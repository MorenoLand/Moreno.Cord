package ui

import (
	"image"
	"io"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type guildMenu struct {
	settingsFor   discord.GuildID
	guildSettings client.GuildSettings
	guildExpanded string
	subList       widget.List
}

var notificationNames = []string{"All Messages", "Only @mentions", "Nothing"}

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
	row := func(key, label, sub, mark string, danger, stay bool, run func()) {
		click := a.part("guildmenu/" + key)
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
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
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
	}
	line := func() {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				s := image.Pt(gtx.Constraints.Max.X, gtx.Dp(unit.Dp(1)))
				fill(gtx, menuEdge, s, 0)
				return layout.Dimensions{Size: s}
			})
		}))
	}
	check := func(on bool) string {
		if on {
			return "☑"
		}
		return "☐"
	}
	expand := func(key string) func() {
		return func() {
			if a.guildExpanded == key {
				key = ""
			}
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
	line()
	mute := "Mute Server"
	if s.Muted {
		mute = "Unmute Server"
	}
	row("mute", mute, "", "", false, false, func() {
		a.changeSettings(guild, func() (client.GuildSettings, error) { return c.MuteServer(guild, !s.Muted) })
	})
	current := notificationNames[min(max(s.Notifications, 0), 2)]
	row("notifications", "Notification Settings", current, "›", false, true, expand("notifications"))
	if a.guildExpanded == "notifications" {
		for i, label := range notificationNames {
			mark := "○"
			if i == s.Notifications {
				mark = "◉"
			}
			row("notify/"+strconv.Itoa(i), "    "+label, "", mark, false, true, func() {
				a.changeSettings(guild, func() (client.GuildSettings, error) {
					return c.SetGuildSettings(guild, map[string]any{"message_notifications": i})
				})
			})
		}
	}
	row("hide", "Hide Muted Channels", "", check(s.HideMuted), false, true, func() {
		a.changeSettings(guild, func() (client.GuildSettings, error) {
			return c.SetGuildSettings(guild, map[string]any{"hide_muted_channels": !s.HideMuted})
		})
	})
	row("all", "Show All Channels", "", check(s.ShowAll()), false, true, func() {
		a.changeSettings(guild, func() (client.GuildSettings, error) { return c.ShowAllChannels(guild, s, !s.ShowAll()) })
	})
	line()
	if can.Has(discord.PermissionManageGuild) {
		row("settings", "Server Settings", "", "›", false, true, expand("settings"))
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
	row("copy", "Copy Server Info", "", "›", false, true, expand("copy"))
	main := parts
	parts = nil
	copyText := func(value string) func() {
		return func() {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		}
	}
	switch a.guildExpanded {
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
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(220), 0), Max: image.Pt(gtx.Dp(220), size.Y)}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	call := record.Stop()
	at := image.Pt(min(a.menuAt.X, size.X-dims.Size.X), max(min(a.menuAt.Y-gtx.Dp(32), size.Y-dims.Size.Y-gtx.Dp(4)), 0))
	offset := op.Offset(at).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	if len(sub) > 0 {
		record := op.Record(gtx.Ops)
		local.Constraints.Max.Y = size.Y - gtx.Dp(16)
		a.subList.Axis = layout.Vertical
		side := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, gtx.Dp(360))
				gtx.Constraints.Min.Y = 0
				return material.List(a.theme, &a.subList).Layout(gtx, len(sub), func(gtx layout.Context, i int) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, sub[i])
				})
			})
		})
		call := record.Stop()
		x := at.X + dims.Size.X + gtx.Dp(4)
		if x+side.Size.X > size.X {
			x = at.X - side.Size.X - gtx.Dp(4)
		}
		y := at.Y + dims.Size.Y - side.Size.Y
		if a.guildExpanded == "settings" {
			y = at.Y + dims.Size.Y/3
		}
		defer op.Offset(image.Pt(x, max(min(y, size.Y-side.Size.Y), 0))).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
	}
	return layout.Dimensions{Size: size}
}
