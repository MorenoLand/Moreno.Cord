package ui

import (
	"image"
	"image/color"
	"regexp"
	"strings"
	"unicode/utf8"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

var highlight = regexp.MustCompile(`(//[^\n]*|/\*(?s:.*?)\*/|(?:^|\s)#[^\n]*|--[^\n]*)|("(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*')|\b(\d+(?:\.\d+)?|0x[0-9a-fA-F]+)\b|\b(abstract|and|as|async|await|bool|break|case|catch|chan|class|const|continue|def|default|defer|do|elif|else|end|enum|export|extends|false|final|finally|fn|for|foreach|from|func|function|go|if|impl|import|in|int|interface|let|local|map|match|mod|mut|new|nil|none|not|null|or|package|private|protected|pub|public|range|return|self|static|string|struct|switch|temp|then|this|throw|true|try|type|use|var|void|while|with|yield)\b|([-+*/%=<>!&|^~]+)`)

var highlightColors = []uint32{0xe4e4e6, 0x999aa1, 0x73c48b, 0xefa275, 0xff9691, 0xffaba6, 0x9db0ff}

var titled = regexp.MustCompile(`\b(?:function|def|func|fn|class)\s+([A-Za-z_]\w*)`)

func layers(code, wrapped, lang string) ([]string, []uint32) {
	kind, pattern, colors := make([]int, len(code)), highlight, highlightColors
	if lang == "gs2" {
		pattern, colors = gs2, gs2Colors
	}
	if lang != "" && lang != "txt" && lang != "text" {
		for _, m := range pattern.FindAllStringSubmatchIndex(code, -1) {
			for group := 1; group < len(m)/2; group++ {
				for i := m[group*2]; i >= 0 && i < m[group*2+1]; i++ {
					kind[i] = group
				}
			}
		}
	}
	if lang != "" && lang != "txt" && lang != "text" && lang != "gs2" {
		for _, m := range titled.FindAllStringSubmatchIndex(code, -1) {
			if kind[m[2]] == 0 {
				for i := m[2]; i < m[3]; i++ {
					kind[i] = 6
				}
			}
		}
	}
	out := make([]strings.Builder, len(colors))
	at := 0
	for _, r := range wrapped {
		group := 0
		if r != '\n' || at < len(code) && code[at] == '\n' {
			group, at = kind[at], at+utf8.RuneLen(r)
		}
		for layer := range out {
			if r == '\n' || group == layer {
				out[layer].WriteRune(r)
			} else {
				out[layer].WriteByte(' ')
			}
		}
	}
	list := make([]string, len(out))
	for i := range out {
		list[i] = out[i].String()
	}
	return list, colors
}

func (a *App) codeBlock(gtx layout.Context, size unit.Sp, code, lang string) layout.Dimensions {
	gtx.Constraints.Min = image.Point{X: gtx.Constraints.Max.X}
	return outlined(gtx, codeColor, 4, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.codeText(gtx, size, code, lang) })
	})
}

func (a *App) codeText(gtx layout.Context, size unit.Sp, code, lang string) layout.Dimensions {
	code = strings.ReplaceAll(code, "\t", "    ")
	var parts []layout.StackChild
	layered, colors := layers(code, a.wrapCode(gtx, size*7/8, code, gtx.Constraints.Max.X), lang)
	for i, text := range layered {
		if i > 0 && strings.TrimSpace(text) == "" {
			continue
		}
		parts = append(parts, layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			l := material.Label(a.theme, size*7/8, text)
			l.Color, l.Font.Typeface = rgb(colors[i]), "Go Mono"
			return l.Layout(gtx)
		}))
	}
	return layout.Stack{}.Layout(gtx, parts...)
}

var codeEdge = color.NRGBA{R: 0x37, G: 0x38, B: 0x45, A: 255}

func outlined(gtx layout.Context, c color.NRGBA, radius int, w layout.Widget) layout.Dimensions {
	return background(gtx, c, unit.Dp(radius), func(gtx layout.Context) layout.Dimensions {
		dims := w(gtx)
		outline(gtx, image.Rectangle{Max: dims.Size}, gtx.Dp(unit.Dp(radius)))
		return dims
	})
}

func outline(gtx layout.Context, r image.Rectangle, radius int) {
	paint.FillShape(gtx.Ops, codeEdge, clip.Stroke{Path: clip.UniformRRect(r, radius).Path(gtx.Ops), Width: float32(max(gtx.Dp(1), 1))}.Op())
}
