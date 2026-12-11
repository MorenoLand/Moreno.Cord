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
	record := op.Record(gtx.Ops)
	dims := editor.Layout(gtx)
	call := record.Stop()
	text := a.composer.Text()
	a.needFaces(text)
	var found []widget.Region
	paintRange := func(from, to int, each func(image.Rectangle)) {
		found = a.composer.Regions(utf8.RuneCountInString(text[:from]), utf8.RuneCountInString(text[:to]), found[:0])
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
	var colons []image.Rectangle
	if a.typedCommand() {
		for _, o := range a.writtenOptions() {
			end := o.name + 1 + len(strings.TrimRight(text[o.name+1:o.end], " "))
			var area image.Rectangle
			paintRange(o.name+1, end, func(r image.Rectangle) { area = area.Union(r) })
			if area.Empty() {
				continue
			}
			edge := image.Rect(area.Min.X-gtx.Dp(4), area.Min.Y+gtx.Dp(1), area.Max.X+gtx.Dp(4), area.Max.Y-gtx.Dp(1))
			if end <= o.value {
				edge.Max.X += gtx.Dp(14)
			}
			box(edge, accentColor, gtx.Dp(5))
			inner := edge.Inset(gtx.Dp(1))
			box(inner, inputColor, gtx.Dp(4))
			paintRange(o.value-1, o.value, func(r image.Rectangle) {
				box(image.Rect(r.Min.X, inner.Min.Y, inner.Max.X, inner.Max.Y), activeColor, gtx.Dp(4))
			})
			paintRange(o.value-1, o.value, func(r image.Rectangle) { colons = append(colons, r) })
		}
	}
	call.Add(gtx.Ops)
	for _, r := range colons {
		box(r, activeColor, 0)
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
			url = emojiPicture(tag)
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
				a.avatar(gtx, emojiPicture(cluster), "", unit.Dp(float32(side)/gtx.Metric.PxPerDp), 0)
			})
		}
		offset += len(cluster)
	}
	start := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(line, "> ") {
			paintRange(start, start+2, func(r image.Rectangle) {
				box(r, inputColor, 0)
				box(image.Rect(r.Min.X, r.Min.Y, r.Min.X+gtx.Dp(4), r.Max.Y), spoilerColor, gtx.Dp(2))
			})
		}
		start += len(line)
	}
	return dims
}
