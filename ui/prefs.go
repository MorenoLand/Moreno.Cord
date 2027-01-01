package ui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/diamondburned/arikawa/v3/discord"
)

type prefs struct {
	Input, Output   string
	InCut, OutCut   int
	InProfile       string
	Silent          bool
	ExitOnClose     bool
	Recent          []choice
	Favorites       []discord.ChannelID
	Last            map[discord.GuildID]discord.ChannelID
	HideFavorites   bool
	HideProfile     bool
	Zoom            int
	NoAnimate       bool
	NoDeveloper     bool
	HideEmbeds      bool
	HideReactions   bool
	HideAttachments bool
	HideGIF         bool
	HideSticker     bool
	HideEmoji       bool
	HideApps        bool
	ShowStore       bool
	Tabs            bool
	TabStore        tabSave
	TabUses         map[discord.ChannelID]int
	SendButton      bool
	Plugins         map[string]bool
	Games           []game
	SideWidth       int
	ThreadWidth     int
	Used            map[string]int
	Visits          map[discord.ChannelID]int
	SkinTone        int
	MemberWidth     int
	NoPublish       map[discord.ChannelID]bool
}

func prefsPath() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "settings.json")
}

func loadPrefs() (p prefs) {
	data, _ := os.ReadFile(prefsPath())
	json.Unmarshal(data, &p)
	return p
}

func (p prefs) save() error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(prefsPath()), 0o700)
	return os.WriteFile(prefsPath(), data, 0o600)
}
