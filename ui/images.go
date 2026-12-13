package ui

import (
	"runtime/debug"
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"time"

	"github.com/kettek/apng"
	scale "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
)

const maxFrames, maxPixels, animationPixels = 120, 24 << 20, 4 << 20

const maxEdge, animationEdge, idle = 800, 400, 3 * time.Minute

var stillImages bool

type images struct {
	entries map[string]*picture
	slots   chan struct{}
	post    func(func())
	swept   time.Time
}

type picture struct {
	frames []paint.ImageOp
	ends   []time.Duration
	ready  bool
	used   time.Time
	loops  int
	start  time.Time
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

func newImages(post func(func())) *images {
	go pruneCache()
	go func() {
		for range time.Tick(time.Minute) {
			debug.FreeOSMemory()
		}
	}()
	return &images{entries: map[string]*picture{}, slots: make(chan struct{}, 6), post: post}
}

func (p *picture) frame(gtx layout.Context) paint.ImageOp {
	if len(p.frames) == 1 || stillImages {
		return p.frames[0]
	}
	total := p.ends[len(p.ends)-1]
	at := time.Duration(gtx.Now.UnixNano()) % total
	if p.loops > 0 {
		if p.start.IsZero() {
			p.start = gtx.Now
		}
		played := gtx.Now.Sub(p.start)
		if played >= total*time.Duration(p.loops) {
			return p.frames[len(p.frames)-1]
		}
		at = played % total
	}
	i := 0
	for at >= p.ends[i] {
		i++
	}
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(p.ends[i] - at)})
	return p.frames[i]
}

func (c *images) get(url string) *picture {
	now := time.Now()
	if p := c.entries[url]; p != nil {
		p.used = now
		return p
	}
	if now.Sub(c.swept) > 10*time.Second {
		c.swept = now
		for key, p := range c.entries {
			if now.Sub(p.used) > idle {
				delete(c.entries, key)
			}
		}
	}
	p := &picture{used: now}
	c.entries[url] = p
	go func() {
		c.slots <- struct{}{}
		defer func() { <-c.slots }()
		frames, ends, loops, err := fetch(url)
		if err != nil {
			return
		}
		c.post(func() { p.frames, p.ends, p.loops, p.ready = frames, ends, loops, true })
	}()
	return p
}

const emojiEdge = 48

func fetch(url string) (frames []paint.ImageOp, ends []time.Duration, loops int, err error) {
	frames, ends, err = decode(url, &loops)
	return
}

func decode(url string, loops *int) ([]paint.ImageOp, []time.Duration, error) {
	if cluster, ok := strings.CutPrefix(url, systemEmoji); ok {
		if frames, err := drawSystemEmoji(cluster); err == nil {
			return frames, nil, nil
		}
		url = twemoji(cluster)
	}
	data, err := download(url)
	if err != nil {
		return nil, nil, err
	}
	if strings.HasSuffix(url, ".json") {
		return lottie(url, data)
	}
	if strings.HasSuffix(url, ".svg") {
		return rasterSVG(data)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width*config.Height > maxPixels {
		return nil, nil, fmt.Errorf("image: unsupported %v", err)
	}
	if format == "gif" {
		return animation(data, loops)
	}
	if (format == "png" || format == "apng") && bytes.Contains(data, []byte("acTL")) {
		return animatedPNG(data, loops)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	edge := maxEdge
	if strings.Contains(url, "twemoji") || strings.Contains(url, "/emojis/") {
		edge = emojiEdge
	}
	return []paint.ImageOp{paint.NewImageOp(shrink(img, edge))}, nil, nil
}

func shrink(img image.Image, edge int) image.Image {
	size := img.Bounds().Size()
	long := max(size.X, size.Y)
	if long <= edge {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, max(size.X*edge/long, 1), max(size.Y*edge/long, 1)))
	scale.CatmullRom.Scale(out, out.Bounds(), img, img.Bounds(), draw.Src, nil)
	return out
}

func animatedPNG(data []byte, loops *int) ([]paint.ImageOp, []time.Duration, error) {
	a, err := apng.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	var canvas *image.RGBA
	var frames []paint.ImageOp
	var ends []time.Duration
	total := time.Duration(0)
	for _, frame := range a.Frames {
		if canvas == nil {
			canvas = image.NewRGBA(image.Rectangle{Max: frame.Image.Bounds().Size()})
		}
		if frame.IsDefault && len(a.Frames) > 1 {
			continue
		}
		if len(frames) >= maxFrames {
			break
		}
		previous := image.NewRGBA(canvas.Bounds())
		copy(previous.Pix, canvas.Pix)
		area := frame.Image.Bounds().Sub(frame.Image.Bounds().Min).Add(image.Pt(frame.XOffset, frame.YOffset))
		op := draw.Over
		if frame.BlendOp == apng.BLEND_OP_SOURCE {
			op = draw.Src
		}
		draw.Draw(canvas, area, frame.Image, frame.Image.Bounds().Min, op)
		shot := shrink(canvas, animationEdge)
		if shot == image.Image(canvas) {
			still := image.NewRGBA(canvas.Bounds())
			copy(still.Pix, canvas.Pix)
			shot = still
		}
		den := int(frame.DelayDenominator)
		if den == 0 {
			den = 100
		}
		total += max(time.Duration(frame.DelayNumerator)*time.Second/time.Duration(den), 20*time.Millisecond)
		frames, ends = append(frames, paint.NewImageOp(shot)), append(ends, total)
		switch frame.DisposeOp {
		case apng.DISPOSE_OP_BACKGROUND:
			draw.Draw(canvas, area, image.Transparent, image.Point{}, draw.Src)
		case apng.DISPOSE_OP_PREVIOUS:
			canvas = previous
		}
	}
	if len(frames) == 0 {
		return nil, nil, fmt.Errorf("image: empty animation")
	}
	*loops = int(a.LoopCount)
	return frames, ends, nil
}

func animation(data []byte, loops *int) ([]paint.ImageOp, []time.Duration, error) {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	if g.LoopCount < 0 {
		*loops = 1
	} else if g.LoopCount > 0 {
		*loops = g.LoopCount + 1
	}
	canvas := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	var frames []paint.ImageOp
	var ends []time.Duration
	total := time.Duration(0)
	for i, frame := range g.Image[:min(len(g.Image), maxFrames, max(animationPixels/max(min(g.Config.Width*g.Config.Height, animationEdge*animationEdge), 1), 1))] {
		previous := image.NewRGBA(canvas.Bounds())
		copy(previous.Pix, canvas.Pix)
		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		shot := shrink(canvas, animationEdge)
		if shot == image.Image(canvas) {
			still := image.NewRGBA(canvas.Bounds())
			copy(still.Pix, canvas.Pix)
			shot = still
		}
		total += time.Duration(max(g.Delay[i], 2)) * 10 * time.Millisecond
		frames, ends = append(frames, paint.NewImageOp(shot)), append(ends, total)
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(canvas, frame.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = previous
		}
	}
	return frames, ends, nil
}
