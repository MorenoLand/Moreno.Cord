//go:build android

package client

import (
	"os"
	"path/filepath"
	"strings"
)

func tokenPath() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "token")
}

func LoadToken() string {
	data, _ := os.ReadFile(tokenPath())
	return strings.TrimSpace(string(data))
}

func SaveToken(token string) error {
	os.MkdirAll(filepath.Dir(tokenPath()), 0o700)
	return os.WriteFile(tokenPath(), []byte(token), 0o600)
}

func DeleteToken() error { return os.Remove(tokenPath()) }
