package ui

import (
	"io"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

func (a *App) roleIcon(gtx layout.Context, url string) layout.Dimensions {
	if a.roleTags == nil {
		a.roleTags = map[string]*string{}
	}
	tag := a.roleTags[url]
	if tag == nil {
		u := url
		tag = &u
		a.roleTags[url] = tag
	}
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
			a.menu, a.menuAt = &target{image: url}, a.mouse
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	record := op.Record(gtx.Ops)
	dims := a.avatar(gtx, url, "", 16, 0)
	call := record.Stop()
	defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
	return dims
}

func (a *App) imageMenuView(gtx layout.Context, t target) layout.Dimensions {
	size := gtx.Constraints.Max
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	main := &menuList{a: a, scope: "imagemenu/"}
	main.row(gtx, "link", "Copy Image Link", "", "", false, func() {
		a.menu = nil
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(t.image))})
	})
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}
