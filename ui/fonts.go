package ui

import (
	"os"
	"path/filepath"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/text"
	"golang.org/x/image/font/gofont/gomono"
)

func systemFace(file string) (font.Face, bool) {
	data, err := os.ReadFile(filepath.Join(os.Getenv("WINDIR"), "Fonts", file))
	if err != nil {
		return nil, false
	}
	face, err := opentype.Parse(data)
	return face, err == nil
}

func fonts() (faces []font.FontFace) {
	add := func(file, name string, style font.Style, weights ...font.Weight) {
		if face, ok := systemFace(file); ok {
			for _, weight := range weights {
				faces = append(faces, font.FontFace{Font: font.Font{Typeface: font.Typeface(name), Style: style, Weight: weight}, Face: face})
			}
		}
	}
	add("segoeui.ttf", "Segoe UI", font.Regular, font.Normal)
	add("seguisb.ttf", "Segoe UI", font.Regular, font.Medium, font.SemiBold)
	add("segoeuib.ttf", "Segoe UI", font.Regular, font.Bold)
	add("segoeuii.ttf", "Segoe UI", font.Italic, font.Normal)
	add("seguisym.ttf", "Segoe UI Symbol", font.Regular, font.Normal)
	if data, err := os.ReadFile(filepath.Join(os.Getenv("WINDIR"), "Fonts", "msgothic.ttc")); err == nil {
		if cjk, err := opentype.ParseCollection(data); err == nil && len(cjk) > 0 {
			faces = append(faces, font.FontFace{Font: font.Font{Typeface: "CJK"}, Face: cjk[0].Face})
		}
	}
	if face, err := opentype.Parse(gomono.TTF); err == nil {
		faces = append(faces, font.FontFace{Font: font.Font{Typeface: "Go Mono"}, Face: face})
	}
	return faces
}

func (a *App) reshape() {
	a.theme.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(a.faces))
}
