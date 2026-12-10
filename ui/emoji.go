package ui

import (
	_ "embed"
	"encoding/json"
	"sync"

	"github.com/diamondburned/arikawa/v3/discord"
)

//go:embed assets/emoji.json
var emojiData []byte

type category struct {
	Name   string     `json:"name"`
	Emojis [][]string `json:"emojis"`
}

var categoryNames = map[string]string{"people": "People", "nature": "Nature", "food": "Food", "activity": "Activities", "travel": "Travel", "objects": "Objects", "symbols": "Symbols", "flags": "Flags"}

var emojiTable = sync.OnceValues(func() (list []category, names map[string]string) {
	json.Unmarshal(emojiData, &list)
	names = map[string]string{}
	for _, c := range list {
		for _, e := range c.Emojis {
			for _, name := range e[1:] {
				names[name] = e[0]
			}
		}
	}
	return list, names
})

type choice struct {
	API       discord.APIEmoji
	Text, URL string
}

func emojiURL(e discord.Emoji) string {
	if e.Animated {
		return "https://cdn.discordapp.com/emojis/" + e.ID.String() + ".gif?size=48"
	}
	return "https://cdn.discordapp.com/emojis/" + e.ID.String() + ".png?size=48"
}
