package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

type pinsPopout struct {
	pinsOpen bool
	pins     []*message
	pinList  widget.List
	pinsFrom int
}

func (a *App) openPins() {
	c, id, session := a.client, a.channel, a.session
	a.pinsOpen, a.pins, a.pinsFrom = true, nil, a.mouse.X
	a.pinList.Axis, a.pinList.Position = layout.Vertical, layout.Position{}
	a.async(func() error {
		found, err := c.Pins(id)
		a.post(func() {
			if session == a.session && id == a.channel {
				for _, m := range found {
					a.pins = append(a.pins, a.wrap(m))
				}
			}
		})
		return err
	})
}

func (a *App) pinsView(gtx layout.Context) layout.Dimensions {
	if !a.pinsOpen {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box := a.part("pins/shade"), a.part("pins/box")
	box.Clicked(gtx)
	if shade.Clicked(gtx) {
		a.pinsOpen = false
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	width, top := min(gtx.Dp(420), size.X), gtx.Dp(48)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, min(size.Y-top-gtx.Dp(16), gtx.Dp(870)))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "PinIcon", 24, mutedColor) }),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Flexed(1, a.text(16, true, "Pinned Messages")),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				line := image.Pt(gtx.Constraints.Max.X, 1)
				fill(gtx, menuLine, line, 0)
				return layout.Dimensions{Size: line}
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				list := material.List(a.theme, &a.pinList)
				list.AnchorStrategy = material.Overlay
				return list.Layout(gtx, len(a.pins), func(gtx layout.Context, i int) layout.Dimensions {
					m := a.pins[i]
					card := a.part("pins/jump/" + m.ID.String())
					if card.Clicked(gtx) {
						a.pinsOpen = false
						a.post(func() { a.seek(m.ID) })
						gtx.Execute(op.InvalidateCmd{})
					}
					return layout.Inset{Left: 8, Right: 8, Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, card, func(gtx layout.Context) layout.Dimensions {
							return framed(gtx, menuEdge, chatColor, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
									return layout.Flex{}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.face(gtx, m.Author.ID, client.AvatarURL(m.Author), client.UserName(m.Author), 40, "")
										}),
										layout.Rigid(layout.Spacer{Width: 16}.Layout),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.messageBody(gtx, m, false) }),
									)
								})
							})
						})
					})
				})
			}),
		)
	})
	call := record.Stop()
	defer op.Offset(image.Pt(max(min(a.pinsFrom-width+gtx.Dp(24), size.X-width-gtx.Dp(8)), gtx.Dp(8)), top)).Push(gtx.Ops).Pop()
	box.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: dims.Size} })
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
