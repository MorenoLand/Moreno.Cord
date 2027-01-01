package ui

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func readable(c int) color.NRGBA {
	v := rgb(uint32(c))
	if light := (299*int(v.R) + 587*int(v.G) + 114*int(v.B)) / 1000; light < 100 {
		lift := float32(100-light) / float32(255-light)
		mix := func(x uint8) uint8 { return x + uint8(float32(255-x)*lift) }
		v.R, v.G, v.B = mix(v.R), mix(v.G), mix(v.B)
	}
	return v
}

func tint(c color.NRGBA, amount int) color.NRGBA {
	mix := func(x uint8) uint8 {
		if amount < 0 {
			return uint8(int(x) * (100 + amount) / 100)
		}
		return uint8(int(x) + (255-int(x))*amount/100)
	}
	return color.NRGBA{R: mix(c.R), G: mix(c.G), B: mix(c.B), A: c.A}
}

func gradient(gtx layout.Context, colors []color.NRGBA, length int, down bool, text func(op.CallOp) layout.Dimensions) layout.Dimensions {
	var dims layout.Dimensions
	at := func(v int) f32.Point {
		if down {
			return f32.Pt(0, float32(v))
		}
		return f32.Pt(float32(v), 0)
	}
	for i := range len(colors) - 1 {
		from, to := length*i/(len(colors)-1), length*(i+1)/(len(colors)-1)
		record := op.Record(gtx.Ops)
		paint.LinearGradientOp{Stop1: at(from), Color1: colors[i], Stop2: at(to), Color2: colors[i+1]}.Add(gtx.Ops)
		fillOp := record.Stop()
		end := to
		if i == len(colors)-2 {
			end = 1 << 14
		}
		bounds := image.Rect(from, -gtx.Dp(8), end, 1<<12)
		if down {
			bounds = image.Rect(-gtx.Dp(8), from-gtx.Dp(8)*min(1, max(0, 1-i)), 1<<14, end)
		}
		area := clip.Rect(bounds).Push(gtx.Ops)
		dims = text(fillOp)
		area.Pop()
	}
	return dims
}

func (a *App) styledName(gtx layout.Context, s *client.NameStyle, face font.Typeface, weight font.Weight, size unit.Sp, name string) layout.Dimensions {
	colors := make([]color.NRGBA, 0, len(s.Colors))
	for _, c := range s.Colors {
		colors = append(colors, readable(c))
	}
	base := colors[0]
	draw := func(material op.CallOp) layout.Dimensions {
		return widget.Label{MaxLines: 1}.Layout(gtx, a.theme.Shaper, font.Font{Typeface: face, Weight: weight}, size, name, material)
	}
	solid := func(c color.NRGBA, x, y int) layout.Dimensions {
		record := op.Record(gtx.Ops)
		paint.ColorOp{Color: c}.Add(gtx.Ops)
		material := record.Stop()
		defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
		return draw(material)
	}
	around := func(c color.NRGBA, spread int) {
		for _, p := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, 1}, {-1, 1}, {1, -1}} {
			solid(c, p.X*spread, p.Y*spread)
		}
	}
	record := op.Record(gtx.Ops)
	measured := draw(op.CallOp{})
	record.Stop()
	switch s.Effect {
	case 3:
		glow := base
		glow.A = 70
		around(glow, gtx.Dp(2))
		around(base, 1)
		return solid(tint(base, 75), 0, 0)
	case 4:
		around(tint(base, -75), max(gtx.Sp(size)/14, 1))
		return gradient(gtx, []color.NRGBA{brightColor, tint(base, 60), tint(base, 30), base}, measured.Size.Y, true, draw)
	case 5:
		solid(base, 0, gtx.Dp(2))
		around(tint(base, -70), 1)
		return solid(brightColor, 0, 0)
	case 6:
		glow := base
		glow.A = 60
		around(glow, gtx.Dp(2))
		return solid(base, 0, 0)
	}
	if len(colors) == 1 {
		return solid(base, 0, 0)
	}
	return gradient(gtx, colors, measured.Size.X, false, draw)
}

func (a *App) userName(gtx layout.Context, id discord.UserID, name string, size unit.Sp, fallback color.NRGBA, tag, colored bool) layout.Dimensions {
	return a.memberName(gtx, id, name, size, fallback, tag, tag, colored)
}

func dark(c int) bool { return readable(c) != rgb(uint32(c)) }

func (a *App) memberName(gtx layout.Context, id discord.UserID, name string, size unit.Sp, fallback color.NRGBA, roles, tag, colored bool) layout.Dimensions {
	look := a.client.Look(id)
	face, weight := a.theme.Face, font.Medium
	s := look.Style
	if s != nil {
		if styled := a.nameFace(s.Font); styled != "" {
			face, weight = styled, font.Normal
		}
	}
	var role client.RoleLook
	if roles && a.guild.IsValid() {
		if role = a.client.RoleLook(a.guild, id); role.Color != 0 {
			fallback = rgb(role.Color)
			merged := client.NameStyle{Colors: role.Colors}
			if s != nil && len(role.Colors) < 2 {
				merged.Effect = s.Effect
			}
			s = &merged
			colored = colored && (merged.Effect > 2 || len(merged.Colors) > 1)
		} else if s != nil && len(s.Colors) > 0 && dark(s.Colors[0]) {
			colored = false
		}
	}
	underline := a.underline
	a.underline = nil
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if tag && look.Tag != "" {
				gtx.Constraints.Max.X = max(gtx.Constraints.Max.X-gtx.Dp(64), 0)
			}
			gtx.Constraints.Min = image.Point{}
			var dims layout.Dimensions
			if colored && s != nil && len(s.Colors) > 0 && !hasEmoji(name) {
				dims = a.styledName(gtx, s, face, weight, size, name)
			} else {
				dims = a.flow(gtx, size, unit.Dp(float32(size)*1.25), 1, []span{{text: name, color: fallback, font: font.Font{Typeface: face, Weight: weight}}}, nil, nil)
			}
			if underline != nil {
				defer op.Offset(image.Pt(0, dims.Size.Y-gtx.Dp(2))).Push(gtx.Ops).Pop()
				fill(gtx, *underline, image.Pt(dims.Size.X, max(gtx.Dp(1), 1)), 0)
			}
			return dims
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !tag || look.Tag == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.guildTag(gtx, look.Guild, look.Badge, look.Tag) })
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if role.Icon == "" && role.Emoji == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: 5}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				if role.Icon != "" {
					return a.roleIcon(gtx, role.Icon)
				}
				return a.label(gtx, 13, textColor, font.Normal, 1, role.Emoji)
			})
		}),
	)
}

func (a *App) tag(gtx layout.Context, badge, text string) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	return background(gtx, color.NRGBA{R: 150, G: 150, B: 157, A: 51}, 4, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 4, Right: 4, Top: 1, Bottom: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if badge == "" {
						return layout.Dimensions{}
					}
					return layout.Inset{Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, badge, "", 12, 0) })
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 11, textColor, font.Bold, 1, text) }),
			)
		})
	})
}

func (a *App) face(gtx layout.Context, id discord.UserID, url, name string, size unit.Dp, status discord.Status) layout.Dimensions {
	var dims layout.Dimensions
	if status == "" {
		dims = a.avatar(gtx, url, name, size, size/2)
	} else {
		dims = a.avatar(gtx, url, name, size, size/2)
	}
	if decoration := a.client.Look(id).Decoration; decoration != "" {
		outer := size * 12 / 10
		shift := (gtx.Dp(outer) - gtx.Dp(size)) / 2
		offset := op.Offset(image.Pt(-shift, -shift)).Push(gtx.Ops)
		a.avatar(gtx, decoration, "", outer, 0)
		offset.Pop()
	}
	switch {
	case status == "":
	case status == discord.OnlineStatus && a.client.Activity(0, id).Mobile:
		phoneStatus(gtx, dims.Size)
	default:
		presenceDot(gtx, dims.Size, status)
	}
	return dims
}

func (a *App) nameplate(gtx layout.Context, id discord.UserID, w layout.Widget) layout.Dimensions {
	a.plate = a.client.Look(id).Nameplate
	dims := w(gtx)
	a.plate = ""
	return dims
}

func (a *App) paintPlate(gtx layout.Context, url string, size image.Point) {
	p := a.images.get(url)
	if !p.ready {
		return
	}
	defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(4)).Push(gtx.Ops).Pop()
	width := size.Y * 16 / 3
	defer op.Offset(image.Pt(size.X-width, 0)).Push(gtx.Ops).Pop()
	a.cover(gtx, p, image.Pt(width, size.Y))
}

func (a *App) appBadge(gtx layout.Context, bot bool) layout.Dimensions {
	if !bot {
		return layout.Dimensions{}
	}
	gtx.Constraints.Min = image.Point{}
	return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, accentColor, 4, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 10, brightColor, font.SemiBold, 1, "APP")
			})
		})
	})
}

func (a *App) opBadge(gtx layout.Context, author discord.UserID) layout.Dimensions {
	if a.client.ForumOf(a.channel) == 0 {
		return layout.Dimensions{}
	}
	if ch, err := a.client.Cabinet.Channel(a.channel); err != nil || ch.OwnerID != author {
		return layout.Dimensions{}
	}
	gtx.Constraints.Min = image.Point{}
	return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, opColor, 4, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 10, accentColor, font.Bold, 1, "OP")
			})
		})
	})
}

func phoneStatus(gtx layout.Context, avatar image.Point) {
	box := func(x, y, w, h, radius unit.Dp, c color.NRGBA) {
		defer op.Offset(avatar.Add(image.Pt(gtx.Dp(x), gtx.Dp(y)))).Push(gtx.Ops).Pop()
		fill(gtx, c, image.Pt(gtx.Dp(w), gtx.Dp(h)), gtx.Dp(radius))
	}
	box(-13, -18, 16, 21, 5, railColor)
	box(-10, -15, 10, 15, 2, statusColor(discord.OnlineStatus))
	box(-8, -13, 6, 8, 0, railColor)
	box(-6, -3, 2, 2, 1, railColor)
}
