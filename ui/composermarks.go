package ui

import (
	"image"
	"image/color"
	"regexp"
	"strings"
	"unicode/utf8"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/rivo/uniseg"
)

var (
	codeMarks = regexp.MustCompile("`[^`\n]+`")
	styleMark = regexp.MustCompile("\\*{1,3}|__|~~|\\|\\||`")
)

func (a *App) composerText(gtx layout.Context, editor material.EditorStyle) layout.Dimensions {
	pad, text := gtx.Dp(3), editor.Editor.Text()
	gutter, lead, tail, quoted, plain := 0, 0, 0, false, false
	rows := strings.Split(text, "\n")
	for i, row := range rows {
		if strings.HasPrefix(row, "> ") {
			quoted, gutter = true, gtx.Dp(14)
			if i == 0 {
				lead = gtx.Dp(4)
			}
			if i == len(rows)-1 {
				tail = gtx.Dp(4)
			}
		} else if row != "" {
			plain = true
		}
	}
	if quoted && !plain {
		editor.Color = rgb(0xabacb2)
	}
	defer op.Offset(image.Pt(gutter, pad+lead)).Push(gtx.Ops).Pop()
	record := op.Record(gtx.Ops)
	inner := gtx
	inner.Constraints.Max.X -= gutter
	inner.Constraints.Min.X = min(inner.Constraints.Min.X, inner.Constraints.Max.X)
	dims := editor.Layout(inner)
	call := record.Stop()
	a.needFaces(text)
	var found []widget.Region
	paintRange := func(from, to int, each func(image.Rectangle)) {
		found = editor.Editor.Regions(utf8.RuneCountInString(text[:from]), utf8.RuneCountInString(text[:to]), found[:0])
		for _, r := range found {
			each(r.Bounds)
		}
	}
	box := func(r image.Rectangle, c color.NRGBA, radius int) {
		defer op.Offset(r.Min).Push(gtx.Ops).Pop()
		fill(gtx, c, r.Size(), radius)
	}
	for _, m := range codeMarks.FindAllStringIndex(text, -1) {
		paintRange(m[0], m[1], func(r image.Rectangle) { box(r, railColor, gtx.Dp(3)) })
	}
	for name := range a.mentionNames() {
		for from := 0; ; {
			i := strings.Index(text[from:], "@"+name)
			if i < 0 {
				break
			}
			from += i + len(name) + 1
			paintRange(from-len(name)-1, from, func(r image.Rectangle) { box(r, mentionColor, gtx.Dp(3)) })
		}
	}
	var colons []image.Rectangle
	if a.typedCommand() {
		for _, o := range a.writtenOptions() {
			end := len(strings.TrimRight(text[:o.end], " "))
			if end <= o.value {
				end = min(o.value+len(optionGap), o.end)
			}
			var area, colon image.Rectangle
			paintRange(o.name+1, end, func(r image.Rectangle) { area = area.Union(r) })
			paintRange(o.value-1, o.value, func(r image.Rectangle) { colon = r })
			if area.Empty() || colon.Empty() {
				continue
			}
			edge := image.Rect(area.Min.X-gtx.Dp(8), area.Min.Y-pad, area.Max.X+gtx.Dp(8), area.Max.Y+pad)
			split := colon.Min.X + gtx.Dp(8)
			edge.Max.X = max(edge.Max.X, split+gtx.Dp(28))
			box(edge, accentColor, gtx.Dp(5))
			inner := edge.Inset(max(gtx.Dp(1), 1))
			box(inner, inputColor, gtx.Dp(4))
			value := image.Rect(split, inner.Min.Y, inner.Max.X, inner.Max.Y)
			box(value, activeColor, gtx.Dp(4))
			box(image.Rect(value.Min.X, value.Min.Y, value.Min.X+gtx.Dp(4), value.Max.Y), activeColor, 0)
			colons = append(colons, colon)
		}
	}
	call.Add(gtx.Ops)
	for _, r := range colons {
		box(r, inputColor, 0)
	}
	for _, m := range styleMark.FindAllStringIndex(text, -1) {
		paintRange(m[0], m[1], func(r image.Rectangle) {
			shade := inputColor
			shade.A = 150
			box(r, shade, 0)
		})
	}
	a.composerStyles(gtx, editor, text)
	for short, tag := range a.emojiTags {
		url := ""
		if parts := strings.Split(strings.Trim(tag, "<>"), ":"); !strings.HasPrefix(tag, "<") {
			url = twemoji(tag)
		} else if parts[0] == "a" {
			url = "https://cdn.discordapp.com/emojis/" + parts[2] + ".gif?size=48"
		} else {
			url = "https://cdn.discordapp.com/emojis/" + parts[2] + ".png?size=48"
		}
		for from := 0; ; {
			i := strings.Index(text[from:], short)
			if i < 0 {
				break
			}
			from += i + len(short)
			paintRange(from-len(short), from, func(r image.Rectangle) {
				side := gtx.Dp(20)
				defer op.Offset(image.Pt(r.Min.X+(r.Dx()-side)/2, r.Min.Y+(r.Dy()-side)/2)).Push(gtx.Ops).Pop()
				a.avatar(gtx, url, "", 20, 0)
			})
		}
	}
	offset, state := 0, -1
	for rest := text; rest != "" && hasEmoji(text); {
		var cluster string
		cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		if from := offset; isEmoji(cluster) {
			paintRange(from, from+len(cluster), func(r image.Rectangle) {
				side := min(r.Dx(), gtx.Dp(20))
				box(r, inputColor, 0)
				defer op.Offset(image.Pt(r.Min.X+(r.Dx()-side)/2, r.Min.Y+(r.Dy()-side)/2)).Push(gtx.Ops).Pop()
				a.avatar(gtx, twemoji(cluster), "", unit.Dp(float32(side)/gtx.Metric.PxPerDp), 0)
			})
		}
		offset += len(cluster)
	}
	start := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(line, "> ") {
			paintRange(start, start+2, func(r image.Rectangle) { box(r, inputColor, 0) })
			var rows image.Rectangle
			paintRange(start, start+len(strings.TrimRight(line, "\n")), func(r image.Rectangle) { rows = rows.Union(r) })
			box(image.Rect(-gtx.Dp(12), rows.Min.Y, -gtx.Dp(8), rows.Max.Y), spoilerColor, gtx.Dp(2))
		}
		start += len(line)
	}
	dims.Size.X, dims.Size.Y, dims.Baseline = dims.Size.X+gutter, dims.Size.Y+2*pad+lead+tail, dims.Baseline+pad+lead
	return dims
}
