package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

func themed(gtx layout.Context, colors []int, width int, w layout.Widget) layout.Dimensions {
	edgeTop, edgeBottom, top, bottom := borderColor, borderColor, sideColor, sideColor
	if len(colors) == 2 {
		edgeTop, edgeBottom = rgb(uint32(colors[0])), rgb(uint32(colors[1]))
		top, bottom = shaded(colors[0]), shaded(colors[1])
	}
	edge := gtx.Dp(3)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width-2*edge, 0), Max: image.Pt(width-2*edge, gtx.Constraints.Max.Y-2*edge)}
	record := op.Record(gtx.Ops)
	dims := w(local)
	call := record.Stop()
	size := image.Pt(width, dims.Size.Y+2*edge)
	box := func(at, area image.Point, radius unit.Dp, from, to color.NRGBA) {
		defer op.Offset(at).Push(gtx.Ops).Pop()
		defer clip.UniformRRect(image.Rectangle{Max: area}, gtx.Dp(radius)).Push(gtx.Ops).Pop()
		paint.LinearGradientOp{Stop1: layout.FPt(image.Point{}), Color1: from, Stop2: layout.FPt(image.Pt(0, area.Y)), Color2: to}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	}
	body := image.Pt(width-2*edge, dims.Size.Y)
	box(image.Point{}, size, 12, edgeTop, edgeBottom)
	box(image.Pt(edge, edge), body, 9, top, bottom)
	defer op.Offset(image.Pt(edge, edge)).Push(gtx.Ops).Pop()
	defer clip.UniformRRect(image.Rectangle{Max: body}, gtx.Dp(9)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
