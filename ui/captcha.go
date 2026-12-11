package ui

import (
	"context"
	"image"
	"image/color"
	"sync"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/captcha"
)

type captchaState struct {
	solving      sync.Mutex
	cancel       context.CancelFunc
	shade, close widget.Clickable
}

func (a *App) solveCaptcha(sitekey, rqdata string) (string, error) {
	a.captcha.solving.Lock()
	defer a.captcha.solving.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.post(func() { a.captcha.cancel = cancel })
	defer a.post(func() { a.captcha.cancel = nil })
	return captcha.Solve(ctx, a.hwnd.Load(), sitekey, rqdata)
}

func (a *App) captchaView(gtx layout.Context, window image.Point) {
	if a.captcha.cancel == nil {
		return
	}
	if a.captcha.close.Clicked(gtx) {
		a.captcha.cancel()
	}
	px := captcha.Scale(a.hwnd.Load())
	box := captcha.Place(a.hwnd.Load(), window)
	a.captcha.shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 190}, window, 0)
		return layout.Dimensions{Size: window}
	})
	card := image.Rectangle{Min: box.Min.Sub(image.Pt(0, px(captcha.Header))), Max: box.Max}
	defer op.Offset(card.Min).Push(gtx.Ops).Pop()
	fill(gtx, rgb(0x313338), card.Size(), px(8))
	local := gtx
	local.Constraints = layout.Exact(image.Pt(card.Dx(), px(captcha.Header)))
	layout.UniformInset(14).Layout(local, func(gtx layout.Context) layout.Dimensions {
		line := func(size float32, shade color.NRGBA, weight font.Weight, value string) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				label := material.Label(a.theme, 0, value)
				label.TextSize, label.Color, label.Font.Weight, label.Alignment = gtx.Metric.PxToSp(px(int(size))), shade, weight, text.Middle
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return label.Layout(gtx)
			})
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			line(20, brightColor, font.Bold, "Wait! Are you human?"),
			line(14, mutedColor, font.Normal, "Please confirm you\u2019re not a robot."),
		)
	})
	defer op.Offset(image.Pt(card.Dx()-px(36), px(8))).Push(gtx.Ops).Pop()
	local.Constraints = layout.Constraints{}
	iconButton(local, &a.captcha.close, iconClose, image.Pt(px(28), px(28)), 18, activeColor, false)
}
