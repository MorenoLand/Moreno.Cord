package ui

import (
	"image"
	"strconv"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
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

func (a *App) openBoosts() { a.boostsFor = a.channel; a.boostsGuild = a.guild }

func (a *App) boostsShown() bool {
	return a.guild.IsValid() && a.boostsGuild == a.guild && a.boostsFor == a.channel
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
	a.boostList.Axis = layout.Vertical
	rows := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 22, brightColor, font.Bold, 1, "Levels")
		},
		func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 2, "Your server will automatically “level up” once it has enough available Boosts.")
		},
		func(gtx layout.Context) layout.Dimensions {
			var cards []layout.FlexChild
			for i, level := range boostLevels {
				cards = append(cards, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 12, Top: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						edge := menuEdge
						if boosts >= level.need {
							edge = rgb(0x2d5c41)
						}
						return framed(gtx, edge, sideColor, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								line := func(size int, text string) layout.FlexChild {
									return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											if size > 14 {
												return a.label(gtx, 16, brightColor, font.Bold, 1, text)
											}
											return a.label(gtx, 13, textColor, font.Normal, 2, text)
										})
									})
								}
								parts := []layout.FlexChild{
									layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "BoostGemIcon", 28, rgb(0xff73fa)) }),
									layout.Rigid(layout.Spacer{Height: 12}.Layout),
									line(16, "Level "+strconv.Itoa(i+1)),
								}
								for _, perk := range level.perks {
									parts = append(parts, line(13, perk))
								}
								state := strconv.Itoa(level.need) + " Boosts"
								if boosts >= level.need {
									state += "   ✓ Enabled"
								}
								parts = append(parts, line(13, state))
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
							})
						})
					})
				}))
			}
			return layout.Flex{}.Layout(gtx, cards...)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 24, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 16, brightColor, font.Bold, 1, strconv.Itoa(boosts)+" Boosts total")
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			button := material.Button(a.theme, buy, "Boost This Server")
			return button.Layout(gtx)
		},
	}
	size := gtx.Constraints.Max
	fill(gtx, chatColor, size, 0)
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "BoostGemIcon", 20, mutedColor) }),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 15, brightColor, font.Bold, 1, "Server Boosts")
						}),
					)
				})
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return material.List(a.theme, &a.boostList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
			})
		}),
	)
	return layout.Dimensions{Size: size}
}
