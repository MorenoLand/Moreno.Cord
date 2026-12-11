package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

func (a *App) tip(gtx layout.Context, c *widget.Clickable, size image.Point, text string, above bool) {
	if !c.Hovered() {
		return
	}
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(240), gtx.Dp(60))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 10, Right: 10, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Medium, 1, text) })
	})
	call := record.Stop()
	at := a.tipPlace(gtx, dims.Size, size, above)
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(at).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}

func (a *App) glyphButton(gtx layout.Context, c *widget.Clickable, name, text string, active bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(36), gtx.Dp(32))
	dims := clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
		color := mutedColor
		if active || c.Hovered() {
			color = brightColor
		}
		defer op.Offset(image.Pt(gtx.Dp(7), gtx.Dp(5))).Push(gtx.Ops).Pop()
		glyph(gtx, name, 22, color)
		return layout.Dimensions{Size: size}
	})
	a.tip(gtx, c, size, text, false)
	return dims
}

func (a *App) railTip(gtx layout.Context, c *widget.Clickable, size image.Point, text string) {
	if !c.Hovered() || text == "" {
		return
	}
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(240), gtx.Dp(60))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 12, Right: 12, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Bold, 1, text) })
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(size.X+gtx.Dp(20), (size.Y-dims.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}

func (a *App) tipPlace(gtx layout.Context, tip, size image.Point, above bool) image.Point {
	at := image.Pt((size.X-tip.X)/2, size.Y+gtx.Dp(6))
	if a.screen.Y > 0 && a.mouse.Y+tip.Y+size.Y+gtx.Dp(12) > a.screen.Y {
		above = true
	}
	if above {
		at.Y = -tip.Y - gtx.Dp(6)
	}
	if a.screen.X > 0 {
		left := a.mouse.X + at.X - size.X/2
		if left < gtx.Dp(8) {
			at.X += gtx.Dp(8) - left
		}
		if right := a.mouse.X + at.X - size.X/2 + tip.X; right > a.screen.X-gtx.Dp(8) {
			at.X -= right - (a.screen.X - gtx.Dp(8))
		}
	}
	return at
}
