package ui

import (
	"image"
	"image/color"
	"io"
	"slices"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/rivo/uniseg"
	"golang.org/x/image/math/fixed"
)

type textPick struct {
	anchor, head     discord.MessageID
	anchorAt, headAt image.Point
	picking, picked  bool
	pickAt, pressAt  image.Point
	pickTick         time.Time
	rowWidth         int
	rowFull, rowLead map[discord.MessageID]int
	rowTop           map[discord.MessageID]int
	pickedText       map[discord.MessageID]string
	marking          *textMark
	headHeight       int
}

type textMark struct {
	from, to image.Point
	out      strings.Builder
}

func (a *App) clearPick() { a.picked, a.picking, a.pickedText = false, false, nil }

func (a *App) pickEvents(gtx layout.Context) {
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &a.pickAt, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			return
		}
		if e, ok := e.(pointer.Event); ok && !mobile() {
			a.pickPointer(e)
		}
	}
}

func (a *App) pickPointer(e pointer.Event) {
	at := e.Position.Round()
	switch {
	case e.Kind == pointer.Press && e.Buttons == pointer.ButtonPrimary:
		a.clearPick()
		if at.X < a.rowWidth {
			a.pickAt, a.pressAt = at, at
			a.anchor, a.anchorAt, a.picking = a.rowAt(at)
		}
	case e.Kind == pointer.Drag && a.picking:
		a.pickAt = at
		if d := at.Sub(a.pressAt); a.picked || d.X*d.X+d.Y*d.Y > 16 {
			a.picked = true
			a.head, a.headAt, _ = a.rowAt(at)
		}
	case e.Kind == pointer.Release || e.Kind == pointer.Cancel:
		a.picking = false
	}
}

func (a *App) rowAt(at image.Point) (discord.MessageID, image.Point, bool) {
	p := a.list.Position
	last := min(p.First+p.Count, len(a.messages)) - 1
	for i, top := p.First, -p.Offset; i <= last; i++ {
		id := a.messages[i].ID
		if bottom := top + a.rowFull[id]; at.Y < bottom || i == last {
			return id, at.Sub(image.Pt(0, top+a.rowLead[id]+a.rowTop[id])), true
		}
		top += a.rowFull[id]
	}
	return 0, at, false
}

func (a *App) pickScroll(gtx layout.Context, height int) {
	over := min(a.pickAt.Y, 0) + max(a.pickAt.Y-height, 0)
	if !a.picking || !a.picked || over == 0 || over > 0 && !a.list.Position.BeforeEnd {
		a.pickTick = gtx.Now
		return
	}
	speed := min(200+10*max(over, -over), gtx.Dp(3000))
	if over < 0 {
		speed = -speed
	}
	if delta := int(float64(speed) * min(gtx.Now.Sub(a.pickTick).Seconds(), 0.05)); delta != 0 {
		a.list.Position.BeforeEnd = true
		a.list.Position.Offset += delta
		a.pickTick = gtx.Now
	}
	gtx.Execute(op.InvalidateCmd{})
}

func (a *App) pickFollow(gtx layout.Context) {
	if !a.picking || !a.picked {
		return
	}
	if id, at, ok := a.rowAt(a.pickAt); ok && (id != a.head || at != a.headAt) {
		a.head, a.headAt = id, at
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (a *App) pickName(gtx layout.Context, m *message, name string, size image.Point, mark *textMark) {
	if mark == nil || mark.from.Y >= size.Y || mark.from.Y >= 0 && mark.from.X >= size.X || mark.to.Y < 0 || mark.to.Y < size.Y && mark.to.X <= 0 {
		return
	}
	fill(gtx, color.NRGBA{R: 88, G: 101, B: 242, A: 110}, size, 0)
	if a.pickedText != nil {
		a.pickedText[m.ID] += name + "\n"
	}
}

func (a *App) markFor(id discord.MessageID, origin image.Point) *textMark {
	if !a.picked {
		return nil
	}
	first, last := a.index(a.anchor), a.index(a.head)
	from, to := a.anchorAt, a.headAt
	if first > last || first == last && (to.Y < from.Y-8 || to.Y <= from.Y+8 && to.X < from.X) {
		first, last, from, to = last, first, to, from
	}
	i := a.index(id)
	if first < 0 || i < first || i > last {
		return nil
	}
	mark := &textMark{from: image.Pt(0, -1<<20), to: image.Pt(0, 1<<20)}
	if i == first {
		mark.from = from.Sub(origin)
	}
	if i == last {
		mark.to = to.Sub(origin)
	}
	return mark
}

func (a *App) picks(gtx layout.Context, size unit.Sp, line []piece, spaced []bool, y, height, ascent int) {
	mark := a.marking
	offset := func(p piece, content string, at image.Point) int {
		switch {
		case at.Y < y:
			return 0
		case at.Y >= y+height:
			return len(content)
		case at.X <= p.x:
			return 0
		case at.X >= p.x+p.dims.Size.X:
			return len(content)
		}
		if p.style.image != "" {
			if at.X < p.x+p.dims.Size.X/2 {
				return 0
			}
			return len(content)
		}
		face := p.style.font
		if face.Typeface == "" {
			face.Typeface = a.theme.Face
		}
		if p.style.scale > 0 {
			size = unit.Sp(float32(size) * p.style.scale)
		}
		width := func(s string) (w fixed.Int26_6) {
			a.theme.Shaper.LayoutString(text.Parameters{Font: face, PxPerEm: fixed.I(gtx.Sp(size)), MaxWidth: 1 << 20}, s)
			for g, ok := a.theme.Shaper.NextGlyph(); ok; g, ok = a.theme.Shaper.NextGlyph() {
				w += g.Advance
			}
			return w
		}
		done, before, state := 0, fixed.Int26_6(0), -1
		for rest := content; rest != ""; {
			var cluster string
			cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
			after := width(content[:done+len(cluster)])
			if fixed.I(at.X-p.x) < (before+after)/2 {
				break
			}
			done, before = done+len(cluster), after
		}
		return done
	}
	for i, p := range line {
		content := p.style.text
		start, end := offset(p, content, mark.from), offset(p, content, mark.to)
		if start >= end {
			continue
		}
		left, right := 0, p.dims.Size.X
		if p.style.image == "" {
			part := func(n int) int {
				if n == len(content) {
					return p.dims.Size.X
				}
				return offsetWidth(a, gtx, size, p, content[:n])
			}
			left, right = part(start), part(end)
		}
		if spaced[i] && end == len(content) && i+1 < len(line) && offset(line[i+1], line[i+1].style.text, mark.to) > 0 {
			right = line[i+1].x - p.x
		}
		shift := op.Offset(image.Pt(p.x+left, y)).Push(gtx.Ops)
		fill(gtx, color.NRGBA{R: 88, G: 101, B: 242, A: 110}, image.Pt(right-left, height), 0)
		shift.Pop()
		mark.out.WriteString(content[start:end])
		if spaced[i] && end == len(content) {
			mark.out.WriteString(" ")
		}
	}
}

func offsetWidth(a *App, gtx layout.Context, size unit.Sp, p piece, s string) int {
	if s == "" {
		return 0
	}
	face := p.style.font
	if face.Typeface == "" {
		face.Typeface = a.theme.Face
	}
	var w fixed.Int26_6
	a.theme.Shaper.LayoutString(text.Parameters{Font: face, PxPerEm: fixed.I(gtx.Sp(size)), MaxWidth: 1 << 20}, s)
	for g, ok := a.theme.Shaper.NextGlyph(); ok; g, ok = a.theme.Shaper.NextGlyph() {
		w += g.Advance
	}
	return w.Round()
}

func (a *App) pickedString(gtx layout.Context) string {
	first, last := a.index(a.anchor), a.index(a.head)
	if first < 0 || last < 0 {
		return ""
	}
	a.pickedText = map[discord.MessageID]string{}
	defer func() { a.pickedText = nil }()
	gtx = gtx.Disabled()
	gtx.Constraints = layout.Constraints{Max: image.Pt(a.rowWidth, 1e6)}
	for i := min(first, last); i <= max(first, last); i++ {
		record := op.Record(gtx.Ops)
		a.messageContent(gtx, i)
		record.Stop()
	}
	var ids []discord.MessageID
	for id, s := range a.pickedText {
		if s != "" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strings.TrimRight(a.pickedText[id], " \n")
	}
	return strings.Join(parts, "\n")
}

func (a *App) copyPick(gtx layout.Context) {
	for a.picked && a.composer.SelectedText() == "" {
		e, ok := gtx.Event(key.Filter{Name: "C", Required: key.ModShortcut})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			if s := a.pickedString(gtx); s != "" {
				gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s))})
			}
		}
	}
}

func (a *App) pickCode(gtx layout.Context, size unit.Sp, code string, top int, dims layout.Dimensions, mark *textMark) {
	code = strings.ReplaceAll(code, "\t", "    ")
	pad, face := gtx.Dp(9), unit.Sp(float32(size)*7/8)
	lines := strings.Split(a.wrapCode(gtx, face, code, dims.Size.X-2*pad), "\n")
	line := (dims.Size.Y - 2*pad) / max(len(lines), 1)
	var charWidth fixed.Int26_6
	a.theme.Shaper.LayoutString(text.Parameters{Font: font.Font{Typeface: "Go Mono"}, PxPerEm: fixed.I(gtx.Sp(face)), MaxWidth: 1 << 20}, "0")
	for g, ok := a.theme.Shaper.NextGlyph(); ok; g, ok = a.theme.Shaper.NextGlyph() {
		charWidth += g.Advance
	}
	column := func(at image.Point, y int, length int) int {
		switch {
		case at.Y < y:
			return 0
		case at.Y >= y+line:
			return length
		}
		return min(max(int((fixed.I(at.X-pad)+charWidth/2)/max(charWidth, 1)), 0), length)
	}
	cursor := 0
	for i, content := range lines {
		y, runes := top+pad+i*line, []rune(content)
		cursor += len(content)
		hard := cursor < len(code) && code[cursor] == '\n'
		if hard {
			cursor++
		}
		if mark.from.Y >= y+line || mark.to.Y < y {
			continue
		}
		start, end := column(mark.from, y, len(runes)), column(mark.to, y, len(runes))
		if start < end {
			shift := op.Offset(image.Pt(pad+int((charWidth*fixed.Int26_6(start)).Round()), y)).Push(gtx.Ops)
			fill(gtx, color.NRGBA{R: 88, G: 101, B: 242, A: 110}, image.Pt(int((charWidth*fixed.Int26_6(end-start)).Round()), line), 0)
			shift.Pop()
			mark.out.WriteString(string(runes[start:end]))
		}
		if hard && i < len(lines)-1 && mark.to.Y >= y+line {
			mark.out.WriteString("\n")
		}
	}
	mark.out.WriteString("\n")
}
