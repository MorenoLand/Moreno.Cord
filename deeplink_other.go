//go:build !windows

package main

func registerScheme() {}

func forwardLink(string) bool { return false }

func serveLinks() {}
