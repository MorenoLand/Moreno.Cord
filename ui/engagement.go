package ui

import (
	"gioui.org/layout"
	"github.com/diamondburned/arikawa/v3/discord"
)

var systemToggles = []struct {
	bit   int
	label string
}{{1, "Send a random welcome message when someone joins this server."}, {8, "Prompt members to reply to welcome messages with a sticker."}, {2, "Send a message when someone boosts this server."}, {4, "Send helpful tips for server setup."}}

var idleTimes = []struct {
	seconds int
	label   string
}{{60, "1 minute"}, {300, "5 minutes"}, {900, "15 minutes"}, {1800, "30 minutes"}, {3600, "1 hour"}}

func (a *App) engagementPage(gtx layout.Context, guild discord.GuildID, g *discord.Guild, add func(layout.Widget), gap func(int)) {
	c := a.client
	option := func(key, label, mark string, change map[string]any) {
		click := a.part("engagement/" + key)
		if click.Clicked(gtx) {
			a.async(func() error { return c.EditServer(guild, change) })
		}
		add(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 15, textColor, 0, 2, mark+"   "+label)
			})
		})
	}
	title := func(s string) {
		gap(28)
		add(a.text(16, true, s))
		gap(8)
	}
	channels := func(key, none, field string, current discord.ChannelID, voice bool) {
		option(key+"/none", none, radioMark(!current.IsValid()), map[string]any{field: nil})
		all, _ := c.Cabinet.Channels(guild)
		for _, ch := range all {
			if voice && ch.Type == discord.GuildVoice || !voice && ch.Type == discord.GuildText {
				option(key+"/"+ch.ID.String(), ch.Name, radioMark(ch.ID == current), map[string]any{field: ch.ID})
			}
		}
	}
	title("System Messages Channel")
	channels("system", "No System Messages", "system_channel_id", g.SystemChannelID, false)
	gap(12)
	for _, t := range systemToggles {
		flags := int(g.SystemChannelFlags)
		option(t.label, t.label, checkMark(flags&t.bit == 0), map[string]any{"system_channel_flags": flags ^ t.bit})
	}
	title("Default Notification Settings")
	for i, label := range []string{"All Messages", "Only @mentions"} {
		option(label, label, radioMark(int(g.Notification) == i), map[string]any{"default_message_notifications": i})
	}
	title("Inactive Channel")
	channels("afk", "No Inactive Channel", "afk_channel_id", g.AFKChannelID, true)
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 13, mutedColor, 0, 3, "Automatically move members to this channel and mute them when they have been idle for longer than the inactive timeout. This does not affect browsers.")
	})
	title("Inactive Timeout")
	for _, t := range idleTimes {
		option("idle/"+t.label, t.label, radioMark(int(g.AFKTimeout) == t.seconds), map[string]any{"afk_timeout": t.seconds})
	}
}
