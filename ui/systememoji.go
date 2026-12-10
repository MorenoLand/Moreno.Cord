package ui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"gioui.org/op/paint"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const systemEmoji = "system-emoji:"

type colorFont struct {
	face   *font.Face
	colr   []byte
	shaper shaping.HarfbuzzShaper
	turn   sync.Mutex
}

var windowsEmoji = sync.OnceValues(func() (*colorFont, error) {
	data, err := os.ReadFile(filepath.Join(os.Getenv("WINDIR"), "Fonts", "seguiemj.ttf"))
	if err != nil {
		return nil, err
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	loader, err := opentype.NewLoader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	colr, err := loader.RawTable(opentype.MustNewTag("COLR"))
	if err != nil || len(colr) < 14 || len(face.CPAL) == 0 {
		return nil, errors.New("emoji: no colour layers")
	}
	return &colorFont{face: face, colr: colr}, nil
})

func (f *colorFont) layers(gid uint16) (out [][2]uint16) {
	u16, u32 := binary.BigEndian.Uint16, binary.BigEndian.Uint32
	count, base, list := int(u16(f.colr[2:])), int(u32(f.colr[4:])), int(u32(f.colr[8:]))
	i := sort.Search(count, func(i int) bool { return u16(f.colr[base+i*6:]) >= gid })
	if i == count || u16(f.colr[base+i*6:]) != gid {
		return nil
	}
	first, n := int(u16(f.colr[base+i*6+2:])), int(u16(f.colr[base+i*6+4:]))
	for j := first; j < first+n; j++ {
		out = append(out, [2]uint16{u16(f.colr[list+j*4:]), u16(f.colr[list+j*4+2:])})
	}
	return out
}

func drawSystemEmoji(cluster string) ([]paint.ImageOp, error) {
	f, err := windowsEmoji()
	if err != nil {
		return nil, err
	}
	f.turn.Lock()
	defer f.turn.Unlock()
	text := []rune(cluster)
	shaped := f.shaper.Shape(shaping.Input{Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: f.face, Size: fixed.I(96)})
	if len(shaped.Glyphs) == 0 {
		return nil, errors.New("emoji: no glyph")
	}
	layers := f.layers(uint16(shaped.Glyphs[0].GlyphID))
	if len(layers) == 0 {
		return nil, errors.New("emoji: no layers")
	}
	outlines := make([]font.GlyphOutline, len(layers))
	low, high := [2]float32{math.MaxFloat32, math.MaxFloat32}, [2]float32{-math.MaxFloat32, -math.MaxFloat32}
	for i, l := range layers {
		outlines[i], _ = f.face.GlyphDataOutline(font.GID(l[0]))
		for _, s := range outlines[i].Segments {
			for _, p := range s.ArgsSlice() {
				low[0], low[1], high[0], high[1] = min(low[0], p.X), min(low[1], p.Y), max(high[0], p.X), max(high[1], p.Y)
			}
		}
	}
	const edge = 96
	span := max(high[0]-low[0], high[1]-low[1])
	if span <= 0 {
		return nil, errors.New("emoji: empty glyph")
	}
	scale := edge / span
	dx, dy := (edge-(high[0]-low[0])*scale)/2, (edge-(high[1]-low[1])*scale)/2
	at := func(p opentype.SegmentPoint) (float32, float32) {
		return dx + (p.X-low[0])*scale, dy + (high[1]-p.Y)*scale
	}
	out := image.NewRGBA(image.Rect(0, 0, edge, edge))
	for i, l := range layers {
		fill := color.NRGBA{255, 255, 255, 255}
		if int(l[1]) < len(f.face.CPAL[0]) {
			c := f.face.CPAL[0][l[1]]
			fill = color.NRGBA{c.Red, c.Green, c.Blue, c.Alpha}
		}
		z := vector.NewRasterizer(edge, edge)
		z.DrawOp = draw.Over
		for _, s := range outlines[i].Segments {
			ax, ay := at(s.Args[0])
			bx, by := at(s.Args[1])
			cx, cy := at(s.Args[2])
			switch s.Op {
			case opentype.SegmentOpMoveTo:
				z.ClosePath()
				z.MoveTo(ax, ay)
			case opentype.SegmentOpLineTo:
				z.LineTo(ax, ay)
			case opentype.SegmentOpQuadTo:
				z.QuadTo(ax, ay, bx, by)
			case opentype.SegmentOpCubeTo:
				z.CubeTo(ax, ay, bx, by, cx, cy)
			}
		}
		z.ClosePath()
		z.Draw(out, out.Bounds(), image.NewUniform(fill), image.Point{})
	}
	return []paint.ImageOp{paint.NewImageOp(out)}, nil
}
