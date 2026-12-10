package ui

import (
	_ "embed"
	"image"
	"image/draw"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

const (
	splashSide            = unit.Dp(300)
	fullWidth, fullHeight = unit.Dp(1200), unit.Dp(760)
	minWidth, minHeight   = unit.Dp(940), unit.Dp(500)
)

//go:embed assets/connecting.webp
var splashData []byte

type splashAnim struct {
	mutex  sync.Mutex
	frames []paint.ImageOp
	ends   []time.Duration
	start  time.Time
	loaded sync.Once
}

func (n *splashAnim) load(data []byte) {
	var total time.Duration
	animatedWebP(data, func(img image.Image, delay time.Duration) {
		frame := image.NewRGBA(img.Bounds())
		draw.Draw(frame, frame.Bounds(), img, image.Point{}, draw.Src)
		total += delay
		n.mutex.Lock()
		n.frames, n.ends = append(n.frames, paint.NewImageOp(frame)), append(n.ends, total)
		n.mutex.Unlock()
	})
}

func (n *splashAnim) frame(now time.Time) (paint.ImageOp, bool) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if len(n.frames) == 0 {
		return paint.ImageOp{}, false
	}
	if n.start.IsZero() {
		n.start = now
	}
	at := now.Sub(n.start) % n.ends[len(n.ends)-1]
	for i, end := range n.ends {
		if at < end {
			return n.frames[i], true
		}
	}
	return n.frames[0], true
}

func WindowSize(splash bool) []app.Option {
	if splash {
		return []app.Option{app.MinSize(splashSide, splashSide), app.Size(splashSide, splashSide)}
	}
	return []app.Option{app.MinSize(minWidth, minHeight), app.Size(fullWidth, fullHeight)}
}

func (a *App) splashing() bool {
	splash := a.client == nil && a.connecting
	if splash != a.splashed {
		a.splashed = splash
		if !splash {
			a.splash = nil
		}
		a.window.Option(WindowSize(splash)...)
		a.window.Perform(system.ActionCenter)
	}
	return splash
}

func (a *App) splashView(gtx layout.Context) layout.Dimensions {
	if a.splash == nil {
		a.splash = &splashAnim{}
	}
	animated := a.splash
	animated.loaded.Do(func() { go animated.load(splashData) })
	size := gtx.Constraints.Max
	fill(gtx, rgb(0x282b30), size, 0)
	system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				box := image.Pt(gtx.Dp(200), gtx.Dp(200))
				gtx.Constraints = layout.Exact(box)
				if img, ok := animated.frame(gtx.Now); ok {
					widget.Image{Src: img, Fit: widget.Contain, Position: layout.Center}.Layout(gtx)
				}
				gtx.Execute(op.InvalidateCmd{})
				return layout.Dimensions{Size: box}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 16, brightColor, font.Medium, 1, "Connecting…")
			}),
		)
	})
	return layout.Dimensions{Size: size}
}
