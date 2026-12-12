package ui

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const memberMin, memberDefault, memberMax, compactBelow = 72, 264, 440, 150

type memberResize struct {
	memberDrag             gesture.Drag
	memberAnchor, memberStart float32
}

func (a *App) memberWidth() unit.Dp {
	if a.prefs.MemberWidth == 0 {
		return memberDefault
	}
	return unit.Dp(min(max(a.prefs.MemberWidth, memberMin), memberMax))
}

func (a *App) compactMembers() bool { return a.tab == panelMembers && a.memberWidth() < compactBelow }

func (a *App) memberHandle(gtx layout.Context, height int) {
	for {
		e, ok := a.memberDrag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		switch e.Kind {
		case pointer.Press:
			a.memberAnchor, a.memberStart = float32(a.mouse.X), float32(a.memberWidth())
		case pointer.Drag:
			width := a.memberStart - (float32(a.mouse.X)-a.memberAnchor)/gtx.Metric.PxPerDp
			a.prefs.MemberWidth = int(min(max(width, memberMin), memberMax))
			gtx.Execute(op.InvalidateCmd{})
		case pointer.Release, pointer.Cancel:
			a.prefs.save()
		}
	}
	defer clip.Rect{Max: image.Pt(gtx.Dp(8), height)}.Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	pointer.CursorColResize.Add(gtx.Ops)
	a.memberDrag.Add(gtx.Ops)
}

func (a *App) compactMember(gtx layout.Context, m client.Member) layout.Dimensions {
	if m.Header {
		return layout.Inset{Top: 12, Bottom: 4, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, dividerColor, size, 0)
			return layout.Dimensions{Size: size}
		})
	}
	c := click(a.memberClicks, m.ID)
	if c.Clicked(gtx) {
		a.post(func() { a.showProfile(m.ID) })
	}
	if (m.Status == "" || m.Status == discord.OfflineStatus || m.Status == discord.InvisibleStatus) && !c.Hovered() {
		defer paint.PushOpacity(gtx.Ops, 0.3).Pop()
	}
	return a.memberContext(gtx, m.ID, m.Name, func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(44))
		dims := clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = size
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				status := m.Status
				if status == discord.OfflineStatus || status == discord.InvisibleStatus {
					status = ""
				}
				return a.face(gtx, m.ID, m.Avatar, m.Name, 32, status)
			})
		})
		a.tip(gtx, c, dims.Size, m.Name, false)
		return dims
	})
}
