package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
)

type addEmojiState struct {
	cloneItem                      *clonable
	addGuild                       discord.GuildID
	addOpen, addAsk                bool
	addKeep, addDiscard            widget.Clickable
	addName                        widget.Editor
	addShade, addX, addDrop, addGo widget.Clickable
}

func (a *App) openAddEmoji(item clonable) {
	a.cloneItem, a.addOpen, a.addAsk, a.addGuild = &item, false, false, 0
	a.addName.SingleLine = true
	a.addName.SetText(item.name)
}

func (a *App) addEmojiView(gtx layout.Context) layout.Dimensions {
	if a.cloneItem == nil {
		return layout.Dimensions{}
	}
	item, c, size := *a.cloneItem, a.client, gtx.Constraints.Max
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
	if a.addGo.Clicked(gtx) && a.addGuild != 0 && a.addName.Text() != "" {
		id, name := a.addGuild, a.addName.Text()
		a.cloneItem = nil
		a.async(func() error {
			if item.sticker {
				return c.CloneSticker(id, name, item.url)
			}
			return c.CloneEmoji(id, name, item.url)
		})
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.addShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 185}, size, 0)
		return layout.Dimensions{Size: size}
	})
	title, label := "Add Emoji", "Emoji name"
	if item.sticker {
		title, label = "Add Sticker", "Sticker name"
	}
	width := min(gtx.Dp(560), size.X-gtx.Dp(32))
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
	dims := framed(local, menuEdge, rgb(0x242429), func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 20, brightColor, font.Bold, 1, title) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, &a.addX, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
						}),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min = image.Pt(gtx.Dp(96), gtx.Dp(96))
								return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Pt(gtx.Dp(96), gtx.Dp(96))
									return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.picture(gtx, item.url, 64, 64, gtx.Dp(64), gtx.Dp(64))
									})
								})
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Bold, 1, label) }),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												ed := material.Editor(a.theme, &a.addName, "")
												ed.Color = textColor
												return a.field(gtx, ed)
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Top: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 12, textColor, font.Bold, 1, "Upload to")
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												name := ""
												for _, g := range guilds {
													if g.ID == a.addGuild {
														name = g.Name
													}
												}
												return clickable(gtx, &a.addDrop, func(gtx layout.Context) layout.Dimensions {
													return background(gtx, railColor, 6, func(gtx layout.Context) layout.Dimensions {
														gtx.Constraints.Min.X = gtx.Constraints.Max.X
														return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
															return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
																layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 1, name) }),
																layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChevronSmallDownIcon", 20, textColor) }),
															)
														})
													})
												})
											})
										}),
									)
								})
							}),
						)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !a.addOpen {
						return layout.Dimensions{}
					}
					return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, gtx.Dp(200))
						a.nestList.Axis = layout.Vertical
						return background(gtx, rgb(0x28282d), 6, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return material.List(a.theme, &a.nestList).Layout(gtx, len(guilds), func(gtx layout.Context, i int) layout.Dimensions {
								g, click := guilds[i], a.part("addemoji/"+guilds[i].ID.String())
								if click.Clicked(gtx) {
									a.addGuild, a.addOpen = g.ID, false
								}
								return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, g.Name) }),
									)
								})
							})
						})
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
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
					})
				}),
			)
		})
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
