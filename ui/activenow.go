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
	first, second := act.Details, act.State
	if since > 0 {
		second = fmt.Sprintf("%02d:%02d:%02d elapsed", int(since.Hours()), int(since.Minutes())%60, int(since.Seconds())%60)
	}
	if first == "" {
		first = act.Name
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				pair := func(picture layout.Widget, top, bottom string) layout.FlexChild {
					return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(picture),
							layout.Rigid(layout.Spacer{Width: 12}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, top, bottom, brightColor) }),
						)
					})
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					pair(func(gtx layout.Context) layout.Dimensions { return a.face(gtx, f.ID, f.Avatar, f.Name, 32, f.Status) }, f.Name, headline),
					layout.Rigid(layout.Spacer{Height: 16}.Layout),
					pair(func(gtx layout.Context) layout.Dimensions {
						return a.avatar(gtx, client.ActivityImage(act), act.Name, 32, 8)
					}, first, second),
				)
			})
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
