package ui

import (
	"bufio"
	"context"
	"fmt"
	"image"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/gen2brain/malgo"
)

type video struct {
	frame          paint.ImageOp
	shown, playing bool
	at, length     float64
	stop           context.CancelFunc
	seen           atomic.Int64
	muted          atomic.Bool
}

var decoder = sync.OnceValue(func() string {
	path, _ := exec.LookPath("ffmpeg")
	return path
})

func hidden(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

func stream(ctx context.Context, url string, from float64, args ...string) (io.Reader, error) {
	cmd := hidden(ctx, decoder(), append([]string{"-loglevel", "error", "-ss", strconv.FormatFloat(from, 'f', 2, 64), "-re", "-i", url}, append(args, "pipe:1")...)...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		<-ctx.Done()
		cmd.Wait()
	}()
	return bufio.NewReaderSize(out, 1<<20), nil
}

func videoLength(url string) float64 {
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, _ := hidden(ctx, probe, "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", url).Output()
	length, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return length
}

func playSound(ctx context.Context, url string, from float64, muted *atomic.Bool) {
	in, err := stream(ctx, url, from, "-vn", "-f", "s16le", "-ar", "48000", "-ac", "2")
	if err != nil {
		return
	}
	audio, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return
	}
	defer audio.Free()
	defer audio.Uninit()
	var turn sync.Mutex
	var pending []byte
	config := malgo.DefaultDeviceConfig(malgo.Playback)
	config.Playback.Format, config.Playback.Channels, config.SampleRate = malgo.FormatS16, 2, 48000
	device, err := malgo.InitDevice(audio.Context, config, malgo.DeviceCallbacks{Data: func(out, _ []byte, _ uint32) {
		turn.Lock()
		defer turn.Unlock()
		n := min(len(out), len(pending))
		if !muted.Load() {
			copy(out, pending[:n])
		}
		pending = pending[n:]
	}})
	if err != nil {
		return
	}
	defer device.Uninit()
	if device.Start() != nil {
		return
	}
	chunk := make([]byte, 9600)
	for ctx.Err() == nil {
		n, err := in.Read(chunk)
		turn.Lock()
		pending = append(pending, chunk[:n]...)
		turn.Unlock()
		if err != nil {
			time.Sleep(200 * time.Millisecond)
			return
		}
	}
}

func (a *App) pauseVideo(v *video) {
	if v.stop != nil {
		v.stop()
	}
	v.playing, v.stop = false, nil
}

func (a *App) playVideo(v *video, url string, size image.Point) {
	a.pauseVideo(v)
	ctx, cancel := context.WithCancel(context.Background())
	v.playing, v.stop = true, cancel
	v.seen.Store(time.Now().UnixMilli())
	from, known := v.at, v.length
	go playSound(ctx, url, from, &v.muted)
	go func() {
		if known == 0 {
			length := videoLength(url)
			a.post(func() { v.length = length })
		}
	}()
	go func() {
		in, err := stream(ctx, url, from, "-an", "-vf", fmt.Sprintf("fps=30,scale=%d:%d", size.X, size.Y), "-f", "rawvideo", "-pix_fmt", "rgba")
		for count := 0; err == nil; count++ {
			picture := image.NewRGBA(image.Rectangle{Max: size})
			if _, err = io.ReadFull(in, picture.Pix); err != nil || time.Since(time.UnixMilli(v.seen.Load())) > time.Second {
				break
			}
			frame, at := paint.NewImageOp(picture), from+float64(count)/30
			a.post(func() {
				if ctx.Err() == nil {
					v.frame, v.shown, v.at = frame, true, at
				}
			})
		}
		a.post(func() {
			if ctx.Err() == nil {
				if v.length > 0 && v.at >= v.length-0.5 {
					v.at = 0
				}
				a.pauseVideo(v)
			}
		})
	}()
}

func clockTime(seconds float64) string {
	return fmt.Sprintf("%d:%02d", int(seconds)/60, int(seconds)%60)
}

func (a *App) videoCard(gtx layout.Context, file discord.Attachment) layout.Dimensions {
	url := string(file.URL)
	w, h := float32(file.Width), float32(file.Height)
	scale := min(1, float32(min(gtx.Constraints.Max.X, gtx.Dp(550)))/w, float32(gtx.Dp(350))/h)
	size := image.Pt(max(int(w*scale)&^1, 2), max(int(h*scale)&^1, 2))
	v := a.videos[url]
	if v == nil {
		v = &video{}
		a.videos[url] = v
	}
	v.seen.Store(time.Now().UnixMilli())
	surface, toggle, bar, sound, save := a.part("video/"+url), a.part("video/toggle/"+url), a.part("video/bar/"+url), a.part("video/sound/"+url), a.part("video/save/"+url)
	pressed := surface.Clicked(gtx)
	if toggle.Clicked(gtx) || pressed {
		switch {
		case decoder() == "":
			openURL(url)
		case v.playing:
			a.pauseVideo(v)
		default:
			a.playVideo(v, url, size)
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	if sound.Clicked(gtx) {
		v.muted.Store(!v.muted.Load())
		gtx.Execute(op.InvalidateCmd{})
	}
	if save.Clicked(gtx) {
		openURL(url)
	}
	left, right := gtx.Dp(92), gtx.Dp(44)
	if bar.Clicked(gtx) && v.length > 0 {
		if history := bar.History(); len(history) > 0 {
			v.at = v.length * float64(min(max(float32(history[len(history)-1].Position.X)/float32(max(size.X-left-right, 1)), 0), 1))
			a.playVideo(v, url, size)
		}
	}
	gtx.Constraints = layout.Exact(size)
	defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(8)).Push(gtx.Ops).Pop()
	clickable(gtx, surface, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, rgb(0x000000), size, 0)
		if v.shown {
			widget.Image{Src: v.frame, Fit: widget.Contain, Position: layout.Center}.Layout(gtx)
		} else if p := a.images.get(string(file.Proxy) + "&format=webp"); p.ready {
			a.cover(gtx, p, size)
		}
		return layout.Dimensions{Size: size}
	})
	shadow := rgb(0x000000)
	shadow.A = 150
	at := func(x, y int, w layout.Widget) {
		defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
		local := gtx
		local.Constraints = layout.Constraints{Max: size}
		w(local)
	}
	icon := func(c *widget.Clickable, name string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, brightColor) })
		}
	}
	at(size.X-gtx.Dp(36), gtx.Dp(8), func(gtx layout.Context) layout.Dimensions {
		return background(gtx, shadow, 6, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(4).Layout(gtx, icon(save, "DownloadIcon"))
		})
	})
	if !v.playing && !v.shown {
		at((size.X-gtx.Dp(56))/2, (size.Y-gtx.Dp(56))/2, func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, toggle, func(gtx layout.Context) layout.Dimensions {
				circle := image.Pt(gtx.Dp(56), gtx.Dp(56))
				fill(gtx, shadow, circle, gtx.Dp(28))
				defer op.Offset(image.Pt(gtx.Dp(16), gtx.Dp(16))).Push(gtx.Ops).Pop()
				glyph(gtx, "PlayIcon", 24, brightColor)
				return layout.Dimensions{Size: circle}
			})
		})
		return layout.Dimensions{Size: size}
	}
	at(0, size.Y-gtx.Dp(36), func(gtx layout.Context) layout.Dimensions {
		fill(gtx, shadow, image.Pt(size.X, gtx.Dp(36)), 0)
		return layout.Dimensions{}
	})
	state, volume := "PlayIcon", "VoiceNormalIcon"
	if v.playing {
		state = "PauseIcon"
	}
	if v.muted.Load() {
		volume = "VoiceXIcon"
	}
	at(gtx.Dp(8), size.Y-gtx.Dp(28), icon(toggle, state))
	at(gtx.Dp(34), size.Y-gtx.Dp(26), func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 12, brightColor, font.Medium, 1, clockTime(v.at))
	})
	at(left, size.Y-gtx.Dp(28), func(gtx layout.Context) layout.Dimensions {
		area := image.Pt(max(size.X-left-right, 1), gtx.Dp(20))
		gtx.Constraints = layout.Exact(area)
		return bar.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			track := image.Pt(area.X, gtx.Dp(4))
			defer op.Offset(image.Pt(0, gtx.Dp(8))).Push(gtx.Ops).Pop()
			fill(gtx, mutedColor, track, gtx.Dp(2))
			if v.length > 0 {
				fill(gtx, accentColor, image.Pt(int(float64(track.X)*min(v.at/v.length, 1)), track.Y), gtx.Dp(2))
			}
			return layout.Dimensions{Size: area}
		})
	})
	at(size.X-gtx.Dp(32), size.Y-gtx.Dp(28), icon(sound, volume))
	return layout.Dimensions{Size: size}
}
