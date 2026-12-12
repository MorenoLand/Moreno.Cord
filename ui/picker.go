package ui

import (
	"errors"
	"image"
	"image/color"
	"slices"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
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
	gifCats       []client.Pick
	gifCatsDone   bool
	gifTrend      bool
	pickFocus     bool
	pickBack      widget.Clickable
	pickClear     widget.Clickable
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
	source                               string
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
	iconOf := map[string]string{}
	var groups []cell
	for _, g := range order {
		emojis, _ := a.client.Cabinet.Emojis(g.ID)
		var found []cell
		for _, e := range emojis {
			byID[e.ID.String()], iconOf[e.ID.String()] = e, g.Icon
			if query != "" && !strings.Contains(strings.ToLower(e.Name), query) || !nitro && (e.Animated || g.ID != a.guild) {
				continue
			}
			entry := custom(e)
			entry.source = g.Icon
			found = append(found, entry)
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
				entry.key, entry.source = "often/"+key, iconOf[key]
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
			shown := a.toned(e[0])
			found = append(found, cell{key: e[0], text: shown, name: e[1], run: run(choice{API: discord.APIEmoji(shown), Text: shown})})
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

func (a *App) loadGIFCategories() {
	c, session := a.client, a.session
	a.gifCatsDone = true
	a.async(func() error {
		list, err := c.GIFCategories()
		a.post(func() {
			if session == a.session {
				a.gifCats = list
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
				a.pickTab, a.gifTrend, a.pickFocus = i, false, true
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
	if a.pickFocus {
		a.pickFocus = false
		gtx.Execute(key.FocusCmd{Tag: &a.pickSearch})
	}
	query := strings.ToLower(strings.TrimSpace(a.pickSearch.Text()))
	c, channel := a.client, a.channel
	reply := discordMessage(0)
	close := func() {
		a.composing, a.focus = false, true
		if a.reply != nil {
			reply, a.reply = a.reply.ID, nil
		}
	}
	var cells []cell
	size, picture := 48, 40
	categories := tab == tabGIFs && query == "" && !a.gifTrend
	switch tab {
	case tabGIFs:
		size, picture = 240, 232
		switch settled := gtx.Now.Sub(a.gifChanged) > 400*time.Millisecond; {
		case !a.gifLoaded || query != a.gifQuery && settled:
			a.loadGIFs(query)
		case query != a.gifQuery:
			gtx.Execute(op.InvalidateCmd{At: a.gifChanged.Add(410 * time.Millisecond)})
		}
		if categories {
			if !a.gifCatsDone {
				a.loadGIFCategories()
			}
			trend := ""
			if len(a.gifs) > 0 && a.gifQuery == "" {
				trend = a.gifs[0].Image
			}
			cells = append(cells, cell{key: "cat/trending", name: "Trending GIFs", image: trend, run: func() { a.gifTrend = true }})
			for _, g := range a.gifCats {
				cells = append(cells, cell{key: "cat/" + g.Name, name: g.Name, image: g.Image, run: func() { a.pickSearch.SetText(g.Name); a.loadGIFs(g.Name) }})
			}
		} else {
			for _, g := range a.gifs {
				cells = append(cells, cell{key: g.URL, image: g.Image, run: func() {
					close()
					a.async(func() error { return c.Send(channel, g.URL, reply, nil) })
				}})
			}
		}
	case tabStickers:
		size, picture = 108, 96
		a.loadFrequent()
		cells = a.stickerCells(query, func(id string) {
			close()
			a.async(func() error { return c.SendSticker(channel, id, reply) })
		})
	default:
		a.loadFrequent()
		cells = a.emojiCells(query, pick)
	}
	gtx.Constraints = layout.Exact(image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(498)), min(gtx.Constraints.Max.Y, gtx.Dp(470))))
	panel := gtx.Constraints.Max
	for i := 1; i <= 18; i++ {
		grow := gtx.Dp(unit.Dp(i))
		paint.FillShape(gtx.Ops, color.NRGBA{A: 6}, clip.UniformRRect(image.Rectangle{Min: image.Pt(-grow, gtx.Dp(12)-grow), Max: image.Pt(panel.X+grow, panel.Y+gtx.Dp(12)+grow)}, gtx.Dp(16)+grow).Op(gtx.Ops))
	}
	fill(gtx, rgb(0x242429), panel, gtx.Dp(16))
	defer clip.UniformRRect(image.Rectangle{Max: panel}, gtx.Dp(16)).Push(gtx.Ops).Pop()
	defer func() {
		paint.FillShape(gtx.Ops, rgb(0x323237), clip.Stroke{Path: clip.UniformRRect(image.Rectangle{Max: panel}, gtx.Dp(16)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	}()
	rail := 0
	if tab != tabGIFs {
		rail = gtx.Dp(48)
	}
	columns := max((gtx.Constraints.Max.X-gtx.Dp(16)-rail)/gtx.Dp(spDp(size)), 1)
	if categories {
		columns = 2
	}
	var rows [][]cell
	for i := 0; i < len(cells); i++ {
		if cells[i].header != "" || len(rows) == 0 || len(rows[len(rows)-1]) >= columns || rows[len(rows)-1][0].header != "" {
			rows = append(rows, nil)
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], cells[i])
	}
	return layout.Inset{Top: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		var parts []layout.FlexChild
		if tabs {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var buttons []layout.FlexChild
				for i, name := range []string{"GIFs", "Stickers", "Emoji"} {
					buttons = append(buttons, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							click := &a.pickTabs[i]
							return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
								bg := color.NRGBA{}
								switch {
								case a.pickTab == i:
									bg = rgb(0x36363c)
									if click.Hovered() {
										bg = rgb(0x3f3f46)
									}
								case click.Hovered():
									bg = rgb(0x2e2e34)
								}
								return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										c := textColor
										if a.pickTab == i {
											c = brightColor
										}
										return a.label(gtx, 14, c, font.SemiBold, 1, name)
									})
								})
							})
						})
					}))
				}
				return layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, buttons...) })
			}), layout.Rigid(layout.Spacer{Height: 12}.Layout))
		}
		parts = append(parts,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				back := tab == tabGIFs && (query != "" || a.gifTrend)
				if a.pickBack.Clicked(gtx) {
					a.gifTrend = false
					a.pickSearch.SetText("")
					a.gifLoaded = false
					a.pickList.Position = layout.Position{}
				}
				if a.pickClear.Clicked(gtx) {
					a.pickSearch.SetText("")
					a.gifChanged = time.Time{}
					a.pickList.Position = layout.Position{}
				}
				return layout.Inset{Left: 16, Right: 16, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if !back {
								return layout.Dimensions{}
							}
							return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, &a.pickBack, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ArrowLargeLeftIcon", 24, mutedColor) })
							})
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							height := gtx.Dp(40)
							gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, height))
							fill(gtx, rgb(0x202024), gtx.Constraints.Max, gtx.Dp(8))
							if gtx.Focused(&a.pickSearch) {
								paint.FillShape(gtx.Ops, accentColor, clip.Stroke{Path: clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Max}, gtx.Dp(8)).Path(gtx.Ops), Width: float32(gtx.Dp(2))}.Op())
							}
							return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.Y = 0
								editor := material.Editor(a.theme, &a.pickSearch, [...]string{"Search Klipy", "Find the perfect sticker", "Find the perfect emoji"}[tab])
								editor.HintColor, editor.TextSize = mutedColor, 16
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										defer op.Offset(image.Pt(0, (height-gtx.Dp(20))/2)).Push(gtx.Ops).Pop()
										glyph(gtx, "MagnifyingGlassIcon", 20, mutedColor)
										return layout.Dimensions{Size: image.Pt(gtx.Dp(20), height)}
									}),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										record := op.Record(gtx.Ops)
										dims := editor.Layout(gtx)
										call := record.Stop()
										defer op.Offset(image.Pt(0, (height-dims.Size.Y)/2)).Push(gtx.Ops).Pop()
										call.Add(gtx.Ops)
										return layout.Dimensions{Size: image.Pt(dims.Size.X, height)}
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if a.pickSearch.Text() == "" {
											return layout.Dimensions{}
										}
										return clickable(gtx, &a.pickClear, func(gtx layout.Context) layout.Dimensions {
											defer op.Offset(image.Pt(0, (height-gtx.Dp(20))/2)).Push(gtx.Ops).Pop()
											glyph(gtx, "CircleXIcon", 20, mutedColor)
											return layout.Dimensions{Size: image.Pt(gtx.Dp(20), height)}
										})
									}),
								)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if tab != tabEmoji {
								return layout.Dimensions{}
							}
							return a.pickerExtras(gtx)
						}),
					)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				var jumps []int
				for i, row := range rows {
					if row[0].header != "" {
						jumps = append(jumps, i)
					}
				}
				fill(gtx, chatColor, gtx.Constraints.Max, 0)
				if rail > 0 {
					corner := float32(gtx.Dp(12))
					left, right, bottom := float32(rail), float32(gtx.Constraints.Max.X), float32(gtx.Constraints.Max.Y)
					var edge clip.Path
					edge.Begin(gtx.Ops)
					edge.MoveTo(f32.Pt(right, 0))
					edge.LineTo(f32.Pt(left+corner, 0))
					edge.QuadTo(f32.Pt(left, 0), f32.Pt(left, corner))
					edge.LineTo(f32.Pt(left, bottom))
					edge.LineTo(f32.Pt(right, bottom))
					edge.LineTo(f32.Pt(right, 0))
					edge.Close()
					shape := edge.End()
					paint.FillShape(gtx.Ops, rgb(0x242429), clip.Outline{Path: shape}.Op())
					inner := clip.Outline{Path: shape}.Op().Push(gtx.Ops)
					paint.FillShape(gtx.Ops, rgb(0x323237), clip.Stroke{Path: shape, Width: float32(gtx.Dp(2))}.Op())
					inner.Pop()
				} else {
					fill(gtx, rgb(0x323237), image.Pt(gtx.Constraints.Max.X, gtx.Dp(1)), 0)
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
						chosen := jumps[i] <= a.pickList.Position.First && (i+1 == len(jumps) || jumps[i+1] > a.pickList.Position.First)
						return layout.Inset{Bottom: 8, Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
								if head.text == "" {
									return a.avatar(gtx, head.icon, head.header, 32, 8)
								}
								gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(32), gtx.Dp(32)))
								return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									if head.header != "Frequently Used" {
										return a.label(gtx, 20, textColor, font.Normal, 1, head.text)
									}
									box, tint := image.Pt(gtx.Dp(24), gtx.Dp(24)), mutedColor
									if chosen {
										fill(gtx, rgb(0x212124), box, gtx.Dp(4))
										tint = brightColor
									}
									inner := op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops)
									glyph(gtx, "ClockIcon", 16, tint)
									inner.Pop()
									return layout.Dimensions{Size: box}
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
							first := rows[i][0]
							return layout.Inset{Top: 8, Bottom: 4, Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if first.text != "" {
											return glyph(gtx, "ClockIcon", 16, mutedColor)
										}
										return a.avatar(gtx, first.icon, header, 16, 4)
									}),
									layout.Rigid(layout.Spacer{Width: 6}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 14, textColor, font.SemiBold, 1, header)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return glyph(gtx, "ChevronSmallDownIcon", 16, textColor)
									}),
								)
							})
						}
						var line []layout.FlexChild
						for _, item := range rows[i] {
							if categories {
								click := a.pickClicks[item.key]
								if click == nil {
									click = new(widget.Clickable)
									a.pickClicks[item.key] = click
								}
								if click.Clicked(gtx) {
									item.run()
									gtx.Execute(op.InvalidateCmd{})
								}
								line = append(line, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.categoryTile(gtx, click, item) }))
								continue
							}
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
										fill(gtx, activeColor, gtx.Constraints.Max, gtx.Dp(8))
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
				return layout.Flex{}.Layout(gtx, layout.Rigid(side), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if categories {
						return layout.Inset{Left: 10, Right: 10, Top: 6}.Layout(gtx, body)
					}
					return layout.Inset{Left: 8}.Layout(gtx, body)
				}))
			}),
		)
		if tab != tabGIFs && a.hover.name != "" && (a.hover.from != "") == (tab == tabStickers) {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.footerIcon(gtx, rail, a.hover.source, func(gtx layout.Context) layout.Dimensions {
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

func (a *App) categoryTile(gtx layout.Context, click *widget.Clickable, item cell) layout.Dimensions {
	return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(110))
			gtx.Constraints = layout.Exact(size)
			defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(4)).Push(gtx.Ops).Pop()
			fill(gtx, rgb(0x36363c), size, 0)
			if item.image != "" {
				if p := a.images.get(item.image); p.ready {
					a.cover(gtx, p, size)
				}
			}
			shade := color.NRGBA{A: 0xb8}
			if click.Hovered() {
				shade = color.NRGBA{A: 0xcc}
			}
			fill(gtx, shade, size, 0)
			layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 16, rgb(0xffffff), font.SemiBold, 1, item.name)
			})
			return layout.Dimensions{Size: size}
		})
	})
}

func footerBox(gtx layout.Context, rail int, w layout.Widget) layout.Dimensions {
	return background(gtx, chatColor, 0, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Inset{Top: 8, Bottom: 8, Left: unit.Dp(float32(rail)/gtx.Metric.PxPerDp + 12)}.Layout(gtx, w)
	})
}

func (a *App) footerIcon(gtx layout.Context, rail int, icon string, w layout.Widget) layout.Dimensions {
	dims := footerBox(gtx, rail, w)
	if icon != "" {
		side := gtx.Dp(24)
		defer op.Offset(image.Pt(dims.Size.X-side-gtx.Dp(16), (dims.Size.Y-side)/2)).Push(gtx.Ops).Pop()
		a.avatar(gtx, icon, "", 24, 8)
	}
	return dims
}
