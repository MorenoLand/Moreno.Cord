package ui

import (
	"io"
	"slices"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type channelMenu struct {
	channelFor      discord.ChannelID
	channelSettings client.ChannelSettings
	channelExpanded string
	channelSide     widget.List
}

var muteChoices = []struct {
	label   string
	minutes int
}{{"For 15 minutes", 15}, {"For 1 hour", 60}, {"For 3 hours", 180}, {"For 8 hours", 480}, {"For 24 hours", 1440}, {"Until I turn it back on", 0}}

var channelNotifications = []struct {
	label string
	value int
}{{"Use Category Default", 3}, {"All Messages", 0}, {"Only @mentions", 1}, {"Nothing", 2}}

func (a *App) setChannel(guild discord.GuildID, channel discord.ChannelID, change map[string]any) {
	c := a.client
	a.async(func() error {
		s, err := c.ChannelSettings(guild, channel, change)
		a.post(func() {
			if err == nil && a.channelFor == channel {
				a.channelSettings = s
				a.refresh()
			}
		})
		return err
	})
}

func (a *App) channelMenuView(gtx layout.Context, t target) layout.Dimensions {
	size, c, guild, id := gtx.Constraints.Max, a.client, a.guild, t.channel
	if a.channelFor != id {
		a.channelFor, a.channelSettings, a.channelExpanded = id, client.ChannelSettings{Notifications: 3}, ""
		a.setChannel(guild, id, nil)
	}
	closeMenu := func() { a.menu, a.channelFor = nil, 0 }
	if a.menuShade.Clicked(gtx) {
		closeMenu()
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	s, manage := a.channelSettings, c.GuildPermissions(guild).Has(discord.PermissionManageChannels)
	main, side := &menuList{a: a, scope: "channelmenu/"}, &menuList{a: a, scope: "channelside/"}
	done := func(run func()) func() { return func() { closeMenu(); run() } }
	expand := func(key string) func() {
		return func() {
			if a.channelExpanded == key {
				key = ""
			}
			a.channelExpanded = key
		}
	}
	copyText := func(value string) func() {
		return done(func() {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		})
	}
	main.row(gtx, "read", "Mark As Read", "", "", false, done(func() { c.MarkRead(id); a.post(a.refresh) }))
	main.line()
	favorite := "Add to Favorites"
	if slices.Contains(a.prefs.Favorites, id) {
		favorite = "Remove from Favorites"
	}
	main.row(gtx, "favorite", favorite, "", "", false, done(func() { a.toggleFavorite(id) }))
	main.line()
	main.row(gtx, "invite", "Invite to Channel", "", "", false, done(func() {
		a.async(func() error {
			link, err := c.Invite(id)
			a.post(func() {
				if err == nil {
					a.invite, a.chatError = link, "Invite link copied: "+link
				}
			})
			return err
		})
	}))
	pin := "Pin Channel to Top"
	if s.Pinned() {
		pin = "Unpin Channel"
	}
	main.row(gtx, "pin", pin, "", "", false, done(func() { a.setChannel(guild, id, s.Pin()) }))
	main.row(gtx, "link", "Copy Link", "", "", false, copyText("https://discord.com/channels/"+guild.String()+"/"+id.String()))
	main.line()
	if s.Muted {
		main.row(gtx, "unmute", "Unmute Channel", "", "", false, done(func() { a.setChannel(guild, id, map[string]any{"muted": false}) }))
	} else {
		main.row(gtx, "mute", "Mute Channel", "", "›", false, expand("mute"))
	}
	current := "Use Category Default"
	for _, n := range channelNotifications {
		if n.value == s.Notifications {
			current = n.label
		}
	}
	main.row(gtx, "notify", "Notification Settings", current, "›", false, expand("notify"))
	if manage {
		main.line()
		main.row(gtx, "edit", "Edit Channel", "", "", false, done(func() {
			a.post(func() { a.editDialog(id) })
		}))
		main.row(gtx, "duplicate", "Duplicate Channel", "", "", false, done(func() { a.async(func() error { return c.DuplicateChannel(id) }) }))
		main.row(gtx, "create", "Create Text Channel", "", "", false, done(func() {
			a.post(func() {
				a.dialog("Create Text Channel", []client.Component{input("name", "Channel name", "")}, func(v map[string]string) { a.async(func() error { return c.NewChannel(guild, v["name"], false) }) })
			})
		}))
		main.row(gtx, "delete", "Delete Channel", "", "", true, done(func() {
			a.post(func() {
				a.dialog("Delete Channel", []client.Component{{Type: 10, Content: "Are you sure you want to delete " + t.name + "? This cannot be undone."}}, func(map[string]string) { a.async(func() error { return c.DeleteChannelNow(id) }) })
				a.submitText = "Delete Channel"
			})
		}))
	}
	main.line()
	main.row(gtx, "id", "Copy Channel ID", "", "", false, copyText(id.String()))
	switch a.channelExpanded {
	case "mute":
		for _, m := range muteChoices {
			side.row(gtx, m.label, m.label, "", "", false, done(func() { a.setChannel(guild, id, client.MuteFor(m.minutes)) }))
		}
	case "notify":
		for _, n := range channelNotifications {
			side.row(gtx, n.label, n.label, "", radioMark(n.value == s.Notifications), false, func() { a.setChannel(guild, id, map[string]any{"message_notifications": n.value}) })
		}
	}
	if t.bell {
		main.parts = nil
		if s.Muted {
			main.row(gtx, "unmute", "Unmute Channel", "", "", false, done(func() { a.setChannel(guild, id, map[string]any{"muted": false}) }))
		} else {
			main.row(gtx, "mute", "Mute Channel", "", "›", false, expand("mute"))
		}
		main.line()
		for _, n := range channelNotifications {
			main.row(gtx, "bell/"+n.label, n.label, "", radioMark(n.value == s.Notifications), false, func() { a.setChannel(guild, id, map[string]any{"message_notifications": n.value}) })
		}
		if a.channelExpanded != "mute" {
			side.parts = nil
		}
	}
	a.flyout(gtx, size, main.parts, side.parts, &a.channelSide, 0.4)
	return layout.Dimensions{Size: size}
}
