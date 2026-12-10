package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
)

func (a *App) olderBar(gtx layout.Context) {
	jump := a.part("older/jump")
	if jump.Clicked(gtx) {
		if a.detached {
			a.post(func() { a.openChannel(a.channel) })
		}
		a.list.Position = layout.Position{}
		gtx.Execute(op.InvalidateCmd{})
	}
	if p := a.list.Position; p.First+p.Count >= len(a.messages)-1 {
		a.fetchNewer()
	}
	if p := a.list.Position; !a.detached && (!p.BeforeEnd || len(a.messages)-p.First-p.Count < 15) {
		return
	}
	size := gtx.Constraints.Max
	local := gtx
	local.Constraints = layout.Constraints{Max: size}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 16, Right: 8, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, textColor, font.Medium, 1, "You're Viewing Older Messages")
				}),
				layout.Rigid(layout.Spacer{Width: 12}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, jump, func(gtx layout.Context) layout.Dimensions {
						return background(gtx, accentColor, 8, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 14, Right: 14, Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, brightColor, font.Medium, 1, "Jump To Present")
							})
						})
					})
				}),
			)
		})
	})
	call := record.Stop()
	defer op.Offset(image.Pt((size.X-dims.Size.X)/2, size.Y-dims.Size.Y-gtx.Dp(12))).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}
