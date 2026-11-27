package qr

import (
	"fmt"
	"math"
	"strings"
)

// inFinder indica se il modulo appartiene a uno dei tre finder pattern.
func inFinder(x, y, size int) bool {
	if x < 7 && y < 7 {
		return true
	}
	if x >= size-7 && y < 7 {
		return true
	}
	if x < 7 && y >= size-7 {
		return true
	}
	return false
}

// isFunctionModule indica se il modulo appartiene a una struttura funzionale
// del QR (finder, separatori, timing, allineamento o formato). Maschere e
// override non devono cancellare o deformare questi moduli.
func isFunctionModule(x, y, size int) bool {
	if x < 0 || y < 0 || x >= size || y >= size {
		return false
	}
	// Finder e separatori.
	if x <= 7 && y <= 7 || x >= size-8 && y <= 7 || x <= 7 && y >= size-8 {
		return true
	}
	// Timing pattern.
	if x == 6 || y == 6 {
		return true
	}
	// Informazioni di formato e modulo scuro.
	if y == 8 && (x <= 8 || x >= size-8) {
		return true
	}
	if x == 8 && (y <= 8 || y >= size-7) {
		return true
	}
	version := (size - 17) / 4
	positions, ok := alignmentPositions[version]
	if !ok {
		return false
	}
	for _, cx := range positions {
		for _, cy := range positions {
			dx, dy := x-cx, y-cy
			if dx >= -2 && dx <= 2 && dy >= -2 && dy <= 2 {
				return true
			}
		}
	}
	return false
}

// FunctionModule espone la protezione dei moduli funzionali all'interfaccia.
func FunctionModule(x, y, size int) bool { return isFunctionModule(x, y, size) }

// alignmentPositions contiene i centri dei pattern di allineamento per versione.
var alignmentPositions = map[int][]int{
	2:  {6, 18},
	3:  {6, 22},
	4:  {6, 26},
	5:  {6, 30},
	6:  {6, 34},
	7:  {6, 22, 38},
	8:  {6, 24, 42},
	9:  {6, 26, 46},
	10: {6, 28, 50},
	11: {6, 30, 54},
	12: {6, 32, 58},
	13: {6, 34, 62},
	14: {6, 26, 46, 66},
	15: {6, 26, 48, 70},
	16: {6, 26, 50, 74},
	17: {6, 30, 54, 78},
	18: {6, 30, 56, 82},
	19: {6, 30, 58, 86},
	20: {6, 34, 62, 90},
	21: {6, 28, 50, 72, 94},
	22: {6, 26, 50, 74, 98},
	23: {6, 30, 54, 78, 102},
	24: {6, 28, 54, 80, 106},
	25: {6, 32, 58, 84, 110},
	26: {6, 30, 58, 86, 114},
	27: {6, 34, 62, 90, 118},
	28: {6, 26, 50, 74, 98, 122},
	29: {6, 30, 54, 78, 102, 126},
	30: {6, 26, 52, 78, 104, 130},
	31: {6, 30, 56, 82, 108, 134},
	32: {6, 34, 60, 86, 112, 138},
	33: {6, 30, 58, 86, 114, 142},
	34: {6, 34, 62, 90, 118, 146},
	35: {6, 30, 54, 78, 102, 126, 150},
	36: {6, 24, 50, 76, 102, 128, 154},
	37: {6, 28, 54, 80, 106, 132, 158},
	38: {6, 32, 58, 84, 110, 136, 162},
	39: {6, 26, 54, 82, 110, 138, 166},
	40: {6, 30, 58, 86, 114, 142, 170},
}

// eyeOrigins restituisce gli angoli superiori sinistri dei tre finder.
func eyeOrigins(size int) [3][2]int {
	return [3][2]int{{0, 0}, {size - 7, 0}, {0, size - 7}}
}

// shapeContains verifica se il punto (u,v), in coordinate unitarie 0..1
// della cella, cade dentro la forma richiesta.
func shapeContains(shape string, u, v, gap, radius float64) bool {
	lo := gap / 2
	hi := 1 - gap/2
	if u < lo || u > hi || v < lo || v > hi {
		// Le forme circolari e a diamante possono comunque esistere
		// nel box: il controllo del bounding box resta valido.
		return false
	}
	half := 0.5 - gap/2
	switch shape {
	case "square", "":
		return true
	case "rounded":
		r := math.Min(radius, half)
		return roundRectContains(u, v, lo, lo, hi, hi, r, r, r, r)
	case "classy", "leaf":
		r := math.Min(radius, half)
		return roundRectContains(u, v, lo, lo, hi, hi, 0, r, 0, r)
	case "dot", "circle":
		dx, dy := u-0.5, v-0.5
		return dx*dx+dy*dy <= half*half
	case "diamond":
		return math.Abs(u-0.5)+math.Abs(v-0.5) <= half
	case "star":
		return pointInPolygon(u, v, starPoints(gap))
	case "plus":
		return pointInPolygon(u, v, plusPoints(gap))
	case "triangle":
		return pointInPolygon(u, v, trianglePoints(gap))
	case "hexagon":
		return pointInPolygon(u, v, hexPoints(gap))
	case "squircle":
		return squircleContains(u, v, half)
	case "cross":
		return pointInPolygon(u, v, crossPoints(gap))
	case "cut":
		return pointInPolygon(u, v, cutPoints(gap))
	case "octagon":
		return pointInPolygon(u, v, octagonPoints(gap))
	case "notch":
		return pointInPolygon(u, v, notchPoints(gap))
	case "burst":
		return pointInPolygon(u, v, burstPoints(gap))
	case "extra":
		r := math.Min(0.45, half)
		return roundRectContains(u, v, lo, lo, hi, hi, r, r, r, r)
	case "shield":
		r := math.Min(0.22, half)
		rb := math.Min(0.55, half)
		return roundRectContains(u, v, lo, lo, hi, hi, r, r, rb, rb)
	}
	return true
}

func roundRectContains(u, v, x0, y0, x1, y1, rTL, rTR, rBR, rBL float64) bool {
	if u < x0 || u > x1 || v < y0 || v > y1 {
		return false
	}
	type corner struct {
		r, cx, cy float64
		test      bool
	}
	corners := []corner{
		{rTL, x0 + rTL, y0 + rTL, u < x0+rTL && v < y0+rTL},
		{rTR, x1 - rTR, y0 + rTR, u > x1-rTR && v < y0+rTR},
		{rBR, x1 - rBR, y1 - rBR, u > x1-rBR && v > y1-rBR},
		{rBL, x0 + rBL, y1 - rBL, u < x0+rBL && v > y1-rBL},
	}
	for _, c := range corners {
		if c.r <= 0 || !c.test {
			continue
		}
		dx, dy := u-c.cx, v-c.cy
		if dx*dx+dy*dy > c.r*c.r {
			return false
		}
	}
	return true
}

func starPoints(gap float64) [][2]float64 {
	r := 0.5 - gap/2
	inner := r * 0.42
	pts := make([][2]float64, 0, 8)
	for i := 0; i < 8; i++ {
		ang := -math.Pi/2 + float64(i)*math.Pi/4
		rad := r
		if i%2 == 1 {
			rad = inner
		}
		pts = append(pts, [2]float64{0.5 + rad*math.Cos(ang), 0.5 + rad*math.Sin(ang)})
	}
	return pts
}

func plusPoints(gap float64) [][2]float64 {
	lo := gap / 2
	hi := 1 - gap/2
	a := 0.5 - 0.19
	b := 0.5 + 0.19
	return [][2]float64{
		{lo, a}, {a, a}, {a, lo}, {b, lo}, {b, a}, {hi, a},
		{hi, b}, {b, b}, {b, hi}, {a, hi}, {a, b}, {lo, b},
	}
}

func trianglePoints(gap float64) [][2]float64 {
	r := 0.5 - gap/2
	pts := make([][2]float64, 0, 3)
	for i := 0; i < 3; i++ {
		ang := -math.Pi/2 + float64(i)*2*math.Pi/3
		pts = append(pts, [2]float64{0.5 + r*math.Cos(ang), 0.5 + r*math.Sin(ang)})
	}
	return pts
}

func hexPoints(gap float64) [][2]float64 {
	r := 0.5 - gap/2
	pts := make([][2]float64, 0, 6)
	for i := 0; i < 6; i++ {
		ang := -math.Pi/2 + float64(i)*math.Pi/3
		pts = append(pts, [2]float64{0.5 + r*math.Cos(ang), 0.5 + r*math.Sin(ang)})
	}
	return pts
}

// squircleContains verifica la superellisse |x|^4 + |y|^4 <= r^4.
func squircleContains(u, v, r float64) bool {
	dx := math.Abs(u - 0.5)
	dy := math.Abs(v - 0.5)
	return math.Pow(dx, 4)+math.Pow(dy, 4) <= math.Pow(r, 4)
}

// crossPoints è una croce a X (più ruotato di 45°).
func crossPoints(gap float64) [][2]float64 {
	return rotatePoints(plusPoints(gap), 45)
}

// cutPoints è un rettangolo con l'angolo superiore destro tagliato.
func cutPoints(gap float64) [][2]float64 {
	lo := gap / 2
	hi := 1 - gap/2
	c := 0.28 * (hi - lo)
	return [][2]float64{
		{lo, lo}, {hi - c, lo}, {hi, lo + c}, {hi, hi}, {lo, hi},
	}
}

// octagonPoints descrive un quadrato con gli angoli smussati.
func octagonPoints(gap float64) [][2]float64 {
	lo := gap / 2
	hi := 1 - gap/2
	c := (hi - lo) * 0.29
	return [][2]float64{
		{lo + c, lo}, {hi - c, lo}, {hi, lo + c}, {hi, hi - c},
		{hi - c, hi}, {lo + c, hi}, {lo, hi - c}, {lo, lo + c},
	}
}

// notchPoints descrive un esagono asimmetrico con due angoli tagliati.
func notchPoints(gap float64) [][2]float64 {
	lo := gap / 2
	hi := 1 - gap/2
	c := (hi - lo) * 0.36
	return [][2]float64{
		{lo, lo}, {hi, lo}, {hi, hi - c}, {hi - c, hi}, {lo, hi}, {lo, lo + c},
	}
}

// burstPoints descrive una stella a dodici punte con nucleo pieno.
func burstPoints(gap float64) [][2]float64 {
	r := 0.5 - gap/2
	inner := r * 0.7
	pts := make([][2]float64, 0, 24)
	for i := 0; i < 24; i++ {
		ang := -math.Pi/2 + float64(i)*math.Pi/12
		rad := r
		if i%2 == 1 {
			rad = inner
		}
		pts = append(pts, [2]float64{0.5 + rad*math.Cos(ang), 0.5 + rad*math.Sin(ang)})
	}
	return pts
}

func pointInPolygon(x, y float64, pts [][2]float64) bool {
	inside := false
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		xi, yi := pts[i][0], pts[i][1]
		xj, yj := pts[j][0], pts[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}

// rotateUnit ruota il punto (u,v) attorno al centro (0.5,0.5) di -deg gradi.
func rotateUnit(u, v, deg float64) (float64, float64) {
	if deg == 0 {
		return u, v
	}
	rad := -deg * math.Pi / 180
	du, dv := u-0.5, v-0.5
	return 0.5 + du*math.Cos(rad) - dv*math.Sin(rad),
		0.5 + du*math.Sin(rad) + dv*math.Cos(rad)
}

// shapeContainsRot applica la rotazione alle sole forme poligonali.
func shapeContainsRot(shape string, u, v, gap, radius, rotation float64) bool {
	var pts [][2]float64
	switch shape {
	case "diamond":
		half := 0.5 - gap/2
		pts = [][2]float64{{0.5, 0.5 - half}, {0.5 + half, 0.5}, {0.5, 0.5 + half}, {0.5 - half, 0.5}}
	case "plus":
		pts = plusPoints(gap)
	case "hexagon":
		pts = hexPoints(gap)
	default:
		return shapeContains(shape, u, v, gap, radius)
	}
	return pointInPolygon(u, v, rotatePoints(pts, rotation))
}

func rotatePoints(pts [][2]float64, deg float64) [][2]float64 {
	if deg == 0 {
		return pts
	}
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		u, v := rotateUnit(p[0], p[1], deg)
		out[i] = [2]float64{u, v}
	}
	return out
}

// ---- Generazione di path SVG ----

func f(v float64) string {
	return strconvF(v, 3)
}

func strconvF(v float64, prec int) string {
	s := fmt.Sprintf("%.*f", prec, v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		s = "0"
	}
	return s
}

func pt(x, y float64) string { return f(x) + "," + f(y) }

func rectPath(x0, y0, x1, y1 float64) string {
	return "M" + pt(x0, y0) + "H" + f(x1) + "V" + f(y1) + "H" + f(x0) + "Z"
}

func roundRectPath(x0, y0, x1, y1, rTL, rTR, rBR, rBL float64) string {
	var b strings.Builder
	b.WriteString("M" + pt(x0+rTL, y0))
	b.WriteString("L" + pt(x1-rTR, y0))
	if rTR > 0 {
		b.WriteString("A" + f(rTR) + "," + f(rTR) + " 0 0 1 " + pt(x1, y0+rTR))
	}
	b.WriteString("L" + pt(x1, y1-rBR))
	if rBR > 0 {
		b.WriteString("A" + f(rBR) + "," + f(rBR) + " 0 0 1 " + pt(x1-rBR, y1))
	}
	b.WriteString("L" + pt(x0+rBL, y1))
	if rBL > 0 {
		b.WriteString("A" + f(rBL) + "," + f(rBL) + " 0 0 1 " + pt(x0, y1-rBL))
	}
	b.WriteString("L" + pt(x0, y0+rTL))
	if rTL > 0 {
		b.WriteString("A" + f(rTL) + "," + f(rTL) + " 0 0 1 " + pt(x0+rTL, y0))
	}
	b.WriteString("Z")
	return b.String()
}

func circlePath(cx, cy, r float64) string {
	return "M" + pt(cx-r, cy) +
		"A" + f(r) + "," + f(r) + " 0 1 1 " + pt(cx+r, cy) +
		"A" + f(r) + "," + f(r) + " 0 1 1 " + pt(cx-r, cy) + "Z"
}

func polyPath(pts [][2]float64) string {
	var b strings.Builder
	b.WriteString("M" + pt(pts[0][0], pts[0][1]))
	for _, p := range pts[1:] {
		b.WriteString("L" + pt(p[0], p[1]))
	}
	b.WriteString("Z")
	return b.String()
}

// modulePath restituisce il path SVG della forma nel modulo (x,y),
// con coordinate in unità modulo.
func modulePath(shape string, x, y int, gap, radius float64) string {
	lo := gap / 2
	hi := 1 - gap/2
	ox, oy := float64(x), float64(y)
	half := 0.5 - gap/2
	switch shape {
	case "square", "":
		return rectPath(ox+lo, oy+lo, ox+hi, oy+hi)
	case "rounded":
		r := math.Min(radius, half)
		return roundRectPath(ox+lo, oy+lo, ox+hi, oy+hi, r, r, r, r)
	case "classy", "leaf":
		r := math.Min(radius, half)
		return roundRectPath(ox+lo, oy+lo, ox+hi, oy+hi, 0, r, 0, r)
	case "dot", "circle":
		return circlePath(ox+0.5, oy+0.5, half)
	case "diamond":
		pts := [][2]float64{
			{ox + 0.5, oy + lo}, {ox + hi, oy + 0.5},
			{ox + 0.5, oy + hi}, {ox + lo, oy + 0.5},
		}
		return polyPath(pts)
	case "star":
		pts := starPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "plus":
		pts := plusPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "triangle":
		pts := trianglePoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "hexagon":
		pts := hexPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "squircle":
		return squirclePath(ox+0.5, oy+0.5, half, half)
	case "cross":
		pts := crossPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "cut":
		pts := cutPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "octagon":
		pts := octagonPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "notch":
		pts := notchPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "burst":
		pts := burstPoints(gap)
		for i := range pts {
			pts[i][0] += ox
			pts[i][1] += oy
		}
		return polyPath(pts)
	case "shield":
		r := math.Min(0.22, half)
		rb := math.Min(0.55, half)
		return roundRectPath(ox+lo, oy+lo, ox+hi, oy+hi, r, r, rb, rb)
	case "extra":
		r := math.Min(0.45, half)
		return roundRectPath(ox+lo, oy+lo, ox+hi, oy+hi, r, r, r, r)
	}
	return rectPath(ox+lo, oy+lo, ox+hi, oy+hi)
}

// squirclePath approssima una superellisse con un poligono.
func squirclePath(cx, cy, rx, ry float64) string {
	const steps = 72
	pts := make([][2]float64, 0, steps)
	for i := 0; i < steps; i++ {
		ang := 2 * math.Pi * float64(i) / steps
		c, s := math.Cos(ang), math.Sin(ang)
		x := math.Copysign(math.Pow(math.Abs(c), 0.5), c)
		y := math.Copysign(math.Pow(math.Abs(s), 0.5), s)
		pts = append(pts, [2]float64{cx + rx*x, cy + ry*y})
	}
	return polyPath(pts)
}

// modulePathRot genera il path del modulo applicando la rotazione.
func modulePathRot(shape string, x, y int, gap, radius, rotation float64) string {
	if rotation == 0 {
		return modulePath(shape, x, y, gap, radius)
	}
	ox, oy := float64(x), float64(y)
	var pts [][2]float64
	switch shape {
	case "diamond":
		half := 0.5 - gap/2
		pts = [][2]float64{{0.5, 0.5 - half}, {0.5 + half, 0.5}, {0.5, 0.5 + half}, {0.5 - half, 0.5}}
	case "plus":
		pts = plusPoints(gap)
	case "hexagon":
		pts = hexPoints(gap)
	default:
		return modulePath(shape, x, y, gap, radius)
	}
	pts = rotatePoints(pts, rotation)
	for i := range pts {
		pts[i][0] += ox
		pts[i][1] += oy
	}
	return polyPath(pts)
}

// eyeOuterContainsRot e eyeBallContainsRot ruotano il punto di campionamento.
func eyeOuterContainsRot(shape string, u, v, rotation float64) bool {
	u, v = rotateUnit(u, v, rotation)
	return eyeOuterContains(shape, u, v)
}

func eyeBallContainsRot(shape string, u, v, rotation float64) bool {
	u, v = rotateUnit(u, v, rotation)
	return eyeBallContains(shape, u, v)
}

// eyeOuterPath restituisce il path del bordo del finder, con il foro
// interno (fill-rule evenodd).
func eyeOuterPath(shape string, x, y int) string {
	return eyeOuterPathT(shape, x, y, 1)
}

// eyeOuterPathT disegna il bordo del finder con uno spessore in moduli.
func eyeOuterPathT(shape string, x, y int, thickness float64) string {
	t := clamp(thickness, 0.9, 1.1)
	ox, oy := float64(x), float64(y)
	outer := shapePathInBox(shape, ox, oy, 7)
	hole := shapePathInBox(shape, ox+t, oy+t, 7-2*t)
	return outer + hole
}

// eyeBallPath restituisce il path della pupilla del finder.
func eyeBallPath(shape string, x, y int) string {
	return shapePathInBox(shape, float64(x+2), float64(y+2), 3)
}

func shapePathInBox(shape string, x, y, box float64) string {
	switch shape {
	case "square", "":
		return rectPath(x, y, x+box, y+box)
	case "rounded":
		r := box * 0.18
		return roundRectPath(x, y, x+box, y+box, r, r, r, r)
	case "circle":
		return circlePath(x+box/2, y+box/2, box/2)
	case "leaf":
		r := box * 0.32
		return roundRectPath(x, y, x+box, y+box, 0, r, 0, r)
	case "shield":
		return roundRectPath(x, y, x+box, y+box, box*0.12, box*0.12, box*0.5, box*0.5)
	case "diamond":
		return polyPath([][2]float64{
			{x + box/2, y}, {x + box, y + box/2},
			{x + box/2, y + box}, {x, y + box/2},
		})
	case "star":
		return scaledPoly(starPoints(0), x, y, box)
	case "hexagon":
		return scaledPoly(hexPoints(0), x, y, box)
	case "triangle":
		return scaledPoly(trianglePoints(0), x, y, box)
	case "extra":
		r := box * 0.45
		return roundRectPath(x, y, x+box, y+box, r, r, r, r)
	case "cut":
		c := box * 0.28
		return polyPath([][2]float64{
			{x, y}, {x + box - c, y}, {x + box, y + c}, {x + box, y + box}, {x, y + box},
		})
	case "squircle":
		return squirclePath(x+box/2, y+box/2, box/2, box/2)
	case "cross":
		return scaledPoly(crossPoints(0), x, y, box)
	}
	return rectPath(x, y, x+box, y+box)
}

func scaledPoly(pts [][2]float64, x, y, box float64) string {
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{x + p[0]*box, y + p[1]*box}
	}
	return polyPath(out)
}

// eyeOuterContains verifica se il punto, in coordinate unitarie del box
// del finder (7x7), cade nel bordo.
func eyeOuterContains(shape string, u, v float64) bool {
	return eyeOuterContainsT(shape, u, v, 0, 1)
}

// eyeOuterContainsT applica rotazione e spessore al bordo del finder.
func eyeOuterContainsT(shape string, u, v, rotation, thickness float64) bool {
	u, v = rotateUnit(u, v, rotation)
	if !shapeContains(shape, u, v, 0, 0.35) {
		return false
	}
	t := clamp(thickness, 0.9, 1.1)
	hole := 7 - 2*t
	if hole <= 0 {
		return true
	}
	hu := (u*7 - t) / hole
	hv := (v*7 - t) / hole
	if hu >= 0 && hu <= 1 && hv >= 0 && hv <= 1 {
		if shapeContains(shape, hu, hv, 0, 0.35) {
			return false
		}
	}
	return true
}

// eyeBallContains verifica se il punto cade nella pupilla 3x3.
func eyeBallContains(shape string, u, v float64) bool {
	bu := (u*7 - 2) / 3
	bv := (v*7 - 2) / 3
	if bu < 0 || bu > 1 || bv < 0 || bv > 1 {
		return false
	}
	return shapeContains(shape, bu, bv, 0, 0.35)
}

// ---- Moduli connessi ----

func connectedRadii(hasN, hasS, hasW, hasE bool) (rTL, rTR, rBR, rBL float64) {
	const r = 0.5
	rTL, rTR, rBR, rBL = r, r, r, r
	if hasN || hasW {
		rTL = 0
	}
	if hasN || hasE {
		rTR = 0
	}
	if hasS || hasE {
		rBR = 0
	}
	if hasS || hasW {
		rBL = 0
	}
	return
}

// connectedModulePath fonde il modulo con i vicini arrotondando solo
// gli angoli esposti.
func connectedModulePath(x, y int, hasN, hasS, hasW, hasE bool) string {
	rTL, rTR, rBR, rBL := connectedRadii(hasN, hasS, hasW, hasE)
	return roundRectPath(float64(x), float64(y), float64(x+1), float64(y+1), rTL, rTR, rBR, rBL)
}

func connectedContains(hasN, hasS, hasW, hasE bool, u, v float64) bool {
	rTL, rTR, rBR, rBL := connectedRadii(hasN, hasS, hasW, hasE)
	return roundRectContains(u, v, 0, 0, 1, 1, rTL, rTR, rBR, rBL)
}

// ---- Jitter deterministico ----

// moduleJitter restituisce uno scostamento riproducibile per il modulo.
// dx e dy sono in unità modulo, rot in gradi.
func moduleJitter(x, y int, amount float64) (dx, dy, rot float64) {
	if amount <= 0 {
		return 0, 0, 0
	}
	h := uint32(x+1)*0x9E3779B1 ^ uint32(y+1)*0x85EBCA77
	h ^= h >> 15
	h *= 0x2545F491
	h ^= h >> 13
	h *= 0x27D4EB2F
	h ^= h >> 16
	r1 := float64(h&0x3FF) / 1023
	r2 := float64((h>>10)&0x3FF) / 1023
	r3 := float64((h>>20)&0x3FF) / 1023
	dx = (r1 - 0.5) * amount * 0.55
	dy = (r2 - 0.5) * amount * 0.55
	rot = (r3 - 0.5) * amount * 120
	return
}

// ---- Forme della scheda ----

func ellipsePath(cx, cy, rx, ry float64) string {
	return "M" + pt(cx-rx, cy) +
		"A" + f(rx) + "," + f(ry) + " 0 1 1 " + pt(cx+rx, cy) +
		"A" + f(rx) + "," + f(ry) + " 0 1 1 " + pt(cx-rx, cy) + "Z"
}

// canvasPath restituisce il contorno della scheda in coordinate pixel.
func canvasPath(shape string, w, h, radius float64) string {
	switch shape {
	case "circle":
		return ellipsePath(w/2, h/2, w/2, h/2)
	case "squircle":
		return squirclePath(w/2, h/2, w/2, h/2)
	case "arch":
		return "M0," + f(h) + "L0," + f(h/2) +
			"A" + f(w/2) + "," + f(h/2) + " 0 0 1 " + pt(w, h/2) +
			"L" + pt(w, h) + "Z"
	case "ticket":
		rn := math.Min(w, h) * 0.07
		return "M0,0H" + f(w) + "V" + f(h/2-rn) +
			"A" + f(rn) + "," + f(rn) + " 0 0 0 " + pt(w, h/2+rn) +
			"V" + f(h) + "H0V" + f(h/2+rn) +
			"A" + f(rn) + "," + f(rn) + " 0 0 0 " + pt(0, h/2-rn) + "Z"
	case "hexagon":
		return polyPath([][2]float64{
			{w * 0.25, 0}, {w * 0.75, 0}, {w, h / 2},
			{w * 0.75, h}, {w * 0.25, h}, {0, h / 2},
		})
	case "rounded":
		r := math.Min(w, h) * radius
		if r <= 0 {
			return rectPath(0, 0, w, h)
		}
		return roundRectPath(0, 0, w, h, r, r, r, r)
	}
	return rectPath(0, 0, w, h)
}

// canvasContains verifica il punto normalizzato (0..1) dentro la scheda.
// aspect è larghezza/altezza.
func canvasContains(shape string, u, v, radius, aspect float64) bool {
	if u < 0 || u > 1 || v < 0 || v > 1 {
		return false
	}
	switch shape {
	case "circle":
		dx, dy := (u-0.5)*2, (v-0.5)*2
		return dx*dx+dy*dy <= 1
	case "squircle":
		return math.Pow(math.Abs(u-0.5)*2, 4)+math.Pow(math.Abs(v-0.5)*2, 4) <= 1
	case "arch":
		if v >= 0.5 {
			return true
		}
		dx, dy := (u-0.5)*2, (v-0.5)*2
		return dx*dx+dy*dy <= 1
	case "ticket":
		rny := 0.09 * aspect
		if dx, dy := u/0.09, (v-0.5)/rny; dx*dx+dy*dy <= 1 {
			return false
		}
		if dx, dy := (u-1)/0.09, (v-0.5)/rny; dx*dx+dy*dy <= 1 {
			return false
		}
		return true
	case "hexagon":
		return pointInPolygon(u, v, [][2]float64{
			{0.25, 0}, {0.75, 0}, {1, 0.5}, {0.75, 1}, {0.25, 1}, {0, 0.5},
		})
	case "rounded":
		rx := radius * math.Min(1, 1/aspect)
		ry := radius * math.Min(aspect, 1)
		if rx <= 0 {
			return true
		}
		if u < rx && v < ry {
			return sq((rx-u)/rx)+sq((ry-v)/ry) <= 1
		}
		if u > 1-rx && v < ry {
			return sq((u-(1-rx))/rx)+sq((ry-v)/ry) <= 1
		}
		if u > 1-rx && v > 1-ry {
			return sq((u-(1-rx))/rx)+sq((v-(1-ry))/ry) <= 1
		}
		if u < rx && v > 1-ry {
			return sq((rx-u)/rx)+sq((v-(1-ry))/ry) <= 1
		}
		return true
	}
	return true
}
