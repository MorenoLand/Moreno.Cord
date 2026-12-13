package ui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sort"
	"sync"
	"time"

	"gioui.org/op/paint"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const systemEmoji = "system-emoji:"

type colorFont struct {
	face   *font.Face
	colr   []byte
	colors []color.NRGBA
	colr1  tables.COLR1
	idle   *time.Timer
	shaper shaping.HarfbuzzShaper
}

var emojiFont struct {
	sync.Mutex
	font *colorFont
}

func loadEmojiFont() (*colorFont, error) {
	data, err := os.ReadFile(filepath.Join(os.Getenv("WINDIR"), "Fonts", "seguiemj.ttf"))
	if err != nil {
		return nil, err
	}
	loader, err := opentype.NewLoader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	colr, err := loader.RawTable(opentype.MustNewTag("COLR"))
	if err != nil || len(colr) < 14 {
		return nil, errors.New("emoji: no colour layers")
	}
	cpal, err := loader.RawTable(opentype.MustNewTag("CPAL"))
	if err != nil || len(cpal) < 14 {
		return nil, errors.New("emoji: no palette")
	}
	u16, u32 := binary.BigEndian.Uint16, binary.BigEndian.Uint32
	first := int(u32(cpal[8:])) + int(u16(cpal[12:]))*4
	colors := make([]color.NRGBA, u16(cpal[2:]))
	for i := range colors {
		if at := first + i*4; at+4 <= len(cpal) {
			colors[i] = color.NRGBA{cpal[at+2], cpal[at+1], cpal[at], cpal[at+3]}
		}
	}
	for i := range int(u16(data[4:])) {
		if tag := data[12+i*16 : 16+i*16]; string(tag) == "COLR" {
			copy(tag, "zzzz")
		}
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	colr1, err := tables.ParseCOLR(colr)
	if err != nil {
		return nil, err
	}
	return &colorFont{face: face, colr: slices.Clone(colr), colr1: colr1, colors: colors, idle: time.AfterFunc(time.Hour, dropEmojiFont)}, nil
}

func dropEmojiFont() {
	emojiFont.Lock()
	emojiFont.font = nil
	emojiFont.Unlock()
	debug.FreeOSMemory()
}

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

func renderSystemEmoji(cluster string) (image.Image, error) {
	emojiFont.Lock()
	defer emojiFont.Unlock()
	if emojiFont.font == nil {
		loaded, err := loadEmojiFont()
		if err != nil {
			return nil, err
		}
		emojiFont.font = loaded
	}
	f := emojiFont.font
	f.idle.Reset(20 * time.Second)
	text := []rune(cluster)
	shaped := f.shaper.Shape(shaping.Input{Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: f.face, Size: fixed.I(96)})
	visible := 0
	for _, g := range shaped.Glyphs {
		if g.Advance > 0 {
			visible++
		}
	}
	if visible != 1 {
		return nil, errors.New("emoji: no glyph")
	}
	if painted := f.painted(uint16(shaped.Glyphs[0].GlyphID)); painted != nil {
		return painted, nil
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
		if int(l[1]) < len(f.colors) {
			fill = f.colors[l[1]]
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
	return out, nil
}

func drawSystemEmoji(cluster string) ([]paint.ImageOp, error) {
	key := systemEmoji + cluster
	if data, ok := cachedBytes(key); ok {
		if img, err := png.Decode(bytes.NewReader(data)); err == nil {
			return []paint.ImageOp{paint.NewImageOp(img)}, nil
		}
	}
	img, err := renderSystemEmoji(cluster)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) == nil {
		storeBytes(key, buf.Bytes())
	}
	return []paint.ImageOp{paint.NewImageOp(img)}, nil
}
