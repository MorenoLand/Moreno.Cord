package rpc

import (
	"net"
	"strconv"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func listen() (listener net.Listener, err error) {
	for i := 0; i < 10; i++ {
		if listener, err = winio.ListenPipe(`\\.\pipe\discord-ipc-`+strconv.Itoa(i), nil); err == nil {
			break
		}
	}
	return listener, err
}

func running(pid uint32) bool {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	var code uint32
	return windows.GetExitCodeProcess(handle, &code) == nil && code == 259
}
