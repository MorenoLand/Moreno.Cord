package ui

import (
	"image"
	"image/color"
	"os/exec"
	"runtime"
	"strings"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
)

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255}
}

var (
	railColor, sideColor, chatColor     = rgb(0x121214), rgb(0x1d1d21), rgb(0x1a1a1e)
	inputColor, hoverColor, activeColor = rgb(0x222327), rgb(0x1f1f23), rgb(0x2c2c31)
	textColor, mutedColor, brightColor  = rgb(0xdfe0e2), rgb(0x94959c), rgb(0xf2f3f5)
	accentColor, linkColor, alertColor  = rgb(0x5865f2), rgb(0x479fe0), rgb(0xda3e44)
	opColor                             = rgb(0xc9cdfb)
	borderColor                         = rgb(0x29292d)
	dividerColor                        = color.NRGBA{R: 150, G: 150, B: 157, A: 31}
	savedColor                          = rgb(0x1f3a2c)
	playingColor                        = rgb(0x43a25a)
)

func fill(gtx layout.Context, c color.NRGBA, size image.Point, radius int) {
	paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: size}, radius).Op(gtx.Ops))
}

func background(gtx layout.Context, c color.NRGBA, radius unit.Dp, w layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, c, gtx.Constraints.Min, gtx.Dp(radius))
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}, w)
}

func column(gtx layout.Context, width unit.Dp, c color.NRGBA, w layout.Widget) layout.Dimensions {
	size := image.Pt(gtx.Dp(width), gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	fill(gtx, c, size, 0)
	w(gtx)
	return layout.Dimensions{Size: size}
}

func (a *App) label(gtx layout.Context, size unit.Sp, c color.NRGBA, weight font.Weight, lines int, s string) layout.Dimensions {
	a.needFaces(s)
	if hasEmoji(s) {
		if lines == 1 {
			defer clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y)}.Push(gtx.Ops).Pop()
		}
		return a.flow(gtx, size, unit.Dp(float32(size)*1.1), lines, []span{{text: s, color: c, font: font.Font{Weight: weight}, system: true}}, nil, nil)
	}
	l := material.Label(a.theme, size, s)
	l.Color, l.Font.Weight, l.MaxLines = c, weight, lines
	return l.Layout(gtx)
}

func (a *App) avatar(gtx layout.Context, url, name string, size, radius unit.Dp) layout.Dimensions {
	s := image.Pt(gtx.Dp(size), gtx.Dp(size))
	gtx.Constraints = layout.Exact(s)
	defer clip.UniformRRect(image.Rectangle{Max: s}, gtx.Dp(radius)).Push(gtx.Ops).Pop()
	if url != "" {
		if p := a.images.get(url); p.ready {
			widget.Image{Src: p.frame(gtx), Fit: widget.Cover, Position: layout.Center}.Layout(gtx)
			return layout.Dimensions{Size: s}
		}
	}
	if name != "" {
		paint.Fill(gtx.Ops, activeColor)
	}
	initials := []rune{}
	for _, word := range strings.Fields(name) {
		if initials = append(initials, []rune(word)[0]); len(initials) == 2 {
			break
		}
	}
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return a.label(gtx, 14, brightColor, font.Medium, 1, string(initials))
	})
	return layout.Dimensions{Size: s}
}

func clickable(gtx layout.Context, c *widget.Clickable, w layout.Widget) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		return w(gtx)
	})
}

func (a *App) button(gtx layout.Context, c *widget.Clickable, text string) layout.Dimensions {
	b := material.Button(a.theme, c, text)
	b.Background = accentColor
	return b.Layout(gtx)
}

func openURL(url string) {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return
	}
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}

func dot(gtx layout.Context, c color.NRGBA, size unit.Dp) layout.Dimensions {
	s := image.Pt(gtx.Dp(size), gtx.Dp(size))
	fill(gtx, c, s, s.X/2)
	return layout.Dimensions{Size: s}
}

func statusColor(s discord.Status) color.NRGBA {
	switch s {
	case discord.OnlineStatus:
		return rgb(0x23a55a)
	case discord.IdleStatus:
		return rgb(0xf0b232)
	case discord.DoNotDisturbStatus:
		return alertColor
	}
	return mutedColor
}

func (a *App) action(gtx layout.Context, c *widget.Clickable, text string) layout.Dimensions {
	color := mutedColor
	if c.Hovered() {
		color = brightColor
	}
	return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, color, font.Medium, 1, text) })
	})
}

func (a *App) row(gtx layout.Context, c *widget.Clickable, selected bool, w layout.Widget) layout.Dimensions {
	return a.paddedRow(gtx, c, selected, 6, w)
}

func (a *App) paddedRow(gtx layout.Context, c *widget.Clickable, selected bool, pad unit.Dp, w layout.Widget) layout.Dimensions {
	plate := a.plate
	a.plate = ""
	bg := color.NRGBA{}
	if c.Hovered() {
		bg = hoverColor
	}
	if selected {
		bg = activeColor
	}
	return layout.Inset{Left: 8, Right: 8, Top: 1, Bottom: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, bg, 4, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				record := op.Record(gtx.Ops)
				dims := layout.Inset{Top: pad, Bottom: pad, Left: 8, Right: 8}.Layout(gtx, w)
				call := record.Stop()
				if plate != "" {
					a.paintPlate(gtx, plate, dims.Size)
				}
				call.Add(gtx.Ops)
				return dims
			})
		})
	})
}

func (a *App) field(gtx layout.Context, editor material.EditorStyle) layout.Dimensions {
	editor.HintColor, editor.TextSize = mutedColor, 14
	return background(gtx, railColor, 6, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y, gtx.Dp(140))
		return layout.UniformInset(10).Layout(gtx, editor.Layout)
	})
}

func spOf(v float32) unit.Sp { return unit.Sp(v) }

func statusBadge(gtx layout.Context, status discord.Status, size int, hole color.NRGBA) {
	fill(gtx, statusColor(status), image.Pt(size, size), size/2)
	cut := func(x, y, w, h int) {
		defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
		fill(gtx, hole, image.Pt(w, h), min(w, h)/2)
	}
	switch status {
	case discord.IdleStatus:
		cut(-size/8, -size/8, size*3/4, size*3/4)
	case discord.DoNotDisturbStatus:
		cut(size/8, size*3/8, size*3/4, size/4)
	case discord.OnlineStatus:
	default:
		cut(size/4, size/4, size/2, size/2)
	}
}

func (a *App) presence(gtx layout.Context, url, name string, size unit.Dp, status discord.Status) layout.Dimensions {
	dims := a.avatar(gtx, url, name, size, size/2)
	presenceDot(gtx, dims.Size, status)
	return dims
}

func presenceDot(gtx layout.Context, avatar image.Point, status discord.Status) {
	outer, inner := gtx.Dp(16), gtx.Dp(10)
	offset := op.Offset(avatar.Sub(image.Pt(outer-gtx.Dp(3), outer-gtx.Dp(3)))).Push(gtx.Ops)
	fill(gtx, railColor, image.Pt(outer, outer), outer/2)
	center := op.Offset(image.Pt((outer-inner)/2, (outer-inner)/2)).Push(gtx.Ops)
	statusBadge(gtx, status, inner, railColor)
	center.Pop()
	offset.Pop()
}

func (a *App) twoLines(gtx layout.Context, top, bottom string, c color.NRGBA) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, c, font.Medium, 1, top) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Normal, 1, bottom)
		}),
	)
}

func (a *App) header(gtx layout.Context, w layout.Widget) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(48))
	gtx.Constraints = layout.Exact(size)
	line := op.Offset(image.Pt(0, size.Y-1)).Push(gtx.Ops)
	fill(gtx, dividerColor, image.Pt(size.X, 1), 0)
	line.Pop()
	layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		gtx.Constraints.Min.Y = 0
		return w(gtx)
	})
	return layout.Dimensions{Size: size}
}

func spDp(v int) unit.Dp { return unit.Dp(v) }

func (a *App) cover(gtx layout.Context, p *picture, size image.Point) {
	gtx.Constraints = layout.Exact(size)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	widget.Image{Src: p.frame(gtx), Fit: widget.Cover, Position: layout.Center}.Layout(gtx)
}
