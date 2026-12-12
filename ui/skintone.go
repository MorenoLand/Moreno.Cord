package ui

import (
	_ "embed"
	"encoding/json"
	"image"
	"sync"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
)

//go:embed assets/emojitones.json
var toneData []byte

var emojiTones = sync.OnceValue(func() (out map[string][]string) {
	json.Unmarshal(toneData, &out)
	return out
})

const toneBase = "\U0001F44F"

type toneState struct {
	superReact, tonePop bool
	pickTone, pickSuper widget.Clickable
	toneItems           [6]widget.Clickable
}

func (a *App) toned(e string) string {
	if t := a.prefs.SkinTone; t >= 1 && t <= 5 {
		if v := emojiTones()[e]; len(v) == 5 {
			return v[t-1]
		}
	}
	return e
}

func toneChoice(i int) string {
	if v := emojiTones()[toneBase]; i >= 1 && i <= 5 && len(v) == 5 {
		return v[i-1]
	}
	return toneBase
}

func (a *App) superReaction(m *message, emoji discord.APIEmoji) {
	c, channel, id := a.client, m.ChannelID, m.ID
	a.message, a.reactor, a.superReact = nil, nil, false
	a.async(func() error { return c.SuperReact(channel, id, emoji) })
}

func (a *App) pickerExtras(gtx layout.Context) layout.Dimensions {
	for i := range a.toneItems {
		if a.toneItems[i].Clicked(gtx) {
			a.prefs.SkinTone, a.tonePop = i, false
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if a.pickTone.Clicked(gtx) {
		a.tonePop = !a.tonePop
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.pickSuper.Clicked(gtx) {
		a.superReact = !a.superReact
		gtx.Execute(op.InvalidateCmd{})
	}
	var parts []layout.FlexChild
	if a.reactor != nil {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			tip := "Enable Super Reactions"
			if a.superReact {
				tip = "Super Reactions enabled"
			}
			return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.glyphButton(gtx, &a.pickSuper, "SuperReactionIcon", tip, a.superReact) })
		}))
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(32), gtx.Dp(32))
			dims := clickable(gtx, &a.pickTone, func(gtx layout.Context) layout.Dimensions {
				if a.pickTone.Hovered() || a.tonePop {
					fill(gtx, rgb(0x2c2c31), size, gtx.Dp(6))
				}
				defer op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops).Pop()
				a.avatar(gtx, twemoji(toneChoice(a.prefs.SkinTone)), "", 24, 0)
				return layout.Dimensions{Size: size}
			})
			if a.tonePop {
				record := op.Record(gtx.Ops)
				local := gtx
				local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(48), gtx.Dp(400))}
				panel := framed(local, menuEdge, rgb(0x242429), func(gtx layout.Context) layout.Dimensions {
					var items []layout.FlexChild
					for i := range a.toneItems {
						items = append(items, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, &a.toneItems[i], func(gtx layout.Context) layout.Dimensions {
								cell := image.Pt(gtx.Dp(36), gtx.Dp(36))
								if a.toneItems[i].Hovered() || a.prefs.SkinTone == i {
									fill(gtx, rgb(0x36363b), cell, gtx.Dp(6))
								}
								defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops).Pop()
								a.avatar(gtx, twemoji(toneChoice(i)), "", 24, 0)
								return layout.Dimensions{Size: cell}
							})
						}))
					}
					return layout.UniformInset(4).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{Axis: layout.Vertical}.Layout(gtx, items...) })
				})
				call := record.Stop()
				deferred := op.Record(gtx.Ops)
				offset := op.Offset(image.Pt(size.X-panel.Size.X, size.Y+gtx.Dp(6))).Push(gtx.Ops)
				call.Add(gtx.Ops)
				offset.Pop()
				op.Defer(gtx.Ops, deferred.Stop())
			}
			return dims
		})
	}))
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
}
