// Comando icon genera l'icona applicativa di QRcody.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const size = 1024

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Sfondo arrotondato con gradiente verticale.
	radius := 210.0
	for y := 0; y < size; y++ {
		t := float64(y) / size
		r := lerp(37, 29, t)
		g := lerp(99, 64, t)
		b := lerp(235, 175, t)
		for x := 0; x < size; x++ {
			if !insideRounded(float64(x), float64(y), 0, 0, size, size, radius) {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}

	// Griglia QR stilizzata 21x21.
	const n = 21
	margin := 190.0
	cell := (size - 2*margin) / n
	dark := func(gx, gy int) bool {
		if finder(gx, gy) {
			return true
		}
		// Pattern deterministico.
		h := (gx*73856093 ^ gy*19349663) % 100
		return h < 44
	}
	for gy := 0; gy < n; gy++ {
		for gx := 0; gx < n; gx++ {
			if !dark(gx, gy) {
				continue
			}
			x0 := margin + float64(gx)*cell
			y0 := margin + float64(gy)*cell
			drawRoundedRect(img, x0+cell*0.08, y0+cell*0.08, cell*0.84, cell*0.84, cell*0.2, color.NRGBA{255, 255, 255, 255})
		}
	}

	// Occhi bianchi con centro blu.
	drawFinder(img, margin, margin, cell)
	drawFinder(img, margin+float64(n-7)*cell, margin, cell)
	drawFinder(img, margin, margin+float64(n-7)*cell, cell)

	f, err := os.Create("build/appicon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}

func finder(gx, gy int) bool {
	in := func(ox, oy int) bool {
		return gx >= ox && gx < ox+7 && gy >= oy && gy < oy+7
	}
	if in(0, 0) || in(14, 0) || in(0, 14) {
		return false // disegnati a parte
	}
	return false
}

func drawFinder(img *image.NRGBA, x, y, cell float64) {
	// Anello bianco 7x7, foro blu 5x5, centro bianco 3x3.
	white := color.NRGBA{255, 255, 255, 255}
	blue := color.NRGBA{37, 99, 235, 255}
	drawRoundedRect(img, x, y, cell*7, cell*7, cell*1.1, white)
	drawRoundedRect(img, x+cell, y+cell, cell*5, cell*5, cell*0.8, blue)
	drawRoundedRect(img, x+cell*2, y+cell*2, cell*3, cell*3, cell*0.5, white)
}

func drawRoundedRect(img *image.NRGBA, x, y, w, h, r float64, c color.NRGBA) {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	x1, y1 := int(math.Ceil(x+w)), int(math.Ceil(y+h))
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			if px < 0 || py < 0 || px >= size || py >= size {
				continue
			}
			if insideRounded(float64(px)+0.5, float64(py)+0.5, x, y, w, h, r) {
				img.SetNRGBA(px, py, c)
			}
		}
	}
}

func insideRounded(px, py, x, y, w, h, r float64) bool {
	if px < x || py < y || px > x+w || py > y+h {
		return false
	}
	corners := [][2]float64{{x + r, y + r}, {x + w - r, y + r}, {x + w - r, y + h - r}, {x + r, y + h - r}}
	for i, c := range corners {
		var inX, inY bool
		switch i {
		case 0:
			inX, inY = px < c[0], py < c[1]
		case 1:
			inX, inY = px > c[0], py < c[1]
		case 2:
			inX, inY = px > c[0], py > c[1]
		case 3:
			inX, inY = px < c[0], py > c[1]
		}
		if inX && inY {
			dx, dy := px-c[0], py-c[1]
			return dx*dx+dy*dy <= r*r
		}
	}
	return true
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
