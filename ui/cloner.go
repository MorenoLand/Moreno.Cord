package ui

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
)

var namedEmoji = regexp.MustCompile(`<(a?):(\w+):(\d+)>`)

type clonable struct {
	name, url string
	sticker   bool
}

func clonables(m *message) (list []clonable) {
	seen := map[string]bool{}
	for _, e := range namedEmoji.FindAllStringSubmatch(m.Content, -1) {
		if ext := ".png"; !seen[e[3]] {
			if e[1] == "a" {
				ext = ".gif"
			}
			seen[e[3]] = true
			list = append(list, clonable{name: e[2], url: "https://cdn.discordapp.com/emojis/" + e[3] + ext + "?size=128"})
		}
	}
	for _, s := range m.Stickers {
		if ext := ".png"; s.FormatType != discord.StickerFormatLottie {
			if s.FormatType == stickerGIF {
				ext = ".gif"
			}
			list = append(list, clonable{name: s.Name, url: "https://media.discordapp.net/stickers/" + s.ID.String() + ext + "?size=320", sticker: true})
		}
	}
	return list
}

func imageOf(m *message) string {
	for _, f := range m.Attachments {
		if strings.HasPrefix(f.ContentType, "image/") {
			return string(f.URL)
		}
	}
	return ""
}

func searchImage(link string) {
	openURL("https://lens.google.com/uploadbyurl?url=" + url.QueryEscape(link))
}

func (a *App) viewImage(title, link string) {
	if link != "" {
		a.view(&message{Message: discord.Message{Author: discord.User{Username: title}}}, link, link, 1024, 1024)
	}
}

func (a *App) inRailOrder(guilds []discord.Guild) []discord.Guild {
	rank := map[discord.GuildID]int{}
	for _, f := range a.folders {
		for _, g := range f.Guilds {
			rank[g.ID] = len(rank)
		}
	}
	out := slices.Clone(guilds)
	slices.SortStableFunc(out, func(x, y discord.Guild) int {
		rx, okx := rank[x.ID]
		ry, oky := rank[y.ID]
		switch {
		case okx && oky:
			return rx - ry
		case okx != oky:
			if okx {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out
}
