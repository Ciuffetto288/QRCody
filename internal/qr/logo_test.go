package qr

import (
	"image"
	"image/color"
	"testing"

	"github.com/Ciuffetto288/QRCody/engine"
)

func TestScaleImageHQCanvas(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 200, G: 40, B: 10, A: 255})
		}
	}
	c := scaleImageHQCanvas(src, 24)
	if c.W != 24 || c.H != 24 {
		t.Fatalf("dimensioni logo: %dx%d", c.W, c.H)
	}
	r, g, b, a := c.At(12, 12)
	if a < 0.99 || r < 0.7 || g > 0.25 || b > 0.1 {
		t.Fatalf("colore logo perso: %v %v %v %v", r, g, b, a)
	}
}

func TestApplyLogoMaskCanvas(t *testing.T) {
	c := engine.NewCanvas(32, 32)
	for i := 3; i < len(c.Pix); i += 4 {
		c.Pix[i] = 1
	}
	applyLogoMaskCanvas(c, "circle", 0)
	if _, _, _, a := c.At(16, 16); a < 0.99 {
		t.Fatalf("centro mascherato: %v", a)
	}
	if _, _, _, a := c.At(1, 1); a > 0.01 {
		t.Fatalf("angolo non mascherato: %v", a)
	}
}
