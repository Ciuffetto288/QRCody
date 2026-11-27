package engine

import (
	"image"
	"image/color"
	"math"
)

// Canvas è un buffer RGBA in virgola mobile con alpha non premoltiplicato.
// Tutti gli stage lavorano qui e convertono solo alla fine, così filtri,
// texture e compositing restano coerenti tra anteprima ed export.
type Canvas struct {
	W, H int
	Pix  []float32 // RGBA, valori 0..1
}

func NewCanvas(w, h int) *Canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &Canvas{W: w, H: h, Pix: make([]float32, w*h*4)}
}

func (c *Canvas) Bounds() image.Rectangle {
	return image.Rect(0, 0, c.W, c.H)
}

func (c *Canvas) At(x, y int) (r, g, b, a float32) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return 0, 0, 0, 0
	}
	i := (y*c.W + x) * 4
	return c.Pix[i], c.Pix[i+1], c.Pix[i+2], c.Pix[i+3]
}

func (c *Canvas) Set(x, y int, r, g, b, a float32) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	i := (y*c.W + x) * 4
	c.Pix[i] = Clamp32(r, 0, 1)
	c.Pix[i+1] = Clamp32(g, 0, 1)
	c.Pix[i+2] = Clamp32(b, 0, 1)
	c.Pix[i+3] = Clamp32(a, 0, 1)
}

// Blend sovrappone un colore con alpha "source over".
func (c *Canvas) Blend(x, y int, r, g, b, a float32) {
	if a <= 0 || x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	if a > 1 {
		a = 1
	}
	i := (y*c.W + x) * 4
	da := c.Pix[i+3]
	oa := a + da*(1-a)
	if oa <= 0 {
		return
	}
	c.Pix[i] = (r*a + c.Pix[i]*da*(1-a)) / oa
	c.Pix[i+1] = (g*a + c.Pix[i+1]*da*(1-a)) / oa
	c.Pix[i+2] = (b*a + c.Pix[i+2]*da*(1-a)) / oa
	c.Pix[i+3] = oa
}

func (c *Canvas) BlendColor(x, y int, col color.NRGBA) {
	r, g, b, a := RGBA(col)
	if a == 0 {
		return
	}
	c.Blend(x, y, r, g, b, a)
}

func (c *Canvas) Fill(col color.NRGBA) {
	rf, gf, bf, af := RGBA(col)
	for i := 0; i < len(c.Pix); i += 4 {
		c.Pix[i], c.Pix[i+1], c.Pix[i+2], c.Pix[i+3] = rf, gf, bf, af
	}
}

func (c *Canvas) Clone() *Canvas {
	out := NewCanvas(c.W, c.H)
	copy(out.Pix, c.Pix)
	return out
}

// ToNRGBA converte il buffer in un'immagine 8 bit.
func (c *Canvas) ToNRGBA() *image.NRGBA {
	return c.toNRGBA(0, false)
}

// ToNRGBADither converte in 8 bit aggiungendo un dithering deterministico.
// Riduce le bande nei gradienti senza cambiare il colore medio.
func (c *Canvas) ToNRGBADither(seed uint64) *image.NRGBA {
	return c.toNRGBA(seed, true)
}

func (c *Canvas) toNRGBA(seed uint64, dither bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			i := (y*c.W + x) * 4
			if !dither {
				img.Pix[i] = To8(c.Pix[i])
				img.Pix[i+1] = To8(c.Pix[i+1])
				img.Pix[i+2] = To8(c.Pix[i+2])
				img.Pix[i+3] = To8(c.Pix[i+3])
				continue
			}
			n := (HashUnit(int64(x), int64(y), int64(seed)) - 0.5) / 255
			img.Pix[i] = To8(Clamp32(c.Pix[i]+float32(n), 0, 1))
			img.Pix[i+1] = To8(Clamp32(c.Pix[i+1]+float32(n), 0, 1))
			img.Pix[i+2] = To8(Clamp32(c.Pix[i+2]+float32(n), 0, 1))
			img.Pix[i+3] = To8(c.Pix[i+3])
		}
	}
	return img
}

// Resize ridimensiona il canvas con un filtro Catmull-Rom applicato
// direttamente ai float, in spazio premoltiplicato. Il downscale allarga il
// supporto del filtro in base al fattore di riduzione, evitando l'aliasing
// che si otterrebbe campionando solo il centro dei pixel.
func (c *Canvas) Resize(w, h int) *Canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w == c.W && h == c.H {
		return c
	}

	// Premoltiplica: il filtro deve lavorare su colore e alpha coerenti.
	src := make([]float32, len(c.Pix))
	for i := 0; i < len(c.Pix); i += 4 {
		a := c.Pix[i+3]
		src[i] = c.Pix[i] * a
		src[i+1] = c.Pix[i+1] * a
		src[i+2] = c.Pix[i+2] * a
		src[i+3] = a
	}

	tmp := make([]float32, w*c.H*4)
	resampleHorizontal(src, c.W, c.H, w, tmp)
	outPix := make([]float32, w*h*4)
	resampleVertical(tmp, w, c.H, h, outPix)

	out := &Canvas{W: w, H: h, Pix: outPix}
	for i := 0; i < len(out.Pix); i += 4 {
		a := out.Pix[i+3]
		if a <= 1e-6 {
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = 0, 0, 0, 0
			continue
		}
		out.Pix[i] = Clamp32(out.Pix[i]/a, 0, 1)
		out.Pix[i+1] = Clamp32(out.Pix[i+1]/a, 0, 1)
		out.Pix[i+2] = Clamp32(out.Pix[i+2]/a, 0, 1)
		out.Pix[i+3] = Clamp32(a, 0, 1)
	}
	return out
}

// contrib è il contributo di un intervallo di pixel sorgente a un pixel
// destinazione, già normalizzato.
type contrib struct {
	start   int
	weights []float32
}

func buildContribs(srcLen, dstLen int) []contrib {
	out := make([]contrib, dstLen)
	if srcLen <= 0 || dstLen <= 0 {
		return out
	}
	ratio := float64(srcLen) / float64(dstLen)
	filterScale := 1.0
	if ratio > 1 {
		filterScale = ratio
	}
	support := 2 * filterScale
	for d := 0; d < dstLen; d++ {
		center := (float64(d)+0.5)*ratio - 0.5
		lo := int(math.Floor(center - support))
		hi := int(math.Ceil(center + support))
		if lo < 0 {
			lo = 0
		}
		if hi > srcLen-1 {
			hi = srcLen - 1
		}
		weights := make([]float32, 0, hi-lo+1)
		var sum float64
		for s := lo; s <= hi; s++ {
			wgt := catmullRom((float64(s) - center) / filterScale)
			if wgt == 0 {
				continue
			}
			weights = append(weights, float32(wgt))
			sum += wgt
		}
		if sum != 0 {
			inv := float32(1 / sum)
			for i := range weights {
				weights[i] *= inv
			}
		}
		out[d] = contrib{start: lo, weights: weights}
	}
	return out
}

func catmullRom(x float64) float64 {
	if x < 0 {
		x = -x
	}
	switch {
	case x < 1:
		return 1.5*x*x*x - 2.5*x*x + 1
	case x < 2:
		return -0.5*x*x*x + 2.5*x*x - 4*x + 2
	default:
		return 0
	}
}

func resampleHorizontal(src []float32, srcW, h, dstW int, dst []float32) {
	cols := buildContribs(srcW, dstW)
	for y := 0; y < h; y++ {
		row := y * srcW * 4
		drow := y * dstW * 4
		for x := 0; x < dstW; x++ {
			cc := cols[x]
			var r, g, b, a float32
			for k, wgt := range cc.weights {
				i := row + (cc.start+k)*4
				r += src[i] * wgt
				g += src[i+1] * wgt
				b += src[i+2] * wgt
				a += src[i+3] * wgt
			}
			o := drow + x*4
			dst[o], dst[o+1], dst[o+2], dst[o+3] = r, g, b, a
		}
	}
}

func resampleVertical(src []float32, w, srcH, dstH int, dst []float32) {
	rows := buildContribs(srcH, dstH)
	for y := 0; y < dstH; y++ {
		cc := rows[y]
		drow := y * w * 4
		for x := 0; x < w; x++ {
			var r, g, b, a float32
			for k, wgt := range cc.weights {
				i := ((cc.start+k)*w + x) * 4
				r += src[i] * wgt
				g += src[i+1] * wgt
				b += src[i+2] * wgt
				a += src[i+3] * wgt
			}
			o := drow + x*4
			dst[o], dst[o+1], dst[o+2], dst[o+3] = r, g, b, a
		}
	}
}

// BlendImage sovrappone un'immagine al canvas, campionandola sul rettangolo.
func (c *Canvas) BlendImage(img image.Image, x, y, w, h, opacity float64) {
	if img == nil || w <= 0 || h <= 0 || opacity <= 0 {
		return
	}
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := int(math.Ceil(x + w))
	y1 := int(math.Ceil(y + h))
	b := img.Bounds()
	for py := y0; py < y1; py++ {
		if py < 0 || py >= c.H {
			continue
		}
		v := (float64(py) + 0.5 - y) / h
		if v < 0 || v > 1 {
			continue
		}
		for px := x0; px < x1; px++ {
			if px < 0 || px >= c.W {
				continue
			}
			u := (float64(px) + 0.5 - x) / w
			if u < 0 || u > 1 {
				continue
			}
			r, g, bl, a := SampleImage(img, b, u, v)
			c.Blend(px, py, r, g, bl, a*float32(opacity))
		}
	}
}

// Sample restituisce il colore del canvas in coordinate normalizzate 0..1 con
// interpolazione bilineare. Serve a comporre immagini float senza passare da
// buffer a 8 bit.
func (c *Canvas) Sample(u, v float64) (r, g, b, a float32) {
	if c == nil || c.W <= 0 || c.H <= 0 {
		return 0, 0, 0, 0
	}
	if u < 0 {
		u = 0
	}
	if u > 1 {
		u = 1
	}
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	fx := u * float64(c.W-1)
	fy := v * float64(c.H-1)
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := float32(fx - float64(x0))
	ty := float32(fy - float64(y0))
	x1, y1 := x0+1, y0+1
	if x1 >= c.W {
		x1 = c.W - 1
	}
	if y1 >= c.H {
		y1 = c.H - 1
	}
	mix := func(v00, v10, v01, v11 float32) float32 {
		top := v00 + (v10-v00)*tx
		bot := v01 + (v11-v01)*tx
		return top + (bot-top)*ty
	}
	r00, g00, b00, a00 := c.At(x0, y0)
	r10, g10, b10, a10 := c.At(x1, y0)
	r01, g01, b01, a01 := c.At(x0, y1)
	r11, g11, b11, a11 := c.At(x1, y1)
	return mix(r00, r10, r01, r11), mix(g00, g10, g01, g11),
		mix(b00, b10, b01, b11), mix(a00, a10, a01, a11)
}

// BlendCanvas sovrappone un canvas sorgente in un rettangolo con coordinate
// float, campionandolo in float. È il corrispondente di BlendImage per le
// risorse che restano nel motore (logo, maschere, layer).
func (c *Canvas) BlendCanvas(src *Canvas, x, y, w, h, opacity float64) {
	if src == nil || src.W <= 0 || src.H <= 0 || w <= 0 || h <= 0 || opacity <= 0 {
		return
	}
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := int(math.Ceil(x + w))
	y1 := int(math.Ceil(y + h))
	op := float32(opacity)
	for py := y0; py < y1; py++ {
		if py < 0 || py >= c.H {
			continue
		}
		v := (float64(py) + 0.5 - y) / h
		if v < 0 || v > 1 {
			continue
		}
		for px := x0; px < x1; px++ {
			if px < 0 || px >= c.W {
				continue
			}
			u := (float64(px) + 0.5 - x) / w
			if u < 0 || u > 1 {
				continue
			}
			r, g, b, a := src.Sample(u, v)
			c.Blend(px, py, r, g, b, a*op)
		}
	}
}

// CompositeRect sovrappone una regione di src al canvas, con offset.
// È usato dal compositing a tile: le regioni di destinazione non si
// sovrappongono, quindi l'ordine dei tile resta deterministico.
func (c *Canvas) CompositeRect(src *Canvas, srcRect image.Rectangle, dstX, dstY int, opacity float32) {
	if src == nil || opacity <= 0 {
		return
	}
	srcRect = srcRect.Intersect(src.Bounds())
	for y := srcRect.Min.Y; y < srcRect.Max.Y; y++ {
		for x := srcRect.Min.X; x < srcRect.Max.X; x++ {
			r, g, b, a := src.At(x, y)
			c.Blend(dstX+x-srcRect.Min.X, dstY+y-srcRect.Min.Y, r, g, b, a*opacity)
		}
	}
}

// FillSDF riempie una forma descritta da una funzione di distanza con
// copertura analitica e colore per pixel.
func (c *Canvas) FillSDF(x0, y0, unit float64, sdf SDF,
	colorAt func(px, py int, u, v, dist float64) (r, g, b, a float32), margin float64) {
	if sdf == nil || unit <= 0 {
		return
	}
	pad := unit * margin
	ix0 := int(math.Floor(x0 - pad))
	iy0 := int(math.Floor(y0 - pad))
	ix1 := int(math.Ceil(x0 + unit + pad))
	iy1 := int(math.Ceil(y0 + unit + pad))
	for py := iy0; py < iy1; py++ {
		if py < 0 || py >= c.H {
			continue
		}
		v := (float64(py) + 0.5 - y0) / unit
		for px := ix0; px < ix1; px++ {
			if px < 0 || px >= c.W {
				continue
			}
			u := (float64(px) + 0.5 - x0) / unit
			cov := Coverage(sdf(u, v), unit)
			if cov <= 0 {
				continue
			}
			r, g, b, a := colorAt(px, py, u, v, sdf(u, v))
			c.Blend(px, py, r, g, b, a*cov)
		}
	}
}

// SampleImage campiona un'immagine con interpolazione bilineare in
// coordinate normalizzate 0..1.
func SampleImage(img image.Image, b image.Rectangle, u, v float64) (r, g, bl, a float32) {
	if img == nil {
		return 0, 0, 0, 0
	}
	if u < 0 {
		u = 0
	}
	if u > 1 {
		u = 1
	}
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	fx := float64(b.Min.X) + u*float64(b.Dx()-1)
	fy := float64(b.Min.Y) + v*float64(b.Dy()-1)
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := float32(fx - float64(x0))
	ty := float32(fy - float64(y0))
	x1, y1 := x0+1, y0+1
	if x1 >= b.Max.X {
		x1 = b.Max.X - 1
	}
	if y1 >= b.Max.Y {
		y1 = b.Max.Y - 1
	}
	r00, g00, b00, a00 := RGBA(img.At(x0, y0))
	r10, g10, b10, a10 := RGBA(img.At(x1, y0))
	r01, g01, b01, a01 := RGBA(img.At(x0, y1))
	r11, g11, b11, a11 := RGBA(img.At(x1, y1))
	mix := func(v00, v10, v01, v11 float32) float32 {
		top := v00 + (v10-v00)*tx
		bot := v01 + (v11-v01)*tx
		return top + (bot-top)*ty
	}
	return mix(r00, r10, r01, r11), mix(g00, g10, g01, g11),
		mix(b00, b10, b01, b11), mix(a00, a10, a01, a11)
}

// RGBA converte un color.Color in componenti 0..1 non premoltiplicate.
func RGBA(c color.Color) (r, g, b, a float32) {
	rr, gg, bb, aa := c.RGBA()
	if aa == 0 {
		return 0, 0, 0, 0
	}
	af := float32(aa) / 65535
	return float32(rr) / float32(aa), float32(gg) / float32(aa), float32(bb) / float32(aa), af
}

// To8 converte un canale 0..1 in un byte.
func To8(v float32) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(v*255 + 0.5)
}
