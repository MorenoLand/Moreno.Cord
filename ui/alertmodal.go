package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

type alertState struct {
	alertTitle, alertBody       string
	alertShade, alertOK, alertX widget.Clickable
}

func (a *App) showAlert(title, body string) { a.alertTitle, a.alertBody = title, body }

func (a *App) alertView(gtx layout.Context) layout.Dimensions {
	if a.alertTitle == "" {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	if a.alertShade.Clicked(gtx) || a.alertOK.Clicked(gtx) || a.alertX.Clicked(gtx) {
		a.alertTitle = ""
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.alertShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 185}, size, 0)
		return layout.Dimensions{Size: size}
	})
	width := min(gtx.Dp(440), size.X-gtx.Dp(32))
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
	dims := framed(local, menuEdge, rgb(0x242429), func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 20, brightColor, font.Bold, 2, a.alertTitle) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, &a.alertX, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
						}),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 8, Bottom: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 16, textColor, font.Normal, 0, a.alertBody) })
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, &a.alertOK, func(gtx layout.Context) layout.Dimensions {
						bg := accentColor
						if a.alertOK.Hovered() {
							bg = rgb(0x4752c4)
						}
						return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(40))
							return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min = image.Point{}
								return a.label(gtx, 15, brightColor, font.Medium, 1, "Okay")
							})
						})
					})
				}),
			)
		})
	})
	call := record.Stop()
	defer op.Offset(image.Pt((size.X-dims.Size.X)/2, (size.Y-dims.Size.Y)/2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
