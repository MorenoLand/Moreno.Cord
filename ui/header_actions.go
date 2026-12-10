package ui

import (
	"image"
	"slices"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (a *App) invitePicker(gtx layout.Context, ch *discord.Channel) {
	if a.inviting != ch.ID {
		return
	}
	var parts []layout.FlexChild
	c, id := a.client, ch.ID
	for _, friend := range c.Friends() {
		if friend.Type != discord.FriendRelationship || len(parts) == 12 || slices.ContainsFunc(ch.DMRecipients, func(u discord.User) bool { return u.ID == friend.ID }) {
			continue
		}
		click := a.part("invite/" + friend.ID.String())
		if click.Clicked(gtx) {
			a.inviting = 0
			user := friend.ID
			a.async(func() error { return c.AddRecipient(id, user) })
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, friend.Avatar, friend.Name, 28, 14) }),
					layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Medium, 1, friend.Name)
					}),
				)
			})
		}))
	}
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(260), 0), Max: image.Pt(gtx.Dp(260), gtx.Dp(600))}
	record := op.Record(gtx.Ops)
	framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(gtx.Dp(-224), gtx.Dp(38))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}
