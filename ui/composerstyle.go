package ui

import (
	"image"
	"image/color"
	"regexp"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	styleBold = 1 << iota
	styleItalic
	styleUnder
	styleStrike
	styleSkip
)

var styleRules = []struct {
	match *regexp.Regexp
	mark  int
	style byte
}{
	{codeMarks, 1, styleSkip},
	{regexp.MustCompile(`\*\*([^\n]+?\*?)\*\*`), 2, styleBold},
	{regexp.MustCompile(`__([^\n]+?)__`), 2, styleUnder},
	{regexp.MustCompile(`~~([^\n]+?)~~`), 2, styleStrike},
	{regexp.MustCompile(`\*([^*\n]+?)\*`), 1, styleItalic},
	{regexp.MustCompile(`\b_([^_\n]+?)_\b`), 1, styleItalic},
}

func styleFlags(text string) []byte {
	flags, rest := make([]byte, len(text)), []byte(text)
	for _, rule := range styleRules {
		for _, m := range rule.match.FindAllIndex(rest, -1) {
			for i := m[0] + rule.mark; i < m[1]-rule.mark; i++ {
				flags[i] |= rule.style
			}
			for i := range rule.mark {
				rest[m[0]+i], rest[m[1]-1-i] = 1, 1
			}
		}
	}
	for i, b := range rest {
		if b == 1 {
			flags[i] |= styleSkip
		}
	}
	return flags
}

func (a *App) composerStyles(gtx layout.Context, editor material.EditorStyle, text string) {
	flags := styleFlags(text)
	if a.typedCommand() {
		for i := range min(len(a.command.Name)+1, len(flags)) {
			flags[i] |= styleBold
		}
	}
	from, to := editor.Editor.Selection()
	from, to = min(from, to), max(from, to)
	caret := editor.Editor.CaretCoords()
	var found []widget.Region
	for start := 0; start < len(text); {
		style, end := flags[start], start
		space := func(i int) bool { r, _ := utf8.DecodeRuneInString(text[i:]); return unicode.IsSpace(r) }
		for end < len(text) && flags[end] == style && !space(end) {
			_, n := utf8.DecodeRuneInString(text[end:])
			end += n
		}
		if end == start {
			_, n := utf8.DecodeRuneInString(text[start:])
			start += n
			continue
		}
		word, first := text[start:end], utf8.RuneCountInString(text[:start])
		start = end
		if style == 0 || style&styleSkip != 0 || hasEmoji(word) {
			continue
		}
		last := first + utf8.RuneCountInString(word)
		found = editor.Editor.Regions(first, last, found[:0])
		if len(found) != 1 {
			continue
		}
		r, base := found[0].Bounds, found[0].Bounds.Max.Y-found[0].Baseline
		if style&(styleBold|styleItalic) != 0 {
			record := op.Record(gtx.Ops)
			paint.ColorOp{Color: textColor}.Add(gtx.Ops)
			ink := record.Stop()
			local := gtx
			local.Constraints.Min, local.Constraints.Max = image.Point{}, image.Pt(1<<14, 1<<14)
			record = op.Record(gtx.Ops)
			dims := widget.Label{MaxLines: 1}.Layout(local, a.theme.Shaper, editor.Font, editor.TextSize, word, ink)
			glyphs := record.Stop()
			if style&styleItalic != 0 {
				a.boxAt(gtx, r, inputColor)
				if from < last && to > first {
					shade := accentColor
					shade.A = 0x60
					a.boxAt(gtx, r, shade)
				}
			}
			offset := op.Offset(image.Pt(r.Min.X, base-(dims.Size.Y-dims.Baseline))).Push(gtx.Ops)
			if style&styleItalic != 0 {
				lean := op.Affine(f32.AffineId().Shear(f32.Pt(0, float32(dims.Size.Y-dims.Baseline)), -0.21, 0)).Push(gtx.Ops)
				glyphs.Add(gtx.Ops)
				if style&styleBold != 0 {
					boldShift(gtx, glyphs)
				}
				lean.Pop()
			} else {
				boldShift(gtx, glyphs)
			}
			offset.Pop()
			if style&styleItalic != 0 && gtx.Focused(editor.Editor) && int(caret.X) >= r.Min.X && int(caret.X) <= r.Max.X && int(caret.Y) == base {
				a.boxAt(gtx, image.Rect(int(caret.X), r.Min.Y, int(caret.X)+max(gtx.Dp(1), 1), r.Max.Y), textColor)
			}
		}
		if style&styleUnder != 0 {
			a.boxAt(gtx, image.Rect(r.Min.X, base+gtx.Dp(2), r.Max.X, base+gtx.Dp(3)), textColor)
		}
		if style&styleStrike != 0 {
			middle := base - gtx.Sp(editor.TextSize)*3/10
			a.boxAt(gtx, image.Rect(r.Min.X, middle, r.Max.X, middle+gtx.Dp(1)), textColor)
		}
	}
}

func boldShift(gtx layout.Context, glyphs op.CallOp) {
	defer op.Affine(f32.AffineId().Offset(f32.Pt(0.6*gtx.Metric.PxPerDp, 0))).Push(gtx.Ops).Pop()
	glyphs.Add(gtx.Ops)
}

func (a *App) boxAt(gtx layout.Context, r image.Rectangle, c color.NRGBA) {
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	fill(gtx, c, r.Size(), 0)
}
