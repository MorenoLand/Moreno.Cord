package ui

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

func (a *App) toolbar(gtx layout.Context, m *message) layout.Dimensions {
	button := func(c *widget.Clickable, text string, draw layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(32), gtx.Dp(32))
			dims := clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
				if c.Hovered() {
					fill(gtx, activeColor, size, gtx.Dp(6))
				}
				defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops).Pop()
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(20), gtx.Dp(20)))
				draw(gtx)
				return layout.Dimensions{Size: size}
			})
			a.tip(gtx, c, size, text, true)
			return dims
		})
	}
	icon := func(c *widget.Clickable, name, text string) layout.FlexChild {
		return button(c, text, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, mutedColor) })
	}
	var parts []layout.FlexChild
	picks := a.reactionPicks()
	for _, pick := range picks[:min(len(picks), 3)] {
		click := a.part("quick/" + m.ID.String() + "/" + string(pick.api))
		if click.Clicked(gtx) {
			emoji := pick.api
			a.post(func() { a.react(m, emoji) })
		}
		parts = append(parts, button(click, ":"+pick.name+":", func(gtx layout.Context) layout.Dimensions { return a.reactionIcon(gtx, pick, 20) }))
	}
	parts = append(parts,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(9), gtx.Dp(32))
			defer op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(6))).Push(gtx.Ops).Pop()
			fill(gtx, menuEdge, image.Pt(1, gtx.Dp(20)), 0)
			return layout.Dimensions{Size: size}
		}),
		icon(&m.actions[actReact], "ReactionIcon", "Add Reaction"),
	)
	if a.mine(m) {
		parts = append(parts, icon(&m.actions[actEdit], "PencilIcon", "Edit"))
	}
	forward := a.part("forward/" + m.ID.String())
	if forward.Clicked(gtx) {
		a.post(func() { a.forwardDialog(m) })
	}
	parts = append(parts, icon(&m.actions[actReply], "ArrowAngleLeftUpIcon", "Reply"), icon(forward, "ArrowAngleRightUpIcon", "Forward"), icon(&m.actions[actMore], "MoreHorizontalIcon", "More"))
	return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, parts...) })
	})
}

func (a *App) floatingBar(gtx layout.Context, m *message, row image.Point) {
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &m.actions, Kinds: pointer.Enter | pointer.Leave})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok {
			if m.overBar = e.Kind == pointer.Enter; m.overBar {
				a.barOwner = m.ID
			}
		}
	}
	if a.barOwner != m.ID {
		m.overBar = false
	}
	if a.barOwner != m.ID || !m.hovered && !m.overBar {
		return
	}
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(row.X, gtx.Dp(40))}
	record := op.Record(gtx.Ops)
	dims := a.toolbar(local, m)
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(row.X-dims.Size.X-gtx.Dp(48), -gtx.Dp(18))).Push(gtx.Ops)
	area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.actions)
	call.Add(gtx.Ops)
	area.Pop()
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}
