//go:build android

package ui

import "runtime/debug"

func (a *App) startTray() {}

func (a *App) trim() {
	a.turn.Lock()
	clear(a.images.entries)
	a.turn.Unlock()
	debug.FreeOSMemory()
}
