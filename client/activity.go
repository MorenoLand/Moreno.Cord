package client

import (
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
)

type Activity struct {
	Text   string
	Game   bool
	Mobile bool
}

func (c *Client) Activity(guildID discord.GuildID, id discord.UserID) (out Activity) {
	p, err := c.PresenceStore.Presence(guildID, id)
	if err != nil {
		if p, err = c.PresenceStore.Presence(0, id); err != nil {
			return out
		}
	}
	active := func(s discord.Status) bool { return s != "" && s != discord.OfflineStatus }
	out.Mobile = active(p.ClientStatus.Mobile) && !active(p.ClientStatus.Desktop) && !active(p.ClientStatus.Web)
	custom := ""
	for _, a := range p.Activities {
		if a.Type == discord.CustomActivity {
			custom = a.State
			if a.Emoji != nil && !a.Emoji.ID.IsValid() {
				custom = strings.TrimSpace(a.Emoji.Name + " " + custom)
			}
		} else if !out.Game {
			out.Text, out.Game = a.Name, true
		}
	}
	if custom != "" {
		out.Text, out.Game = custom, false
	}
	return out
}

func (c *Client) StatusOf(guildID discord.GuildID, id discord.UserID) discord.Status {
	if s := c.status(guildID, id); s != discord.OfflineStatus {
		return s
	}
	return c.status(0, id)
}

func (c *Client) Playing(id discord.UserID) (out discord.Activity, ok bool) {
	p, err := c.PresenceStore.Presence(0, id)
	if err != nil {
		return out, false
	}
	for _, a := range p.Activities {
		if a.Type != discord.CustomActivity {
			return a, true
		}
	}
	return out, false
}

func ActivityImage(a discord.Activity) string {
	if a.Assets == nil || a.Assets.LargeImage == "" {
		return ""
	}
	if path, external := strings.CutPrefix(a.Assets.LargeImage, "mp:"); external {
		return "https://media.discordapp.net/" + path
	}
	return cdn + "app-assets/" + a.AppID.String() + "/" + a.Assets.LargeImage + ".png?size=128"
}
