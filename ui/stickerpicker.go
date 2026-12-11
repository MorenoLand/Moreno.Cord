package ui

import (
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) stickerCells(query string, send func(string)) (list []cell) {
	nitro := false
	if me, err := a.client.Cabinet.Me(); err == nil {
		nitro = me.Nitro != discord.NoUserNitro
	}
	picture := func(s client.Sticker) string {
		id, _ := discord.ParseSnowflake(s.ID)
		return stickerURL(discord.StickerID(id), discord.StickerFormatType(s.Format))
	}
	byGuild := map[string][]client.Sticker{}
	for _, s := range a.client.Stickers() {
		byGuild[s.Guild] = append(byGuild[s.Guild], s)
	}
	byID := map[string]cell{}
	var groups []cell
	add := func(header, icon string, stickers []client.Sticker) {
		var found []cell
		for _, s := range stickers {
			item := cell{key: "sticker/" + s.ID, image: picture(s), name: s.Name, from: header, source: icon, run: func() { send(s.ID) }}
			byID[s.ID] = item
			if query == "" || strings.Contains(strings.ToLower(s.Name), query) {
				found = append(found, item)
			}
		}
		if len(found) > 0 {
			groups = append(append(groups, cell{header: header, icon: icon}), found...)
		}
	}
	var order []client.Guild
	for _, f := range a.folders {
		for _, g := range f.Guilds {
			if g.ID == a.guild {
				order = append([]client.Guild{g}, order...)
			} else if nitro {
				order = append(order, g)
			}
		}
	}
	for _, g := range order {
		add(g.Name, g.Icon, byGuild[g.ID.String()])
	}
	if nitro {
		for _, p := range a.packs {
			cover := ""
			for _, s := range p.Stickers {
				if s.ID == p.Cover || cover == "" {
					cover = picture(s)
				}
			}
			add(p.Name, cover, p.Stickers)
		}
	}
	if query == "" {
		var often []cell
		for _, id := range a.usual {
			if item, ok := byID[id]; ok {
				item.key = "often/" + item.key
				often = append(often, item)
			}
		}
		if len(often) > 0 {
			list = append(append(list, cell{header: "Frequently Used", text: "🕘"}), often...)
		}
	}
	return append(list, groups...)
}
