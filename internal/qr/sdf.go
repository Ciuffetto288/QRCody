package qr

import (
	"math"

	"github.com/Ciuffetto288/QRCody/engine"
)

// shapeSDF mappa i nomi delle forme QR sulle primitive del motore.
// Le forme restano dominio QR: il motore conosce solo box, cerchi,
// rettangoli con raggi indipendenti e poligoni.
func shapeSDF(shape string, gap, radius float64) func(u, v float64) float64 {
	if fn := lookupShape(shape); fn != nil {
		return fn(gap, radius)
	}
	lo := gap / 2
	half := 0.5 - lo
	if half < 0.02 {
		half = 0.02
	}
	r := math.Min(radius, half)
	switch shape {
	case "square", "":
		return func(u, v float64) float64 {
			return engine.SDBox(u-0.5, v-0.5, half, half)
		}
	case "rounded":
		inner := half - r
		if inner < 0.01 {
			inner = 0.01
		}
		return func(u, v float64) float64 {
			return engine.SDBox(u-0.5, v-0.5, inner, inner) - r
		}
	case "dot", "circle":
		return func(u, v float64) float64 {
			return engine.SDCircle(u-0.5, v-0.5, half)
		}
	case "diamond":
		return func(u, v float64) float64 {
			return (math.Abs(u-0.5) + math.Abs(v-0.5) - half) / math.Sqrt2
		}
	case "squircle":
		n := 4.0
		return func(u, v float64) float64 {
			x := math.Abs(u-0.5) / half
			y := math.Abs(v-0.5) / half
			return (math.Pow(x, n) + math.Pow(y, n) - 1) * half / n
		}
	case "classy", "leaf":
		return func(u, v float64) float64 {
			return engine.SDPolygon(u, v, engine.RoundedRectPoly(lo, lo, 1-lo, 1-lo, 0, r, 0, r))
		}
	case "shield":
		rb := math.Min(0.55, half)
		return func(u, v float64) float64 {
			return engine.SDPolygon(u, v, engine.RoundedRectPoly(lo, lo, 1-lo, 1-lo, r, r, rb, rb))
		}
	case "extra":
		rr := math.Min(0.45, half)
		return func(u, v float64) float64 {
			return engine.SDPolygon(u, v, engine.RoundedRectPoly(lo, lo, 1-lo, 1-lo, rr, rr, rr, rr))
		}
	case "plus":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, plusPoints(gap)) }
	case "star":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, starPoints(gap)) }
	case "triangle":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, trianglePoints(gap)) }
	case "hexagon":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, hexPoints(gap)) }
	case "cross":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, crossPoints(gap)) }
	case "cut":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, cutPoints(gap)) }
	case "octagon":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, octagonPoints(gap)) }
	case "notch":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, notchPoints(gap)) }
	case "burst":
		return func(u, v float64) float64 { return engine.SDPolygon(u, v, burstPoints(gap)) }
	}
	return func(u, v float64) float64 {
		return engine.SDBox(u-0.5, v-0.5, half, half)
	}
}
