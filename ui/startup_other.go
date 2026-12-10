//go:build !windows

package ui

const startupSupported = false

func startsOnLogin() bool { return false }

func setStartsOnLogin(bool) error { return nil }
