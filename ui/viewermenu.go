package ui

import (
	"fmt"
	"image"
	"io"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

func sizeLabel(n uint64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func (a *App) viewerMenuView(gtx layout.Context, size image.Point) layout.Dimensions {
	if !a.viewMenu || a.viewURL == "" {
		return layout.Dimensions{Size: size}
	}
	shade := a.part("viewer/menu/shade")
	if shade.Clicked(gtx) {
		a.viewMenu, a.viewInfo = false, false
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{Size: size}
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	file := a.viewFile
	panel := func(width int, rows []layout.FlexChild) (layout.Dimensions, op.CallOp) {
		record := op.Record(gtx.Ops)
		local := gtx
		local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
		dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
			})
		})
		return dims, record.Stop()
	}
	copyText := func(text string) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
	}
	item := func(c *widget.Clickable, label, icon string, run func()) layout.FlexChild {
		if c.Clicked(gtx) {
			run()
			gtx.Execute(op.InvalidateCmd{})
		}
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, icon, 18, textColor) }),
					layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Medium, 1, label)
					}),
				)
			})
		})
	}
	line := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			s := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, menuLine, s, 0)
			return layout.Dimensions{Size: s}
		})
	})
	var rows []layout.FlexChild
	if file != nil {
		rows = append(rows, item(a.part("viewer/menu/details"), "View Details", "CircleInformationIcon", func() { a.viewInfo = !a.viewInfo }), line)
	}
	if file != nil && strings.HasPrefix(file.ContentType, "image/") {
		rows = append(rows, item(a.part("viewer/menu/image"), "Copy Image", "CopyIcon", func() { a.copyImage(a.viewURL) }))
	}
	rows = append(rows, item(a.part("viewer/menu/link"), "Copy Media Link", "LinkIcon", func() { copyText(a.viewURL) }))
	if file != nil {
		rows = append(rows, item(a.part("viewer/menu/id"), "Copy Attachment ID", "IdIcon", func() { copyText(file.ID.String()) }))
	}
	dims, call := panel(gtx.Dp(232), rows)
	at := image.Pt(size.X-gtx.Dp(24)-dims.Size.X, gtx.Dp(36)+gtx.Dp(36)+gtx.Dp(10))
	if at.Y+dims.Size.Y > size.Y-gtx.Dp(8) {
		at.Y = size.Y - dims.Size.Y - gtx.Dp(8)
	}
	offset := op.Offset(at).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	if !a.viewInfo || file == nil {
		return layout.Dimensions{Size: size}
	}
	details := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.twoLines(gtx, "Filename", file.Filename, textColor)
		}),
	}
	if file.Width > 0 || file.Height > 0 {
		details = append(details, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.twoLines(gtx, "Size", fmt.Sprintf("%dx%d, %s", file.Width, file.Height, sizeLabel(file.Size)), textColor)
		}))
	}
	details = append(details, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return a.twoLines(gtx, "Description (Alt Text)", file.Description, textColor)
	}))
	dd, dcall := panel(gtx.Dp(260), details)
	dat := image.Pt(max(at.X-dd.Size.X-gtx.Dp(6), gtx.Dp(8)), at.Y)
	if dat.Y+dd.Size.Y > size.Y-gtx.Dp(8) {
		dat.Y = size.Y - dd.Size.Y - gtx.Dp(8)
	}
	offset = op.Offset(dat).Push(gtx.Ops)
	dcall.Add(gtx.Ops)
	offset.Pop()
	return layout.Dimensions{Size: size}
}
