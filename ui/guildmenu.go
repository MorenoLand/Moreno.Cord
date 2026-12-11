package ui

import (
	"image"
	"io"
	"slices"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type guildMenu struct {
	settingsFor   discord.GuildID
	guildSettings client.GuildSettings
	guildExpanded string
	subList       widget.List
}

var guildNotifyOptions = []struct {
	label         string
	notifications int
	unreads       int
	change        map[string]any
}{
	{"All Messages", 0, 0, map[string]any{"message_notifications": 0, "unread_setting": 1}},
	{"@mentions + Unreads", 1, 1, map[string]any{"message_notifications": 1, "unread_setting": 1}},
	{"Only @mentions", 1, 2, map[string]any{"message_notifications": 1, "unread_setting": 2}},
	{"Nothing", 2, 0, map[string]any{"message_notifications": 2}},
}

func notifyLabel(s client.GuildSettings) string {
	switch {
	case s.Notifications == 1 && s.Unreads == 1:
		return "@mentions + Unreads"
	case s.Notifications == 0:
		return "All Messages"
	case s.Notifications == 1:
		return "Only @mentions"
	}
	return "Nothing"
}

func (a *App) changeSettings(guild discord.GuildID, work func() (client.GuildSettings, error)) {
	a.async(func() error {
		s, err := work()
		a.post(func() {
			if err == nil && a.settingsFor == guild {
				a.guildSettings = s
				a.refresh()
			}
		})
		return err
	})
}

func (a *App) guildMenuView(gtx layout.Context, t target) layout.Dimensions {
	size, c, guild := gtx.Constraints.Max, a.client, t.guild
	if a.settingsFor != guild {
		a.settingsFor, a.guildSettings, a.guildExpanded = guild, client.GuildSettings{}, ""
		a.changeSettings(guild, func() (client.GuildSettings, error) { return c.SetGuildSettings(guild, map[string]any{}) })
	}
	closeMenu := func() { a.menu, a.settingsFor = nil, 0 }
	if a.menuShade.Clicked(gtx) {
		closeMenu()
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	s, can := a.guildSettings, c.GuildPermissions(guild)
	var parts []layout.FlexChild
	byKey := map[string]layout.FlexChild{}
	row := func(key, label, sub, mark string, danger, stay bool, run func()) {
		if a.prefs.NoDeveloper && isCopyID(label) {
			return
		}
		click := a.part("guildmenu/" + key)
		a.hoverOpen(gtx, click, "guild", mark, run)
		if click.Clicked(gtx) {
			if !stay {
				closeMenu()
			}
			run()
			gtx.Execute(op.InvalidateCmd{})
		}
		color := textColor
		if danger {
			color = alertColor
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if a.measuring {
				return a.menuNeed(gtx, label, sub, mark, t.header && guildMenuIcons[key] != "")
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !t.header || guildMenuIcons[key] == "" {
							return menuIcon(gtx, label, color)
						}
						return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, guildMenuIcons[key], 18, color) })
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if sub != "" {
							return a.twoLines(gtx, label, sub, color)
						}
						return a.label(gtx, 14, color, font.Medium, 1, label)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 14, mutedColor, font.Normal, 1, mark)
					}),
				)
			})
		}))
		byKey[key] = parts[len(parts)-1]
	}
	line := func() {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				s := image.Pt(gtx.Constraints.Max.X, gtx.Dp(unit.Dp(1)))
				fill(gtx, menuLine, s, 0)
				return layout.Dimensions{Size: s}
			})
		}))
	}
	expand := func(key string) func() {
		return func() {
			a.guildExpanded = key
		}
	}
	form := func(title string, fields []client.Component, submit func(map[string]string) error) func() {
		return func() {
			a.post(func() {
				a.dialog(title, fields, func(v map[string]string) { a.async(func() error { return submit(v) }) })
			})
		}
	}
	row("read", "Mark As Read", "", "", false, false, func() {
		if channels, err := c.Cabinet.Channels(guild); err == nil {
			for _, ch := range channels {
				c.MarkRead(ch.ID)
			}
		}
		a.post(a.refresh)
	})
	line()
	row("invite", "Invite to Server", "", "", false, false, func() {
		a.post(func() { a.selectGuild(guild); a.invitePeople = true })
	})
	row("join", "Join a server", "", "", false, false, func() { a.post(a.joinDialog) })
	line()
	mute := "Mute Server"
	if s.Muted {
		mute = "Unmute Server"
	}
	row("mute", mute, "", "", false, false, func() {
		a.changeSettings(guild, func() (client.GuildSettings, error) { return c.MuteServer(guild, !s.Muted) })
	})
	current := notifyLabel(s)
	row("notifications", "Notification Settings", current, "›", false, true, expand("notifications"))
	row("hide", "Hide Muted Channels", "", checkMark(s.HideMuted), false, true, func() {
		a.changeSettings(guild, func() (client.GuildSettings, error) {
			return c.SetGuildSettings(guild, map[string]any{"hide_muted_channels": !s.HideMuted})
		})
	})
	row("all", "Show All Channels", "", checkMark(s.ShowAll()), false, true, func() {
		a.changeSettings(guild, func() (client.GuildSettings, error) { return c.ShowAllChannels(guild, s, !s.ShowAll()) })
	})
	row("move", "Move to...", "", "❯", false, true, expand("move"))
	line()
	if can.Has(discord.PermissionManageGuild) {
		row("settings", "Server Settings", "", "›", false, true, expand("settings"))
	}
	if g, err := c.Cabinet.Guild(guild); err == nil && slices.Contains(g.Features, discord.GuildFeature("COMMUNITY")) {
		row("community", "Community Settings", "", "", false, false, func() {
			a.post(func() { a.openServerSettings(guild, "Community Overview") })
		})
	}
	row("privacy", "Privacy Settings", "", "", false, false, func() { a.post(func() { a.openSettings(pageAccount) }) })
	row("profile", "Edit Per-server Profile", "", "", false, false, form("Edit Per-server Profile", []client.Component{input("nick", "Server nickname", "")}, func(v map[string]string) error { return c.ServerNick(guild, v["nick"]) }))
	line()
	if can.Has(discord.PermissionManageChannels) {
		row("channel", "Create Channel", "", "", false, false, form("Create Channel", []client.Component{input("name", "Channel name", "")}, func(v map[string]string) error { return c.NewChannel(guild, v["name"], false) }))
		row("category", "Create Category", "", "", false, false, form("Create Category", []client.Component{input("name", "Category name", "")}, func(v map[string]string) error { return c.NewCategory(guild, v["name"]) }))
	}
	if can.Has(discord.PermissionManageEvents) {
		row("event", "Create Event", "", "", false, false, form("Create Event", []client.Component{input("name", "Event topic", ""), input("location", "Location", ""), input("hours", "Starts in (hours)", "1")}, func(v map[string]string) error { return c.NewEvent(guild, v["name"], v["location"], v["hours"]) }))
	}
	if can&(discord.PermissionManageChannels|discord.PermissionManageEvents) != 0 {
		line()
	}
	row("report", "Report Server", "", "", false, false, func() { openURL("https://dis.gd/report") })
	pause := client.Component{Type: 3, CustomID: "what", Label: "Pause", Options: []client.Choice{{Label: "Invites and DMs", Value: "both"}, {Label: "Invites", Value: "invites"}, {Label: "Direct messages", Value: "dms"}}}
	if can.Has(discord.PermissionManageGuild) {
		row("security", "Security Actions", "", "", true, false, form("Security Actions", []client.Component{pause, input("hours", "Hours (0 to resume, up to 24)", "1")}, func(v map[string]string) error {
			hours, err := strconv.Atoi(v["hours"])
			if err != nil {
				return err
			}
			return c.PauseActions(guild, min(hours, 24), v["what"] != "dms", v["what"] != "invites")
		}))
	}
	row("leave", "Leave Server", "", "", true, false, func() { a.post(func() { a.askLeave(t) }) })
	line()
	if g, err := c.Cabinet.Guild(guild); err == nil && a.plugin(pluginViewIcons) {
		if g.Icon != "" {
			row("viewicon", "View Server Icon", "", "", false, false, func() { a.post(func() { a.viewImage(g.Name, g.IconURLWithType(discord.PNGImage)+"?size=1024") }) })
		}
		if g.Banner != "" {
			row("viewbanner", "View Server Banner", "", "", false, false, func() { a.post(func() { a.viewImage(g.Name, g.BannerURLWithType(discord.PNGImage)+"?size=1024") }) })
		}
	}
	row("copy", "Copy Server Info", "", "›", false, true, expand("copy"))
	if t.header {
		parts = nil
		row("boost", "Server Boost", "", "", false, false, func() { a.post(a.openBoosts) })
		row("threads", "Active Threads", "", "", false, false, func() { a.info("Active Threads", func() (string, error) { return c.ActiveThreads(guild) }) })
		row("apps", "App Directory", "", "", false, false, func() { a.post(a.openDiscover) })
		if can.Has(discord.PermissionManageGuild) {
			row("insights", "Server Insights", "", "", false, false, func() { openURL("https://discord.com/developers/servers/" + guild.String()) })
		}
		parts = nil
		for _, group := range [][]string{{"boost"}, {"invite", "settings", "insights", "channel", "category", "event", "threads", "apps"}, {"all", "notifications", "privacy"}, {"profile", "hide"}, {"security", "report", "leave"}, {"copy"}} {
			if len(parts) > 0 {
				line()
			}
			for _, key := range group {
				if child, ok := byKey[key]; ok {
					parts = append(parts, child)
				}
			}
		}
	}
	main := parts
	parts = nil
	copyText := func(value string) func() {
		return func() {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		}
	}
	switch a.guildExpanded {
	case "notifications":
		change := func(field string, value any) func() {
			return func() {
				a.changeSettings(guild, func() (client.GuildSettings, error) { return c.SetGuildSettings(guild, map[string]any{field: value}) })
			}
		}
		for i, option := range guildNotifyOptions {
			on := s.Notifications == option.notifications && (option.notifications != 1 || s.Unreads == option.unreads)
			change := option.change
			row("notify/"+strconv.Itoa(i), option.label, "", radioMark(on), false, true, func() {
				a.changeSettings(guild, func() (client.GuildSettings, error) { return c.SetGuildSettings(guild, change) })
			})
		}
		line()
		row("everyone", "Suppress @everyone and @here", "", checkMark(s.Everyone), false, true, change("suppress_everyone", !s.Everyone))
		row("roles", "Suppress All Role @mentions", "", checkMark(s.Roles), false, true, change("suppress_roles", !s.Roles))
		row("highlights", "Suppress Highlights", "", checkMark(s.Highlights == 1), false, true, change("notify_highlights", map[bool]int{true: 2, false: 1}[s.Highlights == 1]))
		row("events", "Mute New Events", "", checkMark(s.Events), false, true, change("mute_scheduled_events", !s.Events))
		line()
		row("push", "Mobile Push Notifications", "", checkMark(s.Push), false, true, change("mobile_push", !s.Push))
	case "move":
		current := int64(-1)
		for _, f := range a.folders {
			for _, g := range f.Guilds {
				if g.ID == guild {
					current = f.ID
				}
			}
		}
		move := func(folder int64) func() {
			return func() {
				a.async(func() error {
					if err := c.MoveGuild(guild, folder); err != nil {
						return err
					}
					a.post(a.refresh)
					return nil
				})
			}
		}
		row("move/none", "No Folder", "", radioMark(current == 0), false, false, move(0))
		for _, f := range a.folders {
			if f.ID == 0 {
				continue
			}
			name := f.Name
			if name == "" {
				name = "Folder"
			}
			row("move/"+strconv.FormatInt(f.ID, 10), name, "", radioMark(current == f.ID), false, false, move(f.ID))
		}
	case "copy":
		row("copy/id", "Copy Server ID", "", "", false, false, copyText(guild.String()))
		if g, err := c.Cabinet.Guild(guild); err == nil && g.Icon != "" {
			row("copy/icon", "Copy Server Icon Image Link", "", "", false, false, copyText(g.IconURLWithType(discord.PNGImage)))
		}
	case "settings":
		for _, p := range serverPages {
			row("page/"+p.title, p.title, "", "", false, false, func() { a.post(func() { a.openServerSettings(guild, p.title) }) })
		}
	}
	sub := parts
	parts = main
	drop := float32(0.2)
	switch a.guildExpanded {
	case "settings":
		drop = 0.35
	case "copy":
		drop = 0.85
	}
	a.flyout(gtx, size, main, sub, &a.subList, drop)
	return layout.Dimensions{Size: size}
}
