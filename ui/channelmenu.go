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
	threadJoined    bool
	threadMuted     bool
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
		if a.threadJoined, a.threadMuted = false, false; t.thread {
			go func() {
				joined, muted := c.ThreadMembership(id)
				a.post(func() {
					if a.channelFor == id {
						a.threadJoined, a.threadMuted = joined, muted
					}
				})
			}()
		}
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
			a.channelExpanded = key
		}
	}
	copyText := func(value string) func() {
		return done(func() {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		})
	}
	main.row(gtx, "read", "Mark As Read", "", "", false, done(func() { c.MarkRead(id); a.post(a.refresh) }))
	if a.tabsOn() && len(a.tabList) < maxTabs {
		main.row(gtx, "newtab", "Open in New Tab", "", "", false, done(func() { a.post(func() { a.tabOpen(place{a.guild, id}, false) }) }))
	}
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
	if ch, err := c.Cabinet.Channel(id); err == nil && (ch.Type == discord.GuildVoice || ch.Type == discord.GuildStageVoice) && c.Offline().HasPermissions(id, discord.PermissionConnect) {
		main.row(gtx, "chat", "Open Chat", "", "", false, done(func() { a.post(func() { a.openChannel(id) }) }))
	}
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
	if ch, err := c.Cabinet.Channel(id); err == nil && strings.TrimSpace(ch.Topic) != "" {
		main.row(gtx, "topic", "Copy Topic", "", "", false, copyText(ch.Topic))
	}
	main.row(gtx, "id", "Copy Channel ID", "", "", false, copyText(id.String()))
	if t.category {
		main.parts = nil
		a.categoryRows(gtx, main, t, manage, done, expand, copyText)
	}
	if t.thread {
		main.parts = nil
		a.threadRows(gtx, main, side, t, done, copyText)
	}
	switch a.channelExpanded {
	case "mute":
		for _, m := range muteChoices {
			side.row(gtx, m.label, m.label, "", "", false, done(func() {
				if t.thread {
					a.async(func() error { return c.MuteThread(id, client.MuteFor(m.minutes)) })
					return
				}
				a.setChannel(guild, id, client.MuteFor(m.minutes))
			}))
		}
	case "notify":
		for _, n := range channelNotifications {
			label := n.label
			if t.category && n.value == 3 {
				label = "Use Server Default"
			}
			side.row(gtx, n.label, label, "", radioMark(n.value == s.Notifications), false, func() { a.setChannel(guild, id, map[string]any{"message_notifications": n.value}) })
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

func (a *App) categoryRows(gtx layout.Context, main *menuList, t target, manage bool, done func(func()) func(), expand func(string) func(), copyText func(string) func()) {
	c, guild, id, s := a.client, a.guild, t.channel, a.channelSettings
	main.row(gtx, "read", "Mark As Read", "", "", false, done(func() {
		parent := discord.ChannelID(0)
		for _, ch := range a.channels {
			if ch.Category {
				parent = ch.ID
			} else if parent == id {
				c.MarkRead(ch.ID)
			}
		}
		a.post(a.refresh)
	}))
	main.line()
	check := "☐"
	if a.collapsed[id] {
		check = "☑"
	}
	main.row(gtx, "collapse", "Collapse Category", "", check, false, func() { a.collapsed[id] = !a.collapsed[id] })
	main.row(gtx, "collapseall", "Collapse All Categories", "", "", false, done(func() {
		for _, ch := range a.channels {
			if ch.Category {
				a.collapsed[ch.ID] = true
			}
		}
	}))
	main.line()
	if s.Muted {
		main.row(gtx, "unmute", "Unmute Category", "", "", false, done(func() { a.setChannel(guild, id, map[string]any{"muted": false}) }))
	} else {
		main.row(gtx, "mute", "Mute Category", "", "›", false, expand("mute"))
	}
	current := "Use Server Default"
	for _, n := range channelNotifications {
		if n.value == s.Notifications && n.value != 3 {
			current = n.label
		}
	}
	main.row(gtx, "notify", "Notification Settings", current, "›", false, expand("notify"))
	if manage {
		main.line()
		main.row(gtx, "edit", "Edit Category", "", "", false, done(func() {
			a.post(func() {
				name := input("name", "Category Name", "")
				name.Value = t.name
				a.dialog("Edit Category", []client.Component{name}, func(v map[string]string) { a.async(func() error { return c.EditChannel(id, v["name"], "") }) })
				a.submitText = "Save Changes"
			})
		}))
		main.row(gtx, "delete", "Delete Category", "", "", true, done(func() {
			a.post(func() {
				a.dialog("Delete Category", []client.Component{{Type: 10, Content: "Are you sure you want to delete " + t.name + "? This cannot be undone."}}, func(map[string]string) { a.async(func() error { return c.DeleteChannelNow(id) }) })
				a.submitText = "Delete Category"
			})
		}))
	}
	main.line()
	main.row(gtx, "id", "Copy Category ID", "", "", false, copyText(id.String()))
}
