package ui

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"slices"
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
	if from, to := bytes.Index(data, []byte("<defs>")), bytes.LastIndex(data, []byte("</defs>")); from > 0 && to > from {
		if root := bytes.IndexByte(data, '>') + 1; root > 0 && root <= from {
			data = slices.Concat(data[:root], data[from:to+7], data[root:from], data[to+7:])
		}
	}
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	w, h := 96, 96
	if box := icon.ViewBox; box.W > 0 && box.H > 0 {
		side := min(max(2*max(box.W, box.H), 96), 480)
		scale := side / max(box.W, box.H)
		w, h = max(int(box.W*scale), 1), max(int(box.H*scale), 1)
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	icon.SetTarget(0, 0, float64(w), float64(h))
	icon.Draw(rasterx.NewDasher(w, h, rasterx.NewScannerGV(w, h, out, out.Bounds())), 1)
	return []paint.ImageOp{paint.NewImageOp(out)}, nil, nil
}
