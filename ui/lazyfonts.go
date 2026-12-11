package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

func (a *App) covered(r rune) bool {
	if r < 0x2000 || unicode.In(r, unicode.Variation_Selector, unicode.Join_Control) || r >= 0x1F000 {
		return true
	}
	return slices.ContainsFunc(a.faces, func(f font.FontFace) bool {
		_, ok := f.Face.Face().NominalGlyph(r)
		return ok
	})
}

func (a *App) needFaces(s string) {
	if a.loaded["cjk"] || strings.IndexFunc(s, func(r rune) bool { return !a.covered(r) }) < 0 {
		return
	}
	a.loaded["cjk"] = true
	go func() {
		data, err := os.ReadFile(filepath.Join(os.Getenv("WINDIR"), "Fonts", "msgothic.ttc"))
		if err != nil {
			return
		}
		cjk, err := opentype.ParseCollection(data)
		if err != nil || len(cjk) == 0 {
			return
		}
		a.post(func() {
			a.faces = append(slices.Clip(a.faces), font.FontFace{Font: font.Font{Typeface: "CJK"}, Face: cjk[0].Face})
			a.reshape()
		})
	}()
}
