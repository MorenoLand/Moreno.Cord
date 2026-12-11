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

func (a *App) paste(gtx layout.Context) {
	files := clipboardFiles()
	if len(files) == 0 {
		gtx.Execute(clipboard.ReadCmd{Tag: &a.pasteTag})
	}
	for _, f := range files {
		if len(a.files) < 10 {
			a.files = append(a.files, f)
		}
	}
}

func (a *App) textTarget(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		for {
			e, ok := gtx.Event(pointer.Filter{Target: &a.textMenu, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) && a.canSend {
				a.menu, a.menuAt = &target{text: true}, a.mouse
				gtx.Execute(op.InvalidateCmd{})
			}
		}
		record := op.Record(gtx.Ops)
		dims := w(gtx)
		call := record.Stop()
		defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		defer pointer.PassOp{}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, &a.textMenu)
		return dims
	}
}

func (a *App) textMenuView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	main, selected := &menuList{a: a, scope: "textmenu/"}, a.composer.SelectedText()
	done := func(run func()) func() {
		return func() {
			a.menu, a.focus = nil, true
			run()
		}
	}
	copied := func() {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(a.resolveMentions(selected)))})
	}
	if selected != "" {
		main.row(gtx, "cut", "Cut", "", "", false, done(func() { copied(); a.composer.Insert("") }))
		main.row(gtx, "copy", "Copy", "", "", false, done(copied))
	}
	main.row(gtx, "paste", "Paste", "", "", false, done(func() { a.paste(gtx) }))
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}
