package ui

import (
	"fmt"
	"image"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) activeNow(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	fill(gtx, dividerColor, image.Pt(1, size.Y), 0)
	var cards []layout.Widget
	for _, f := range a.client.Friends() {
		act, ok := a.client.Playing(f.ID)
		if !ok || f.Type != discord.FriendRelationship || f.Status == discord.OfflineStatus || f.Status == discord.InvisibleStatus {
			continue
		}
		cards = append(cards, func(gtx layout.Context) layout.Dimensions { return a.activeCard(gtx, f, act) })
	}
	if len(cards) == 0 {
		cards = append(cards, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(a.text(15, true, "It's quiet for now...")),
				layout.Rigid(layout.Spacer{Height: 6}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 13, mutedColor, font.Normal, 4, "When a friend starts an activity, like playing a game, we'll show it here!")
				}),
			)
		})
	}
	return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.text(20, true, "Active Now")),
			layout.Rigid(layout.Spacer{Height: 16}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				list := material.List(a.theme, &a.activeList)
				list.AnchorStrategy = material.Overlay
				return list.Layout(gtx, len(cards), func(gtx layout.Context, i int) layout.Dimensions {
					return layout.Inset{Bottom: 12}.Layout(gtx, cards[i])
				})
			}),
		)
	})
}

func (a *App) activeCard(gtx layout.Context, f client.Friend, act discord.Activity) layout.Dimensions {
	click := a.part("active/" + f.ID.String())
	if click.Clicked(gtx) {
		a.post(func() { a.showProfile(f.ID) })
	}
	since := time.Duration(0)
	if act.Timestamps != nil && act.Timestamps.Start > 0 {
		since = time.Since(time.UnixMilli(int64(act.Timestamps.Start)))
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	}
	headline := act.Name
	switch {
	case since >= time.Hour:
		headline += " – " + fmt.Sprintf("%dh", int(since.Hours()))
	case since >= time.Minute:
		headline += " – " + fmt.Sprintf("%dm", int(since.Minutes()))
	}
	lines := []string{act.Details, act.State}
	if lines[0] == "" {
		lines[0] = act.Name
	}
	if since >= time.Hour {
		lines = append(lines, fmt.Sprintf("%d:%02d:%02d elapsed", int(since.Hours()), int(since.Minutes())%60, int(since.Seconds())%60))
	} else if since > 0 {
		lines = append(lines, fmt.Sprintf("%02d:%02d elapsed", int(since.Minutes()), int(since.Seconds())%60))
	}
	icon, small := a.client.AppIcon(act.AppID), client.SmallImage(act)
	art := client.ActivityImage(act)
	if art == "" {
		art = icon
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, menuEdge, 16, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				gtx.Constraints.Min.Y = 0
				record := op.Record(gtx.Ops)
				head := op.Record(gtx.Ops)
				top := layout.UniformInset(15).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.face(gtx, f.ID, f.Avatar, f.Name, 32, f.Status) }),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 14, brightColor, font.Medium, 1, f.Name)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 13, mutedColor, font.Normal, 1, headline)
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if icon == "" {
								return layout.Dimensions{}
							}
							return a.avatar(gtx, icon, "", 20, 4)
						}),
					)
				})
				drawHead := head.Stop()
				fill(gtx, rgb(0x232429), image.Pt(gtx.Constraints.Max.X, top.Size.Y), 0)
				drawHead.Add(gtx.Ops)
				offset := op.Offset(image.Pt(0, top.Size.Y)).Push(gtx.Ops)
				body := layout.UniformInset(15).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							dims := a.avatar(gtx, art, act.Name, 32, 8)
							if small != "" {
								defer op.Offset(dims.Size.Sub(image.Pt(gtx.Dp(10), gtx.Dp(10)))).Push(gtx.Ops).Pop()
								a.avatar(gtx, small, "", 14, 7)
							}
							return dims
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							var parts []layout.FlexChild
							for i, line := range lines {
								if line == "" {
									continue
								}
								size, weight, shade := unit.Sp(12), font.Normal, mutedColor
								if i == 0 {
									size, weight, shade = 13, font.Medium, brightColor
								}
								parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, size, shade, weight, 1, line) }))
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
						}),
					)
				})
				offset.Pop()
				call := record.Stop()
				size := image.Pt(gtx.Constraints.Max.X, top.Size.Y+body.Size.Y)
				defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(15)).Push(gtx.Ops).Pop()
				fill(gtx, sideColor, size, 0)
				call.Add(gtx.Ops)
				return layout.Dimensions{Size: size}
			})
		})
	})
}

func (a *App) addFriendExtras(gtx layout.Context) layout.Dimensions {
	explore := a.part("friends/explore")
	if explore.Clicked(gtx) {
		a.post(a.openDiscover)
	}
	return layout.Inset{Top: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.text(16, true, "Other Places to Make Friends")),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 15, textColor, font.Normal, 4, "Don't have a username on hand? Check out our list of public servers that includes everything from gaming to cooking, music, anime and more.")
			}),
			layout.Rigid(layout.Spacer{Height: 20}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return clickable(gtx, explore, func(gtx layout.Context) layout.Dimensions {
					return framed(gtx, menuEdge, rgb(0x1f2023), func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return background(gtx, rgb(0x3a9d5d), 8, func(gtx layout.Context) layout.Dimensions {
										return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "CompassIcon", 20, brightColor) })
									})
								}),
								layout.Rigid(layout.Spacer{Width: 10}.Layout),
								layout.Rigid(a.text(15, false, "Explore Discoverable Servers")),
								layout.Rigid(layout.Spacer{Width: 10}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChevronSmallRightIcon", 20, textColor) }),
							)
						})
					})
				})
			}),
		)
	})
}
