package ui

import (
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type lengthLimit struct {
	tooLong                    int
	tooLongClose, tooLongSpare widget.Clickable
	tooLongUpload              widget.Clickable
	pasteTag                   bool
}

func textLength(s string) int { return len(utf16.Encode([]rune(s))) }

func (a *App) nitroFull() bool {
	me, err := a.client.Cabinet.Me()
	return err == nil && me.Nitro == discord.NitroFull
}

func (a *App) charLimit() int {
	if a.nitroFull() {
		return 4000
	}
	return 2000
}

func (a *App) overLimit(content string) bool {
	if n := textLength(content); n > a.charLimit() {
		a.tooLong = n
		return true
	}
	return false
}

func (a *App) attachText(text string) bool {
	if len(a.files) >= 10 {
		return false
	}
	a.files = append(a.files, client.File{Name: "message.txt", Reader: io.NopCloser(strings.NewReader(text))})
	return true
}

func (a *App) pasted(gtx layout.Context) {
	area := clip.Rect{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &a.pasteTag)
	area.Pop()
	for {
		e, ok := gtx.Event(transfer.TargetFilter{Target: &a.pasteTag, Type: "application/text"})
		if !ok {
			break
		}
		if e, ok := e.(transfer.DataEvent); ok {
			r := e.Open()
			data, err := io.ReadAll(r)
			r.Close()
			text := strings.ReplaceAll(string(data), "\r\n", "\n")
			if err != nil || textLength(text) > a.charLimit() && a.editing == 0 && a.threading == 0 && a.attachText(text) {
				continue
			}
			a.composer.Insert(text)
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

func (a *App) counted(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		dims := w(gtx)
		limit := a.charLimit()
		left := limit - textLength(a.composer.Text())
		if left > limit/10 {
			return dims
		}
		fg := textColor
		if left < 0 {
			fg = alertColor
		}
		record := op.Record(gtx.Ops)
		local := gtx
		local.Constraints.Min = image.Point{}
		size := a.label(local, 14, fg, font.SemiBold, 1, strconv.Itoa(left)).Size
		call := record.Stop()
		defer op.Offset(dims.Size.Sub(size).Sub(image.Pt(gtx.Dp(14), gtx.Dp(6)))).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		return dims
	}
}

func (a *App) tooLongDialog(gtx layout.Context) layout.Dimensions {
	size, nitro := gtx.Constraints.Max, a.nitroFull()
	closed := a.dialogShade.Clicked(gtx)
	closed = a.tooLongClose.Clicked(gtx) || closed
	closed = a.tooLongSpare.Clicked(gtx) || closed
	if a.tooLongUpload.Clicked(gtx) && a.attachText(a.resolveMentions(a.composer.Text())) {
		a.composer.SetText("")
		closed = true
	}
	if closed {
		a.tooLong, a.focus = 0, true
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.dialogShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 180}, size, 0)
		return layout.Dimensions{Size: size}
	})
	title, lines := "Your message is too long.", []string{"Please make your message of " + strconv.Itoa(a.tooLong) + " characters shorter. We've set the limit at 4000 characters to be courteous to others."}
	button, text := &a.tooLongSpare, "Okay"
	if !nitro {
		title, lines = "Your message is too long...", []string{"You’ve hit the 2000 character count limit.", "Speak your mind with 2x longer messages, send larger file uploads, and more with Discord Nitro!"}
		button, text = &a.tooLongUpload, "Upload as File"
	}
	gtx.Constraints = layout.Exact(size)
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		width := min(gtx.Dp(400), size.X)
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
		return a.dialogCard.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, sideColor, 12, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 18, brightColor, font.Bold, 2, title) }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return iconButton(gtx, &a.tooLongClose, iconClose, image.Pt(gtx.Dp(28), gtx.Dp(28)), 20, activeColor, false)
							}),
						)
					})}
					for _, line := range lines {
						parts = append(parts, layout.Rigid(layout.Spacer{Height: 10}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Normal, 5, line) }))
					}
					parts = append(parts, layout.Rigid(layout.Spacer{Height: 20}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						style := material.Button(a.theme, button, text)
						style.Background, style.Color, style.CornerRadius, style.TextSize = accentColor, brightColor, 8, 14
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return style.Layout(gtx)
					}))
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
				})
			})
		})
	})
}
