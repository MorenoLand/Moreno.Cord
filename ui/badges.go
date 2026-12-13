package ui

import (
	_ "embed"
	"encoding/json"
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

//go:embed assets/badges.json
var badgeData []byte

type badgeLayer struct {
	M []int `json:"m"`
	F struct {
		C string  `json:"c"`
		T string  `json:"t"`
		H float64 `json:"h"`
		W float64 `json:"w"`
	} `json:"f"`
}

var (
	badgeOnce  sync.Once
	badgeSet   map[string][]badgeLayer
	badgeCache = map[string]paint.ImageOp{}
	badgeLock  sync.Mutex
	badgeSides = map[int]int{0: 2, 1: 1, 2: 1, 3: 2, 4: 1, 5: 1, 6: 1, 7: 1, 8: 1, 9: 2, 10: 2, 11: 2, 12: 2, 13: 2, 14: 2, 15: 2, 16: 2, 17: 2, 18: 2, 19: 2, 20: 2, 21: 1, 22: 2, 23: 2, 24: 1, 25: 1, 26: 1, 27: 2, 28: 1, 29: 1, 30: 1, 31: 1, 32: 1, 33: 2, 34: 1, 35: 2, 36: 2, 37: 2, 38: 2, 39: 2, 40: 1}
)

func hexRGB(s string) (c [3]float64, ok bool) {
	if len(s) != 7 || s[0] != '#' {
		return c, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	return [3]float64{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}, err == nil
}

func relLum(c [3]float64) float64 {
	l := func(v float64) float64 {
		v /= 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*l(c[0]) + 0.7152*l(c[1]) + 0.0722*l(c[2])
}

func withLum(c [3]float64, t float64) [3]float64 {
	if t <= 0 {
		return [3]float64{}
	}
	if t >= 1 {
		return [3]float64{255, 255, 255}
	}
	mix := func(a, b [3]float64) [3]float64 {
		return [3]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2, (a[2] + b[2]) / 2}
	}
	lo, hi := c, c
	if relLum(c) > t {
		lo = [3]float64{}
	} else {
		hi = [3]float64{255, 255, 255}
	}
	mid := mix(lo, hi)
	for i := 0; i < 20; i++ {
		l := relLum(mid)
		if math.Abs(t-l) < 1e-7 {
			break
		}
		if l > t {
			hi = mid
		} else {
			lo = mid
		}
		mid = mix(lo, hi)
	}
	return mid
}

func badgeOp(id int, primary, secondary string) paint.ImageOp {
	key := strconv.Itoa(id) + primary + secondary
	badgeLock.Lock()
	defer badgeLock.Unlock()
	if o, ok := badgeCache[key]; ok {
		return o
	}
	badgeOnce.Do(func() { json.Unmarshal(badgeData, &badgeSet) })
	pc, pok := hexRGB(primary)
	sc, sok := hexRGB(secondary)
	const scale = 8
	img := image.NewNRGBA(image.Rect(0, 0, 16*scale, 16*scale))
	for _, l := range badgeSet[strconv.Itoa(id)] {
		base, ok := hexRGB(l.F.C)
		if !ok {
			continue
		}
		if l.F.T == "p" && pok {
			base = withLum(pc, l.F.H*(1-l.F.W)+relLum(pc)*l.F.W)
		} else if l.F.T == "s" && sok {
			base = withLum(sc, l.F.H*(1-l.F.W)+relLum(sc)*l.F.W)
		}
		fill := color.NRGBA{uint8(math.Round(base[0])), uint8(math.Round(base[1])), uint8(math.Round(base[2])), 255}
		for y, row := range l.M {
			for x := 0; x < 16; x++ {
				if row>>x&1 == 1 {
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							img.SetNRGBA(x*scale+dx, y*scale+dy, fill)
						}
					}
				}
			}
		}
	}
	o := paint.NewImageOp(img)
	badgeCache[key] = o
	return o
}

func badge(gtx layout.Context, id int, primary, secondary string, size unit.Dp) layout.Dimensions {
	px := gtx.Dp(size)
	defer op.Affine(f32.Affine2D{}.Scale(f32.Pt(0, 0), f32.Pt(float32(px)/128, float32(px)/128))).Push(gtx.Ops).Pop()
	o := badgeOp(id, primary, secondary)
	o.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(px, px)}
}
