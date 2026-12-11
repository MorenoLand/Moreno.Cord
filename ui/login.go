package ui

import (
	"context"
	"image"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget/material"
	"github.com/skip2/go-qrcode"

	"morenocord/client"
)

type login struct {
	modules [][]bool
	hint    string
	cancel  context.CancelFunc
}

func (a *App) startQR() {
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel, a.modules, a.hint = cancel, nil, "Loading…"
	update := func(f func()) {
		a.post(func() {
			if ctx.Err() == nil {
				f()
			}
		})
	}
	go func() {
		for ctx.Err() == nil {
			token, err := client.QRLogin(ctx, func(url string) {
				if code, err := qrcode.New(url, qrcode.Medium); err == nil {
					modules := code.Bitmap()
					update(func() { a.modules, a.hint = modules, "Scan with the Discord mobile app" })
				}
			}, func(name string) {
				update(func() { a.modules, a.hint = nil, "Confirm on your phone, "+name })
			}, nil)
			if err == nil {
				update(func() { a.connect(token) })
				return
			}
			update(func() { a.modules, a.status = nil, err.Error() })
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
			}
		}
	}()
}

func (a *App) stopQR() {
	if a.cancel != nil {
		a.cancel()
		a.cancel, a.modules = nil, nil
	}
}

func (a *App) loginView(gtx layout.Context) layout.Dimensions {
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(a.qrView),
			layout.Rigid(layout.Spacer{Height: 16}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Label(a.theme, 15, a.hint)
				l.Color, l.Alignment, l.Font.Weight = textColor, text.Middle, font.Medium
				return l.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 13, alertColor, font.Normal, 3, a.status)
			}),
		)
	})
}

func (a *App) qrView(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Dp(260), gtx.Dp(260))
	if a.modules == nil {
		return layout.Dimensions{Size: size}
	}
	fill(gtx, rgb(0xffffff), size, gtx.Dp(8))
	n := len(a.modules)
	module := size.X / n
	margin := (size.X - module*n) / 2
	for y, row := range a.modules {
		for x, dark := range row {
			if dark {
				at := image.Pt(margin+x*module, margin+y*module)
				paint.FillShape(gtx.Ops, rgb(0x000000), clip.Rect{Min: at, Max: at.Add(image.Pt(module, module))}.Op())
			}
		}
	}
	return layout.Dimensions{Size: size}
}
