package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type guildCardState struct {
	guildCard  discord.GuildID
	guildCards map[discord.GuildID]*client.GuildCard
	guildAt    image.Point
}

func (a *App) guildTag(gtx layout.Context, guild discord.GuildID, badge, text string) layout.Dimensions {
	if !guild.IsValid() {
		return a.tag(gtx, badge, text)
	}
	click := a.part("gtag/" + guild.String())
	if click.Clicked(gtx) {
		a.guildAt = a.mouse
		a.guildCard = guild
		a.loadGuildCard(guild)
		gtx.Execute(op.InvalidateCmd{})
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions { return a.tag(gtx, badge, text) })
}

func (a *App) loadGuildCard(id discord.GuildID) {
	if _, ok := a.guildCards[id]; ok {
		return
	}
	if a.guildCards == nil {
		a.guildCards = map[discord.GuildID]*client.GuildCard{}
	}
	a.guildCards[id] = nil
	c, session := a.client, a.session
	go func() {
		card, err := c.GuildCard(id)
		a.post(func() {
			if session != a.session {
				return
			}
			if err != nil {
				delete(a.guildCards, id)
				return
			}
			a.guildCards[id] = &card
		})
	}()
}

func (a *App) guildCardView(gtx layout.Context) layout.Dimensions {
	if !a.guildCard.IsValid() {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box := a.part("guildcard/shade"), a.part("guildcard/box")
	box.Clicked(gtx)
	if shade.Clicked(gtx) {
		a.guildCard = 0
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	info := a.guildCards[a.guildCard]
	if info == nil {
		return layout.Dimensions{Size: size}
	}
	_, err := a.client.Cabinet.Guild(info.Guild.ID)
	joined := err == nil
	goTo := a.part("guildcard/go")
	if goTo.Clicked(gtx) && joined {
		id := info.Guild.ID
		a.guildCard = 0
		a.post(func() { a.selectGuild(id) })
	}
	card := func(gtx layout.Context) layout.Dimensions {
		return a.guildCardPanel(gtx, info, size, joined, goTo, rgb(0x371a36), rgb(0x75506f))
	}
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: size}
	dims := card(local)
	call := record.Stop()
	at := image.Pt(a.guildAt.X+gtx.Dp(16), max(min(a.guildAt.Y-dims.Size.Y/2, size.Y-dims.Size.Y-gtx.Dp(8)), gtx.Dp(8)))
	if at.X+dims.Size.X > size.X-gtx.Dp(8) {
		at.X = max(a.guildAt.X-gtx.Dp(16)-dims.Size.X, gtx.Dp(8))
	}
	defer op.Offset(at).Push(gtx.Ops).Pop()
	box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		call.Add(gtx.Ops)
		return dims
	})
	return layout.Dimensions{Size: size}
}

func (a *App) guildCardPanel(gtx layout.Context, info *client.GuildCard, size image.Point, joined bool, goTo *widget.Clickable, top, bottom color.NRGBA) layout.Dimensions {
	gtx.Constraints.Max.X = min(gtx.Dp(300), size.X-gtx.Dp(16))
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	text := func(w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Inset{Left: 16, Right: 16, Top: 4}.Layout(gtx, w) })
	}
	record := op.Record(gtx.Ops)
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			banner := image.Pt(gtx.Constraints.Max.X, gtx.Dp(72))
			shape := clip.Rect{Max: banner}.Push(gtx.Ops)
			paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: top, Stop2: f32.Pt(0, float32(banner.Y)), Color2: bottom}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			if url := info.BannerURL(); url != "" {
				if p := a.images.get(url); p.ready {
					a.cover(gtx, p, banner)
				}
			}
			shape.Pop()
			defer op.Offset(image.Pt(gtx.Dp(16), banner.Y-gtx.Dp(32))).Push(gtx.Ops).Pop()
			fill(gtx, rgb(0x242429), image.Pt(gtx.Dp(72), gtx.Dp(72)), gtx.Dp(16))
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
			count := func(s string, online bool) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					c := mutedColor
					if online {
						c = statusColor(discord.OnlineStatus)
					}
					return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return dot(gtx, c, 8) }),
							layout.Rigid(layout.Spacer{Width: 5}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, textColor, font.Normal, 1, s) }),
						)
					})
				})
			}
			return layout.Flex{}.Layout(gtx, count(strconv.Itoa(info.Online)+" Online", true), count(strconv.Itoa(info.Members)+" Members", false))
		}),
		text(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 13, mutedColor, font.Normal, 1, "Est. "+info.Guild.ID.Time().Format("Jan 2006"))
		}),
		text(func(gtx layout.Context) layout.Dimensions {
			if info.Description == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 6, info.Description) })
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
		text(func(gtx layout.Context) layout.Dimensions {
			var chips []layout.Widget
			for _, t := range info.Traits {
				label := strings.TrimSpace(t)
				chips = append(chips, func(gtx layout.Context) layout.Dimensions { return a.chip(gtx, nil, label, false) })
			}
			return wrapWidgets(gtx, chips)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !joined {
				return layout.Spacer{Height: 16}.Layout(gtx)
			}
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, goTo, func(gtx layout.Context) layout.Dimensions {
					return background(gtx, rgb(0x00863a), 8, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(32))
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 14, brightColor, font.Medium, 1, "Go to Server")
						})
					})
				})
			})
		}),
	)
	call := record.Stop()
	fill(gtx, rgb(0x242429), dims.Size, gtx.Dp(8))
	defer clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(8)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	outline(gtx, image.Rectangle{Max: dims.Size}, gtx.Dp(8))
	return dims
}
