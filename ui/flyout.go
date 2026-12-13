package ui

import (
	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"image"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type menuList struct {
	a     *App
	scope string
	parts []layout.FlexChild
	icon  string
	keys  map[string]layout.FlexChild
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
	side := float32(size.X)
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(f32.Pt(side*0.25, side*0.52))
	path.LineTo(f32.Pt(side*0.43, side*0.70))
	path.LineTo(f32.Pt(side*0.76, side*0.32))
	paint.FillShape(gtx.Ops, brightColor, clip.Stroke{Path: path.End(), Width: side * 0.1}.Op())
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
		if a.measuring {
			return a.menuNeed(gtx, label, sub, mark, icon != "" || hasMenuIcon(label))
		}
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
					return a.menuLabel(gtx, color, label)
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
	if m.keys != nil && len(m.parts) > 0 {
		m.keys[key] = m.parts[len(m.parts)-1]
	}
}

func hasMenuIcon(label string) bool {
	return isCopyID(label) || label == "Add to Favorites" || label == "Remove from Favorites"
}

func (a *App) menuNeed(gtx layout.Context, label, sub, mark string, icon bool) layout.Dimensions {
	width := func(size unit.Sp, s string) int {
		local := gtx
		local.Constraints = layout.Constraints{Max: image.Pt(1<<12, 1<<12)}
		record := op.Record(gtx.Ops)
		plain, pictures := s, 0
		if hasEmoji(s) {
			head, rest, _ := strings.Cut(s, " ")
			if hasEmoji(head) {
				plain, pictures = rest, gtx.Sp(size)*3/2
			}
		}
		l := material.Label(a.theme, size, plain)
		l.Font.Weight, l.MaxLines = font.Medium, 1
		dims := l.Layout(local)
		record.Stop()
		return dims.Size.X + pictures
	}
	need := width(14, label) + gtx.Dp(46)
	if sub != "" {
		need = max(need, width(12, sub)+gtx.Dp(46))
	}
	if icon {
		need += gtx.Dp(30)
	}
	if mark != "" {
		need += gtx.Dp(32)
	}
	a.needed = max(a.needed, need)
	return layout.Dimensions{}
}

func (a *App) menuWidth(gtx layout.Context, parts []layout.FlexChild) int {
	least, most := gtx.Dp(188), gtx.Dp(320)
	a.measuring, a.needed = true, 0
	defer func() { a.measuring = false }()
	for _, part := range parts {
		local := gtx
		local.Constraints = layout.Constraints{Max: image.Pt(least, 1<<12)}
		record := op.Record(gtx.Ops)
		layout.Flex{Axis: layout.Vertical}.Layout(local, part)
		record.Stop()
	}
	return min(max(a.needed, least), most)
}

func menuIcon(gtx layout.Context, label string, color color.NRGBA) layout.Dimensions {
	name := ""
	switch {
	case isCopyID(label):
		name = "IdIcon"
	case hasMenuIcon(label):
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
		if m.a.measuring {
			return layout.Dimensions{}
		}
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
	box := func(wide int, w layout.Widget) (layout.Dimensions, op.CallOp) {
		local := gtx
		local.Constraints = layout.Constraints{Min: image.Pt(wide, 0), Max: image.Pt(wide, size.Y)}
		record := op.Record(gtx.Ops)
		dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions { return layout.UniformInset(6).Layout(gtx, w) })
		return dims, record.Stop()
	}
	dims, call := box(a.menuWidth(gtx, main), func(gtx layout.Context) layout.Dimensions {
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
	sideDims, sideCall := box(a.menuWidth(gtx, side), func(gtx layout.Context) layout.Dimensions {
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

func (a *App) menuLabel(gtx layout.Context, c color.NRGBA, text string) layout.Dimensions {
	return layout.Inset{Top: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, c, font.Medium, 1, text) })
}
