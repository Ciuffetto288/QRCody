package qr

import (
	"image"
	"image/color"
	"testing"
)

// TestSDFTextDrawsGlyphs verifica che il raster SDF produca pixel opachi e
// bordi anti-aliased, senza dipendere dall'hinting del pacchetto font.
func TestSDFTextDrawsGlyphs(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 220, 80))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
		img.Pix[i+1] = 255
		img.Pix[i+2] = 255
		img.Pix[i+3] = 255
	}
	if err := drawTextLine(img, "bold", "QRcody", 34, 0.05, 52, "center", color.NRGBA{0, 0, 0, 255}); err != nil {
		t.Fatal(err)
	}
	dark, soft := 0, 0
	for i := 0; i < len(img.Pix); i += 4 {
		v := int(img.Pix[i])
		switch {
		case v < 64:
			dark++
		case v < 200:
			soft++
		}
	}
	if dark < 150 {
		t.Fatalf("testo non disegnato: %d pixel scuri", dark)
	}
	if soft == 0 {
		t.Fatal("nessun pixel di bordo: manca l'anti-aliasing SDF")
	}
}

// TestSDFTextDeterministic verifica che due rendering identici coincidano.
func TestSDFTextDeterministic(t *testing.T) {
	render := func() []byte {
		img := image.NewNRGBA(image.Rect(0, 0, 160, 60))
		if err := drawTextLine(img, "regular", "ABCD", 24, 0, 40, "left", color.NRGBA{10, 20, 30, 255}); err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	a, b := render(), render()
	if len(a) != len(b) {
		t.Fatal("dimensioni diverse")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("pixel %d diverso: %d != %d", i, a[i], b[i])
		}
	}
}
