package ui

import (
	"os/exec"
	"strings"
	"syscall"
)

func speak(text string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", "Add-Type -AssemblyName System.Speech; (New-Object System.Speech.Synthesis.SpeechSynthesizer).Speak([Console]::In.ReadToEnd())")
	cmd.Stdin, cmd.SysProcAttr = strings.NewReader(text), &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd.Run()
}
