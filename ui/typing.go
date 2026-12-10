package ui

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (a *App) someoneTyping(gtx layout.Context, channel discord.ChannelID) bool {
	var next time.Time
	for id, until := range a.typers[channel] {
		if gtx.Now.After(until) {
			delete(a.typers[channel], id)
		} else if next.IsZero() || until.Before(next) {
			next = until
		}
	}
	if next.IsZero() {
		return false
	}
	gtx.Execute(op.InvalidateCmd{At: next})
	return true
}

func (a *App) typingBadge(gtx layout.Context, avatar image.Point, status discord.Status) {
	size, dot := image.Pt(gtx.Dp(24), gtx.Dp(11)), gtx.Dp(5)
	defer op.Offset(avatar.Sub(image.Pt(size.X-gtx.Dp(4), size.Y-gtx.Dp(2)))).Push(gtx.Ops).Pop()
	fill(gtx, railColor, size.Add(image.Pt(gtx.Dp(4), gtx.Dp(4))), gtx.Dp(8))
	defer op.Offset(image.Pt(gtx.Dp(2), gtx.Dp(2))).Push(gtx.Ops).Pop()
	fill(gtx, statusColor(status), size, size.Y/2)
	step := int(gtx.Now.UnixMilli()/300) % 3
	for i := range 3 {
		c := brightColor
		if i != step {
			c.A = 110
		}
		offset := op.Offset(image.Pt(gtx.Dp(3)+i*(dot+gtx.Dp(2)), (size.Y-dot)/2)).Push(gtx.Ops)
		fill(gtx, c, image.Pt(dot, dot), dot/2)
		offset.Pop()
	}
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(300 * time.Millisecond)})
}
