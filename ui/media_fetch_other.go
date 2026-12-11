//go:build !linux || android

package ui

func canFetch() bool { return false }

func fetchDecoder(func(done, total int64)) error { return nil }
