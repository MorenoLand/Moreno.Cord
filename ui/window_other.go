//go:build !windows

package ui

import (
	_ "embed"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/system"
)

//go:embed assets/icon.png
var trayIcon []byte

const closesToTray = false

func (a *App) viewEvent(event.Event) {}

func (a *App) quit() {
	a.quitting.Store(true)
	a.window.Perform(system.ActionClose)
}

func (a *App) reveal() {
	a.window.Option(app.Windowed.Option())
	a.window.Perform(system.ActionRaise)
}

func (a *App) toggle() { a.reveal() }
