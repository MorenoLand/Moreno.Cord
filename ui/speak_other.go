//go:build !windows

package ui

import (
	"os/exec"
	"runtime"
	"strings"
)

func speak(text string) error {
	name, args := "spd-say", []string{"--wait", "--pipe-mode"}
	if runtime.GOOS == "darwin" {
		name, args = "say", nil
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
