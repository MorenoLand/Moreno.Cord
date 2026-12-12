package ui

import (
	"image"
	"slices"
	"strings"
	"sync"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const emojiLink = "emoji:"

type emojiInfo struct {
	id, name, glyph string
	animated        bool
	at              image.Point
}

type emojiPopout struct{ emojiPop *emojiInfo }

func parseEmoji(url string) (emojiInfo, bool) {
	rest, ok := strings.CutPrefix(url, emojiLink)
	if !ok {
		return emojiInfo{}, false
	}
	if glyph, ok := strings.CutPrefix(rest, "u:"); ok {
		name := unicodeName(glyph)
		return emojiInfo{glyph: glyph, name: name}, name != ""
	}
	parts := strings.SplitN(rest, ":", 3)
	if len(parts) < 3 {
		return emojiInfo{}, false
	}
	return emojiInfo{id: parts[0], name: parts[1], animated: parts[2] == "a"}, true
}

func emojiPicture(e emojiInfo) string {
	if e.glyph != "" {
		return twemoji(e.glyph)
	}
	ext := ".png"
	if e.animated {
		ext = ".gif"
	}
	return "https://cdn.discordapp.com/emojis/" + e.id + ext + "?size=96"
}

func (a *App) emojiTip(gtx layout.Context, e emojiInfo, size image.Point) {
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(260), gtx.Dp(120))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, rgb(0x242429), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 12, Right: 16, Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, emojiPicture(e), "", 48, 0) }),
				layout.Rigid(layout.Spacer{Width: 12}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, brightColor, font.SemiBold, 1, ":"+e.name+":")
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 13, mutedColor, font.Normal, 1, "Click to learn more")
						}),
					)
				}),
			)
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(a.tipPlace(gtx, dims.Size, size, true)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}

func (a *App) emojiSource(id string) (client.Guild, bool) {
	for _, f := range a.folders {
		for _, g := range f.Guilds {
			emojis, _ := a.client.Cabinet.Emojis(g.ID)
			if slices.ContainsFunc(emojis, func(e discord.Emoji) bool { return e.ID.String() == id }) {
				return g, true
			}
		}
	}
	return client.Guild{}, false
}

func (a *App) emojiPopView(gtx layout.Context) layout.Dimensions {
	e := a.emojiPop
	if e == nil {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box := a.part("emojipop/shade"), a.part("emojipop/box")
	box.Clicked(gtx)
	if shade.Clicked(gtx) {
		a.emojiPop = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	if e.glyph != "" {
		return a.unicodePopView(gtx, e, size, box)
	}
	nitro := false
	if me, err := a.client.Cabinet.Me(); err == nil {
		nitro = me.Nitro != discord.NoUserNitro
	}
	source, joined := a.emojiSource(e.id)
	current := joined && source.ID == a.guild
	var description string
	switch {
	case nitro && joined && current:
		description = "This emoji is from this server. You can use it everywhere."
	case nitro && joined:
		description = "This emoji is from one of your servers. Type its name in the chat bar to use it."
	case nitro:
		description = "This emoji is from a server that is either invite-only or unavailable."
	case joined && current:
		description = "This emoji is from this server. Get Nitro to use it everywhere."
	case joined:
		description = "This emoji is from one of your servers. Get Nitro to use it everywhere."
	default:
		description = "This emoji is from a server that is either invite-only or unavailable."
	}
	card := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Dp(340), size.X-gtx.Dp(16))
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			record := op.Record(gtx.Ops)
			dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return background(gtx, rgb(0x2b2b30), 0, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, emojiPicture(*e), "", 48, 0) }),
								layout.Rigid(layout.Spacer{Width: 12}.Layout),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 15, brightColor, font.SemiBold, 1, ":"+e.name+":")
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 13, mutedColor, font.Normal, 4, description)
										}),
									)
								}),
							)
						})
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !joined {
						return layout.Dimensions{}
					}
					return layout.Inset{Left: 16, Right: 16, Top: 12, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 13, mutedColor, font.Medium, 1, "This emoji is from")
							}),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, source.Icon, source.Name, 32, 8) }),
									layout.Rigid(layout.Spacer{Width: 12}.Layout),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 15, brightColor, font.SemiBold, 1, source.Name)
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												if g, err := a.client.Cabinet.Guild(source.ID); err == nil && !slices.Contains(g.Features, "DISCOVERABLE") {
													return a.label(gtx, 13, mutedColor, font.Normal, 1, "Invite-only server")
												}
												return layout.Dimensions{}
											}),
										)
									}),
								)
							}),
						)
					})
				}),
			)
			call := record.Stop()
			fill(gtx, chatColor, dims.Size, gtx.Dp(8))
			defer clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(8)).Push(gtx.Ops).Pop()
			call.Add(gtx.Ops)
			outline(gtx, image.Rectangle{Max: dims.Size}, gtx.Dp(8))
			return dims
		})
	}
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: size}
	dims := card(local)
	call := record.Stop()
	at := image.Pt(e.at.X+gtx.Dp(24), max(min(e.at.Y-dims.Size.Y/2, size.Y-dims.Size.Y-gtx.Dp(8)), gtx.Dp(8)))
	if at.X+dims.Size.X > size.X-gtx.Dp(8) {
		at.X = max(e.at.X-gtx.Dp(24)-dims.Size.X, gtx.Dp(8))
	}
	defer op.Offset(at).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

var unicodeNames = sync.OnceValue(func() map[string]string {
	_, names := emojiTable()
	out := map[string]string{}
	for name, glyph := range names {
		for _, key := range []string{glyph, strings.ReplaceAll(glyph, "\ufe0f", "")} {
			if old, ok := out[key]; !ok || len(name) < len(old) || len(name) == len(old) && name < old {
				out[key] = name
			}
		}
	}
	return out
})

func unicodeName(glyph string) string {
	names := unicodeNames()
	if name, ok := names[glyph]; ok {
		return name
	}
	return names[strings.ReplaceAll(glyph, "\ufe0f", "")]
}

func (a *App) unicodePopView(gtx layout.Context, e *emojiInfo, size image.Point, box *widget.Clickable) layout.Dimensions {
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(min(gtx.Dp(340), size.X-gtx.Dp(16)), size.Y)}
	local.Constraints.Min.X = local.Constraints.Max.X
	dims := box.Layout(local, func(gtx layout.Context) layout.Dimensions {
		return framed(gtx, menuEdge, rgb(0x2b2b30), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, emojiPicture(*e), "", 48, 0) }),
					layout.Rigid(layout.Spacer{Width: 12}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 15, brightColor, font.SemiBold, 1, ":"+e.name+":")
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 13, mutedColor, font.Normal, 4, "A default emoji. You can use this emoji everywhere on Discord.")
							}),
						)
					}),
				)
			})
		})
	})
	call := record.Stop()
	at := image.Pt(e.at.X+gtx.Dp(24), max(min(e.at.Y-dims.Size.Y/2, size.Y-dims.Size.Y-gtx.Dp(8)), gtx.Dp(8)))
	if at.X+dims.Size.X > size.X-gtx.Dp(8) {
		at.X = max(e.at.X-gtx.Dp(24)-dims.Size.X, gtx.Dp(8))
	}
	defer op.Offset(at).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
