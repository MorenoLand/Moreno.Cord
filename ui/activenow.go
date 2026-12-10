package ui

import (
	"fmt"
	"image"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) activeNow(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	fill(gtx, borderColor, image.Pt(1, size.Y), 0)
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
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			head := func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.face(gtx, f.ID, f.Avatar, f.Name, 40, f.Status) }),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, f.Name, headline, brightColor) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if icon == "" {
								return layout.Dimensions{}
							}
							return a.avatar(gtx, icon, "", 24, 4)
						}),
					)
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return background(gtx, hoverColor, 7, head) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								dims := a.avatar(gtx, client.ActivityImage(act), act.Name, 40, 8)
								if small != "" {
									defer op.Offset(dims.Size.Sub(image.Pt(gtx.Dp(12), gtx.Dp(12)))).Push(gtx.Ops).Pop()
									a.avatar(gtx, small, "", 18, 9)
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
									size, weight, shade := spOf(12), font.Normal, mutedColor
									if i == 0 {
										size, weight, shade = 14, font.Medium, brightColor
									}
									parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, size, shade, weight, 1, line) }))
								}
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
							}),
						)
					})
				}),
			)
		})
	})
}

func (a *App) addFriendExtras(gtx layout.Context) layout.Dimensions {
	explore := a.part("friends/explore")
	if explore.Clicked(gtx) {
		a.post(a.openDiscover)
	}
	return layout.Inset{Top: 32}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.text(20, true, "Other Places to Make Friends")),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 15, textColor, font.Normal, 4, "Don't have a username on hand? Check out our list of public servers that includes everything from gaming to cooking, music, anime and more.")
			}),
			layout.Rigid(layout.Spacer{Height: 20}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.button(gtx, explore, "Explore Discoverable Servers  ›")
			}),
		)
	})
}
