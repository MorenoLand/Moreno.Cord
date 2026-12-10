package ui

import (
	"strings"

	"gioui.org/io/key"
	"gioui.org/layout"
)

func (a *App) formatKeys(gtx layout.Context) {
	for {
		e, ok := gtx.Event(key.Filter{Focus: &a.composer, Name: "B", Required: key.ModShortcut}, key.Filter{Focus: &a.composer, Name: "I", Required: key.ModShortcut},
			key.Filter{Focus: &a.composer, Name: "U", Required: key.ModShortcut}, key.Filter{Focus: &a.composer, Name: "S", Required: key.ModShortcut | key.ModShift})
		if !ok {
			return
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press && a.composer.Len() > 0 {
			a.wrapSelection(map[key.Name]string{"B": "**", "I": "*", "U": "__", "S": "~~"}[e.Name])
		}
	}
}

func (a *App) wrapSelection(mark string) {
	text := []rune(a.composer.Text())
	from, to := a.composer.Selection()
	if from > to {
		from, to = to, from
	}
	before, picked, after := string(text[:from]), string(text[from:to]), string(text[to:])
	n := len(mark)
	run := len(before) - len(strings.TrimRight(before, mark[:1]))
	switch wrapped := strings.HasSuffix(before, mark) && strings.HasPrefix(after, mark) && (mark != "*" || run%2 == 1); {
	case wrapped:
		before, after, from = before[:len(before)-n], after[n:], from-n
	default:
		before, after, from = before+mark, mark+after, from+n
	}
	a.composer.SetText(before + picked + after)
	a.composer.SetCaret(from+len([]rune(picked)), from)
}
