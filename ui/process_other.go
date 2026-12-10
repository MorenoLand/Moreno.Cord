//go:build !windows

package ui

const gamesSupported = false

func runningPaths() map[string]bool { return nil }

func openWindows() []game { return nil }
