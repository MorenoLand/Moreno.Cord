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
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) inviteInfo(code string) *client.Invite {
	if info, ok := a.invites[code]; ok {
		return info
	}
	if a.invites == nil {
		a.invites = map[string]*client.Invite{}
	}
	a.invites[code] = nil
	c, session := a.client, a.session
	go func() {
		info, err := c.InviteInfo(code)
		a.post(func() {
			if session == a.session && err == nil && info.Guild.ID.IsValid() {
				a.invites[code] = &info
			}
		})
	}()
	return nil
}

func (a *App) inviteCard(gtx layout.Context, code string) layout.Dimensions {
	info := a.inviteInfo(code)
	if info == nil {
		return layout.Dimensions{}
	}
	_, err := a.client.Cabinet.Guild(info.Guild.ID)
	joined := err == nil
	click := a.part("invite/" + code)
	if click.Clicked(gtx) {
		if joined {
			id := info.Guild.ID
			a.post(func() { a.selectGuild(id) })
		} else {
			c := a.client
			a.async(func() error { return c.JoinServer(code, a.solveCaptcha) })
		}
	}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(300))
	gtx.Constraints.Min = image.Point{X: gtx.Constraints.Max.X}
	return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, activeColor, 12, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, sideColor, 11, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					text := func(w layout.Widget) layout.FlexChild {
						return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 16, Right: 16, Top: 4}.Layout(gtx, w)
						})
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							banner := image.Pt(gtx.Constraints.Max.X, gtx.Dp(72))
							shape := clip.UniformRRect(image.Rectangle{Max: banner}, gtx.Dp(11)).Push(gtx.Ops)
							paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: rgb(0x371a36), Stop2: f32.Pt(0, float32(banner.Y)), Color2: rgb(0x75506f)}.Add(gtx.Ops)
							paint.PaintOp{}.Add(gtx.Ops)
							shape.Pop()
							if url := info.BannerURL(); url != "" {
								if p := a.images.get(url); p.ready {
									a.cover(gtx, p, banner)
								}
							}
							defer op.Offset(image.Pt(gtx.Dp(16), banner.Y-gtx.Dp(32))).Push(gtx.Ops).Pop()
							fill(gtx, sideColor, image.Pt(gtx.Dp(72), gtx.Dp(72)), gtx.Dp(16))
							defer op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops).Pop()
							a.avatar(gtx, info.IconURL(), info.Guild.Name, 64, 14)
							return layout.Dimensions{Size: image.Pt(banner.X, banner.Y+gtx.Dp(44))}
						}),
						text(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return a.label(gtx, 16, brightColor, font.Bold, 1, info.Guild.Name)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.guildBadge(gtx, info.Guild.ID) })
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if info.Profile.Tag == "" {
										return layout.Dimensions{}
									}
									return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.tag(gtx, info.BadgeURL(), info.Profile.Tag) })
								}),
							)
						}),
						text(func(gtx layout.Context) layout.Dimensions {
							count := func(c color.NRGBA, s string) layout.FlexChild {
								return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions { return dot(gtx, c, 8) }),
											layout.Rigid(layout.Spacer{Width: 5}.Layout),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, textColor, font.Normal, 1, s) }),
										)
									})
								})
							}
							return layout.Flex{}.Layout(gtx, count(statusColor(discord.OnlineStatus), strconv.Itoa(info.Online)+" Online"), count(mutedColor, strconv.Itoa(info.Members)+" Members"))
						}),
						text(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 13, mutedColor, font.Normal, 1, "Est. "+info.Guild.ID.Time().Format("Jan 2006"))
						}),
						text(func(gtx layout.Context) layout.Dimensions {
							var icons []layout.FlexChild
							for _, url := range info.Icons {
								icons = append(icons, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Top: 4, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, url, "", 24, 5) })
								}))
							}
							return layout.Flex{}.Layout(gtx, icons...)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								label := "Join Server"
								if joined {
									label = "Go to Server"
								}
								return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
									return background(gtx, rgb(0x00863a), 8, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(32))
										return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											gtx.Constraints.Min = image.Point{}
											return a.label(gtx, 14, brightColor, font.Medium, 1, label)
										})
									})
								})
							})
						}),
					)
				})
			})
		})
	})
}
