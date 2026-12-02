package qr

import (
	"image"
	"image/color"
	stddraw "image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/Ciuffetto288/QRCody/engine"
)

func sdfFont(name string) *sfnt.Font {
	f := fontBold
	switch name {
	case "mono":
		f = fontMono
	case "italic":
		f = fontItalic
	}
	return f
}

// sdfTextRaster disegna una riga di testo convertendo i contorni dei glifi in
// segmenti e calcolando una copertura analitica (SDF). Rispetto al raster
// hinting del pacchetto font mantiene i bordi nitidi a ogni dimensione e
// permette di riusare la stessa geometria per effetti e parità vettoriale.
type sdfTextRaster struct {
	font  *sfnt.Font
	buf   sfnt.Buffer
	ppem  fixed.Int26_6
	scale float64
}

func newSDFTextRaster(f *sfnt.Font, size float64) *sdfTextRaster {
	ppem := fixed.Int26_6(math.Round(size * 64))
	if ppem < 64 {
		ppem = 64
	}
	return &sdfTextRaster{font: f, ppem: ppem, scale: float64(ppem) / 64}
}

// advance restituisce la larghezza in pixel del testo, spaziatura inclusa.
func (r *sdfTextRaster) advance(text string, spacing float64) float64 {
	total := 0.0
	runes := []rune(text)
	for _, rn := range runes {
		gi, err := r.font.GlyphIndex(&r.buf, rn)
		if err == nil {
			if adv, err := r.font.GlyphAdvance(&r.buf, gi, r.ppem, font.HintingNone); err == nil {
				total += float64(adv) / 64
			}
		}
	}
	if spacing > 0 && len(runes) > 1 {
		total += spacing * float64(len(runes)-1)
	}
	return total
}

type textEdge struct {
	x0, y0, x1, y1 float64
}

// drawLine rasterizza il testo sulla baseline indicata.
func (r *sdfTextRaster) drawLine(dst *image.NRGBA, text string, spacing, penX, baseline float64, c color.NRGBA) {
	runes := []rune(text)
	for _, rn := range runes {
		gi, err := r.font.GlyphIndex(&r.buf, rn)
		if err != nil {
			continue
		}
		segs, err := r.font.LoadGlyph(&r.buf, gi, r.ppem, nil)
		if err == nil && len(segs) > 0 {
			r.drawGlyph(dst, segs, penX, baseline, c)
		}
		adv, err := r.font.GlyphAdvance(&r.buf, gi, r.ppem, font.HintingNone)
		if err != nil {
			continue
		}
		penX += float64(adv)/64 + spacing
	}
}

func (r *sdfTextRaster) drawGlyph(dst *image.NRGBA, segs sfnt.Segments, penX, baseline float64, c color.NRGBA) {
	edges, minX, minY, maxX, maxY := flattenSegments(segs, penX, baseline)
	if len(edges) == 0 {
		return
	}
	b := dst.Bounds()
	x0 := int(math.Floor(minX)) - 1
	y0 := int(math.Floor(minY)) - 1
	x1 := int(math.Ceil(maxX)) + 1
	y1 := int(math.Ceil(maxY)) + 1
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	if x1 <= x0 || y1 <= y0 {
		return
	}
	mask := image.NewAlpha(image.Rect(x0, y0, x1, y1))
	for py := y0; py < y1; py++ {
		cy := float64(py) + 0.5
		for px := x0; px < x1; px++ {
			cx := float64(px) + 0.5
			if winding(edges, cx, cy) == 0 {
				continue
			}
			d := nearestEdgeDistance(edges, cx, cy)
			cov := engine.Coverage(-d, 1)
			if cov > 0 {
				mask.SetAlpha(px, py, color.Alpha{A: uint8(float64(cov)*255 + 0.5)})
			}
		}
	}
	stddraw.DrawMask(dst, mask.Bounds(), image.NewUniform(c), image.Point{}, mask, mask.Bounds().Min, stddraw.Over)
}

// flattenSegments converte i comandi del font in segmenti lineari. Le curve
// sono suddivise in base alla loro lunghezza per mantenere l'errore sotto il
// pixel.
func flattenSegments(segs sfnt.Segments, penX, baseline float64) ([]textEdge, float64, float64, float64, float64) {
	var edges []textEdge
	var cur, start [2]float64
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	add := func(x0, y0, x1, y1 float64) {
		edges = append(edges, textEdge{x0, y0, x1, y1})
		minX = math.Min(minX, math.Min(x0, x1))
		maxX = math.Max(maxX, math.Max(x0, x1))
		minY = math.Min(minY, math.Min(y0, y1))
		maxY = math.Max(maxY, math.Max(y0, y1))
	}
	toPx := func(p fixed.Point26_6) [2]float64 {
		return [2]float64{penX + float64(p.X)/64, baseline + float64(p.Y)/64}
	}
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if cur != start {
				add(cur[0], cur[1], start[0], start[1])
			}
			cur = toPx(s.Args[0])
			start = cur
		case sfnt.SegmentOpLineTo:
			next := toPx(s.Args[0])
			add(cur[0], cur[1], next[0], next[1])
			cur = next
		case sfnt.SegmentOpQuadTo:
			c1 := toPx(s.Args[0])
			p2 := toPx(s.Args[1])
			steps := curveSteps(cur, c1, p2)
			prev := cur
			for i := 1; i <= steps; i++ {
				t := float64(i) / float64(steps)
				p := quadPoint(cur, c1, p2, t)
				add(prev[0], prev[1], p[0], p[1])
				prev = p
			}
			cur = p2
		case sfnt.SegmentOpCubeTo:
			c1 := toPx(s.Args[0])
			c2 := toPx(s.Args[1])
			p3 := toPx(s.Args[2])
			steps := curveSteps(cur, c1, c2, p3)
			prev := cur
			for i := 1; i <= steps; i++ {
				t := float64(i) / float64(steps)
				p := cubePoint(cur, c1, c2, p3, t)
				add(prev[0], prev[1], p[0], p[1])
				prev = p
			}
			cur = p3
		}
	}
	if cur != start {
		add(cur[0], cur[1], start[0], start[1])
	}
	return edges, minX, minY, maxX, maxY
}

func curveSteps(pts ...[2]float64) int {
	length := 0.0
	for i := 1; i < len(pts); i++ {
		dx := pts[i][0] - pts[i-1][0]
		dy := pts[i][1] - pts[i-1][1]
		length += math.Hypot(dx, dy)
	}
	steps := int(math.Ceil(length / 3))
	if steps < 2 {
		steps = 2
	}
	if steps > 24 {
		steps = 24
	}
	return steps
}

func quadPoint(p0, p1, p2 [2]float64, t float64) [2]float64 {
	mt := 1 - t
	return [2]float64{
		mt*mt*p0[0] + 2*mt*t*p1[0] + t*t*p2[0],
		mt*mt*p0[1] + 2*mt*t*p1[1] + t*t*p2[1],
	}
}

func cubePoint(p0, p1, p2, p3 [2]float64, t float64) [2]float64 {
	mt := 1 - t
	a := mt * mt * mt
	b := 3 * mt * mt * t
	c := 3 * mt * t * t
	d := t * t * t
	return [2]float64{
		a*p0[0] + b*p1[0] + c*p2[0] + d*p3[0],
		a*p0[1] + b*p1[1] + c*p2[1] + d*p3[1],
	}
}

func isLeft(x0, y0, x1, y1, px, py float64) float64 {
	return (x1-x0)*(py-y0) - (px-x0)*(y1-y0)
}

// winding calcola il numero di avvolgimento con la regola nonzero.
func winding(edges []textEdge, px, py float64) int {
	wn := 0
	for _, e := range edges {
		if e.y0 <= py {
			if e.y1 > py && isLeft(e.x0, e.y0, e.x1, e.y1, px, py) > 0 {
				wn++
			}
		} else if e.y1 <= py && isLeft(e.x0, e.y0, e.x1, e.y1, px, py) < 0 {
			wn--
		}
	}
	return wn
}

func nearestEdgeDistance(edges []textEdge, px, py float64) float64 {
	best := math.Inf(1)
	for _, e := range edges {
		d := pointSegmentDistance(px, py, e.x0, e.y0, e.x1, e.y1)
		if d < best {
			best = d
		}
	}
	return best
}

func pointSegmentDistance(px, py, x0, y0, x1, y1 float64) float64 {
	dx := x1 - x0
	dy := y1 - y0
	den := dx*dx + dy*dy
	if den <= 1e-12 {
		return math.Hypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / den
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}
