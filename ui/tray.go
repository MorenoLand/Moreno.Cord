//go:build !android

package ui

import (
	_ "embed"
	"runtime"
	"runtime/debug"

	"fyne.io/systray"
)

func (a *App) startTray() {
	go func() {
		runtime.LockOSThread()
		systray.Run(func() {
			systray.SetIcon(trayIcon)
			systray.SetTooltip("Moreno.Cord")
			systray.SetOnTapped(a.toggle)
			open, quit := systray.AddMenuItem("Open", ""), systray.AddMenuItem("Quit", "")
			for {
				select {
				case <-open.ClickedCh:
					a.reveal()
				case <-quit.ClickedCh:
					a.quit()
				}
			}
		}, nil)
	}()
}

func (a *App) trim() {
	a.turn.Lock()
	clear(a.images.entries)
	a.turn.Unlock()
	debug.FreeOSMemory()
}
