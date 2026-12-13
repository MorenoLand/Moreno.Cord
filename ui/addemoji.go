package ui

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type addEmojiState struct {
	cloneItem                      *clonable
	addGuild                       discord.GuildID
	addEditID                      string
	addOpen, addAsk                bool
	addKeep, addDiscard, addClear  widget.Clickable
	addName                        widget.Editor
	addShade, addX, addDrop, addGo widget.Clickable
}

func (a *App) openAddEmoji(item clonable) {
	a.cloneItem, a.addOpen, a.addAsk, a.addGuild, a.addEditID = &item, false, false, 0, ""
	a.addName.SingleLine = true
	a.addName.SetText(item.name)
}

func (a *App) openEditEmoji(guild discord.GuildID, e client.Expression) {
	a.openAddEmoji(clonable{name: e.Name, url: e.Image})
	a.addGuild, a.addEditID = guild, e.ID
}

func (a *App) emojiSlots(g discord.Guild, animated bool) int {
	limit, used := [4]int{50, 100, 150, 250}[min(int(g.NitroBoost), 3)], 0
	if list, err := a.client.Cabinet.Emojis(g.ID); err == nil {
		for _, e := range list {
			if e.Animated == animated {
				used++
			}
		}
	}
	return max(limit-used, 0)
}

func (a *App) addEmojiView(gtx layout.Context) layout.Dimensions {
	if a.cloneItem == nil {
		return layout.Dimensions{}
	}
	item, c, size := *a.cloneItem, a.client, gtx.Constraints.Max
	editing := a.addEditID != ""
	if a.addAsk {
		if a.addKeep.Clicked(gtx) || a.addX.Clicked(gtx) {
			a.addAsk = false
			gtx.Execute(op.InvalidateCmd{})
		}
		if a.addDiscard.Clicked(gtx) {
			a.cloneItem, a.addAsk = nil, false
			gtx.Execute(op.InvalidateCmd{})
			return layout.Dimensions{}
		}
	} else if a.addShade.Clicked(gtx) || a.addX.Clicked(gtx) {
		a.addAsk = true
		gtx.Execute(op.InvalidateCmd{})
	}
	var guilds []discord.Guild
	if all, err := c.Cabinet.Guilds(); err == nil {
		for _, g := range a.inRailOrder(all) {
			if p := c.GuildPermissions(g.ID); p.Has(discord.PermissionManageEmojisAndStickers) || p.Has(1<<43) {
				guilds = append(guilds, g)
			}
		}
	}
	if a.addGuild == 0 && len(guilds) > 0 {
		a.addGuild = guilds[0].ID
	}
	if a.addDrop.Clicked(gtx) {
		a.addOpen = !a.addOpen
	}
	if a.addClear.Clicked(gtx) {
		a.addName.SetText("")
	}
	if a.addGo.Clicked(gtx) && a.addGuild != 0 && a.addName.Text() != "" {
		id, name, edit := a.addGuild, a.addName.Text(), a.addEditID
		a.cloneItem = nil
		a.async(func() error {
			var err error
			switch {
			case edit != "":
				err = c.RenameEmoji(id, edit, name)
			case item.sticker:
				err = c.CloneSticker(id, name, item.url)
			default:
				err = c.CloneEmoji(id, name, item.url)
			}
			a.post(func() {
				if a.settingsGuild == id {
					a.loadExpressions()
				}
			})
			return err
		})
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.addShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 185}, size, 0)
		return layout.Dimensions{Size: size}
	})
	title, label := "Add Emoji", "Emoji name"
	switch {
	case editing:
		title = "Edit Emoji"
	case item.sticker:
		title, label = "Add Sticker", "Sticker name"
	}
	width, height := min(gtx.Dp(960), size.X-gtx.Dp(32)), min(gtx.Dp(673), size.Y-gtx.Dp(32))
	side := gtx.Dp(288)
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Exact(image.Pt(width, height))
	dims := framed(local, menuEdge, rgb(0x1a1a1e), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Stack{}.Layout(gtx,
					layout.Expanded(func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							box := gtx.Dp(290)
							return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									fill(gtx, rgb(0xffffff), image.Pt(box, box), 0)
									in := image.Pt(box-gtx.Dp(4), box-gtx.Dp(4))
									func() {
										defer op.Offset(image.Pt(gtx.Dp(2), gtx.Dp(2))).Push(gtx.Ops).Pop()
										cell := gtx.Dp(12)
										for y := 0; y*cell < in.Y; y++ {
											for x := 0; x*cell < in.X; x++ {
												shade := rgb(0x2a2a2e)
												if (x+y)%2 == 1 {
													shade = rgb(0x1f1f23)
												}
												func() {
													defer op.Offset(image.Pt(x*cell, y*cell)).Push(gtx.Ops).Pop()
													fill(gtx, shade, image.Pt(min(cell, in.X-x*cell), min(cell, in.Y-y*cell)), 0)
												}()
											}
										}
										a.picture(gtx, item.url, 128, 128, in.X, in.Y)
									}()
									return layout.Dimensions{Size: image.Pt(box, box)}
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 11, mutedColor, font.Normal, 1, "Drag image to reposition")
									})
								}),
							)
						})
					}),
					layout.Stacked(func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, &a.addX, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, textColor) })
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 18, brightColor, font.Medium, 1, title)
									})
								}),
								layout.Rigid(layout.Spacer{Width: 24}.Layout),
							)
						})
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(side, gtx.Constraints.Max.Y))
				return background(gtx, rgb(0x242429), 0, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = gtx.Constraints.Max
					return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(a.text(14, true, "Preview")),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								tile := func(w layout.Widget) layout.FlexChild {
									return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
											gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(110))
											return layout.Center.Layout(gtx, w)
										})
									})
								}
								return layout.Flex{}.Layout(gtx,
									tile(func(gtx layout.Context) layout.Dimensions {
										return background(gtx, rgb(0x2b2b30), 8, func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
													layout.Rigid(func(gtx layout.Context) layout.Dimensions {
														return layout.Inset{Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
															return a.picture(gtx, item.url, 20, 20, gtx.Dp(20), gtx.Dp(20))
														})
													}),
													layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Bold, 1, "6") }),
												)
											})
										})
									}),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									tile(func(gtx layout.Context) layout.Dimensions {
										return a.picture(gtx, item.url, 48, 48, gtx.Dp(48), gtx.Dp(48))
									}),
								)
							}),
							layout.Rigid(layout.Spacer{Height: 20}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{}.Layout(gtx,
									layout.Rigid(a.text(14, true, label)),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, alertColor, font.Bold, 1, "*") })
									}),
								)
							}),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
											layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
												ed := material.Editor(a.theme, &a.addName, "")
												ed.Color, ed.TextSize = textColor, 14
												return ed.Layout(gtx)
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return clickable(gtx, &a.addClear, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "CircleXIcon", 18, mutedColor) })
											}),
										)
									})
								})
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if editing {
									return layout.Dimensions{}
								}
								return a.uploadTo(gtx, guilds, item.url)
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, &a.addGo, func(gtx layout.Context) layout.Dimensions {
									bg := accentColor
									if a.addGo.Hovered() {
										bg = rgb(0x4752c4)
									}
									return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(40))
										return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											gtx.Constraints.Min = image.Point{}
											return a.label(gtx, 15, brightColor, font.Medium, 1, "Finish")
										})
									})
								})
							}),
						)
					})
				})
			}),
		)
	})
	call := record.Stop()
	func() {
		defer op.Offset(image.Pt((size.X-dims.Size.X)/2, (size.Y-dims.Size.Y)/2)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
	}()
	if a.addAsk {
		a.discardView(gtx)
	}
	return layout.Dimensions{Size: size}
}

func (a *App) uploadTo(gtx layout.Context, guilds []discord.Guild, url string) layout.Dimensions {
	animated := len(url) > 4 && url[len(url)-4:] == ".gif" || len(url) > 9 && url[len(url)-9:] == ".gif?size=128"
	row := func(g discord.Guild) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.avatar(gtx, g.IconURLWithType(discord.PNGImage)+"?size=32", g.Name, 24, 6)
					})
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, g.Name) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, mutedColor, font.Normal, 1, strconv.Itoa(a.emojiSlots(g, animated))+" slots")
				}),
			)
		}
	}
	var current layout.Widget = func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	for _, g := range guilds {
		if g.ID == a.addGuild {
			current = row(g)
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(layout.Spacer{Height: 20}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(a.text(14, true, "Upload to")),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, alertColor, font.Bold, 1, "*") })
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, &a.addDrop, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, current),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								name := "ChevronSmallDownIcon"
								if a.addOpen {
									name = "ChevronSmallUpIcon"
								}
								return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, textColor) })
							}),
						)
					})
				})
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !a.addOpen {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, gtx.Dp(210))
				a.nestList.Axis = layout.Vertical
				return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return material.List(a.theme, &a.nestList).Layout(gtx, len(guilds), func(gtx layout.Context, i int) layout.Dimensions {
						g, click := guilds[i], a.part("addemoji/"+guilds[i].ID.String())
						if click.Clicked(gtx) {
							a.addGuild, a.addOpen = g.ID, false
						}
						return a.row(gtx, click, g.ID == a.addGuild, row(g))
					})
				})
			})
		}),
	)
}

func (a *App) discardView(gtx layout.Context) {
	size := gtx.Constraints.Max
	fill(gtx, color.NRGBA{A: 120}, size, 0)
	width := min(gtx.Dp(440), size.X-gtx.Dp(32))
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
	button := func(c *widget.Clickable, bg, hover color.NRGBA, text string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
				b := bg
				if c.Hovered() {
					b = hover
				}
				return background(gtx, b, 4, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(38))
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 15, brightColor, font.Medium, 1, text)
					})
				})
			})
		}
	}
	dims := framed(local, menuEdge, rgb(0x242429), func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 20, brightColor, font.Bold, 2, "Discard your emoji?")
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, &a.addX, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
						}),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 8, Bottom: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 16, textColor, font.Normal, 0, "You haven't uploaded this emoji yet. If you exit now, all changes you've made will be lost.")
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						layout.Flexed(1, button(&a.addKeep, rgb(0x3b3b41), rgb(0x44444b), "Keep Editing")),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Flexed(1, button(&a.addDiscard, rgb(0xd83c3e), rgb(0xb8312f), "Discard")),
					)
				}),
			)
		})
	})
	call := record.Stop()
	defer op.Offset(image.Pt((size.X-dims.Size.X)/2, (size.Y-dims.Size.Y)/2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}
