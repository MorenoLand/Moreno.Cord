//go:build !android

package client

import "github.com/zalando/go-keyring"

const service = "Moreno.Cord"

func loadToken(key string) string       { t, _ := keyring.Get(service, key); return t }
func saveToken(key, token string) error { return keyring.Set(service, key, token) }
func deleteToken(key string) error      { return keyring.Delete(service, key) }
