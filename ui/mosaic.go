package ui

import (
	"image"
	"strings"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"github.com/diamondburned/arikawa/v3/discord"
)

func mosaicImages(m *message) (list []discord.Attachment) {
	for _, f := range m.Attachments {
		if strings.HasPrefix(f.ContentType, "image/") && f.Width > 0 && f.Height > 0 && !strings.HasPrefix(f.Filename, "SPOILER_") {
			list = append(list, f)
		}
	}
	if len(list) < 2 {
		return nil
	}
	return list
}

func mosaicLayout(count, width, gap int, short, tall int) (cells []image.Rectangle) {
	y := 0
	row := func(n, height int) {
		for i := range n {
			from, to := i*(width+gap)/n, (i+1)*(width+gap)/n-gap
			cells = append(cells, image.Rect(from, y, to, y+height))
		}
		y += height + gap
	}
	switch {
	case count == 2:
		row(2, min((width-gap)/2, short))
	case count == 3:
		height := min((width-gap)*2/3, tall)
		wide, half := (width-gap)*2/3, (height-gap)/2
		return []image.Rectangle{image.Rect(0, 0, wide, height), image.Rect(wide+gap, 0, width, half), image.Rect(wide+gap, half+gap, width, height)}
	case count == 4:
		row(2, (tall-gap)/2)
		row(2, (tall-gap)/2)
	default:
		switch count % 3 {
		case 1:
			row(1, short)
			count--
		case 2:
			row(2, min((width-gap)/2, short))
			count -= 2
		}
		for ; count > 0; count -= 3 {
			row(3, (width-2*gap)/3)
		}
	}
	return cells
}

func (a *App) mosaic(gtx layout.Context, m *message, files []discord.Attachment) layout.Dimensions {
	width := min(gtx.Constraints.Max.X, gtx.Dp(550))
	cells := mosaicLayout(len(files), width, gtx.Dp(4), gtx.Dp(280), gtx.Dp(350))
	size := image.Pt(width, cells[len(cells)-1].Max.Y)
	defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(8)).Push(gtx.Ops).Pop()
	for i, cell := range cells {
		file := files[i]
		c := click(m.links, string(file.URL))
		if c.Clicked(gtx) {
			a.viewAttachment(m, file)
			gtx.Execute(op.InvalidateCmd{})
		}
		offset := op.Offset(cell.Min).Push(gtx.Ops)
		local := gtx
		local.Constraints = layout.Exact(cell.Size())
		clickable(local, c, func(gtx layout.Context) layout.Dimensions {
			area := clip.Rect{Max: cell.Size()}.Push(gtx.Ops)
			if p := a.images.get(string(file.Proxy)); p.ready {
				a.cover(gtx, p, cell.Size())
			} else {
				fill(gtx, sideColor, cell.Size(), 0)
			}
			area.Pop()
			return layout.Dimensions{Size: cell.Size()}
		})
		a.mediaPress(local, cell.Size(), newMedia(string(file.URL), file.Filename))
		offset.Pop()
	}
	return layout.Dimensions{Size: size}
}
