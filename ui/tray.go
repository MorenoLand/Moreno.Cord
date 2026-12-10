package ui

import (
	_ "embed"
	"runtime"
	"runtime/debug"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
)

//go:embed assets/icon.ico
var trayIcon []byte

const wmClose, swHide, swShow, swRestore = 0x10, 0, 5, 9

var (
	setWindowLong    = user32.NewProc("SetWindowLongPtrW")
	callWindowProc   = user32.NewProc("CallWindowProcW")
	showWindow       = user32.NewProc("ShowWindow")
	foregroundWindow = user32.NewProc("SetForegroundWindow")
	isIconic         = user32.NewProc("IsIconic")
	postMessage      = user32.NewProc("PostMessageW")
)

func (a *App) startTray() {
	go func() {
		runtime.LockOSThread()
		systray.Run(func() {
			systray.SetIcon(trayIcon)
			systray.SetTooltip("Moreno.Cord")
			systray.SetOnTapped(a.reveal)
			open, quit := systray.AddMenuItem("Open", ""), systray.AddMenuItem("Quit", "")
			for {
				select {
				case <-open.ClickedCh:
					a.reveal()
				case <-quit.ClickedCh:
					a.quitting.Store(true)
					postMessage.Call(a.hwnd.Load(), wmClose, 0, 0)
				}
			}
		}, nil)
	}()
}

func (a *App) hook(hwnd uintptr) {
	if hwnd == 0 || !a.hwnd.CompareAndSwap(0, hwnd) {
		return
	}
	var previous uintptr
	proc := windows.NewCallback(func(window, message, wparam, lparam uintptr) uintptr {
		if message == wmClose && !a.quitting.Load() && !a.exitOnClose.Load() {
			a.hidden.Store(true)
			showWindow.Call(window, swHide)
			go a.trim()
			return 0
		}
		result, _, _ := callWindowProc.Call(previous, window, message, wparam, lparam)
		return result
	})
	index := -4
	previous, _, _ = setWindowLong.Call(hwnd, uintptr(index), proc)
}

func (a *App) reveal() {
	hwnd := a.hwnd.Load()
	a.hidden.Store(false)
	command := uintptr(swShow)
	if iconic, _, _ := isIconic.Call(hwnd); iconic != 0 {
		command = swRestore
	}
	showWindow.Call(hwnd, command)
	foregroundWindow.Call(hwnd)
	a.window.Invalidate()
}

func (a *App) trim() {
	a.turn.Lock()
	clear(a.images.entries)
	a.turn.Unlock()
	debug.FreeOSMemory()
}
