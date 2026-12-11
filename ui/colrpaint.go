package ui

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
	"golang.org/x/image/vector"
)

type matrix [6]float32

func (m matrix) mul(n matrix) matrix {
	return matrix{m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1], m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3], m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5]}
}

func (m matrix) apply(x, y float32) (float32, float32) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

func (m matrix) invert() (matrix, bool) {
	d := m[0]*m[3] - m[2]*m[1]
	if d == 0 {
		return m, false
	}
	return matrix{m[3] / d, -m[1] / d, -m[2] / d, m[0] / d, (m[2]*m[5] - m[3]*m[4]) / d, (m[1]*m[4] - m[0]*m[5]) / d}, true
}

func translate(x, y float32) matrix { return matrix{1, 0, 0, 1, x, y} }

func around(t matrix, x, y float32) matrix { return translate(x, y).mul(t).mul(translate(-x, -y)) }

func scaling(x, y float32) matrix { return matrix{x, 0, 0, y, 0, 0} }

func turn(v tables.Fixed214) float64 { return float64(v) / 16384 * math.Pi }

func f214(v tables.Fixed214) float32 { return float32(v) / 16384 }

func rotation(v tables.Fixed214) matrix {
	s, c := math.Sincos(turn(v))
	return matrix{float32(c), float32(s), float32(-s), float32(c), 0, 0}
}

func skewing(x, y tables.Fixed214) matrix {
	return matrix{1, float32(math.Tan(turn(y))), float32(-math.Tan(turn(x))), 1, 0, 0}
}

const colrEdge = 96

type layer [][4]float32

type colrRender struct {
	f     *colorFont
	depth int
}

type stop struct {
	at float32
	c  [4]float32
}

func (r *colrRender) colour(index uint16, alpha float32) [4]float32 {
	c := color.NRGBA{255, 255, 255, 255}
	if int(index) < len(r.f.colors) {
		c = r.f.colors[index]
	}
	a := float32(c.A) / 255 * alpha
	return [4]float32{float32(c.R) / 255 * a, float32(c.G) / 255 * a, float32(c.B) / 255 * a, a}
}

func (r *colrRender) outline(gid uint16, m matrix, clip []float32) []float32 {
	data, _ := r.f.face.GlyphDataOutline(font.GID(gid))
	z := vector.NewRasterizer(colrEdge, colrEdge)
	at := func(p opentype.SegmentPoint) (float32, float32) { return m.apply(p.X, p.Y) }
	for _, s := range data.Segments {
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
	mask := image.NewAlpha(image.Rect(0, 0, colrEdge, colrEdge))
	z.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	out := make([]float32, colrEdge*colrEdge)
	for i := range out {
		out[i] = float32(mask.Pix[i]) / 255
		if clip != nil {
			out[i] *= clip[i]
		}
	}
	return out
}

func over(dst *[4]float32, src [4]float32) {
	for k := range 4 {
		dst[k] = src[k] + dst[k]*(1-src[3])
	}
}

func fillLayer(dst layer, m matrix, clip []float32, shade func(x, y float32) ([4]float32, bool)) {
	inverse, ok := m.invert()
	if !ok {
		return
	}
	for i := range dst {
		cover := float32(1)
		if clip != nil {
			cover = clip[i]
		}
		if cover == 0 {
			continue
		}
		c, ok := shade(inverse.apply(float32(i%colrEdge)+0.5, float32(i/colrEdge)+0.5))
		if ok {
			over(&dst[i], [4]float32{c[0] * cover, c[1] * cover, c[2] * cover, c[3] * cover})
		}
	}
}

func lineAt(stops []stop, extend tables.Extend, t float32) [4]float32 {
	first, last := stops[0].at, stops[len(stops)-1].at
	if span := last - first; span > 0 && extend != tables.ExtendPad {
		u := float64((t - first) / span)
		if extend == tables.ExtendRepeat {
			u -= math.Floor(u)
		} else if u = math.Mod(math.Abs(u), 2); u > 1 {
			u = 2 - u
		}
		t = first + float32(u)*span
	}
	if t <= first {
		return stops[0].c
	}
	for i := 1; i < len(stops); i++ {
		if a, b := stops[i-1], stops[i]; t <= b.at {
			k := float32(1)
			if b.at > a.at {
				k = (t - a.at) / (b.at - a.at)
			}
			var c [4]float32
			for n := range 4 {
				c[n] = a.c[n] + (b.c[n]-a.c[n])*k
			}
			return c
		}
	}
	return stops[len(stops)-1].c
}

func (r *colrRender) stops(line []tables.ColorStop) []stop {
	out := make([]stop, len(line))
	for i, s := range line {
		out[i] = stop{f214(s.StopOffset), r.colour(s.PaletteIndex, f214(s.Alpha))}
	}
	slices.SortStableFunc(out, func(a, b stop) int { return int(math.Copysign(1, float64(a.at-b.at))) })
	return out
}

func (r *colrRender) varStops(line []tables.VarColorStop) []stop {
	plain := make([]tables.ColorStop, len(line))
	for i, s := range line {
		plain[i] = tables.ColorStop{StopOffset: s.StopOffset, PaletteIndex: s.PaletteIndex, Alpha: s.Alpha}
	}
	return r.stops(plain)
}

func linear(dst layer, m matrix, clip []float32, stops []stop, extend tables.Extend, x0, y0, x1, y1, x2, y2 float32) {
	if len(stops) == 0 {
		return
	}
	nx, ny := y2-y0, x0-x2
	along := (x1-x0)*nx + (y1-y0)*ny
	if along == 0 {
		return
	}
	fillLayer(dst, m, clip, func(x, y float32) ([4]float32, bool) {
		return lineAt(stops, extend, ((x-x0)*nx+(y-y0)*ny)/along), true
	})
}

func radial(dst layer, m matrix, clip []float32, stops []stop, extend tables.Extend, x0, y0, r0, x1, y1, r1 float32) {
	if len(stops) == 0 {
		return
	}
	dx, dy, dr := float64(x1-x0), float64(y1-y0), float64(r1-r0)
	a := dx*dx + dy*dy - dr*dr
	fillLayer(dst, m, clip, func(x, y float32) ([4]float32, bool) {
		px, py := float64(x-x0), float64(y-y0)
		b := -2 * (px*dx + py*dy + float64(r0)*dr)
		c := px*px + py*py - float64(r0)*float64(r0)
		var t float64
		if math.Abs(a) < 1e-6 {
			if b == 0 {
				return [4]float32{}, false
			}
			t = -c / b
		} else {
			d := b*b - 4*a*c
			if d < 0 {
				return [4]float32{}, false
			}
			t = (-b + math.Sqrt(d)) / (2 * a)
			if other := (-b - math.Sqrt(d)) / (2 * a); other > t && float64(r0)+other*dr >= 0 || float64(r0)+t*dr < 0 {
				t = other
			}
		}
		if float64(r0)+t*dr < 0 {
			return [4]float32{}, false
		}
		return lineAt(stops, extend, float32(t)), true
	})
}

func sweep(dst layer, m matrix, clip []float32, stops []stop, extend tables.Extend, cx, cy float32, from, to tables.Fixed214) {
	if len(stops) == 0 {
		return
	}
	start, end := (float64(f214(from))+1)*180, (float64(f214(to))+1)*180
	if start == end {
		return
	}
	fillLayer(dst, m, clip, func(x, y float32) ([4]float32, bool) {
		angle := math.Atan2(float64(y-cy), float64(x-cx)) * 180 / math.Pi
		if angle < 0 {
			angle += 360
		}
		return lineAt(stops, extend, float32((angle-start)/(end-start))), true
	})
}

func blend(mode tables.CompositeMode, s, d [4]float32) (out [4]float32) {
	porter := func(fs, fd float32) {
		for k := range 4 {
			out[k] = min(s[k]*fs+d[k]*fd, 1)
		}
	}
	sa, da := s[3], d[3]
	switch mode {
	case tables.CompositeClear:
	case tables.CompositeSrc:
		porter(1, 0)
	case tables.CompositeDest:
		porter(0, 1)
	case tables.CompositeDestOver:
		porter(1-da, 1)
	case tables.CompositeSrcIn:
		porter(da, 0)
	case tables.CompositeDestIn:
		porter(0, sa)
	case tables.CompositeSrcOut:
		porter(1-da, 0)
	case tables.CompositeDestOut:
		porter(0, 1-sa)
	case tables.CompositeSrcAtop:
		porter(da, 1-sa)
	case tables.CompositeDestAtop:
		porter(1-da, sa)
	case tables.CompositeXor:
		porter(1-da, 1-sa)
	case tables.CompositePlus:
		porter(1, 1)
	default:
		porter(1, 1-sa)
		if mode < tables.CompositeScreen || mode > tables.CompositeMultiply || sa == 0 || da == 0 {
			return out
		}
		for k := range 3 {
			cs, cb := float64(s[k]/sa), float64(d[k]/da)
			hard := func(cb, cs float64) float64 {
				if cs <= 0.5 {
					return cb * 2 * cs
				}
				return cb + (2*cs - 1) - cb*(2*cs-1)
			}
			var v float64
			switch mode {
			case tables.CompositeScreen:
				v = cb + cs - cb*cs
			case tables.CompositeOverlay:
				v = hard(cs, cb)
			case tables.CompositeDarken:
				v = math.Min(cb, cs)
			case tables.CompositeLighten:
				v = math.Max(cb, cs)
			case tables.CompositeColorDodge:
				v = math.Min(1, cb/math.Max(1-cs, 1e-6))
			case tables.CompositeColorBurn:
				v = 1 - math.Min(1, (1-cb)/math.Max(cs, 1e-6))
			case tables.CompositeHardLight:
				v = hard(cb, cs)
			case tables.CompositeSoftLight:
				if cs <= 0.5 {
					v = cb - (1-2*cs)*cb*(1-cb)
				} else {
					g := math.Sqrt(cb)
					if cb <= 0.25 {
						g = ((16*cb-12)*cb + 4) * cb
					}
					v = cb + (2*cs-1)*(g-cb)
				}
			case tables.CompositeDifference:
				v = math.Abs(cb - cs)
			case tables.CompositeExclusion:
				v = cb + cs - 2*cb*cs
			case tables.CompositeMultiply:
				v = cb * cs
			}
			out[k] = s[k]*(1-da) + d[k]*(1-sa) + sa*da*float32(v)
		}
	}
	return out
}

func (r *colrRender) paint(dst layer, p tables.PaintTable, m matrix, clip []float32) {
	if r.depth++; r.depth > 64 {
		return
	}
	defer func() { r.depth-- }()
	into := func(child tables.PaintTable, t matrix) { r.paint(dst, child, m.mul(t), clip) }
	v := func(i int16) float32 { return float32(i) }
	solid := func(index uint16, alpha tables.Fixed214) {
		c := r.colour(index, f214(alpha))
		fillLayer(dst, m, clip, func(float32, float32) ([4]float32, bool) { return c, true })
	}
	switch p := p.(type) {
	case tables.PaintColrLayers:
		layers, err := r.f.colr1.LayerList.Resolve(p)
		if err != nil {
			return
		}
		for _, child := range layers {
			into(child, scaling(1, 1))
		}
	case tables.PaintColrLayersResolved:
		for _, l := range p {
			mask := r.outline(uint16(l.GlyphID), m, clip)
			c := r.colour(l.PaletteIndex, 1)
			fillLayer(dst, m, mask, func(float32, float32) ([4]float32, bool) { return c, true })
		}
	case tables.PaintColrGlyph:
		if child, ok := r.f.colr1.Search(tables.GlyphID(p.GlyphID)); ok {
			into(child, scaling(1, 1))
		}
	case tables.PaintGlyph:
		r.paint(dst, p.Paint, m, r.outline(p.GlyphID, m, clip))
	case tables.PaintSolid:
		solid(p.PaletteIndex, p.Alpha)
	case tables.PaintVarSolid:
		solid(p.PaletteIndex, p.Alpha)
	case tables.PaintLinearGradient:
		linear(dst, m, clip, r.stops(p.ColorLine.ColorStops), p.ColorLine.Extend, v(p.X0), v(p.Y0), v(p.X1), v(p.Y1), v(p.X2), v(p.Y2))
	case tables.PaintVarLinearGradient:
		linear(dst, m, clip, r.varStops(p.ColorLine.ColorStops), p.ColorLine.Extend, v(p.X0), v(p.Y0), v(p.X1), v(p.Y1), v(p.X2), v(p.Y2))
	case tables.PaintRadialGradient:
		radial(dst, m, clip, r.stops(p.ColorLine.ColorStops), p.ColorLine.Extend, v(p.X0), v(p.Y0), float32(p.Radius0), v(p.X1), v(p.Y1), float32(p.Radius1))
	case tables.PaintVarRadialGradient:
		radial(dst, m, clip, r.varStops(p.ColorLine.ColorStops), p.ColorLine.Extend, v(p.X0), v(p.Y0), float32(p.Radius0), v(p.X1), v(p.Y1), float32(p.Radius1))
	case tables.PaintSweepGradient:
		sweep(dst, m, clip, r.stops(p.ColorLine.ColorStops), p.ColorLine.Extend, v(p.CenterX), v(p.CenterY), p.StartAngle, p.EndAngle)
	case tables.PaintVarSweepGradient:
		sweep(dst, m, clip, r.varStops(p.ColorLine.ColorStops), p.ColorLine.Extend, v(p.CenterX), v(p.CenterY), p.StartAngle, p.EndAngle)
	case tables.PaintTransform:
		t := p.Transform
		into(p.Paint, matrix{t.Xx, t.Yx, t.Xy, t.Yy, t.Dx, t.Dy})
	case tables.PaintVarTransform:
		t := p.Transform
		into(p.Paint, matrix{t.Xx, t.Yx, t.Xy, t.Yy, t.Dx, t.Dy})
	case tables.PaintTranslate:
		into(p.Paint, translate(v(p.Dx), v(p.Dy)))
	case tables.PaintVarTranslate:
		into(p.Paint, translate(v(p.Dx), v(p.Dy)))
	case tables.PaintScale:
		into(p.Paint, scaling(f214(p.ScaleX), f214(p.ScaleY)))
	case tables.PaintVarScale:
		into(p.Paint, scaling(f214(p.ScaleX), f214(p.ScaleY)))
	case tables.PaintScaleAroundCenter:
		into(p.Paint, around(scaling(f214(p.ScaleX), f214(p.ScaleY)), v(p.CenterX), v(p.CenterY)))
	case tables.PaintVarScaleAroundCenter:
		into(p.Paint, around(scaling(f214(p.ScaleX), f214(p.ScaleY)), v(p.CenterX), v(p.CenterY)))
	case tables.PaintScaleUniform:
		into(p.Paint, scaling(f214(p.Scale), f214(p.Scale)))
	case tables.PaintVarScaleUniform:
		into(p.Paint, scaling(f214(p.Scale), f214(p.Scale)))
	case tables.PaintScaleUniformAroundCenter:
		into(p.Paint, around(scaling(f214(p.Scale), f214(p.Scale)), v(p.CenterX), v(p.CenterY)))
	case tables.PaintVarScaleUniformAroundCenter:
		into(p.Paint, around(scaling(f214(p.Scale), f214(p.Scale)), v(p.CenterX), v(p.CenterY)))
	case tables.PaintRotate:
		into(p.Paint, rotation(p.Angle))
	case tables.PaintVarRotate:
		into(p.Paint, rotation(p.Angle))
	case tables.PaintRotateAroundCenter:
		into(p.Paint, around(rotation(p.Angle), v(p.CenterX), v(p.CenterY)))
	case tables.PaintVarRotateAroundCenter:
		into(p.Paint, around(rotation(p.Angle), v(p.CenterX), v(p.CenterY)))
	case tables.PaintSkew:
		into(p.Paint, skewing(p.XSkewAngle, p.YSkewAngle))
	case tables.PaintVarSkew:
		into(p.Paint, skewing(p.XSkewAngle, p.YSkewAngle))
	case tables.PaintSkewAroundCenter:
		into(p.Paint, around(skewing(p.XSkewAngle, p.YSkewAngle), v(p.CenterX), v(p.CenterY)))
	case tables.PaintVarSkewAroundCenter:
		into(p.Paint, around(skewing(p.XSkewAngle, p.YSkewAngle), v(p.CenterX), v(p.CenterY)))
	case tables.PaintComposite:
		back, front := make(layer, len(dst)), make(layer, len(dst))
		r.paint(back, p.BackdropPaint, m, clip)
		r.paint(front, p.SourcePaint, m, clip)
		for i := range dst {
			over(&dst[i], blend(p.CompositeMode, front[i], back[i]))
		}
	}
}

func (f *colorFont) painted(gid uint16) *image.RGBA {
	root, ok := f.colr1.Search(tables.GlyphID(gid))
	if !ok {
		return nil
	}
	low, high := [2]float32{}, [2]float32{float32(f.face.Upem()), float32(f.face.Upem())}
	if box, ok := f.colr1.ClipList.Search(tables.GlyphID(gid)); ok {
		switch b := box.(type) {
		case tables.ClipBoxFormat1:
			low, high = [2]float32{float32(b.XMin), float32(b.YMin)}, [2]float32{float32(b.XMax), float32(b.YMax)}
		case tables.ClipBoxFormat2:
			low, high = [2]float32{float32(b.XMin), float32(b.YMin)}, [2]float32{float32(b.XMax), float32(b.YMax)}
		}
	}
	span := max(high[0]-low[0], high[1]-low[1])
	if span <= 0 {
		return nil
	}
	scale := colrEdge / span
	m := matrix{scale, 0, 0, -scale, (colrEdge-(high[0]-low[0])*scale)/2 - low[0]*scale, (colrEdge-(high[1]-low[1])*scale)/2 + high[1]*scale}
	pixels := make(layer, colrEdge*colrEdge)
	(&colrRender{f: f}).paint(pixels, root, m, nil)
	out := image.NewRGBA(image.Rect(0, 0, colrEdge, colrEdge))
	for i, p := range pixels {
		for k := range 4 {
			out.Pix[i*4+k] = uint8(min(max(p[k], 0), 1)*255 + 0.5)
		}
	}
	return out
}
