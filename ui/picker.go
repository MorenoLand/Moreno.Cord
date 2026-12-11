package ui

import (
	"errors"
	"image"
	"slices"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const (
	tabGIFs = iota
	tabStickers
	tabEmoji
)

type picker struct {
	pickTab       int
	pickTabs      [3]widget.Clickable
	pickSearch    widget.Editor
	pickList      widget.List
	pickClicks    map[string]*widget.Clickable
	pickRail      widget.List
	gifs          []client.Pick
	gifQuery      string
	gifLoaded     bool
	gifChanged    time.Time
	frequent      []string
	usual         []string
	usualCommands []string
	packs         []client.StickerPack
	quickPicks    []string
	hover         cell
	fetched       bool
}

type cell struct {
	key, text, image, header, icon, name string
	run                                  func()
	from                                 string
}

func (a *App) initPicker() {
	a.pickRail.Axis = layout.Vertical
	a.pickList.Axis, a.pickSearch.SingleLine, a.pickTab = layout.Vertical, true, tabEmoji
	a.pickClicks = map[string]*widget.Clickable{}
}

func (a *App) loadFrequent() {
	if a.fetched {
		return
	}
	a.fetched = true
	c, session := a.client, a.session
	a.async(func() error {
		emojis, reactions, stickers, commands, err := c.Frequent()
		packs, packsErr := c.StickerPacks()
		a.post(func() {
			if session == a.session {
				a.frequent, a.quickPicks, a.usual, a.packs, a.usualCommands = emojis, reactions, stickers, packs, commands
			}
		})
		return errors.Join(err, packsErr)
	})
}

func (a *App) emojiCells(query string, pick func(choice)) (list []cell) {
	nitro := false
	if me, err := a.client.Cabinet.Me(); err == nil {
		nitro = me.Nitro != discord.NoUserNitro
	}
	run := func(c choice) func() {
		return func() {
			a.prefs.Recent = slices.Insert(slices.DeleteFunc(a.prefs.Recent, func(o choice) bool { return o.API == c.API }), 0, c)
			a.prefs.Recent = a.prefs.Recent[:min(len(a.prefs.Recent), 36)]
			a.prefs.save()
			pick(c)
		}
	}
	custom := func(e discord.Emoji) cell {
		c := choice{API: e.APIString(), Text: "<:" + e.Name + ":" + e.ID.String() + ">", URL: emojiURL(e)}
		if e.Animated {
			c.Text = "<a:" + e.Name + ":" + e.ID.String() + ">"
		}
		return cell{key: e.ID.String(), image: c.URL, name: e.Name, run: run(c)}
	}
	table, names := emojiTable()
	var order []client.Guild
	for _, f := range a.folders {
		for _, g := range f.Guilds {
			if g.ID == a.guild {
				order = append([]client.Guild{g}, order...)
			} else {
				order = append(order, g)
			}
		}
	}
	byID := map[string]discord.Emoji{}
	var groups []cell
	for _, g := range order {
		emojis, _ := a.client.Cabinet.Emojis(g.ID)
		var found []cell
		for _, e := range emojis {
			byID[e.ID.String()] = e
			if query != "" && !strings.Contains(strings.ToLower(e.Name), query) || !nitro && (e.Animated || g.ID != a.guild) {
				continue
			}
			found = append(found, custom(e))
		}
		if len(found) > 0 {
			groups = append(append(groups, cell{header: g.Name, icon: g.Icon}), found...)
		}
	}
	if query == "" {
		var often []cell
		for _, key := range a.frequent {
			if e, ok := byID[key]; ok {
				entry := custom(e)
				entry.key = "often/" + key
				often = append(often, entry)
			} else if glyph, ok := names[key]; ok {
				often = append(often, cell{key: "often/" + key, text: glyph, name: key, run: run(choice{API: discord.APIEmoji(glyph), Text: glyph})})
			}
		}
		if len(often) > 0 {
			list = append(append(list, cell{header: "Frequently Used", text: "🕘"}), often...)
		}
	}
	list = append(list, groups...)
	for _, group := range table {
		var found []cell
		for _, e := range group.Emojis {
			if query != "" && !slices.ContainsFunc(e[1:], func(name string) bool { return strings.Contains(name, query) }) {
				continue
			}
			found = append(found, cell{key: e[0], text: e[0], name: e[1], run: run(choice{API: discord.APIEmoji(e[0]), Text: e[0]})})
		}
		if len(found) > 0 {
			list = append(append(list, cell{header: categoryNames[group.Name], text: group.Emojis[0][0]}), found...)
		}
	}
	return list
}

func (a *App) loadGIFs(query string) {
	c, session := a.client, a.session
	a.gifQuery, a.gifLoaded = query, true
	a.async(func() error {
		list, err := c.GIFs(query)
		a.post(func() {
			if session == a.session && query == a.gifQuery {
				a.gifs = list
			}
		})
		return err
	})
}

func (a *App) emojiPicker(gtx layout.Context, tabs bool, pick func(choice)) layout.Dimensions {
	tab := tabEmoji
	if tabs {
		for i := range a.pickTabs {
			if a.pickTabs[i].Clicked(gtx) {
				a.pickTab = i
				a.pickSearch.SetText("")
				a.pickList.Position = layout.Position{}
			}
		}
		tab = a.pickTab
	}
	for {
		e, ok := a.pickSearch.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.ChangeEvent); ok {
			a.gifChanged = gtx.Now
			a.pickList.Position = layout.Position{}
		}
	}
	query := strings.ToLower(strings.TrimSpace(a.pickSearch.Text()))
	c, channel := a.client, a.channel
	close := func() { a.composing, a.focus = false, true }
	var cells []cell
	size, picture := 48, 40
	switch tab {
	case tabGIFs:
		size, picture = 136, 130
		switch settled := gtx.Now.Sub(a.gifChanged) > 400*time.Millisecond; {
		case !a.gifLoaded || query != a.gifQuery && settled:
			a.loadGIFs(query)
		case query != a.gifQuery:
			gtx.Execute(op.InvalidateCmd{At: a.gifChanged.Add(410 * time.Millisecond)})
		}
		for _, g := range a.gifs {
			cells = append(cells, cell{key: g.URL, image: g.Image, run: func() {
				close()
				a.async(func() error { return c.Send(channel, g.URL, 0, nil) })
			}})
		}
	case tabStickers:
		size, picture = 100, 96
		a.loadFrequent()
		cells = a.stickerCells(query, func(id string) {
			close()
			a.async(func() error { return c.SendSticker(channel, id) })
		})
	default:
		a.loadFrequent()
		cells = a.emojiCells(query, pick)
	}
	gtx.Constraints = layout.Exact(image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(498)), min(gtx.Constraints.Max.Y, gtx.Dp(470))))
	fill(gtx, borderColor, gtx.Constraints.Max, gtx.Dp(8))
	rail := 0
	if tab != tabGIFs {
		rail = gtx.Dp(48)
	}
	columns := max((gtx.Constraints.Max.X-gtx.Dp(32)-rail)/gtx.Dp(spDp(size)), 1)
	var rows [][]cell
	for i := 0; i < len(cells); i++ {
		if cells[i].header != "" || len(rows) == 0 || len(rows[len(rows)-1]) >= columns || rows[len(rows)-1][0].header != "" {
			rows = append(rows, nil)
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], cells[i])
	}
	return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		var parts []layout.FlexChild
		if tabs {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var buttons []layout.FlexChild
				for i, name := range []string{"GIFs", "Stickers", "Emoji"} {
					buttons = append(buttons, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(92), gtx.Dp(92)
						return a.row(gtx, &a.pickTabs[i], a.pickTab == i, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, name) })
					}))
				}
				return layout.Flex{}.Layout(gtx, buttons...)
			}), layout.Rigid(layout.Spacer{Height: 6}.Layout))
		}
		parts = append(parts,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.field(gtx, material.Editor(a.theme, &a.pickSearch, [...]string{"Search GIFs", "Find the perfect sticker", "Find the perfect emoji"}[tab]))
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				var jumps []int
				for i, row := range rows {
					if row[0].header != "" {
						jumps = append(jumps, i)
					}
				}
				side := func(gtx layout.Context) layout.Dimensions {
					if rail == 0 {
						return layout.Dimensions{}
					}
					gtx.Constraints = layout.Exact(image.Pt(rail, gtx.Constraints.Max.Y))
					return a.pickRail.List.Layout(gtx, len(jumps), func(gtx layout.Context, i int) layout.Dimensions {
						head := rows[jumps[i]][0]
						click := a.part("rail/" + head.header)
						if click.Clicked(gtx) {
							a.pickList.Position = layout.Position{First: jumps[i], BeforeEnd: true}
							gtx.Execute(op.InvalidateCmd{})
						}
						return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
								if head.text == "" {
									return a.avatar(gtx, head.icon, head.header, 32, 8)
								}
								gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(32), gtx.Dp(32)))
								return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									if isEmoji(head.text) {
										return a.avatar(gtx, twemoji(head.text), "", 24, 0)
									}
									return a.label(gtx, 20, textColor, font.Normal, 1, head.text)
								})
							})
						})
					})
				}
				body := func(gtx layout.Context) layout.Dimensions {
					list := material.List(a.theme, &a.pickList)
					list.AnchorStrategy = material.Overlay
					return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
						if header := rows[i][0].header; header != "" {
							return layout.Inset{Top: 8, Bottom: 4, Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, header) })
						}
						var line []layout.FlexChild
						for _, item := range rows[i] {
							click := a.pickClicks[item.key]
							if click == nil {
								click = new(widget.Clickable)
								a.pickClicks[item.key] = click
							}
							if pressed, ok := click.Update(gtx); ok {
								a.keepPicking = pressed.Modifiers.Contain(key.ModShortcut) || pressed.Modifiers.Contain(key.ModShift)
								item.run()
								gtx.Execute(op.InvalidateCmd{})
							}
							line = append(line, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(spDp(size)), gtx.Dp(spDp(size))))
									if click.Hovered() {
										if a.hover.key != item.key {
											a.hover = item
											if p := a.images.entries[item.image]; p != nil && p.loops > 0 {
												p.start = gtx.Now
											}
											gtx.Execute(op.InvalidateCmd{})
										}
										fill(gtx, activeColor, gtx.Constraints.Max, gtx.Dp(6))
									}
									return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										if item.image != "" {
											return a.avatar(gtx, item.image, "", spDp(picture), 4)
										}
										gtx.Constraints.Min = image.Point{}
										if item.text != "" && isEmoji(item.text) {
											return a.avatar(gtx, twemoji(item.text), "", 32, 0)
										}
										return a.label(gtx, 28, textColor, font.Normal, 1, item.text)
									})
								})
							}))
						}
						return layout.Flex{}.Layout(gtx, line...)
					})
				}
				return layout.Flex{}.Layout(gtx, layout.Rigid(side), layout.Flexed(1, body))
			}),
		)
		if tab != tabGIFs && a.hover.name != "" && (a.hover.from != "") == (tab == tabStickers) {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 8, Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if a.hover.image != "" {
								return a.avatar(gtx, a.hover.image, "", 28, 4)
							}
							gtx.Constraints.Min = image.Point{}
							if a.hover.text != "" && isEmoji(a.hover.text) {
								return a.avatar(gtx, twemoji(a.hover.text), "", 28, 0)
							}
							return a.label(gtx, 22, textColor, font.Normal, 1, a.hover.text)
						}),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if a.hover.from == "" {
								return a.label(gtx, 14, brightColor, font.Medium, 1, ":"+a.hover.name+":")
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 14, brightColor, font.Medium, 1, a.hover.name)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 12, mutedColor, font.Normal, 1, "from "+a.hover.from)
								}),
							)
						}),
					)
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	})
}
