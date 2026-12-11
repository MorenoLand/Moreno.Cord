package ui

import (
	_ "embed"
	"unsafe"

	"gioui.org/app"
	"gioui.org/io/event"
	"golang.org/x/sys/windows"
)

//go:embed assets/icon.ico
var trayIcon []byte

const closesToTray = true

const wmClose, wmPositioned, wmFrame, swHide, swShow, swRestore = 0x10, 0x47, 0x8001, 0, 5, 9

const wmDropFiles, wmCopyGlobalData, wmCopyData, allowMessage = 0x233, 0x49, 0x4A, 1

var (
	setWindowLong    = user32.NewProc("SetWindowLongPtrW")
	callWindowProc   = user32.NewProc("CallWindowProcW")
	showWindow       = user32.NewProc("ShowWindow")
	foregroundWindow = user32.NewProc("SetForegroundWindow")
	isIconic         = user32.NewProc("IsIconic")
	postMessage      = user32.NewProc("PostMessageW")
	allowFilter      = user32.NewProc("ChangeWindowMessageFilterEx")
	extendFrame      = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmExtendFrameIntoClientArea")
)

func (a *App) viewEvent(e event.Event) {
	if view, ok := e.(app.Win32ViewEvent); ok {
		a.hook(view.HWND)
	}
}

func (a *App) quit() {
	a.quitting.Store(true)
	postMessage.Call(a.hwnd.Load(), wmClose, 0, 0)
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
		if message == wmDropFiles {
			files := dropped(wparam)
			dragFinish.Call(wparam)
			a.post(func() { a.drop(files) })
			return 0
		}
		if message == wmSize {
			result, _, _ := callWindowProc.Call(previous, window, message, wparam, lparam)
			squircle(window)
			return result
		}
		if message == wmFrame {
			squircle(window)
			margins := [4]int32{0, 0, 1, 0}
			extendFrame.Call(window, uintptr(unsafe.Pointer(&margins)))
			for _, allowed := range []uintptr{wmDropFiles, wmCopyData, wmCopyGlobalData} {
				allowFilter.Call(window, allowed, allowMessage, 0)
			}
			dragAcceptFiles.Call(window, 1)
			return 0
		}
		result, _, _ := callWindowProc.Call(previous, window, message, wparam, lparam)
		if message == wmPositioned {
			postMessage.Call(window, wmFrame, 0, 0)
		}
		return result
	})
	index := -4
	previous, _, _ = setWindowLong.Call(hwnd, uintptr(index), proc)
	postMessage.Call(hwnd, wmFrame, 0, 0)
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

func (a *App) toggle() {
	hwnd := a.hwnd.Load()
	if iconic, _, _ := isIconic.Call(hwnd); iconic != 0 || a.hidden.Load() {
		a.reveal()
		return
	}
	a.hidden.Store(true)
	showWindow.Call(hwnd, swHide)
	go a.trim()
}
