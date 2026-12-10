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
	const edge = 96
	out := image.NewRGBA(image.Rect(0, 0, edge, edge))
	icon.SetTarget(0, 0, edge, edge)
	icon.Draw(rasterx.NewDasher(edge, edge, rasterx.NewScannerGV(edge, edge, out, out.Bounds())), 1)
	return []paint.ImageOp{paint.NewImageOp(out)}, nil, nil
}
