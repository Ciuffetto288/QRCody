package qr

import (
	"image"
	"math"

	"github.com/Ciuffetto288/QRCody/engine"
)

// applyCurve simula un'etichetta applicata a una superficie cilindrica
// (bottiglia, tazza, colonna). Le coordinate orizzontali vengono compresse
// verso i bordi e l'illuminazione cala lateralmente.
func applyCurve(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w < 4 || h < 4 || amount <= 0 {
		return src
	}
	out := image.NewNRGBA(src.Bounds())
	cx := float64(w) / 2
	thetaMax := (math.Pi / 2) * (0.55 + 0.35*clamp(amount, 0, 1))
	sinMax := math.Sin(thetaMax)
	for y := 0; y < h; y++ {
		// Leggera incurvatura verticale, come una superficie morbida.
		vy := (float64(y)+0.5)/float64(h) - 0.5
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5 - cx) / cx
			theta := u * thetaMax
			srcU := math.Sin(theta) / sinMax
			sx := cx + srcU*cx
			sy := float64(y) + 0.5 - vy*amount*amount*4
			r, g, b := bilinear(src, sx, sy)
			shade := 1 - amount*0.42*(1-math.Cos(theta))
			if shade < 0.35 {
				shade = 0.35
			}
			// Riflesso verticale sul lato illuminato.
			hl := math.Exp(-math.Pow((u-0.35)/0.22, 2)) * amount * 18
			i := out.PixOffset(x, y)
			out.Pix[i] = uint8(clamp(float64(r)*shade+hl, 0, 255) + 0.5)
			out.Pix[i+1] = uint8(clamp(float64(g)*shade+hl, 0, 255) + 0.5)
			out.Pix[i+2] = uint8(clamp(float64(b)*shade+hl, 0, 255) + 0.5)
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyInk simula il sanguinamento dell'inchiostro e il dot gain della stampa:
// i bordi scuri si allargano e i mezzi toni si scuriscono.
func applyInk(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	gamma := 1 + 0.42*clamp(amount, 0, 1)
	spread := clamp(amount*0.72, 0, 0.9)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var mn [3]uint8 = [3]uint8{255, 255, 255}
			for dy := -1; dy <= 1; dy++ {
				yy := y + dy
				if yy < 0 {
					yy = 0
				} else if yy >= h {
					yy = h - 1
				}
				for dx := -1; dx <= 1; dx++ {
					xx := x + dx
					if xx < 0 {
						xx = 0
					} else if xx >= w {
						xx = w - 1
					}
					j := src.PixOffset(xx, yy)
					for c := 0; c < 3; c++ {
						if src.Pix[j+c] < mn[c] {
							mn[c] = src.Pix[j+c]
						}
					}
				}
			}
			i := src.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				v := float64(src.Pix[i+c])
				edge := float64(mn[c])
				blended := v*(1-spread) + edge*spread
				out.Pix[i+c] = uint8(clamp(255*math.Pow(blended/255, gamma), 0, 255) + 0.5)
			}
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyPaper aggiunge fibre e grana della carta, con variazioni a bassa
// frequenza e micro-texture deterministiche.
func applyPaper(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	a := clamp(amount, 0, 1)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			low := math.Sin(float64(x)*0.071+float64(y)*0.023)*0.5 + math.Sin(float64(y)*0.117-float64(x)*0.011)*0.5
			fiber := (engine.HashUnit(int64(x/2), int64(y/2), 91) - 0.5)
			f := 1 + a*0.055*low + a*0.05*fiber
			warm := a * 3
			i := src.PixOffset(x, y)
			out.Pix[i] = uint8(clamp(float64(src.Pix[i])*f+warm, 0, 255) + 0.5)
			out.Pix[i+1] = uint8(clamp(float64(src.Pix[i+1])*f+warm*0.6, 0, 255) + 0.5)
			out.Pix[i+2] = uint8(clamp(float64(src.Pix[i+2])*f, 0, 255) + 0.5)
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyFold simula una piega della carta: una banda diagonale in ombra con un
// sottile bordo illuminato.
func applyFold(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	a := clamp(amount, 0, 1)
	// Pieghe diverse in base alle proporzioni, sempre deterministiche.
	lines := []struct{ c, slope float64 }{{0.72, -0.35}, {0.28, 0.55}}
	for y := 0; y < h; y++ {
		ny := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			nx := (float64(x) + 0.5) / float64(w)
			shadow := 0.0
			highlight := 0.0
			for _, ln := range lines {
				d := nx + ny*ln.slope - ln.c
				shadow += math.Exp(-math.Pow(d/0.035, 2))
				highlight += math.Exp(-math.Pow((d-0.045)/0.018, 2))
			}
			f := 1 - a*0.22*clamp(shadow, 0, 1.4) + a*0.1*clamp(highlight, 0, 1)
			i := src.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				out.Pix[i+c] = uint8(clamp(float64(src.Pix[i+c])*f, 0, 255) + 0.5)
			}
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyDamage aggiunge graffi e piccole aree consumate, come un adesivo
// esposto agli agenti atmosferici.
func applyDamage(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	a := clamp(amount, 0, 1)
	type scratch struct {
		ox, oy, angle, width, alpha float64
	}
	scratches := make([]scratch, 0, 7)
	for k := 0; k < 5; k++ {
		ox := engine.HashUnit(int64(k), 1, 31) * float64(w)
		oy := engine.HashUnit(int64(k), 2, 31) * float64(h)
		angle := engine.HashUnit(int64(k), 3, 31) * math.Pi
		width := 0.8 + engine.HashUnit(int64(k), 4, 31)*2.2
		alpha := (0.35 + engine.HashUnit(int64(k), 5, 31)*0.5) * a
		scratches = append(scratches, scratch{ox, oy, angle, width, alpha})
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			light := 0.0
			for _, sc := range scratches {
				sinA, cosA := math.Sin(sc.angle), math.Cos(sc.angle)
				d := math.Abs((float64(x)+0.5-sc.ox)*sinA - (float64(y)+0.5-sc.oy)*cosA)
				if d < sc.width {
					light += sc.alpha * (1 - d/sc.width)
				}
			}
			// Piccole zone consumate.
			for k := 0; k < 6; k++ {
				cx := engine.HashUnit(int64(k), 6, 47) * float64(w)
				cy := engine.HashUnit(int64(k), 7, 47) * float64(h)
				r := (2 + engine.HashUnit(int64(k), 8, 47)*5) * (0.6 + a)
				dist := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
				if dist < r {
					light += a * 0.5 * (1 - dist/r)
				}
			}
			if light <= 0 {
				continue
			}
			i := src.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				out.Pix[i+c] = uint8(clamp(float64(src.Pix[i+c])+light*90, 0, 255) + 0.5)
			}
		}
	}
	return out
}

// applyFlash simula un flash diretto: alone centrale molto luminoso e
// illuminazione più dura.
func applyFlash(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	a := clamp(amount, 0, 1)
	cx, cy := 0.55, 0.38
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			nx := (float64(x) + 0.5) / float64(w)
			ny := (float64(y) + 0.5) / float64(h)
			d := math.Hypot((nx-cx)*1.15, ny-cy)
			spot := math.Max(0, 1-d/0.62)
			spot *= spot
			add := spot * a * 235
			// Il flash aumenta il contrasto locale.
			i := src.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				v := 128 + (float64(src.Pix[i+c])-128)*1.12
				out.Pix[i+c] = uint8(clamp(v+add, 0, 255) + 0.5)
			}
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyRolling simula il rolling shutter: ogni riga è spostata lateralmente
// in modo leggermente diverso.
func applyRolling(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	a := clamp(amount, 0, 1)
	maxShift := a * 7
	for y := 0; y < h; y++ {
		phase := float64(y) / float64(h)
		dx := maxShift * math.Sin(phase*math.Pi*2.4+0.6)
		for x := 0; x < w; x++ {
			r, g, b := bilinear(src, float64(x)+0.5-dx, float64(y)+0.5)
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = r, g, b, 255
		}
	}
	return out
}

// applyBanding riproduce le bande di quantizzazione e l'angolo di visione di
// uno schermo fotografato.
func applyBanding(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	a := clamp(amount, 0, 1)
	for y := 0; y < h; y++ {
		band := math.Sin(float64(y)*1.85) * 0.5
		rowTilt := 1 - a*0.14*float64(y)/float64(h)
		for x := 0; x < w; x++ {
			f := rowTilt * (1 + a*0.075*band + a*0.05*math.Sin(float64(x)*0.33))
			i := src.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				out.Pix[i+c] = uint8(clamp(float64(src.Pix[i+c])*f, 0, 255) + 0.5)
			}
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyOcclusion copre parzialmente il codice con un dito o un oggetto, con
// bordo morbido e ombra.
func applyOcclusion(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	a := clamp(amount, 0, 1)
	cx := float64(w) * (0.92 + a*0.1)
	cy := float64(h) * 0.57
	rx := float64(w) * (0.10 + a*0.55)
	ry := float64(h) * (0.26 + a*0.12)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			d := math.Hypot(dx, dy)
			if d >= 1.12 {
				continue
			}
			cover := clamp((1.12-d)/0.12, 0, 1)
			i := src.PixOffset(x, y)
			// Dito scuro con una leggera componente calda.
			fingerR, fingerG, fingerB := 38.0, 28.0, 24.0
			for c, finger := range []float64{fingerR, fingerG, fingerB} {
				out.Pix[i+c] = uint8(clamp(float64(src.Pix[i+c])*(1-cover)+finger*cover, 0, 255) + 0.5)
			}
			// Ombra sul bordo.
			if d > 0.85 && d < 1.12 {
				shade := 1 - 0.35*(1-(d-0.85)/0.27)
				for c := 0; c < 3; c++ {
					out.Pix[i+c] = uint8(clamp(float64(out.Pix[i+c])*shade, 0, 255) + 0.5)
				}
			}
		}
	}
	return out
}
