package ui

import (
	"image"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type tabItem struct {
	guild   discord.GuildID
	channel discord.ChannelID
	name    string
	icon    string
}

type tabbing struct {
	tabs  []tabItem
	tabAt int
}

func (a *App) tabsOn() bool { return a.prefs.Tabs && a.client != nil }

func (a *App) currentTab() tabItem {
	t := tabItem{guild: a.guild, channel: a.channel, name: "Friends"}
	if g, err := a.client.Cabinet.Guild(a.guild); err == nil && g.Icon != "" {
		t.icon = g.IconURLWithType(discord.PNGImage) + "?size=64"
	}
	if a.channel.IsValid() {
		if ch, err := a.client.Cabinet.Channel(a.channel); err == nil {
			t.name = ch.Name
			if ch.GuildID.IsValid() {
				t.name = "# " + ch.Name
			} else if t.name == "" || ch.Type == discord.DirectMessage {
				t.name = a.client.DirectName(ch)
			}
		}
	}
	return t
}

func (a *App) syncTab() {
	if len(a.tabs) == 0 {
		a.tabs, a.tabAt = []tabItem{{}}, 0
	}
	a.tabAt = min(a.tabAt, len(a.tabs)-1)
	a.tabs[a.tabAt] = a.currentTab()
}

func (a *App) newTab() {
	a.syncTab()
	a.tabs = append(a.tabs, a.tabs[a.tabAt])
	a.tabAt = len(a.tabs) - 1
	a.openSwitcher()
}

func (a *App) openTab(i int) {
	if i == a.tabAt || i >= len(a.tabs) {
		return
	}
	a.tabAt = i
	t := a.tabs[i]
	if t.channel.IsValid() {
		a.jump(client.Target{Guild: t.guild, Channel: t.channel})
		return
	}
	if t.guild != a.guild || a.channel.IsValid() {
		a.selectGuild(t.guild)
		a.openChannel(0)
	}
}

func (a *App) closeTab(i int) {
	if len(a.tabs) < 2 || i >= len(a.tabs) {
		return
	}
	a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
	switch {
	case i < a.tabAt:
		a.tabAt--
	case i == a.tabAt:
		a.tabAt = min(i, len(a.tabs)-1)
		t := a.tabs[a.tabAt]
		if t.channel.IsValid() {
			a.jump(client.Target{Guild: t.guild, Channel: t.channel})
		} else {
			a.selectGuild(t.guild)
			a.openChannel(0)
		}
	}
}

func (a *App) tabStrip(gtx layout.Context) layout.Dimensions {
	a.syncTab()
	size := gtx.Constraints.Max
	height := gtx.Dp(30)
	var parts []layout.FlexChild
	search, plus := a.part("tabs/search"), a.part("tabs/new")
	if search.Clicked(gtx) || plus.Clicked(gtx) {
		a.post(a.newTab)
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, search, func(gtx layout.Context) layout.Dimensions {
			box := image.Pt(gtx.Dp(36), size.Y)
			if search.Hovered() {
				fill(gtx, hoverColor, box, 0)
			}
			gtx.Constraints = layout.Exact(box)
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MagnifyingGlassIcon", 18, mutedColor) })
		})
	}))
	room := size.X - gtx.Dp(36+36)
	width := min(gtx.Dp(236), room/max(len(a.tabs), 1))
	for i := range a.tabs {
		t := a.tabs[i]
		pick, shut := a.part("tabs/pick/"+strconv.Itoa(i)), a.part("tabs/close/"+strconv.Itoa(i))
		if shut.Clicked(gtx) {
			a.post(func() { a.closeTab(i) })
		} else if pick.Clicked(gtx) {
			a.post(func() { a.openTab(i) })
		}
		active := i == a.tabAt
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(width, size.Y))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				box := image.Pt(width-gtx.Dp(4), height)
				gtx.Constraints = layout.Exact(box)
				return clickable(gtx, pick, func(gtx layout.Context) layout.Dimensions {
					switch {
					case active:
						fill(gtx, rgb(0x35363c), box, gtx.Dp(6))
					case pick.Hovered():
						fill(gtx, hoverColor, box, gtx.Dp(6))
					}
					return layout.Inset{Left: 10, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y = height
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if t.icon == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, t.icon, t.name, 16, 4) })
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								fg := mutedColor
								if active || pick.Hovered() {
									fg = brightColor
								}
								return a.label(gtx, 13, fg, font.Medium, 1, t.name)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if len(a.tabs) < 2 || !active && !pick.Hovered() && !shut.Hovered() {
									return layout.Dimensions{}
								}
								return clickable(gtx, shut, func(gtx layout.Context) layout.Dimensions {
									return layout.UniformInset(5).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 14, mutedColor) })
								})
							}),
						)
					})
				})
			})
		}))
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, plus, func(gtx layout.Context) layout.Dimensions {
			box := image.Pt(gtx.Dp(36), size.Y)
			gtx.Constraints = layout.Exact(box)
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "PlusLargeIcon", 18, mutedColor) })
		})
	}))
	defer op.Offset(image.Point{}).Push(gtx.Ops).Pop()
	layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	return layout.Dimensions{Size: size}
}
