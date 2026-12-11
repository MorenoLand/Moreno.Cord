//go:build !windows

package rpc

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

func listen() (listener net.Listener, err error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	for i := 0; i < 10; i++ {
		path := filepath.Join(dir, "discord-ipc-"+strconv.Itoa(i))
		if conn, dialErr := net.Dial("unix", path); dialErr == nil {
			conn.Close()
		} else {
			os.Remove(path)
		}
		if listener, err = net.Listen("unix", path); err == nil {
			break
		}
	}
	return listener, err
}

func running(pid uint32) bool { return syscall.Kill(int(pid), 0) == nil }
