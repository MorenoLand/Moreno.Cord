//go:build android

package client

import (
	"os"
	"path/filepath"
	"strings"
)

func tokenPath(key string) string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "token-"+key)
}

func loadToken(key string) string {
	data, _ := os.ReadFile(tokenPath(key))
	return strings.TrimSpace(string(data))
}

func saveToken(key, token string) error {
	os.MkdirAll(filepath.Dir(tokenPath(key)), 0o700)
	return os.WriteFile(tokenPath(key), []byte(token), 0o600)
}

func deleteToken(key string) error { return os.Remove(tokenPath(key)) }
