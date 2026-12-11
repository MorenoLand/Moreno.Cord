package ui

import (
	"regexp"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const userLink, channelPrefix = "user:", "https://discord.com/channels/"

var channelURL = regexp.MustCompile(`^https://(?:(?:ptb|canary)\.)?discord(?:app)?\.com/channels/(@me|\d+)/(\d+)(?:/(\d+))?/?$`)

func guildPart(id discord.GuildID) string {
	if id.IsValid() {
		return id.String()
	}
	return "@me"
}

func linked(url string) (channel discord.ChannelID, message discord.MessageID, ok bool) {
	m := channelURL.FindStringSubmatch(url)
	if m == nil {
		return 0, 0, false
	}
	c, _ := discord.ParseSnowflake(m[2])
	id, _ := discord.ParseSnowflake(m[3])
	return discord.ChannelID(c), discord.MessageID(id), true
}

func (p *parser) channelLink(url string, s style) bool {
	channel, message, ok := linked(url)
	if !ok {
		return false
	}
	ch, err := p.client.Cabinet.Channel(channel)
	if err != nil {
		return false
	}
	var parts []span
	other := ch.GuildID.IsValid() && ch.GuildID != p.guild
	if other {
		if g, err := p.client.Cabinet.Guild(ch.GuildID); err == nil {
			if icon := g.IconURL(); icon != "" {
				parts = append(parts, span{image: icon + "?size=64"}, span{text: " "})
			}
			parts = append(parts, span{text: g.Name})
		}
	}
	name := ch.Name
	if name == "" && len(ch.DMRecipients) > 0 {
		name = p.client.Name(ch.DMRecipients[0])
	}
	if !other || !message.IsValid() {
		if len(parts) > 0 {
			parts = append(parts, span{text: " › "})
		}
		symbol := span{icon: "TextIcon"}
		if !ch.GuildID.IsValid() {
			symbol = span{text: "@"}
		}
		parts = append(parts, symbol, span{text: " " + name})
	}
	if message.IsValid() {
		parts = append(parts, span{text: " › "}, span{icon: "ChatIcon"})
	}
	p.pill(s, parts...)
	return true
}

func (a *App) follow(url string) {
	if e, ok := parseEmoji(url); ok {
		e.at = a.mouse
		a.post(func() { a.emojiPop = &e })
		return
	}
	if id, ok := strings.CutPrefix(url, userLink); ok {
		user, _ := discord.ParseSnowflake(id)
		a.post(func() { a.showProfile(discord.UserID(user)) })
		return
	}
	channel, message, ok := linked(url)
	if !ok {
		openURL(url)
		return
	}
	ch, err := a.client.Cabinet.Channel(channel)
	if err != nil {
		openURL(url)
		return
	}
	a.post(func() {
		if ch.ID != a.channel {
			a.jump(client.Target{Guild: ch.GuildID, Channel: ch.ID})
		}
		if message.IsValid() {
			a.seek(message)
		}
	})
}
