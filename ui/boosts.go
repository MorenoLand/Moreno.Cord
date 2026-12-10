package ui

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var boostLevels = []struct {
	need  int
	perks []string
}{
	{2, []string{"100 Emoji Slots", "24 Soundboard Slots", "Animated Server Icon", "Better Quality Audio"}},
	{7, []string{"HD Streaming", "50MB File Uploads", "Custom Role Icons", "Server Banner"}},
	{14, []string{"250 Emoji Slots", "100MB File Uploads", "Custom Invite Link", "48 Soundboard Slots"}},
}

func (a *App) boostBar(gtx layout.Context, boosts int) layout.Dimensions {
	click := a.part("guild/boostbar")
	if click.Clicked(gtx) {
		a.post(a.openBoosts)
	}
	goal := 0
	for i := len(boostLevels) - 1; i >= 0; i-- {
		if boosts < boostLevels[i].need {
			goal = boostLevels[i].need
		}
	}
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(26))
	count, share := strconv.Itoa(boosts)+" Boosts  ›", 0.55
	if goal > 0 {
		count, share = strconv.Itoa(boosts)+"/"+strconv.Itoa(goal)+" Boosts  ›", float64(boosts)/float64(goal)
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(size)
		background(gtx, menuEdge, 13, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fill(gtx, sideColor, gtx.Constraints.Max, gtx.Constraints.Max.Y/2)
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		})
		inner := op.Offset(image.Pt(gtx.Dp(3), gtx.Dp(3))).Push(gtx.Ops)
		bar := image.Pt(max(int(float64(size.X-gtx.Dp(6))*share), gtx.Dp(90)), size.Y-gtx.Dp(6))
		shape := clip.UniformRRect(image.Rectangle{Max: bar}, bar.Y/2).Push(gtx.Ops)
		paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: rgb(0x3d2440), Stop2: f32.Pt(float32(bar.X), 0), Color2: rgb(0x9c3f8c)}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		shape.Pop()
		inner.Pop()
		layout.Inset{Left: 11, Right: 11}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			half := func(side layout.Direction, text string, bright bool) {
				side.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					if bright {
						return a.label(gtx, 12, brightColor, font.Medium, 1, text)
					}
					return a.label(gtx, 12, textColor, font.Normal, 1, text)
				})
			}
			half(layout.W, "Boost Goal", true)
			half(layout.E, count, false)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
		return layout.Dimensions{Size: size}
	})
}

func (a *App) openBoosts() {
	a.boostsFor, a.boostsGuild, a.recentGuild = a.channel, a.guild, 0
	c, guild := a.client, a.guild
	a.boosts, a.perks = nil, nil
	a.async(func() error {
		boosts, err := c.BoostList(guild)
		perks, _ := c.Perks(guild)
		a.post(func() {
			if guild == a.boostsGuild {
				a.boosts, a.perks = boosts, perks
			}
		})
		return err
	})
}

func (a *App) boostsShown() bool {
	return a.guild.IsValid() && a.boostsGuild == a.guild && a.boostsFor == a.channel
}

var boostPink = rgb(0xff73fa)

func (a *App) boostCard(gtx layout.Context, edge color.NRGBA, parts ...layout.FlexChild) layout.Dimensions {
	return framed(gtx, edge, sideColor, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
}

func (a *App) copyLine(size unit.Sp, color color.NRGBA, weight font.Weight, s string) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, size, color, weight, 3, s) })
	})
}

func (a *App) priceLine(price int, active bool) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "BoostGemIcon", 16, boostPink) }),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Flexed(1, a.text(13, false, plural(price, "Boost"))),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !active {
						return layout.Dimensions{}
					}
					gtx.Constraints.Min = image.Point{}
					return a.label(gtx, 13, rgb(0x3ba55d), font.Medium, 1, "✓ Enabled")
				}),
			)
		})
	})
}

func (a *App) boostGrid(columns int, cards []layout.Widget) []layout.Widget {
	var rows []layout.Widget
	for i := 0; i < len(cards); i += columns {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			var parts []layout.FlexChild
			for j := range columns {
				parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if i+j >= len(cards) {
						return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
					}
					return layout.Inset{Right: 12, Top: 12}.Layout(gtx, cards[i+j])
				}))
			}
			return layout.Flex{}.Layout(gtx, parts...)
		})
	}
	return rows
}

func (a *App) boostsView(gtx layout.Context) layout.Dimensions {
	g, err := a.client.Cabinet.Guild(a.guild)
	if err != nil {
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
	boosts := int(g.NitroBoosters)
	buy := a.part("boosts/buy")
	if buy.Clicked(gtx) {
		openURL("https://discord.com/channels/" + a.guild.String() + "/boosts")
	}
	a.boostList.Axis, a.boostSide.Axis = layout.Vertical, layout.Vertical
	var levels, extras []layout.Widget
	spent, need, number := 0, 0, 0
	for _, perk := range a.perks {
		if perk.Active {
			spent += perk.Price
		}
		if perk.Level {
			need += perk.Price
			index := number
			number++
			if index >= len(boostLevels) {
				continue
			}
			levels = append(levels, func(gtx layout.Context) layout.Dimensions {
				edge := menuEdge
				if perk.Active {
					edge = rgb(0x2d5c41)
				}
				parts := []layout.FlexChild{
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "BoostGemIcon", 32, boostPink) }),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
					a.copyLine(16, brightColor, font.Bold, perk.Name),
				}
				for _, line := range boostLevels[index].perks {
					parts = append(parts, a.copyLine(13, textColor, font.Normal, line))
				}
				parts = append(parts, a.copyLine(13, textColor, font.Normal, "...and more!"), a.priceLine(perk.Price, perk.Active))
				return a.boostCard(gtx, edge, parts...)
			})
			continue
		}
		extras = append(extras, func(gtx layout.Context) layout.Dimensions {
			edge := menuEdge
			if perk.Active {
				edge = rgb(0x2d5c41)
			}
			enable := a.part("boosts/enable/" + perk.ID)
			if enable.Clicked(gtx) {
				openURL("https://discord.com/channels/" + a.guild.String() + "/boosts")
			}
			return a.boostCard(gtx, edge,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.picture(gtx, perk.Image, 400, 250, gtx.Constraints.Max.X, gtx.Dp(140))
					})
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
				a.copyLine(15, brightColor, font.Bold, perk.Name),
				a.copyLine(13, textColor, font.Normal, perk.About),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !perk.Active {
						return layout.Dimensions{}
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, a.priceLine(perk.Price, true))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if perk.Active {
						return layout.Dimensions{}
					}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 10}.Layout(gtx, material.Button(a.theme, enable, "Enable · "+strconv.Itoa(perk.Price)).Layout)
				}),
			)
		})
	}
	heading := func(size unit.Sp, s string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 20, Bottom: 6}.Layout(gtx, a.text(size, true, s))
		}
	}
	about := func(s string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 2, s) }
	}
	width := gtx.Constraints.Max.X - gtx.Dp(360)
	columns := max(min(width/gtx.Dp(240), 3), 1)
	rows := []layout.Widget{heading(20, "Levels"), about("Your server will automatically “level up” once it has enough available Boosts.")}
	rows = append(rows, a.boostGrid(columns, levels)...)
	rows = append(rows, heading(20, "Additional Perks"), about("Individual perks that can be unlocked using available Boosts. No level required."))
	rows = append(rows, a.boostGrid(max(min(columns, 2), 1), extras)...)
	side := []layout.Widget{
		heading(16, "Server Boosts"),
		func(gtx layout.Context) layout.Dimensions {
			var parts []layout.FlexChild
			for _, tile := range []struct {
				label string
				count int
			}{{"Available", max(boosts-spent, 0)}, {"Spent", spent}, {"Total", boosts}} {
				parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						center := func(w layout.Widget) layout.FlexChild {
							return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { gtx.Constraints.Min = image.Point{}; return w(gtx) })
							})
						}
						return a.boostCard(gtx, menuEdge, center(a.text(18, true, strconv.Itoa(tile.count))), center(a.text(13, false, tile.label)))
					})
				}))
			}
			return layout.Flex{}.Layout(gtx, parts...)
		},
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Top: 8, Right: 6}.Layout(gtx, material.Button(a.theme, buy, "Boost This Server").Layout)
		},
		heading(16, "Notices"),
		func(gtx layout.Context) layout.Dimensions {
			return a.boostCard(gtx, menuEdge, a.copyLine(15, brightColor, font.Bold, "How do Boosts work?"), a.copyLine(13, textColor, font.Normal, "Members of this server can pay to Boost it, and admins use those Boosts to unlock new features."))
		},
		heading(16, "Recent Activity"),
	}
	for _, b := range a.boosts {
		side = append(side, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 10, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "BoostGemIcon", 14, mutedColor) }),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					layout.Flexed(1, a.text(14, true, a.client.Name(b.User)+" gave 1 boost.")),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 11, mutedColor, font.Normal, 1, ago(b.ID.Time()))
					}),
				)
			})
		})
	}
	size := gtx.Constraints.Max
	fill(gtx, chatColor, size, 0)
	column := func(list *widget.List, rows []layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 20, Right: 16, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				style := material.List(a.theme, list)
				style.AnchorStrategy = material.Overlay
				return style.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
			})
		}
	}
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.pageHeader(gtx, "BoostGemIcon", "Server Boosts") }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Flexed(1, column(&a.boostList, rows)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(360), gtx.Dp(360)
					return column(&a.boostSide, side)(gtx)
				}),
			)
		}),
	)
	return layout.Dimensions{Size: size}
}
