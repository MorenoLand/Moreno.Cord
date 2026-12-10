package rpc

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"

	"github.com/Microsoft/go-winio"
)

const (
	opHandshake, opFrame, opClose, opPing, opPong = 0, 1, 2, 3, 4
	maxFrame                                      = 64 << 10
)

type Resolver func(appID string, activity map[string]any) map[string]any

type Server struct {
	listener net.Listener
	user     map[string]any
	resolve  Resolver
	publish  func([]map[string]any)
	mutex    sync.Mutex
	active   map[net.Conn]map[string]any
	conns    map[net.Conn]bool
	pids     map[net.Conn]uint32
	kept     map[uint32]saved
	done     chan struct{}
	closed   bool
}

type message struct {
	Cmd   string          `json:"cmd"`
	Nonce any             `json:"nonce"`
	Evt   string          `json:"evt"`
	Args  json.RawMessage `json:"args"`
}

func Listen(user map[string]any, resolve Resolver, publish func([]map[string]any)) (*Server, error) {
	var listener net.Listener
	var err error
	for i := 0; i < 10; i++ {
		if listener, err = winio.ListenPipe(`\\.\pipe\discord-ipc-`+strconv.Itoa(i), nil); err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("rich presence pipe: %w", err)
	}
	s := &Server{listener: listener, user: user, resolve: resolve, publish: publish, active: map[net.Conn]map[string]any{}, conns: map[net.Conn]bool{}, pids: map[net.Conn]uint32{}, kept: map[uint32]saved{}, done: make(chan struct{})}
	s.restore()
	go s.watch()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return s, nil
}

func (s *Server) Close() {
	s.listener.Close()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.store()
	s.closed = true
	close(s.done)
	for conn := range s.conns {
		conn.Close()
	}
}

func read(r io.Reader) (uint32, []byte, error) {
	var head [8]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	size := binary.LittleEndian.Uint32(head[4:])
	if size > maxFrame {
		return 0, nil, fmt.Errorf("frame of %d bytes", size)
	}
	body := make([]byte, size)
	_, err := io.ReadFull(r, body)
	return binary.LittleEndian.Uint32(head[:4]), body, err
}

func write(w io.Writer, op uint32, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	frame := binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, op), uint32(len(body)))
	_, err = w.Write(append(frame, body...))
	return err
}

func (s *Server) update(conn net.Conn, activity map[string]any) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if _, had := s.active[conn]; !had && activity == nil {
		return
	}
	if delete(s.active, conn); activity != nil {
		s.active[conn] = activity
		delete(s.kept, s.pids[conn])
	}
	if !s.closed {
		s.store()
	}
	s.publish(s.list())
}

func (s *Server) serve(conn net.Conn) {
	s.mutex.Lock()
	s.conns[conn] = true
	s.mutex.Unlock()
	defer func() {
		s.update(conn, nil)
		s.mutex.Lock()
		delete(s.conns, conn)
		s.mutex.Unlock()
		conn.Close()
	}()
	op, body, err := read(conn)
	var hello struct {
		ClientID string `json:"client_id"`
	}
	if err != nil || op != opHandshake || json.Unmarshal(body, &hello) != nil || hello.ClientID == "" {
		return
	}
	ready := map[string]any{"cmd": "DISPATCH", "evt": "READY", "nonce": nil, "data": map[string]any{"v": 1, "user": s.user, "config": map[string]any{"cdn_host": "cdn.discordapp.com", "api_endpoint": "//discord.com/api", "environment": "production"}}}
	if write(conn, opFrame, ready) != nil {
		return
	}
	for {
		op, body, err := read(conn)
		if err != nil || op == opClose {
			return
		}
		if op == opPing {
			write(conn, opPong, json.RawMessage(body))
			continue
		}
		var m message
		if op != opFrame || json.Unmarshal(body, &m) != nil {
			continue
		}
		reply := map[string]any{"cmd": m.Cmd, "nonce": m.Nonce, "evt": nil, "data": nil}
		switch m.Cmd {
		case "SET_ACTIVITY":
			var args struct {
				PID      uint32         `json:"pid"`
				Activity map[string]any `json:"activity"`
			}
			if json.Unmarshal(m.Args, &args) != nil {
				return
			}
			s.mutex.Lock()
			s.pids[conn] = args.PID
			s.mutex.Unlock()
			if args.Activity != nil {
				reply["data"] = args.Activity
				s.update(conn, s.resolve(hello.ClientID, args.Activity))
			} else {
				s.update(conn, nil)
			}
		case "SUBSCRIBE", "UNSUBSCRIBE":
			reply["data"] = map[string]any{"evt": m.Evt}
		default:
			reply["evt"], reply["data"] = "ERROR", map[string]any{"code": 4002, "message": "unsupported command " + m.Cmd}
		}
		if write(conn, opFrame, reply) != nil {
			return
		}
	}
}
