package ui

import (
	"fmt"
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"morenocord/client"
)

type report struct {
	message *message
	menu    client.ReportMenu
	path    []int
}

func (a *App) startReport(m *message) {
	c, session := a.client, a.session
	go func() {
		menu, err := c.ReportMenu()
		a.post(func() {
			switch {
			case session != a.session:
			case err != nil:
				a.chatError = err.Error()
			default:
				a.reporting = &report{message: m, menu: menu, path: []int{menu.Root}}
			}
		})
	}()
}

func (a *App) reportView(gtx layout.Context) {
	r := a.reporting
	if r == nil {
		return
	}
	size := gtx.Constraints.Max
	shade, box := a.part("report/shade"), a.part("report/box")
	box.Clicked(gtx)
	if shade.Clicked(gtx) {
		a.reporting = nil
		gtx.Execute(op.InvalidateCmd{})
		return
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, rgb(0x000000), size, 0)
		return layout.Dimensions{Size: size}
	})
	node := r.menu.Nodes[fmt.Sprint(r.path[len(r.path)-1])]
	list := &menuList{a: a, scope: "report/"}
	text := func(points unit.Sp, weight font.Weight, value string) {
		if value != "" {
			list.parts = append(list.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, points, textColor, weight, 4, value)
				})
			}))
		}
	}
	text(18, font.Bold, node.Header)
	text(14, font.Normal, node.Subheader)
	for _, child := range node.Children {
		label, next := fmt.Sprint(child[0]), 0
		if n, ok := child[1].(float64); ok {
			next = int(n)
		}
		list.row(gtx, fmt.Sprint("node", next), label, "", "›", false, func() { r.path = append(r.path, next) })
	}
	if node.Button != nil && len(node.Elements) == 0 {
		switch node.Button.Type {
		case "submit":
			list.row(gtx, "submit", "Submit Report", "", "", true, func() {
				c, m, path, menu := a.client, r.message, r.path, r.menu
				a.reporting = nil
				a.async(func() error { return c.Report(menu, path, m.ChannelID, m.ID) })
			})
		case "done", "cancel":
			list.row(gtx, "done", "Done", "", "", false, func() { a.reporting = nil })
		}
	}
	if len(r.path) > 1 {
		list.row(gtx, "back", "Back", "", "", false, func() { r.path = r.path[:len(r.path)-1] })
	}
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(440), 0), Max: image.Pt(gtx.Dp(440), size.Y)}
	record := op.Record(gtx.Ops)
	dims := box.Layout(local, func(gtx layout.Context) layout.Dimensions {
		return framed(gtx, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list.parts...)
			})
		})
	})
	call := record.Stop()
	defer op.Offset(size.Sub(dims.Size).Div(2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}
