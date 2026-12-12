package ui

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

const sideMin, sideCompact, sideDefault, sideMax = 184, 64, 240, 440

type sideResize struct {
	sideDrag   gesture.Drag
	sideAnchor float32
	sideOrigin float32
	sideStart  float32
}

func (a *App) sideFloor() int {
	if a.guild.IsValid() {
		return sideMin
	}
	return sideCompact
}

func (a *App) compactSide() bool { return !a.guild.IsValid() && a.sideWidth() < compactBelow }

func (a *App) sideWidth() unit.Dp {
	if a.prefs.SideWidth == 0 {
		return sideDefault
	}
	return unit.Dp(min(max(a.prefs.SideWidth, a.sideFloor()), sideMax))
}

func (a *App) sideHandle(gtx layout.Context, edge, height int) {
	for {
		e, ok := a.sideDrag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		switch e.Kind {
		case pointer.Press:
			a.sideAnchor, a.sideStart = e.Position.X+a.sideOrigin, float32(a.sideWidth())
		case pointer.Drag:
			width := a.sideStart + (e.Position.X+a.sideOrigin-a.sideAnchor)/gtx.Metric.PxPerDp
			a.prefs.SideWidth = int(min(max(width, float32(a.sideFloor())), sideMax))
			gtx.Execute(op.InvalidateCmd{})
		case pointer.Release, pointer.Cancel:
			a.prefs.save()
		}
	}
	a.sideOrigin = float32(edge - gtx.Dp(4))
	defer op.Offset(image.Pt(edge-gtx.Dp(4), 0)).Push(gtx.Ops).Pop()
	defer clip.Rect{Max: image.Pt(gtx.Dp(8), height)}.Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	pointer.CursorColResize.Add(gtx.Ops)
	a.sideDrag.Add(gtx.Ops)
}
