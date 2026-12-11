package ui

import (
	"context"
	"image"
	"image/color"
	"sync"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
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

const captchaArt = "https://discord.com/assets/a1c385fb82c39bab.svg"

func (a *App) captchaView(gtx layout.Context, window image.Point) {
	if a.captcha.cancel == nil {
		return
	}
	if a.captcha.close.Clicked(gtx) {
		a.captcha.cancel()
	}
	px := captcha.Scale(a.hwnd.Load())
	a.captcha.shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 215}, window, 0)
		return layout.Dimensions{Size: window}
	})
	a.captchaCard(gtx, captcha.Card(a.hwnd.Load(), window), px)
}

func (a *App) captchaCard(gtx layout.Context, card image.Rectangle, px func(int) int) {
	defer op.Offset(card.Min).Push(gtx.Ops).Pop()
	size := card.Size()
	round := clip.UniformRRect(image.Rectangle{Max: size}, px(12)).Push(gtx.Ops)
	paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: rgb(0x36365f), Stop2: f32.Pt(float32(px(60)), float32(px(280))), Color2: rgb(0x26262b)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	round.Pop()
	paint.FillShape(gtx.Ops, menuEdge, clip.Stroke{Path: clip.UniformRRect(image.Rectangle{Max: size}, px(12)).Path(gtx.Ops), Width: float32(px(1))}.Op())
	if p := a.images.get(captchaArt); p.ready {
		art := gtx
		art.Constraints = layout.Exact(image.Pt(px(232), px(120)))
		offset := op.Offset(image.Pt((size.X-px(232))/2, px(64))).Push(gtx.Ops)
		widget.Image{Src: p.frame(art), Fit: widget.Contain, Position: layout.Center}.Layout(art)
		offset.Pop()
	}
	line := func(top, height int, shade color.NRGBA, weight font.Weight, value string) {
		defer op.Offset(image.Pt(0, px(top))).Push(gtx.Ops).Pop()
		local := gtx
		local.Constraints = layout.Constraints{Min: image.Pt(size.X, 0), Max: image.Pt(size.X, px(40))}
		label := material.Label(a.theme, gtx.Metric.PxToSp(px(height)), value)
		label.Color, label.Font.Weight, label.Alignment = shade, weight, text.Middle
		label.Layout(local)
	}
	line(228, 20, brightColor, font.Bold, "Wait! Are you human?")
	line(266, 15, mutedColor, font.Normal, "Please confirm you\u2019re not a robot.")
	defer op.Offset(image.Pt(size.X-px(47), px(12))).Push(gtx.Ops).Pop()
	local := gtx
	local.Constraints = layout.Constraints{}
	a.glyphButton(local, &a.captcha.close, "XSmallIcon", "Close", false)
}
