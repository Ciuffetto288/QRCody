package qr

import (
	"math"
	"strings"

	"github.com/go-pdf/fpdf"
)

// vectorShapeOK indica se una forma può essere disegnata in modo vettoriale
// senza perdere fedeltà rispetto al motore raster.
func vectorShapeOK(shape string) bool {
	switch shape {
	case "", "square", "rounded", "dot", "circle", "squircle", "diamond", "hexagon", "classy", "leaf", "shield",
		"star", "plus", "triangle", "cross", "cut", "octagon", "notch", "burst", "extra":
		return true
	}
	return false
}

// canVector decide se un elemento può essere stampato in PDF vettoriale.
// Le personalizzazioni che richiedono raster (texture, effetti del Motore creativo,
// pattern, ombre, schede non quadrate, logo) ricadono automaticamente
// sull'immagine ad alta risoluzione.
func canVector(st Style) bool {
	st.Normalize()
	if st.Creative.Enabled || st.Transparent || st.Shadow.Enabled {
		return false
	}
	if st.Creative.Texture.Type != "" && st.Creative.Texture.Type != "none" {
		return false
	}
	if st.Pattern.Type != "" && st.Pattern.Type != "none" {
		return false
	}
	if st.Logo.Enabled && strings.TrimSpace(st.Logo.Data) != "" {
		return false
	}
	if st.CanvasShape != "" && st.CanvasShape != "square" {
		return false
	}
	if st.BGradient.Enabled || st.ModuleJitter > 0 || st.ModuleRotation != 0 || st.EyeRotation != 0 {
		return false
	}
	if needsRasterGradient(st) {
		return false
	}
	if !vectorShapeOK(st.ModuleShape) || !vectorShapeOK(st.EyeFrame) || !vectorShapeOK(st.EyeBall) {
		return false
	}
	return true
}

func pdfColor(c Color) (int, int, int) {
	r, g, b, _ := c.RGBA()
	return int(r), int(g), int(b)
}

// fillShapePDF disegna una forma piena in un riquadro di lato unit.
func fillShapePDF(pdf *fpdf.Fpdf, shape string, x, y, unit, gap, radius float64) {
	half := (0.5 - gap/2) * unit
	cx := x + unit/2
	cy := y + unit/2
	size := half * 2
	if size <= 0.001 {
		return
	}
	switch shape {
	case "dot", "circle":
		pdf.Circle(cx, cy, half, "F")
	case "diamond":
		pdf.Polygon([]fpdf.PointType{
			{X: cx, Y: cy - half},
			{X: cx + half, Y: cy},
			{X: cx, Y: cy + half},
			{X: cx - half, Y: cy},
		}, "F")
	case "hexagon":
		pts := make([]fpdf.PointType, 0, 6)
		for i := 0; i < 6; i++ {
			a := math.Pi/180*60*float64(i) - math.Pi/2
			pts = append(pts, fpdf.PointType{X: cx + half*math.Cos(a), Y: cy + half*math.Sin(a)})
		}
		pdf.Polygon(pts, "F")
	case "rounded", "squircle":
		r := math.Min(radius, 0.5) * unit
		if shape == "squircle" {
			r = half * 0.9
		}
		if r > size/2 {
			r = size / 2
		}
		if r < 0.01 {
			pdf.Rect(x+gap/2*unit, y+gap/2*unit, size, size, "F")
			return
		}
		pdf.RoundedRect(x+gap/2*unit, y+gap/2*unit, size, size, r, "1234", "F")
	case "classy", "leaf":
		r := math.Min(radius, 0.5) * unit
		if r <= 0.01 {
			r = size * 0.32
		}
		if r > size/2 {
			r = size / 2
		}
		pdf.RoundedRectExt(x+gap/2*unit, y+gap/2*unit, size, size, r, 0, r, 0, "F")
	case "shield":
		r := math.Min(radius, 0.5) * unit
		if r <= 0.01 {
			r = size * 0.24
		}
		pdf.RoundedRectExt(x+gap/2*unit, y+gap/2*unit, size, size, r, r, 0, 0, "F")
	case "star", "plus", "triangle", "cross", "cut", "octagon", "notch", "burst":
		pts := shapePointsPDF(shape, gap)
		poly := make([]fpdf.PointType, 0, len(pts))
		for _, p := range pts {
			poly = append(poly, fpdf.PointType{X: x + p[0]*unit, Y: y + p[1]*unit})
		}
		pdf.Polygon(poly, "F")
	case "extra":
		r := half * 0.9
		pdf.RoundedRect(x+gap/2*unit, y+gap/2*unit, size, size, r, "1234", "F")
	default:
		pdf.Rect(x+gap/2*unit, y+gap/2*unit, size, size, "F")
	}
}

// shapePointsPDF restituisce i vertici in coordinate unit per le forme
// poligonali, così PDF e Motore creativo usano la stessa geometria.
func shapePointsPDF(shape string, gap float64) [][2]float64 {
	switch shape {
	case "star":
		return starPoints(gap)
	case "plus":
		return plusPoints(gap)
	case "triangle":
		return trianglePoints(gap)
	case "cross":
		return crossPoints(gap)
	case "cut":
		return cutPoints(gap)
	case "octagon":
		return octagonPoints(gap)
	case "notch":
		return notchPoints(gap)
	case "burst":
		return burstPoints(gap)
	}
	return nil
}

// eyeOriginsPDF restituisce gli angoli superiori sinistri dei tre finder.
func eyeOriginsPDF(size int) [][2]int {
	return [][2]int{{0, 0}, {size - 7, 0}, {0, size - 7}}
}

// drawVectorQR disegna il codice in PDF vettoriale. Restituisce false se lo
// stile non è compatibile, così il chiamante può ricadere sul raster.
func drawVectorQR(pdf *fpdf.Fpdf, payload string, st Style, x, y, size float64) bool {
	st.Normalize()
	if !canVector(st) {
		return false
	}
	m, err := Encode(payload, st.ECC)
	if err != nil {
		return false
	}
	total := m.Size + 2*st.QuietZone
	if total <= 0 {
		return false
	}
	unit := size / float64(total)
	sampler := newGradientSampler(st.Gradient)

	// Sfondo e bordo della scheda.
	br, bgc, bb := pdfColor(st.BG)
	pdf.SetFillColor(br, bgc, bb)
	pdf.Rect(x, y, size, size, "F")
	if st.Border.Enabled {
		lr, lg, lb := pdfColor(st.Border.Color)
		pdf.SetDrawColor(lr, lg, lb)
		pdf.SetLineWidth(math.Max(0.1, st.Border.Width*unit))
		if st.Border.Dashed {
			pdf.SetDashPattern([]float64{1.2, 0.9}, 0)
		}
		pdf.Rect(x, y, size, size, "D")
		if st.Border.Dashed {
			pdf.SetDashPattern([]float64{}, 0)
		}
	}

	// Moduli normali (i finder vengono ridisegnati a parte).
	inEye := func(mx, my int) bool {
		for _, o := range eyeOriginsPDF(m.Size) {
			if mx >= o[0] && mx < o[0]+7 && my >= o[1] && my < o[1]+7 {
				return true
			}
		}
		return false
	}
	shape := st.ModuleShape
	if shape == "" {
		shape = "square"
	}
	for my := 0; my < m.Size; my++ {
		for mx := 0; mx < m.Size; mx++ {
			if !m.At(mx, my) || inEye(mx, my) {
				continue
			}
			u := (float64(mx) + 0.5 + float64(st.QuietZone)) / float64(total)
			v := (float64(my) + 0.5 + float64(st.QuietZone)) / float64(total)
			r, g, b, _ := moduleColor(st, sampler, u, v)
			pdf.SetFillColor(int(r), int(g), int(b))
			px := x + float64(mx+st.QuietZone)*unit
			py := y + float64(my+st.QuietZone)*unit
			fillShapePDF(pdf, shape, px, py, unit, st.ModuleGap, st.ModuleRadius)
		}
	}

	// Finder con forma e spessore personalizzati.
	eyeFrame := st.EyeFrame
	if eyeFrame == "" {
		eyeFrame = "square"
	}
	eyeBall := st.EyeBall
	if eyeBall == "" {
		eyeBall = "square"
	}
	t := clamp(st.EyeThickness, 0.9, 1.1)
	holeScale := (7 - 2*t) / 7
	holeOff := t / 7
	for _, o := range eyeOriginsPDF(m.Size) {
		ox := float64(o[0] + st.QuietZone)
		oy := float64(o[1] + st.QuietZone)
		cx := x + (ox+3.5)*unit
		cy := y + (oy+3.5)*unit
		eyeUnit := 7 * unit

		// Cornice esterna.
		if st.UseEyeColors {
			r, g, b := pdfColor(st.EyeOuter)
			pdf.SetFillColor(r, g, b)
		} else {
			u := (ox + 3.5) / float64(total)
			v := (oy + 3.5) / float64(total)
			r, g, b, _ := moduleColor(st, sampler, u, v)
			pdf.SetFillColor(int(r), int(g), int(b))
		}
		fillShapePDF(pdf, eyeFrame, cx-eyeUnit/2, cy-eyeUnit/2, eyeUnit, 0, 0.35)

		// Foro interno con il colore di sfondo.
		br, bgc, bb := pdfColor(st.BG)
		pdf.SetFillColor(br, bgc, bb)
		hole := eyeUnit * holeScale
		off := eyeUnit * holeOff
		fillShapePDF(pdf, eyeFrame, cx-eyeUnit/2+off, cy-eyeUnit/2+off, hole, 0, 0.35)

		// Pallino centrale.
		if st.UseEyeColors {
			r, g, b := pdfColor(st.EyeInner)
			pdf.SetFillColor(r, g, b)
		} else {
			u := (ox + 3.5) / float64(total)
			v := (oy + 3.5) / float64(total)
			r, g, b, _ := moduleColor(st, sampler, u, v)
			pdf.SetFillColor(int(r), int(g), int(b))
		}
		ball := 3 * unit
		fillShapePDF(pdf, eyeBall, cx-ball/2, cy-ball/2, ball, 0, 0.35)
	}
	return true
}
