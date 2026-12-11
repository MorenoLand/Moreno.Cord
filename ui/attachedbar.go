package ui

import (
	"image"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/diamondburned/arikawa/v3/discord"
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
			if !reply || option != "" {
				return layout.Dimensions{}
			}
			ping := a.part("attached/ping")
			if ping.Clicked(gtx) {
				a.quiet = !a.quiet
				gtx.Execute(op.InvalidateCmd{})
			}
			color, state := linkColor, "@ ON"
			if a.quiet {
				color, state = mutedColor, "@ OFF"
			}
			return layout.Inset{Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, ping, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, color, font.Bold, 1, state) })
			})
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
	offer, chain := op.CallOp{}, a.replyChain()
	offered := 0
	if reply && option == "" && chain >= 3 && a.guild.IsValid() && a.client.Offline().HasPermissions(a.channel, discord.PermissionCreatePublicThreads) {
		offer, offered = a.threadOffer(gtx, chain)
	}
	size, round := image.Pt(gtx.Constraints.Max.X, dims.Size.Y+offered+1), gtx.Dp(8)
	area := clip.RRect{Rect: image.Rect(0, 0, size.X, size.Y+round), NW: round, NE: round}.Push(gtx.Ops)
	paint.ColorOp{Color: inputColor}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	area.Pop()
	call.Add(gtx.Ops)
	if offered > 0 {
		below := op.Offset(image.Pt(0, dims.Size.Y)).Push(gtx.Ops)
		fill(gtx, dividerColor, image.Pt(size.X, 1), 0)
		offer.Add(gtx.Ops)
		below.Pop()
	}
	defer op.Offset(image.Pt(0, size.Y-1)).Push(gtx.Ops).Pop()
	fill(gtx, dividerColor, image.Pt(size.X, 1), 0)
	return layout.Dimensions{Size: size}
}

func (a *App) replyChain() (count int) {
	for m := a.reply; m != nil && m.Reference != nil && count < 20; count++ {
		id := m.Reference.MessageID
		m = nil
		for _, o := range a.messages {
			if o.ID == id {
				m = o
				break
			}
		}
	}
	return count
}

func (a *App) threadOffer(gtx layout.Context, chain int) (op.CallOp, int) {
	create := a.part("attached/thread")
	if create.Clicked(gtx) {
		a.post(func() {
			if a.reply != nil {
				id := a.reply.ID
				a.cancelCompose()
				a.threading, a.focus = id, true
			}
		})
	}
	record := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 8, Bottom: 8, Left: 16, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 14, textColor, font.Normal, 1, "Want to make it easier to follow this chain of "+strconv.Itoa(chain)+" replies?")
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, create, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return a.label(gtx, 14, linkColor, font.Medium, 1, "Create Thread")
				})
			}),
		)
	})
	return record.Stop(), dims.Size.Y
}
