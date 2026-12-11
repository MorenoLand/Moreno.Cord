package ui

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type imageViewer struct {
	viewURL, viewShown string
	viewSize           image.Point
	viewAuthor         discord.User
	viewAt             time.Time
	viewFrom           *message
	viewFile           *discord.Attachment
	viewZoom           bool
	viewMenu, viewInfo bool
}

func (a *App) view(m *message, url, shown string, width, height int) {
	a.viewFrom, a.viewURL, a.viewShown, a.viewSize, a.viewZoom = m, url, shown, image.Pt(width, height), false
	a.viewAuthor, a.viewAt = m.Author, m.ID.Time()
	a.viewFile, a.viewMenu, a.viewInfo = nil, false, false
}

func (a *App) viewAttachment(m *message, file discord.Attachment) {
	a.view(m, string(file.URL), string(file.Proxy), int(file.Width), int(file.Height))
	a.viewFile = &file
}

func (a *App) viewable(gtx layout.Context, m *message, url, shown string, width, height int, w layout.Widget) layout.Dimensions {
	c := a.part("view/" + m.ID.String() + url)
	if c.Clicked(gtx) {
		a.view(m, url, shown, width, height)
		gtx.Execute(op.InvalidateCmd{})
	}
	dims := clickable(gtx, c, w)
	a.mediaPress(gtx, dims.Size, newMedia(url, ""))
	return dims
}

func (a *App) viewerView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if a.viewURL == "" {
		return layout.Dimensions{}
	}
	back, shut := a.part("viewer/back"), a.part("viewer/close")
	zoom, forward, open, more := a.part("viewer/zoom"), a.part("viewer/forward"), a.part("viewer/open"), a.part("viewer/more")
	closing := back.Clicked(gtx) || shut.Clicked(gtx)
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			closing = true
		}
	}
	picked := a.part("viewer/image")
	if zoom.Clicked(gtx) || picked.Clicked(gtx) {
		a.viewZoom = !a.viewZoom
	}
	if open.Clicked(gtx) {
		openURL(a.viewURL)
	}
	if more.Clicked(gtx) {
		a.viewMenu, a.viewInfo = !a.viewMenu, false
		gtx.Execute(op.InvalidateCmd{})
	}
	if forward.Clicked(gtx) && a.viewFrom != nil {
		from := a.viewFrom
		a.post(func() { a.forwardDialog(from) })
		closing = true
	}
	if closing {
		a.viewURL, a.viewMenu, a.viewInfo, a.viewFile = "", false, false, nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	back.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 232}, size, 0)
		return layout.Dimensions{Size: size}
	})
	if a.viewSize.X > 0 && a.viewSize.Y > 0 {
		area := image.Pt(size.X-gtx.Dp(120), size.Y-gtx.Dp(200))
		scale := min(1, float32(area.X)/float32(a.viewSize.X), float32(area.Y)/float32(a.viewSize.Y))
		if a.viewZoom {
			scale = max(1, scale*2)
		}
		shown := image.Pt(max(int(float32(a.viewSize.X)*scale), 1), max(int(float32(a.viewSize.Y)*scale), 1))
		at := size.Sub(shown).Div(2)
		if shown.X > size.X {
			at.X = -(shown.X - size.X) * min(max(a.mouse.X, 0), size.X) / size.X
		}
		if shown.Y > size.Y {
			at.Y = -(shown.Y - size.Y) * min(max(a.mouse.Y, 0), size.Y) / size.Y
		}
		if a.viewZoom {
			gtx.Execute(op.InvalidateCmd{})
		}
		url := a.viewShown
		if a.viewZoom || scale == 1 {
			url = a.viewURL
		}
		picture := a.images.get(url)
		if !picture.ready {
			picture = a.images.get(a.viewShown)
		}
		offset := op.Offset(at).Push(gtx.Ops)
		local := gtx
		local.Constraints = layout.Exact(shown)
		area2 := clip.Rect{Max: shown}.Push(gtx.Ops)
		if picture.ready {
			widget.Image{Src: picture.frame(gtx), Fit: widget.Contain}.Layout(local)
		}
		area2.Pop()
		clickable(local, picked, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: shown} })
		a.viewerPress(local, shown, at)
		offset.Pop()
	}
	name := a.client.Name(a.viewAuthor)
	head := op.Offset(image.Pt(gtx.Dp(24), gtx.Dp(36))).Push(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(size.X/2, gtx.Dp(48))}
	layout.Flex{Alignment: layout.Middle}.Layout(local,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.avatar(gtx, client.AvatarURL(a.viewAuthor), name, 40, 20)
		}),
		layout.Rigid(layout.Spacer{Width: 12}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.twoLines(gtx, name, a.viewAt.Local().Format("1/2/06, 3:04 PM"), brightColor)
		}),
	)
	head.Pop()
	bar, gap, pad := gtx.Dp(36), gtx.Dp(6), gtx.Dp(6)
	panel := func(x, count int) {
		defer op.Offset(image.Pt(x-pad, gtx.Dp(36)-pad)).Push(gtx.Ops).Pop()
		fill(gtx, menuColor, image.Pt(count*bar+(count-1)*gap+2*pad, bar+2*pad), gtx.Dp(12))
	}
	button := func(c *widget.Clickable, icon string, x int) {
		defer op.Affine(f32.Affine2D{}.Offset(f32.Pt(float32(x), float32(gtx.Dp(36))))).Push(gtx.Ops).Pop()
		local := gtx
		local.Constraints = layout.Exact(image.Pt(bar, bar))
		clickable(local, c, func(gtx layout.Context) layout.Dimensions {
			bg := menuColor
			if c.Hovered() {
				bg = activeColor
			}
			fill(gtx, bg, image.Pt(bar, bar), gtx.Dp(8))
			defer op.Offset(image.Pt(gtx.Dp(8), gtx.Dp(8))).Push(gtx.Ops).Pop()
			glyph(gtx, icon, 20, textColor)
			return layout.Dimensions{Size: image.Pt(bar, bar)}
		})
	}
	zoomIcon := "MagnifyingGlassPlusIcon"
	if a.viewZoom {
		zoomIcon = "MagnifyingGlassMinusIcon"
	}
	x := size.X - gtx.Dp(24) - bar
	panel(x, 1)
	button(shut, "XSmallIcon", x)
	actions := []struct {
		c    *widget.Clickable
		icon string
	}{{zoom, zoomIcon}, {forward, "ArrowAngleRightUpIcon"}, {open, "WindowLaunchIcon"}, {more, "MoreHorizontalIcon"}}
	x -= pad*2 + gtx.Dp(12) + len(actions)*bar + (len(actions)-1)*gap
	panel(x, len(actions))
	for i, b := range actions {
		button(b.c, b.icon, x+i*(bar+gap))
	}
	a.viewerContext(gtx, size)
	return a.viewerMenuView(gtx, size)
}
