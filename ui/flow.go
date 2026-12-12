package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/rivo/uniseg"
)

type span struct {
	text, url, image  string
	icon              string
	block             bool
	lang              string
	font              font.Font
	color, bg         color.NRGBA
	underline, strike bool
	scale             float32
	above, below      int
	system            bool
	quote             bool
	bullet            bool
	level             int
	alt               string
}

type token struct {
	span
	space, newline bool
}

type piece struct {
	call  op.CallOp
	dims  layout.Dimensions
	x     int
	style span
}

const defaultEmoji = "⌚⌛⏩⏪⏫⏬⏰⏳◽◾☔☕♈♉♊♋♌♍♎♏♐♑♒♓♿⚓⚡⚪⚫⚽⚾⛄⛅⛎⛔⛪⛲⛳⛵⛺⛽✅✊✋✨❌❎❓❔❕❗➕➖➗➰➿⬛⬜⭐⭕"

func isEmoji(cluster string) bool {
	r := []rune(cluster)[0]
	return r >= 0x1F000 && r <= 0x1FAFF || strings.ContainsRune(cluster, 0xFE0F) || strings.ContainsRune(cluster, 0x20E3) || strings.ContainsRune(defaultEmoji, r)
}

func hasEmoji(s string) bool {
	for _, r := range s {
		if r >= 0x1F000 && r <= 0x1FAFF || r == 0xFE0F || r == 0x20E3 || r >= 0x2300 && strings.ContainsRune(defaultEmoji, r) {
			return true
		}
	}
	return false
}

func twemoji(cluster string) string {
	var points []string
	for _, r := range cluster {
		if r != 0xFE0F || strings.ContainsRune(cluster, 0x200D) {
			points = append(points, strconv.FormatInt(int64(r), 16))
		}
	}
	if hash := emojiArt()[strings.Join(points, "-")]; hash != "" {
		return "https://discord.com/assets/" + hash + ".svg"
	}
	return "https://cdn.jsdelivr.net/gh/jdecked/twemoji@latest/assets/72x72/" + strings.Join(points, "-") + ".png"
}

func tokenize(spans []span) []token {
	var out []token
	for _, s := range spans {
		if s.image != "" || s.icon != "" || s.block {
			out = append(out, token{span: s})
			continue
		}
		var word strings.Builder
		emit := func(space, newline bool) {
			t := token{span: s, space: space, newline: newline}
			t.text = word.String()
			word.Reset()
			if t.text != "" || space || newline {
				out = append(out, t)
			}
		}
		state := -1
		for rest := s.text; rest != ""; {
			var cluster string
			cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
			switch {
			case cluster == "\n" || cluster == "\r\n":
				emit(false, true)
			case cluster == " " || cluster == "\t":
				emit(true, false)
			case isEmoji(cluster):
				emit(false, false)
				t := token{span: s}
				t.image, t.alt = twemoji(cluster), cluster
				if t.url == "" && !s.system && unicodeName(cluster) != "" {
					t.url = emojiLink + "u:" + cluster
				}
				if s.system {
					t.image = systemEmoji + cluster
				}
				out = append(out, t)
			default:
				word.WriteString(cluster)
			}
		}
		emit(false, false)
	}
	return out
}

func (a *App) flow(gtx layout.Context, size unit.Sp, picture unit.Dp, maxLines int, spans []span, clicks map[int]*widget.Clickable, activate func(url string)) layout.Dimensions {
	for _, s := range spans {
		a.needFaces(s.text)
	}
	maxWidth, minWidth := gtx.Constraints.Max.X, gtx.Constraints.Min.X
	space := gtx.Sp(size) * 5 / 18
	var line []piece
	x, y, width, lines, baseline := 0, 0, 0, 0, 0
	mark := a.marking
	a.marking = nil
	pend, prevAbove, quoteTop := 0, 0, -1
	indent := gtx.Dp(16)
	limit := func(t token) int {
		switch {
		case t.quote:
			return maxWidth*9/10 - indent - gtx.Dp(8)
		case t.level > 0:
			if len(line) > 0 && line[0].style.bullet {
				return maxWidth - t.level*indent + line[0].dims.Size.X
			}
			return maxWidth - t.level*indent
		}
		return maxWidth
	}
	closeQuote := func() {
		if quoteTop >= 0 {
			defer op.Offset(image.Pt(0, quoteTop)).Push(gtx.Ops).Pop()
			fill(gtx, spoilerColor, image.Pt(gtx.Dp(4), y-quoteTop), gtx.Dp(2))
			y, quoteTop = y+gtx.Dp(4), -1
		}
	}
	var spaced []bool
	flush := func() {
		quoted := len(line) > 0 && line[0].style.quote
		if quoted {
			for i := range line {
				line[i].x += indent
			}
			if quoteTop < 0 {
				y += gtx.Dp(4)
				quoteTop = y
			}
		} else {
			closeQuote()
		}
		if len(line) > 0 && line[0].style.level > 0 {
			depth := line[0].style.level * indent
			if line[0].style.bullet {
				wide := line[0].dims.Size.X
				for i := 1; i < len(line); i++ {
					line[i].x += depth - wide
				}
				line[0].x = depth - wide - gtx.Dp(5)
			} else {
				for i := range line {
					line[i].x += depth
				}
			}
		}
		ascent, descent := 0, 0
		for _, p := range line {
			up := p.dims.Size.Y - p.dims.Baseline
			ascent, descent = max(ascent, up), max(descent, p.dims.Baseline)
		}
		if len(line) == 0 {
			ascent = gtx.Sp(size)
		}
		if mark != nil {
			a.marking = mark
			a.picks(gtx, size, line, spaced, y, ascent+descent, ascent)
			a.marking = nil
		}
		for i, p := range line {
			from, top := p.x, y+ascent-(p.dims.Size.Y-p.dims.Baseline)
			if i > 0 && line[i-1].style.bg == p.style.bg {
				from = line[i-1].x + line[i-1].dims.Size.X
			}
			rule := func(at int, c color.NRGBA, height int) {
				defer op.Offset(image.Pt(from, at)).Push(gtx.Ops).Pop()
				fill(gtx, c, image.Pt(p.x+p.dims.Size.X-from, height), 0)
			}
			switch {
			case p.style.bg == codeColor:
				if i == 0 || line[i-1].style.bg != codeColor {
					end := p.x + p.dims.Size.X
					for _, next := range line[i+1:] {
						if next.style.bg != codeColor {
							break
						}
						end = next.x + next.dims.Size.X
					}
					area := image.Rect(p.x-gtx.Dp(2), top-gtx.Dp(1), end+gtx.Dp(2), top+p.dims.Size.Y+gtx.Dp(1))
					shift := op.Offset(area.Min).Push(gtx.Ops)
					fill(gtx, codeColor, area.Size(), gtx.Dp(4))
					outline(gtx, image.Rectangle{Max: area.Size()}, gtx.Dp(4))
					shift.Pop()
				}
			case p.style.bg == mentionColor:
				if i == 0 || line[i-1].style.bg != mentionColor || line[i-1].style.url != p.style.url {
					end, up, down := p.x+p.dims.Size.X, 0, 0
					for j := i; j < len(line) && line[j].style.bg == mentionColor && line[j].style.url == p.style.url; j++ {
						end, up, down = line[j].x+line[j].dims.Size.X, max(up, line[j].dims.Size.Y-line[j].dims.Baseline), max(down, line[j].dims.Baseline)
					}
					area := image.Rect(p.x-gtx.Dp(2), y+ascent-up, end+gtx.Dp(2), y+ascent+down)
					shift := op.Offset(area.Min).Push(gtx.Ops)
					fill(gtx, mentionColor, area.Size(), gtx.Dp(3))
					shift.Pop()
				}
			case p.style.bg.A > 0:
				rule(top, p.style.bg, p.dims.Size.Y)
			}
			if p.style.underline || p.style.url != "" && p.style.color == linkColor && p.style.underline {
				rule(y+ascent+gtx.Dp(2), p.style.color, gtx.Dp(1))
			}
			if p.style.strike {
				rule(top+p.dims.Size.Y*55/100, p.style.color, gtx.Dp(1))
			}
			offset := op.Offset(image.Pt(p.x, y+ascent-(p.dims.Size.Y-p.dims.Baseline))).Push(gtx.Ops)
			p.call.Add(gtx.Ops)
			offset.Pop()
			width = max(width, p.x+p.dims.Size.X)
		}
		y, x, line, baseline, spaced = y+ascent+descent, 0, line[:0], descent, spaced[:0]
		lines++
	}
	for i, t := range tokenize(spans) {
		if maxLines > 0 && lines >= maxLines {
			break
		}
		if t.block {
			if len(line) > 0 {
				flush()
			}
			closeQuote()
			offset := op.Offset(image.Pt(0, y+gtx.Dp(6))).Push(gtx.Ops)
			local := gtx
			local.Constraints = layout.Constraints{Max: image.Pt(maxWidth, 1<<20)}
			dims := a.codeBlock(local, size, t.text, t.lang)
			offset.Pop()
			if mark != nil && mark.from.Y < y+dims.Size.Y && mark.to.Y > y {
				a.pickCode(gtx, size, t.text, y+gtx.Dp(6), dims, mark)
			}
			y, width = y+gtx.Dp(6)+dims.Size.Y, max(width, dims.Size.X)
			continue
		}
		if t.text != "" || t.image != "" || t.icon != "" {
			if len(line) == 0 && x == 0 {
				gap := pend
				if t.above > 0 && prevAbove == 0 {
					gap = max(gtx.Dp(unit.Dp(t.above)), pend)
					if lines == 0 && y == 0 {
						gap = min(gap, gtx.Dp(8))
					}
				}
				y += gap
			}
			pend = 0
		}
		prevAbove = t.above
		if t.newline || t.text != "" || t.image != "" || t.icon != "" {
			record := op.Record(gtx.Ops)
			local := gtx
			local.Constraints = layout.Constraints{Max: image.Pt(maxWidth, gtx.Constraints.Max.Y)}
			draw := func(gtx layout.Context) layout.Dimensions {
				if t.icon != "" {
					d := glyph(gtx, t.icon, unit.Dp(size), t.color)
					d.Baseline = d.Size.Y / 6
					return d
				}
				if t.image != "" {
					side, radius := picture, unit.Dp(0)
					if t.bg == mentionColor {
						side, radius = unit.Dp(size), unit.Dp(size)/4
					}
					d := a.avatar(gtx, t.image, "", side, radius)
					d.Baseline = d.Size.Y / 6
					return d
				}
				if t.text == "" {
					return layout.Dimensions{}
				}
				scaled := size
				if t.scale > 0 {
					scaled = unit.Sp(float32(size) * t.scale)
				}
				l := material.Label(a.theme, scaled, t.text)
				l.Color, l.Font = t.color, t.font
				l.LineHeight, l.LineHeightScale = scaled*11/8, 1
				if l.Font.Typeface == "" {
					l.Font.Typeface = a.theme.Face
				}
				if maxLines == 1 {
					l.MaxLines = 1
				}
				return l.Layout(gtx)
			}
			var dims layout.Dimensions
			if t.url != "" && clicks != nil {
				c := click(clicks, i)
				if c.Clicked(gtx) {
					activate(t.url)
				}
				dims = c.Layout(local, func(gtx layout.Context) layout.Dimensions {
					pointer.CursorPointer.Add(gtx.Ops)
					return draw(gtx)
				})
				if e, ok := parseEmoji(t.url); ok && c.Hovered() {
					a.emojiTip(local, e, dims.Size)
				}
			} else {
				dims = draw(local)
			}
			call := record.Stop()
			if maxLines != 1 && x > 0 && x+dims.Size.X > limit(t) {
				flush()
				if maxLines > 0 && lines >= maxLines {
					break
				}
			}
			if dims.Size.X > 0 {
				style := t.span
				style.text = t.text
				if t.image != "" {
					style.text = t.alt
				}
				if n := len(line); n > 0 {
					last := line[n-1].style
					for _, pill := range []bool{last.bg == mentionColor, style.bg == mentionColor} {
						if pill && (last.bg != style.bg || last.url != style.url) {
							x += gtx.Dp(2)
						}
					}
				}
				line, spaced = append(line, piece{call, dims, x, style}), append(spaced, false)
				x += dims.Size.X
			}
		}
		if t.space {
			x += space
			if len(spaced) > 0 {
				spaced[len(spaced)-1] = true
			}
		}
		if t.newline {
			flush()
			pend = gtx.Dp(unit.Dp(t.below))
			if mark != nil && mark.from.Y < y && mark.to.Y >= y {
				mark.out.WriteString("\n")
			}
		}
	}
	if len(line) > 0 {
		flush()
	}
	closeQuote()
	a.marking = mark
	return layout.Dimensions{Size: image.Pt(min(max(width, minWidth), maxWidth), y), Baseline: baseline}
}
