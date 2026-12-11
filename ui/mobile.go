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
		from     image.Point
		armed    bool
		dragging bool
		base     float32
		travel   int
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
	if d := target - a.drawerShift; !a.swipe.dragging && (d > 0.01 || d < -0.01) {
		a.drawerShift += d * 0.3
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(16 * time.Millisecond)})
	} else if !a.swipe.dragging {
		a.drawerShift = target
	}
	main := gtx
	main.Constraints = layout.Exact(size)
	a.mainView(main)
	a.swipes(gtx, size, width)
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

func (a *App) swipes(gtx layout.Context, size image.Point, width int) {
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
			a.swipe.from, a.swipe.armed, a.swipe.dragging, a.swipe.base, a.swipe.travel = p.Position.Round(), true, false, a.drawerShift, 0
		case pointer.Drag:
			if !a.swipe.armed {
				continue
			}
			d := p.Position.Round().Sub(a.swipe.from)
			a.swipe.travel = d.X
			if !a.swipe.dragging {
				if abs(d.X) < gtx.Dp(14) || abs(d.Y) > abs(d.X) {
					continue
				}
				a.swipe.dragging = true
			}
			if a.shown || !a.drawer && d.X < 0 {
				continue
			}
			a.drawerShift = min(max(a.swipe.base+float32(d.X)/float32(width), 0), 1)
			gtx.Execute(op.InvalidateCmd{})
		case pointer.Release:
			if a.swipe.dragging {
				d := a.swipe.travel
				switch {
				case a.shown && d > gtx.Dp(60):
					a.shown = false
				case !a.shown && !a.drawer && d < -gtx.Dp(60) && a.channel.IsValid():
					a.shown, a.tab = true, panelMembers
					a.loadMembers()
				case !a.shown:
					a.drawer = a.drawerShift > 0.35
					if d < -gtx.Dp(30) {
						a.drawer = false
					}
				}
				gtx.Execute(op.InvalidateCmd{})
			}
			a.swipe.armed, a.swipe.dragging = false, false
		default:
			a.swipe.armed, a.swipe.dragging = false, false
			a.drawer = a.drawerShift > 0.35
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
