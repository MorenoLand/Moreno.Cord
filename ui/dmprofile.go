package ui

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) loadProfile(id discord.UserID) *client.Profile {
	if a.profiles == nil {
		a.profiles = map[discord.UserID]*client.Profile{}
	}
	p, ok := a.profiles[id]
	if !ok {
		a.profiles[id] = nil
		c := a.client
		go func() {
			found, err := c.Profile(id, 0)
			a.post(func() {
				if err == nil && a.client == c {
					a.profiles[id] = &found
				}
			})
		}()
	}
	return p
}

func (a *App) dmProfile(gtx layout.Context, ch *discord.Channel) layout.Dimensions {
	if a.prefs.HideProfile || a.guild.IsValid() || ch == nil || ch.Type != discord.DirectMessage || len(ch.DMRecipients) == 0 || a.tab != panelMembers {
		return layout.Dimensions{}
	}
	user := ch.DMRecipients[0]
	full := a.part("profile/full")
	if full.Clicked(gtx) {
		a.post(func() { a.openFullProfile(user.ID) })
	}
	p := a.loadProfile(user.ID)
	width := min(gtx.Dp(304), gtx.Constraints.Max.X/2)
	size := image.Pt(width, gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	return layout.Inset{Right: 8, Bottom: 8, Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		area := gtx.Constraints.Max
		top, bottom := rgb(0x000000), rgb(0x050506)
		if p != nil && len(p.Details.Colors) == 2 {
			top, bottom = shaded(p.Details.Colors[0]), shaded(p.Details.Colors[1])
		}
		defer clip.UniformRRect(image.Rectangle{Max: area}, gtx.Dp(8)).Push(gtx.Ops).Pop()
		paint.LinearGradientOp{Stop1: layout.FPt(image.Point{}), Stop2: layout.FPt(image.Pt(0, area.Y)), Color1: top, Color2: bottom}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var rows []layout.Widget
			add := func(top unit.Dp, w layout.Widget) {
				rows = append(rows, func(gtx layout.Context) layout.Dimensions { return layout.Inset{Top: top}.Layout(gtx, w) })
			}
			add(8, func(gtx layout.Context) layout.Dimensions {
				return a.face(gtx, user.ID, client.AvatarURL(user), a.client.Name(user), 80, a.client.Presence(user.ID))
			})
			add(14, func(gtx layout.Context) layout.Dimensions {
				return a.userName(gtx, user.ID, a.client.Name(user), 20, brightColor, true, true)
			})
			add(4, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, textColor, font.Normal, 1, user.Username)
			})
			if p != nil {
				var mutual []string
				if p.Friends > 0 {
					mutual = append(mutual, plural(p.Friends, "Mutual Friend"))
				}
				if len(p.Guilds) > 0 {
					mutual = append(mutual, plural(len(p.Guilds), "Mutual Server"))
				}
				if len(mutual) > 0 {
					add(8, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 12, mutedColor, font.Normal, 1, strings.Join(mutual, "  •  "))
					})
				}
				if p.Details.Bio != "" {
					add(16, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Normal, 12, p.Details.Bio)
					})
				}
			}
			add(16, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, brightColor, font.Bold, 1, "Member Since")
			})
			add(6, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, textColor, font.Normal, 1, discord.Snowflake(user.ID).Time().Format("Jan 2, 2006"))
			})
			if act, ok := a.client.Playing(user.ID); ok {
				add(16, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.playingCard(gtx, act) })
					})
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					a.sideList.Axis = layout.Vertical
					return material.List(a.theme, &a.sideList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.button(gtx, full, "View Full Profile")
				}),
			)
		})
	})
}
