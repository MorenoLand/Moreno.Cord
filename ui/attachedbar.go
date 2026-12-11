package ui

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func (a *App) focusedOption() (name, info string) {
	if !a.typedCommand() || len(a.command.Options) == 0 {
		return "", ""
	}
	text, at := a.composer.Text(), -1
	name, info = a.command.Options[0].Name, a.command.Options[0].Info
	for _, o := range a.command.Options {
		if i := strings.LastIndex(text, " "+o.Name+":"); i > at {
			at, name, info = i, o.Name, o.Info
		}
	}
	return name, info
}

func (a *App) attachedBar(gtx layout.Context) layout.Dimensions {
	option, info := a.focusedOption()
	reply := a.reply != nil && a.editing == 0 && a.threading == 0
	if option == "" && !reply {
		return layout.Dimensions{}
	}
	closer := a.part("attached/close")
	if closer.Clicked(gtx) {
		a.post(func() {
			if option != "" {
				a.command = nil
				a.composer.SetText("")
			} else {
				a.reply = nil
			}
			a.focus = true
		})
	}
	record := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 8, Bottom: 8, Left: 16, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		words := func(c font.Weight, muted bool, s string) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				color := textColor
				if muted {
					color = mutedColor
				}
				return a.label(gtx, 14, color, c, 1, s)
			})
		}
		var parts []layout.FlexChild
		if option != "" {
			parts = []layout.FlexChild{words(font.Bold, false, option), words(font.Normal, true, "  "+info)}
		} else {
			parts = []layout.FlexChild{words(font.Normal, true, "Replying to "), words(font.Bold, false, a.client.AuthorName(a.guild, a.reply.Author))}
		}
		parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
		}), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions {
				side := image.Pt(gtx.Dp(18), gtx.Dp(18))
				fill(gtx, mutedColor, side, side.X/2)
				defer op.Offset(image.Pt(gtx.Dp(2), gtx.Dp(2))).Push(gtx.Ops).Pop()
				glyph(gtx, "XSmallIcon", 14, sideColor)
				return layout.Dimensions{Size: side}
			})
		}))
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	})
	call := record.Stop()
	size, round := image.Pt(gtx.Constraints.Max.X, dims.Size.Y), gtx.Dp(8)
	area := clip.RRect{Rect: image.Rect(0, 0, size.X, size.Y+round), NW: round, NE: round}.Push(gtx.Ops)
	paint.ColorOp{Color: stackedColor}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	area.Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
