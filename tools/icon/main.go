// Comando icon genera l'icona applicativa di QRcody e il logo vettoriale.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
)

const size = 1024

// Parametri condivisi tra PNG e SVG: una sola geometria per icona e logo.
const (
	cornerRadius = 210.0
	grid         = 21
	gridMargin   = 190.0
)

var cell = (size - 2*gridMargin) / grid

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Sfondo arrotondato con gradiente verticale.
	for y := 0; y < size; y++ {
		t := float64(y) / size
		r := lerp(37, 29, t)
		g := lerp(99, 64, t)
		b := lerp(235, 175, t)
		for x := 0; x < size; x++ {
			if !insideRounded(float64(x), float64(y), 0, 0, size, size, cornerRadius) {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}

	// Griglia QR stilizzata 21x21.
	for gy := 0; gy < grid; gy++ {
		for gx := 0; gx < grid; gx++ {
			if inFinder(gx, gy) || !darkModule(gx, gy) {
				continue
			}
			x0 := gridMargin + float64(gx)*cell
			y0 := gridMargin + float64(gy)*cell
			drawRoundedRect(img, x0+cell*0.08, y0+cell*0.08, cell*0.84, cell*0.84, cell*0.2, color.NRGBA{255, 255, 255, 255})
		}
	}

	// Occhi bianchi con centro blu.
	drawFinder(img, gridMargin, gridMargin)
	drawFinder(img, gridMargin+float64(grid-7)*cell, gridMargin)
	drawFinder(img, gridMargin, gridMargin+float64(grid-7)*cell)

	if err := writePNG("build/appicon.png", img); err != nil {
		panic(err)
	}
	if err := os.MkdirAll("assets", 0o755); err != nil {
		panic(err)
	}
	for _, dst := range []string{"assets/appicon.png", "assets/logo.png"} {
		if err := copyFile("build/appicon.png", dst); err != nil {
			panic(err)
		}
	}
	if err := writeSVG("assets/logo.svg"); err != nil {
		panic(err)
	}
}

func darkModule(gx, gy int) bool {
	h := (gx*73856093 ^ gy*19349663) % 100
	return h < 44
}

func inFinder(gx, gy int) bool {
	in := func(ox, oy int) bool {
		return gx >= ox && gx < ox+7 && gy >= oy && gy < oy+7
	}
	return in(0, 0) || in(grid-7, 0) || in(0, grid-7)
}

func drawFinder(img *image.NRGBA, x, y float64) {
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

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

// writeSVG riproduce la stessa geometria dell'icona in formato vettoriale.
func writeSVG(path string) error {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" role="img" aria-labelledby="title desc">` + "\n")
	b.WriteString("  <title id=\"title\">QRcody</title>\n")
	b.WriteString("  <desc id=\"desc\">Icona QRcody: codice QR stilizzato su fondo blu.</desc>\n")
	b.WriteString("  <defs>\n")
	b.WriteString("    <linearGradient id=\"bg\" x1=\"0\" y1=\"0\" x2=\"0\" y2=\"1\">\n")
	b.WriteString("      <stop offset=\"0\" stop-color=\"#2563EB\"/>\n")
	b.WriteString("      <stop offset=\"1\" stop-color=\"#1D40AF\"/>\n")
	b.WriteString("    </linearGradient>\n")
	b.WriteString("  </defs>\n")
	fmt.Fprintf(&b, "  <rect width=\"%d\" height=\"%d\" rx=\"%.0f\" fill=\"url(#bg)\"/>\n", size, size, cornerRadius)

	for gy := 0; gy < grid; gy++ {
		for gx := 0; gx < grid; gx++ {
			if inFinder(gx, gy) || !darkModule(gx, gy) {
				continue
			}
			x := gridMargin + float64(gx)*cell + cell*0.08
			y := gridMargin + float64(gy)*cell + cell*0.08
			fmt.Fprintf(&b, "  <rect x=\"%.3f\" y=\"%.3f\" width=\"%.3f\" height=\"%.3f\" rx=\"%.3f\" fill=\"#FFFFFF\"/>\n",
				x, y, cell*0.84, cell*0.84, cell*0.2)
		}
	}

	writeFinderSVG(&b, gridMargin, gridMargin)
	writeFinderSVG(&b, gridMargin+float64(grid-7)*cell, gridMargin)
	writeFinderSVG(&b, gridMargin, gridMargin+float64(grid-7)*cell)
	b.WriteString("</svg>\n")

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeFinderSVG(b *strings.Builder, x, y float64) {
	fmt.Fprintf(b, "  <rect x=\"%.3f\" y=\"%.3f\" width=\"%.3f\" height=\"%.3f\" rx=\"%.3f\" fill=\"#FFFFFF\"/>\n",
		x, y, cell*7, cell*7, cell*1.1)
	fmt.Fprintf(b, "  <rect x=\"%.3f\" y=\"%.3f\" width=\"%.3f\" height=\"%.3f\" rx=\"%.3f\" fill=\"#2563EB\"/>\n",
		x+cell, y+cell, cell*5, cell*5, cell*0.8)
	fmt.Fprintf(b, "  <rect x=\"%.3f\" y=\"%.3f\" width=\"%.3f\" height=\"%.3f\" rx=\"%.3f\" fill=\"#FFFFFF\"/>\n",
		x+cell*2, y+cell*2, cell*3, cell*3, cell*0.5)
}
