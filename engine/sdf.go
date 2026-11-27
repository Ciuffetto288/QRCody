package engine

import "math"

// SDF è una funzione di distanza con segno nel box unitario 0..1.
// La distanza è negativa all'interno della forma e positiva all'esterno.
type SDF func(u, v float64) float64

// Coverage converte una distanza con segno in copertura anti-aliased.
// unit è la dimensione in pixel del box unitario: la transizione avviene
// su un pixel, indipendentemente dalla risoluzione.
func Coverage(d, unit float64) float32 {
	return Clamp32(float32(0.5-d*unit), 0, 1)
}

func SDBox(px, py, bx, by float64) float64 {
	dx := math.Abs(px) - bx
	dy := math.Abs(py) - by
	out := math.Hypot(math.Max(dx, 0), math.Max(dy, 0))
	in := math.Min(math.Max(dx, dy), 0)
	return out + in
}

func SDCircle(px, py, r float64) float64 {
	return math.Hypot(px, py) - r
}

// SDRoundBox4 è la distanza con segno da un rettangolo con quattro raggi
// d'angolo indipendenti. px,py sono centrati; half è la metà del lato.
func SDRoundBox4(px, py, half, rTL, rTR, rBR, rBL float64) float64 {
	r := rTL
	switch {
	case px >= 0 && py < 0:
		r = rTR
	case px >= 0 && py >= 0:
		r = rBR
	case px < 0 && py >= 0:
		r = rBL
	}
	if r > half {
		r = half
	}
	qx := math.Abs(px) - half + r
	qy := math.Abs(py) - half + r
	out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	in := math.Min(math.Max(qx, qy), 0)
	return out + in - r
}

// SDPolygon calcola la distanza con segno da un poligono.
func SDPolygon(x, y float64, pts [][2]float64) float64 {
	if len(pts) < 3 {
		return 1
	}
	d := (x-pts[0][0])*(x-pts[0][0]) + (y-pts[0][1])*(y-pts[0][1])
	s := 1.0
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		ex := pts[j][0] - pts[i][0]
		ey := pts[j][1] - pts[i][1]
		wx := x - pts[i][0]
		wy := y - pts[i][1]
		t := (wx*ex + wy*ey) / (ex*ex + ey*ey + 1e-12)
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		bx := wx - ex*t
		by := wy - ey*t
		if v := bx*bx + by*by; v < d {
			d = v
		}
		c1 := y >= pts[i][1]
		c2 := y < pts[j][1]
		c3 := ex*wy > ey*wx
		if (c1 && c2 && c3) || (!c1 && !c2 && !c3) {
			s = -s
		}
		j = i
	}
	return s * math.Sqrt(d)
}

// RoundedRectPoly approssima un rettangolo con angoli arrotondati.
func RoundedRectPoly(x0, y0, x1, y1, rTL, rTR, rBR, rBL float64) [][2]float64 {
	pts := make([][2]float64, 0, 40)
	arc := func(cx, cy, r, a0, a1 float64) {
		if r <= 0 {
			pts = append(pts, [2]float64{cx, cy})
			return
		}
		steps := 6
		for i := 0; i <= steps; i++ {
			a := a0 + (a1-a0)*float64(i)/float64(steps)
			pts = append(pts, [2]float64{cx + r*math.Cos(a), cy + r*math.Sin(a)})
		}
	}
	// Alto-sinistra, alto-destra, basso-destra, basso-sinistra.
	arc(x0+rTL, y0+rTL, rTL, math.Pi, 1.5*math.Pi)
	arc(x1-rTR, y0+rTR, rTR, 1.5*math.Pi, 2*math.Pi)
	arc(x1-rBR, y1-rBR, rBR, 0, 0.5*math.Pi)
	arc(x0+rBL, y1-rBL, rBL, 0.5*math.Pi, math.Pi)
	return pts
}
