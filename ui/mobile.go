package ui

import (
	"image"
	"runtime"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

type shell struct {
	drawer      bool
	drawerShift float32
	drawerScrim widget.Clickable
	swipe       struct {
		from  image.Point
		armed bool
	}
}

func mobile() bool { return runtime.GOOS == "android" || runtime.GOOS == "ios" }

func (a *App) mobileShell(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	width := min(gtx.Dp(72+a.sideWidth()), size.X-gtx.Dp(40))
	target := float32(0)
	if a.drawer {
		target = 1
	}
	if d := target - a.drawerShift; d > 0.01 || d < -0.01 {
		a.drawerShift += d * 0.3
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(16 * time.Millisecond)})
	} else {
		a.drawerShift = target
	}
	main := gtx
	main.Constraints = layout.Exact(size)
	a.mainView(main)
	a.swipes(gtx, size)
	if a.drawerShift > 0 {
		if a.drawerScrim.Clicked(gtx) {
			a.drawer = false
			gtx.Execute(op.InvalidateCmd{})
		}
		a.drawerScrim.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			shade := railColor
			shade.A = uint8(150 * a.drawerShift)
			fill(gtx, shade, size, 0)
			return layout.Dimensions{Size: size}
		})
		offset := op.Offset(image.Pt(-int(float32(width)*(1-a.drawerShift)), 0)).Push(gtx.Ops)
		drawer := gtx
		drawer.Constraints = layout.Exact(image.Pt(width, size.Y))
		a.leftView(drawer)
		offset.Pop()
	}
	return layout.Dimensions{Size: size}
}

func (a *App) swipes(gtx layout.Context, size image.Point) {
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &a.swipe)
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &a.swipe, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			return
		}
		p, ok := e.(pointer.Event)
		if !ok {
			continue
		}
		switch p.Kind {
		case pointer.Press:
			a.swipe.from, a.swipe.armed = p.Position.Round(), true
		case pointer.Drag:
			d := p.Position.Round().Sub(a.swipe.from)
			if !a.swipe.armed || d.X < gtx.Dp(70) && d.X > -gtx.Dp(70) || abs(d.Y)*2 > abs(d.X) {
				continue
			}
			a.swipe.armed = false
			switch {
			case d.X > 0 && !a.drawer && !a.shown:
				a.drawer = true
			case d.X > 0 && a.shown:
				a.shown = false
			case d.X < 0 && a.drawer:
				a.drawer = false
			case d.X < 0 && !a.drawer && a.channel.IsValid():
				a.shown, a.tab = true, panelMembers
				a.loadMembers()
			}
			gtx.Execute(op.InvalidateCmd{})
		default:
			a.swipe.armed = false
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
