package client

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

type SavedAccount struct{ ID, Name, Avatar string }

type accountBook struct {
	Active string
	List   []SavedAccount
}

const legacyKey = "token"

func bookPath() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "accounts.json")
}

func loadBook() (b accountBook) {
	data, _ := os.ReadFile(bookPath())
	json.Unmarshal(data, &b)
	return b
}

func (b accountBook) save() {
	data, _ := json.Marshal(b)
	os.MkdirAll(filepath.Dir(bookPath()), 0o700)
	os.WriteFile(bookPath(), data, 0o600)
}

func Accounts() ([]SavedAccount, string) { b := loadBook(); return b.List, b.Active }

func SavedToken() string {
	if b := loadBook(); b.Active != "" {
		if t := loadToken(b.Active); t != "" {
			return t
		}
	}
	return loadToken(legacyKey)
}

func AccountToken(id string) string { return loadToken(id) }

func RememberAccount(a SavedAccount, token string) error {
	if err := saveToken(a.ID, token); err != nil {
		return err
	}
	b := loadBook()
	if i := slices.IndexFunc(b.List, func(o SavedAccount) bool { return o.ID == a.ID }); i >= 0 {
		b.List[i] = a
	} else {
		b.List = append(b.List, a)
	}
	b.Active = a.ID
	b.save()
	deleteToken(legacyKey)
	return nil
}

func SetActiveAccount(id string) { b := loadBook(); b.Active = id; b.save() }

func ForgetAccount(id string) {
	b := loadBook()
	b.List = slices.DeleteFunc(b.List, func(o SavedAccount) bool { return o.ID == id })
	if b.Active == id {
		b.Active = ""
		if len(b.List) > 0 {
			b.Active = b.List[0].ID
		}
	}
	b.save()
	deleteToken(id)
}

func ForgetToken(token string) {
	b := loadBook()
	for _, o := range b.List {
		if loadToken(o.ID) == token {
			ForgetAccount(o.ID)
			return
		}
	}
	if loadToken(legacyKey) == token {
		deleteToken(legacyKey)
	}
}
