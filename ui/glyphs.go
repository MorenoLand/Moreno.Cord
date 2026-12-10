package ui

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"strings"
	"sync"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"github.com/srwiley/scanFT"
)

//go:embed assets/icons.json
var glyphData []byte

var glyphPaths = sync.OnceValue(func() (out map[string][][2]string) {
	json.Unmarshal(glyphData, &out)
	return out
})

type glyphKey struct {
	name  string
	size  int
	color color.NRGBA
}

var glyphCache sync.Map

func renderGlyph(key glyphKey) paint.ImageOp {
	if found, ok := glyphCache.Load(key); ok {
		return found.(paint.ImageOp)
	}
	var svg strings.Builder
	svg.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">`)
	for _, p := range glyphPaths()[key.name] {
		fmt.Fprintf(&svg, `<path fill="#%02x%02x%02x" fill-rule="%s" d="%s"/>`, key.color.R, key.color.G, key.color.B, p[1], p[0])
	}
	svg.WriteString(`</svg>`)
	img := image.NewRGBA(image.Rect(0, 0, key.size, key.size))
	if icon, err := oksvg.ReadIconStream(strings.NewReader(svg.String())); err == nil {
		icon.SetTarget(0, 0, float64(key.size), float64(key.size))
		scanner := scanFT.NewScannerFT(key.size, key.size, scanFT.NewRGBAPainter(img))
		paths := glyphPaths()[key.name]
		for i := range icon.SVGPaths {
			icon.SVGPaths[i].UseNonZeroWinding = i >= len(paths) || paths[i][1] != "evenodd"
		}
		icon.Draw(rasterx.NewDasher(key.size, key.size, scanner), 1)
	}
	out := paint.NewImageOp(img)
	glyphCache.Store(key, out)
	return out
}

func glyph(gtx layout.Context, name string, size unit.Dp, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	area := image.Pt(px, px)
	defer clip.Rect{Max: area}.Push(gtx.Ops).Pop()
	renderGlyph(glyphKey{name, px, c}).Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	return layout.Dimensions{Size: area}
}

var menuColor, menuEdge, menuLine = rgb(0x2b2c31), rgb(0x3b3c43), rgb(0x46474f)
