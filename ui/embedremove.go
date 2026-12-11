package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (a *App) removeEmbeds(gtx layout.Context, m *message, dims layout.Dimensions) {
	if len(m.Embeds) == 0 || !a.mine(m) && !a.client.Offline().HasPermissions(m.ChannelID, discord.PermissionManageMessages) {
		return
	}
	click := a.part("embed/remove/" + m.ID.String())
	if click.Clicked(gtx) {
		c, channel, id, flags := a.client, m.ChannelID, m.ID, m.Flags
		a.async(func() error { return c.SuppressEmbeds(channel, id, flags) })
	}
	if !m.hovered && !click.Hovered() {
		return
	}
	side := gtx.Dp(20)
	defer op.Offset(image.Pt(dims.Size.X-side-gtx.Dp(8), gtx.Dp(10))).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(side, side))
	clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		fg := mutedColor
		if click.Hovered() {
			fg = brightColor
		}
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 16, fg) })
	})
}
