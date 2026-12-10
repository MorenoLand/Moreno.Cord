package ui

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"gioui.org/font"
	"gioui.org/font/opentype"
	woff "github.com/tdewolff/font"
)

type webFont struct {
	family string
	style  font.Style
	weight font.Weight
	asset  string
}

var interfaceFonts = []webFont{
	{"gg sans", font.Regular, font.Normal, "66d715454104d24e"},
	{"gg sans", font.Regular, font.Medium, "b272b33815319bae"},
	{"gg sans", font.Regular, font.SemiBold, "2df2c3ff74408972"},
	{"gg sans", font.Regular, font.Bold, "189422196a4f8b53"},
	{"gg sans", font.Italic, font.Normal, "dd24010f3cf7def7"},
	{"gg sans", font.Italic, font.Bold, "ce3b8055f5114434"},
}

var nameFonts = map[int]webFont{
	3:  {"Sakura", font.Regular, font.Normal, "33d4f12a85e1f736"},
	4:  {"Jellybean", font.Regular, font.Normal, "e6f5f44abb520735"},
	6:  {"Modern", font.Regular, font.Normal, "c560709c3470bb66"},
	7:  {"Medieval", font.Regular, font.Normal, "52b541f86401a5b6"},
	8:  {"8Bit", font.Regular, font.Normal, "69c735ca5c604de7"},
	10: {"Vampyre", font.Regular, font.Normal, "8f20cb550d739cea"},
	12: {"Tempo", font.Regular, font.Normal, "27b34a77ba5d693e"},
	13: {"Monkey Bars", font.Regular, font.Normal, "45ef50dce38a931a"},
	14: {"Mainframe", font.Regular, font.Normal, "4841dace333e9054"},
	15: {"Headbang", font.Regular, font.Normal, "c00df4f25667809b"},
	16: {"Journal", font.Regular, font.Normal, "aa59ae54ce7e540a"},
}

func (f webFont) load() (font.Face, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "Moreno.Cord", "fonts", f.asset+".woff2")
	data, err := os.ReadFile(path)
	if err != nil {
		res, err := httpClient.Get("https://discord.com/assets/" + f.asset + ".woff2")
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("font %s: %s", f.family, res.Status)
		}
		if data, err = io.ReadAll(io.LimitReader(res.Body, 4<<20)); err != nil {
			return nil, err
		}
		os.MkdirAll(filepath.Dir(path), 0o700)
		os.WriteFile(path, data, 0o600)
	}
	sfnt, err := woff.ParseWOFF2(data)
	if err != nil {
		return nil, err
	}
	return opentype.Parse(sfnt)
}

func (a *App) fetchFont(f webFont) {
	if a.loaded[f.asset] {
		return
	}
	a.loaded[f.asset] = true
	go func() {
		face, err := f.load()
		a.post(func() {
			if err != nil {
				a.chatError = err.Error()
				return
			}
			a.faces = append(a.faces, font.FontFace{Font: font.Font{Typeface: font.Typeface(f.family), Style: f.style, Weight: f.weight}, Face: face})
			a.reshape()
		})
	}()
}

func (a *App) nameFace(id int) font.Typeface {
	f, ok := nameFonts[id]
	if !ok {
		return ""
	}
	a.fetchFont(f)
	return font.Typeface("\""+f.family+"\", ") + a.theme.Face
}
