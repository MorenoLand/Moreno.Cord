package ui

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type menuList struct {
	a     *App
	scope string
	parts []layout.FlexChild
	icon  string
}

func (a *App) checkBox(gtx layout.Context, on bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(20), gtx.Dp(20))
	gtx.Constraints = layout.Exact(size)
	if !on {
		fill(gtx, mutedColor, size, gtx.Dp(5))
		defer op.Offset(image.Pt(gtx.Dp(1), gtx.Dp(1))).Push(gtx.Ops).Pop()
		fill(gtx, menuColor, image.Pt(size.X-2*gtx.Dp(1), size.Y-2*gtx.Dp(1)), gtx.Dp(4))
		return layout.Dimensions{Size: size}
	}
	fill(gtx, accentColor, size, gtx.Dp(5))
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return a.label(gtx, 14, brightColor, font.Bold, 1, "✓")
	})
	return layout.Dimensions{Size: size}
}

func (a *App) hoverOpen(gtx layout.Context, click *widget.Clickable, scope, mark string, run func()) {
	if !click.Hovered() {
		return
	}
	if mark == "›" || mark == "❯" {
		if a.hovered != click {
			a.hovered = click
			run()
			gtx.Execute(op.InvalidateCmd{})
		}
		return
	}
	switch scope {
	case "channelmenu/":
		a.hovered, a.channelExpanded = nil, ""
	case "":
		a.hovered, a.guildExpanded = nil, ""
	}
}

func (m *menuList) row(gtx layout.Context, key, label, sub, mark string, danger bool, run func()) {
	a := m.a
	if a.prefs.NoDeveloper && isCopyID(label) {
		return
	}
	click := a.part(m.scope + key)
	if click.Clicked(gtx) {
		run()
		gtx.Execute(op.InvalidateCmd{})
	}
	a.hoverOpen(gtx, click, m.scope, mark, run)
	color := textColor
	if danger {
		color = alertColor
	}
	icon := m.icon
	m.icon = ""
	m.parts = append(m.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if icon == "" {
						return menuIcon(gtx, label, color)
					}
					return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, icon, "", 20, 0) })
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if sub != "" {
						return a.twoLines(gtx, label, sub, color)
					}
					return a.label(gtx, 14, color, font.Medium, 1, label)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					if mark == checkMark(true) || mark == checkMark(false) {
						return a.checkBox(gtx, mark == checkMark(true))
					}
					return a.label(gtx, 14, mutedColor, font.Normal, 1, mark)
				}),
			)
		})
	}))
}

func menuIcon(gtx layout.Context, label string, color color.NRGBA) layout.Dimensions {
	name := ""
	switch {
	case isCopyID(label):
		name = "IdIcon"
	case label == "Add to Favorites" || label == "Remove from Favorites":
		name = "StarIcon"
	default:
		return layout.Dimensions{}
	}
	return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 18, color) })
}

func isCopyID(label string) bool {
	return strings.HasPrefix(label, "Copy ") && strings.HasSuffix(label, " ID")
}

func (m *menuList) line() {
	m.parts = append(m.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			s := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, menuLine, s, 0)
			return layout.Dimensions{Size: s}
		})
	}))
}

func checkMark(on bool) string {
	if on {
		return "☑"
	}
	return "☐"
}

func radioMark(on bool) string {
	if on {
		return "◉"
	}
	return "○"
}

func (a *App) flyout(gtx layout.Context, size image.Point, main, side []layout.FlexChild, list *widget.List, drop float32) {
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(220), 0), Max: image.Pt(gtx.Dp(220), size.Y)}
	box := func(w layout.Widget) (layout.Dimensions, op.CallOp) {
		record := op.Record(gtx.Ops)
		dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions { return layout.UniformInset(6).Layout(gtx, w) })
		return dims, record.Stop()
	}
	dims, call := box(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, main...)
	})
	at := image.Pt(min(a.menuAt.X, size.X-dims.Size.X), max(min(a.menuAt.Y-gtx.Dp(32), size.Y-dims.Size.Y-gtx.Dp(4)), 0))
	if len(main) > 0 {
		offset := op.Offset(at).Push(gtx.Ops)
		call.Add(gtx.Ops)
		offset.Pop()
	} else {
		dims.Size = image.Pt(-gtx.Dp(4), 0)
	}
	if len(side) == 0 {
		return
	}
	list.Axis = layout.Vertical
	sideDims, sideCall := box(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.Y, gtx.Constraints.Min.Y = min(gtx.Constraints.Max.Y, gtx.Dp(380)), 0
		return material.List(a.theme, list).Layout(gtx, len(side), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, side[i])
		})
	})
	x := at.X + dims.Size.X + gtx.Dp(4)
	if x+sideDims.Size.X > size.X {
		x = at.X - sideDims.Size.X - gtx.Dp(4)
	}
	defer op.Offset(image.Pt(x, max(min(at.Y+int(float32(dims.Size.Y)*drop), size.Y-sideDims.Size.Y), 0))).Push(gtx.Ops).Pop()
	sideCall.Add(gtx.Ops)
}
