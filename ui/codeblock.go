package ui

import (
	"image"
	"regexp"
	"strings"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

var highlight = regexp.MustCompile(`(//[^\n]*|/\*(?s:.*?)\*/|(?:^|\s)#[^\n]*|--[^\n]*)|("(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*')|\b(\d+(?:\.\d+)?|0x[0-9a-fA-F]+)\b|\b(abstract|and|as|async|await|bool|break|case|catch|chan|class|const|continue|def|default|defer|do|elif|else|end|enum|export|extends|false|final|finally|fn|for|foreach|from|func|function|go|if|impl|import|in|int|interface|let|local|map|match|mod|mut|new|nil|none|not|null|or|package|private|protected|pub|public|range|return|self|static|string|struct|switch|temp|then|this|throw|true|try|type|use|var|void|while|with|yield)\b`)

var highlightColors = []uint32{0xdbdee1, 0x7f848e, 0x98c379, 0xd19a66, 0xc678dd}

func layers(code, lang string) []string {
	kind := make([]int, len(code))
	if lang != "" && lang != "txt" && lang != "text" {
		for _, m := range highlight.FindAllStringSubmatchIndex(code, -1) {
			for group := 1; group <= 4; group++ {
				for i := m[group*2]; i >= 0 && i < m[group*2+1]; i++ {
					kind[i] = group
				}
			}
		}
	}
	out := make([]strings.Builder, len(highlightColors))
	for i, r := range code {
		for layer := range out {
			if r == '\n' || kind[i] == layer {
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
	return list
}

func (a *App) codeBlock(gtx layout.Context, size unit.Sp, code, lang string) layout.Dimensions {
	gtx.Constraints.Min = image.Point{X: gtx.Constraints.Max.X}
	code = strings.ReplaceAll(code, "\t", "    ")
	return background(gtx, borderColor, 6, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, codeColor, 5, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var parts []layout.StackChild
					for i, text := range layers(code, lang) {
						if i > 0 && strings.TrimSpace(text) == "" {
							continue
						}
						parts = append(parts, layout.Stacked(func(gtx layout.Context) layout.Dimensions {
							l := material.Label(a.theme, size*7/8, text)
							l.Color, l.Font.Typeface = rgb(highlightColors[i]), "Go Mono"
							return l.Layout(gtx)
						}))
					}
					return layout.Stack{}.Layout(gtx, parts...)
				})
			})
		})
	})
}
