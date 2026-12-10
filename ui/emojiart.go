package ui

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"sync"
	"time"

	"gioui.org/op/paint"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

//go:embed assets/emojiart.json
var emojiArtData []byte

var emojiArt = sync.OnceValue(func() (art map[string]string) {
	json.Unmarshal(emojiArtData, &art)
	return art
})

func rasterSVG(data []byte) ([]paint.ImageOp, []time.Duration, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	w, h := 96, 96
	if box := icon.ViewBox; box.W > 0 && box.H > 0 {
		if box.W > box.H {
			h = max(int(96*box.H/box.W), 1)
		} else {
			w = max(int(96*box.W/box.H), 1)
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	icon.SetTarget(0, 0, float64(w), float64(h))
	icon.Draw(rasterx.NewDasher(w, h, rasterx.NewScannerGV(w, h, out, out.Bounds())), 1)
	return []paint.ImageOp{paint.NewImageOp(out)}, nil, nil
}
