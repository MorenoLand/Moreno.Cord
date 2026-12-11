//go:build !android

package client

import "github.com/zalando/go-keyring"

const service, account = "Moreno.Cord", "token"

func LoadToken() string            { t, _ := keyring.Get(service, account); return t }
func SaveToken(token string) error { return keyring.Set(service, account, token) }
func DeleteToken() error           { return keyring.Delete(service, account) }
