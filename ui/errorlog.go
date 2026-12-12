package ui

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *App) logError() {
	if a.chatError == a.loggedError {
		return
	}
	a.loggedError = a.chatError
	if a.chatError == "" || strings.HasPrefix(a.chatError, "Invite link copied") {
		return
	}
	path := filepath.Join(filepath.Dir(prefsPath()), "errors.log")
	os.MkdirAll(filepath.Dir(path), 0o700)
	if file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		file.WriteString(time.Now().Format(time.RFC3339) + " " + a.chatError + "\n")
		file.Close()
	}
}
