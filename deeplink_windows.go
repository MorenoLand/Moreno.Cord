package main

import (
	"net"
	"os"
	"strings"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows/registry"

	"morenocord/ui"
)

const linkPipe = `\\.\pipe\moreno-cord-link`

func registerScheme() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	set := func(path, name, value string) {
		if key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE); err == nil {
			key.SetStringValue(name, value)
			key.Close()
		}
	}
	set(`Software\Classes\discord`, "", "URL:Discord Protocol")
	set(`Software\Classes\discord`, "URL Protocol", "")
	set(`Software\Classes\discord\shell\open\command`, "", `"`+exe+`" "%1"`)
}

func forwardLink(link string) bool {
	timeout := 400 * time.Millisecond
	conn, err := winio.DialPipe(linkPipe, &timeout)
	if err != nil {
		return false
	}
	defer conn.Close()
	_, err = conn.Write([]byte(link + "\n"))
	return err == nil
}

func serveLinks() {
	listener, err := winio.ListenPipe(linkPipe, nil)
	if err != nil {
		return
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func(conn net.Conn) {
			defer conn.Close()
			buf := make([]byte, 4096)
			n, _ := conn.Read(buf)
			if link := strings.TrimSpace(string(buf[:n])); strings.HasPrefix(link, "discord://") {
				ui.Links <- link
			}
		}(conn)
	}
}
