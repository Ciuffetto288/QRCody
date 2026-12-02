package qr

import (
	"image"
	"math"

	"github.com/Ciuffetto288/QRCody/engine"
)

// textureSample restituisce colore e alpha della texture nel punto globale
// (gx,gy) in coordinate QR normalizzate 0..1.
func textureSample(t Texture, img image.Image, gx, gy float64, base [3]float32) (r, g, b, a float32) {
	if t.Type == "" || t.Type == "none" || t.Opacity <= 0 {
		return 0, 0, 0, 0
	}
	if fn := lookupTexture(t.Type); fn != nil {
		return fn(t, img, gx, gy, base)
	}
	tr, tg, tb, _ := t.Color.RGBA()
	cr, cg, cb := float32(tr)/255, float32(tg)/255, float32(tb)/255
	scale := t.Scale
	if scale <= 0 {
		scale = 1
	}
	op := float32(t.Opacity)
	switch t.Type {
	case "noise":
		n := float32(engine.HashUnit(int64(gx*scale*512), int64(gy*scale*512), 7))
		cr, cg, cb = cr*n, cg*n, cb*n
		a = op
	case "dots":
		n := 12 * scale
		fx := gx*n - math.Floor(gx*n) - 0.5
		fy := gy*n - math.Floor(gy*n) - 0.5
		d := math.Hypot(fx, fy)
		a = float32(engine.Clamp((0.32-d)*4, 0, 1)) * op
	case "stripes":
		s := math.Sin((gx+gy)*math.Pi*2*10*scale + 0.8)
		a = float32(engine.Clamp(s*1.4, 0, 1)) * op
	case "checker":
		n := 10 * scale
		if (int(math.Floor(gx*n))+int(math.Floor(gy*n)))%2 == 0 {
			a = op
		} else {
			a = 0
		}
	case "grid":
		n := 12 * scale
		fx := math.Abs(gx*n - math.Floor(gx*n) - 0.5)
		fy := math.Abs(gy*n - math.Floor(gy*n) - 0.5)
		if fx > 0.46 || fy > 0.46 {
			a = op
		}
	case "halftone":
		lum := 0.2126*base[0] + 0.7152*base[1] + 0.0722*base[2]
		n := 14 * scale
		fx := gx*n - math.Floor(gx*n) - 0.5
		fy := gy*n - math.Floor(gy*n) - 0.5
		rad := 0.18 + 0.26*(1-float64(lum))
		if math.Hypot(fx, fy) < rad {
			a = op
		}
	case "waves":
		n := 9 * scale
		warp := math.Sin(gy*math.Pi*2*1.7) * 0.06
		f := math.Sin((gx + warp) * math.Pi * 2 * n)
		a = float32(engine.Clamp(f*1.8, 0, 1)) * op
	case "bricks":
		n := 7 * scale
		row := int(math.Floor(gy * n))
		bx := gx * n
		if row%2 == 1 {
			bx += 0.5
		}
		fx := bx - math.Floor(bx)
		fy := gy*n - float64(row)
		if fx < 0.09 || fy < 0.11 {
			a = op
		}
	case "scanlines":
		n := 26 * scale
		v := 0.5 + 0.5*math.Cos(gy*n*math.Pi*2)
		a = float32(math.Pow(v, 4)) * op
	case "speckle":
		n := 240 * scale
		if engine.HashUnit(int64(gx*n), int64(gy*n), 23) > 0.87 {
			a = op
		}
	case "rings":
		dx, dy := gx-0.5, gy-0.5
		n := 16 * scale
		v := 0.5 + 0.5*math.Cos(math.Hypot(dx, dy)*math.Pi*2*n)
		a = float32(math.Pow(v, 5)) * op
	case "image":
		if img == nil {
			return 0, 0, 0, 0
		}
		ir, ig, ib, ia := engine.SampleImage(img, img.Bounds(), gx, gy)
		cr, cg, cb = ir, ig, ib
		a = op * ia
	}
	return cr, cg, cb, a
}

// applyTexture fonde la texture sul colore base.
func applyTexture(t Texture, img image.Image, gx, gy float64, base [3]float32) [3]float32 {
	r, g, b, a := textureSample(t, img, gx, gy, base)
	if a <= 0 {
		return base
	}
	mode := t.Blend
	if mode == "" {
		mode = "over"
	}
	return [3]float32{
		base[0] + (engine.BlendChannel(mode, base[0], r)-base[0])*a,
		base[1] + (engine.BlendChannel(mode, base[1], g)-base[1])*a,
		base[2] + (engine.BlendChannel(mode, base[2], b)-base[2])*a,
	}
}

// maskSampler campiona una maschera in scala di grigi.
type maskSampler struct {
	img  image.Image
	mode string
}

// at restituisce un valore 0..1: 1 = area attiva (nera nella maschera).
func (m *maskSampler) at(mx, my float64) float64 {
	if m == nil || m.img == nil {
		return 0
	}
	if mx < 0 || mx > 1 || my < 0 || my > 1 {
		return 0
	}
	r, g, b, a := engine.SampleImage(m.img, m.img.Bounds(), mx, my)
	if a <= 0 {
		return 0
	}
	lum := 0.2126*r + 0.7152*g + 0.0722*b
	return engine.Clamp(1-float64(lum), 0, 1)
}
