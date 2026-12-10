package main

import "syscall"

func quit() {
	h, _ := syscall.GetCurrentProcess()
	syscall.TerminateProcess(h, 0)
}
