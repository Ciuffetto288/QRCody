package qr

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	_ "golang.org/x/image/webp"

	"github.com/Ciuffetto288/QRCody/engine"
)

var (
	fontOnce   sync.Once
	fontReg    *opentype.Font
	fontBold   *opentype.Font
	fontMono   *opentype.Font
	fontItalic *opentype.Font
	fontErr    error
)

func loadFonts() error {
	fontOnce.Do(func() {
		if fontReg, fontErr = opentype.Parse(goregular.TTF); fontErr != nil {
			return
		}
		if fontBold, fontErr = opentype.Parse(gobold.TTF); fontErr != nil {
			return
		}
		if fontMono, fontErr = opentype.Parse(gomono.TTF); fontErr != nil {
			return
		}
		fontItalic, fontErr = opentype.Parse(goitalic.TTF)
	})
	return fontErr
}

func fontFace(name string, size float64) (font.Face, error) {
	f := fontBold
	switch name {
	case "mono":
		f = fontMono
	case "italic":
		f = fontItalic
	}
	return opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

// renderPNGLegacy è il vecchio rasterizzatore, mantenuto come riferimento
// durante la transizione al Motore creativo.
func renderPNGLegacy(payload string, style Style, px int) (*Result, []byte, error) {
	style.Normalize()
	if px < 64 {
		px = 64
	}
	if px > 6000 {
		px = 6000
	}
	m, err := Encode(payload, style.ECC)
	if err != nil {
		return nil, nil, err
	}
	total := m.Size + 2*style.QuietZone
	frameH := 0.0
	if style.Frame.Enabled && strings.TrimSpace(style.Frame.Text) != "" {
		frameH = style.Frame.Height
	}
	totalH := float64(total) + frameH
	qrTopModules := 0.0
	if frameH > 0 && style.Frame.Position == "top" {
		qrTopModules = frameH
	}
	height := int(math.Round(float64(px) * totalH / float64(total)))

	ss := supersample(px, height)
	W, H := px*ss, height*ss
	img := image.NewNRGBA(image.Rect(0, 0, W, H))

	modulePx := float64(W) / float64(total)
	qrTopPx := qrTopModules * modulePx
	canvasR := 0.0
	if !style.Transparent && style.CanvasRadius > 0 {
		canvasR = math.Min(float64(W), float64(H)) * style.CanvasRadius
	}
	if !style.Transparent {
		if style.BGradient.Enabled && len(style.BGradient.Stops) > 0 {
			fillBackgroundGradient(img, newGradientSampler(style.BGradient))
		} else {
			r, g, b, a := style.BG.RGBA()
			fillRect(img, image.Rect(0, 0, W, H), color.NRGBA{r, g, b, a})
		}
	}
	if style.Pattern.Type != "none" {
		fillPattern(img, style.Pattern, float64(W)/float64(total), qrTopModules)
	}

	moduleSampler := newGradientSampler(style.Gradient)
	effGap := style.ModuleGap + (1 - style.ModuleScale)

	// Moduli.
	for y := 0; y < m.Size; y++ {
		for x := 0; x < m.Size; x++ {
			if !m.At(x, y) || inFinder(x, y, m.Size) {
				continue
			}
			x0 := float64(x+style.QuietZone) * modulePx
			y0 := qrTopPx + float64(y+style.QuietZone)*modulePx
			margin := 0.0
			contains := func(u, v float64) bool {
				return shapeContainsRot(style.ModuleShape, u, v, effGap, style.ModuleRadius, float64(style.ModuleRotation))
			}
			if style.Connected {
				hasN := y > 0 && m.At(x, y-1) && !inFinder(x, y-1, m.Size)
				hasS := y < m.Size-1 && m.At(x, y+1) && !inFinder(x, y+1, m.Size)
				hasW := x > 0 && m.At(x-1, y) && !inFinder(x-1, y, m.Size)
				hasE := x < m.Size-1 && m.At(x+1, y) && !inFinder(x+1, y, m.Size)
				contains = func(u, v float64) bool {
					return connectedContains(hasN, hasS, hasW, hasE, u, v)
				}
			} else if style.ModuleJitter > 0 {
				dx, dy, rot := moduleJitter(x, y, style.ModuleJitter)
				margin = 0.25
				contains = func(u, v float64) bool {
					u -= dx
					v -= dy
					u, v = rotateUnit(u, v, rot)
					return shapeContainsRot(style.ModuleShape, u, v, effGap, style.ModuleRadius, float64(style.ModuleRotation))
				}
			}
			drawShape(img, x0, y0, modulePx, margin,
				contains,
				func(px, py int) (uint8, uint8, uint8, uint8) {
					return moduleColor(style, moduleSampler, float64(px)/float64(W), (float64(py)-qrTopPx)/float64(W))
				})
		}
	}

	// Occhi.
	eyeColor := func(px, py int) (uint8, uint8, uint8, uint8) {
		if style.UseEyeColors {
			r, g, b, a := style.EyeOuter.RGBA()
			return r, g, b, a
		}
		return moduleColor(style, moduleSampler, float64(px)/float64(W), float64(py)/float64(W))
	}
	ballColor := func(px, py int) (uint8, uint8, uint8, uint8) {
		if style.UseEyeColors {
			r, g, b, a := style.EyeInner.RGBA()
			return r, g, b, a
		}
		return moduleColor(style, moduleSampler, float64(px)/float64(W), float64(py)/float64(W))
	}
	for _, o := range eyeOrigins(m.Size) {
		ox := float64(o[0]+style.QuietZone) * modulePx
		oy := qrTopPx + float64(o[1]+style.QuietZone)*modulePx
		box := 7 * modulePx
		drawShape(img, ox, oy, box, 0, func(u, v float64) bool {
			return eyeOuterContainsT(style.EyeFrame, u, v, float64(style.EyeRotation), style.EyeThickness)
		}, eyeColor)
		drawShape(img, ox, oy, box, 0, func(u, v float64) bool {
			return eyeBallContainsRot(style.EyeBall, u, v, float64(style.EyeRotation))
		}, ballColor)
	}

	// Cornice.
	if frameH > 0 {
		r, g, b, a := style.Frame.Background.RGBA()
		frameTop := float64(total) * modulePx
		rr := frameH * modulePx * style.Frame.Radius
		if style.Frame.Position == "top" {
			frameTop = 0
			fillRoundRect(img, 0, 0, float64(W), frameH*modulePx, 0, 0, rr, rr, color.NRGBA{r, g, b, a})
		} else {
			fillRoundRect(img, 0, frameTop, float64(W), frameH*modulePx, rr, rr, 0, 0, color.NRGBA{r, g, b, a})
		}
		if err := drawFrameText(img, style, total, frameH, modulePx, frameTop); err != nil {
			return nil, nil, err
		}
	}

	// Logo.
	if style.Logo.Enabled && style.Logo.Data != "" {
		if err := compositeLogo(img, style, total, modulePx, qrTopPx); err != nil {
			// Un logo illeggibile non deve bloccare l'export.
			style.Logo.Enabled = false
		}
	}

	if style.CanvasShape != "square" {
		applyCanvasMask(img, style.CanvasShape, canvasR)
		if style.Shadow.Enabled && !style.Transparent {
			applyCanvasShadow(img, style, modulePx, canvasR)
		}
		if style.Border.Enabled {
			drawCanvasBorder(img, style, canvasR, modulePx)
		}
	}

	out := img
	if ss > 1 {
		out = image.NewNRGBA(image.Rect(0, 0, px, height))
		draw.CatmullRom.Scale(out, out.Bounds(), img, img.Bounds(), stddraw.Over, nil)
	}

	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := enc.Encode(&buf, out); err != nil {
		return nil, nil, err
	}

	res := &Result{
		Matrix:       m,
		Warnings:     style.CheckQuality(m),
		Content:      payload,
		TotalModules: total,
		Version:      m.Version,
		ECC:          m.Level,
		Width:        px,
		Height:       height,
	}
	return res, buf.Bytes(), nil
}

func supersample(px, height int) int {
	ss := 4
	for ss > 1 && (px*ss)*(height*ss) > 40_000_000 {
		ss--
	}
	return ss
}

func moduleColor(st Style, sampler *gradientSampler, u, v float64) (uint8, uint8, uint8, uint8) {
	if st.Gradient.Enabled {
		r, g, b := sampler.at(u, v)
		return r, g, b, 255
	}
	return st.FG.RGBA()
}

func fillBackgroundGradient(img *image.NRGBA, sampler *gradientSampler) {
	b := img.Bounds()
	w := float64(b.Dx())
	h := float64(b.Dy())
	for y := 0; y < b.Dy(); y++ {
		v := (float64(y) + 0.5) / h
		for x := 0; x < b.Dx(); x++ {
			u := (float64(x) + 0.5) / w
			r, g, bl := sampler.at(u, v)
			i := img.PixOffset(x, y)
			img.Pix[i] = r
			img.Pix[i+1] = g
			img.Pix[i+2] = bl
			img.Pix[i+3] = 255
		}
	}
}

// drawShape disegna una forma campionando i pixel del bounding box.
// unit è la dimensione in pixel della cella; margin allarga l'area
// campionata (utile per moduli ruotati o spostati).
func drawShape(img *image.NRGBA, x0, y0, unit, margin float64,
	contains func(u, v float64) bool,
	colorAt func(px, py int) (uint8, uint8, uint8, uint8)) {
	pad := unit * margin
	x1 := x0 + unit + pad
	y1 := y0 + unit + pad
	ix0 := int(math.Floor(x0 - pad))
	iy0 := int(math.Floor(y0 - pad))
	ix1 := int(math.Ceil(x1))
	iy1 := int(math.Ceil(y1))
	b := img.Bounds()
	for py := iy0; py < iy1; py++ {
		if py < b.Min.Y || py >= b.Max.Y {
			continue
		}
		v := (float64(py) + 0.5 - y0) / unit
		for pxx := ix0; pxx < ix1; pxx++ {
			if pxx < b.Min.X || pxx >= b.Max.X {
				continue
			}
			u := (float64(pxx) + 0.5 - x0) / unit
			if !contains(u, v) {
				continue
			}
			r, g, bl, a := colorAt(pxx, py)
			blendPixel(img, pxx, py, r, g, bl, a)
		}
	}
}

func fillPattern(img *image.NRGBA, p Pattern, modulePx, _ float64) {
	spacing := math.Max(0.8, 2*p.Scale) * modulePx
	if spacing < 2 {
		spacing = 2
	}
	r, g, b, _ := p.Color.RGBA()
	a := uint8(clamp(p.Opacity, 0, 1)*255 + 0.5)
	if a == 0 {
		return
	}
	c := color.NRGBA{r, g, b, a}
	W := float64(img.Bounds().Dx())
	H := float64(img.Bounds().Dy())
	switch p.Type {
	case "dots":
		radius := math.Max(1.2, spacing*0.12)
		for cy := spacing / 2; cy < H; cy += spacing {
			for cx := spacing / 2; cx < W; cx += spacing {
				drawDot(img, cx, cy, radius, c)
			}
		}
	case "grid":
		t := math.Max(1, spacing*0.05)
		for x := 0.0; x <= W; x += spacing {
			blendRect(img, image.Rect(int(x), 0, int(x+t)+1, int(H)), c)
		}
		for y := 0.0; y <= H; y += spacing {
			blendRect(img, image.Rect(0, int(y), int(W), int(y+t)+1), c)
		}
	case "diagonal":
		t := math.Max(1, spacing*0.06)
		for start := -H; start < W; start += spacing {
			drawLine(img, start, 0, start+H, H, t, c)
		}
	case "scanlines":
		t := math.Max(1, spacing*0.07)
		for y := spacing / 2; y < H; y += spacing {
			blendRect(img, image.Rect(0, int(y), int(W), int(y+t)+1), c)
		}
	case "waves":
		t := math.Max(1, spacing*0.07)
		amp := spacing * 0.42
		step := math.Max(1, spacing/7)
		for baseY := spacing / 2; baseY < H+amp; baseY += spacing {
			prevX, prevY := 0.0, baseY
			for x := step; x <= W+step; x += step {
				y := baseY + amp*math.Sin(x/(spacing*2.2)*math.Pi*2)
				drawLine(img, prevX, prevY, x, y, t, c)
				prevX, prevY = x, y
			}
		}
	case "hex":
		t := math.Max(1, spacing*0.06)
		r := spacing * 0.46
		row := 0
		for cy := spacing / 2; cy < H+spacing; cy += spacing * 0.86 {
			offset := 0.0
			if row%2 == 1 {
				offset = spacing / 2
			}
			for cx := spacing/2 + offset; cx < W+spacing; cx += spacing {
				var pts [6][2]float64
				for i := 0; i < 6; i++ {
					ang := math.Pi/3*float64(i) + math.Pi/6
					pts[i] = [2]float64{cx + r*math.Cos(ang), cy + r*math.Sin(ang)}
				}
				for i := 0; i < 6; i++ {
					j := (i + 1) % 6
					drawLine(img, pts[i][0], pts[i][1], pts[j][0], pts[j][1], t, c)
				}
			}
			row++
		}
	}
}

func blendRect(img *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			blendPixel(img, x, y, c.R, c.G, c.B, c.A)
		}
	}
}

func drawDot(img *image.NRGBA, cx, cy, radius float64, c color.NRGBA) {
	x0, y0 := int(math.Floor(cx-radius)), int(math.Floor(cy-radius))
	x1, y1 := int(math.Ceil(cx+radius)), int(math.Ceil(cy+radius))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy <= radius*radius {
				blendPixel(img, x, y, c.R, c.G, c.B, c.A)
			}
		}
	}
}

func drawLine(img *image.NRGBA, x0, y0, x1, y1, width float64, c color.NRGBA) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0)))
	if steps <= 0 {
		return
	}
	half := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x0 + (x1-x0)*t
		y := y0 + (y1-y0)*t
		blendRect(img, image.Rect(int(x-half), int(y-half), int(x+half)+1, int(y+half)+1), c)
	}
}

func roundCorners(img *image.NRGBA, radius float64) {
	if radius <= 0 {
		return
	}
	W := float64(img.Bounds().Dx())
	H := float64(img.Bounds().Dy())
	r := math.Min(radius, math.Min(W, H)/2)
	if r <= 0 {
		return
	}
	ri := int(math.Ceil(r))
	for y := 0; y < ri; y++ {
		for x := 0; x < ri; x++ {
			// Distanza dal bordo per il pixel specchiato in ogni angolo.
			d := float64(x) + 0.5
			e := float64(y) + 0.5
			if sq(r-d)+sq(r-e) <= r*r {
				continue
			}
			img.Pix[img.PixOffset(x, y)+3] = 0
			img.Pix[img.PixOffset(int(W)-1-x, y)+3] = 0
			img.Pix[img.PixOffset(x, int(H)-1-y)+3] = 0
			img.Pix[img.PixOffset(int(W)-1-x, int(H)-1-y)+3] = 0
		}
	}
}

func sq(v float64) float64 { return v * v }

// applyCanvasMask azzera l'alfa fuori dalla forma della scheda.
func applyCanvasMask(img *image.NRGBA, shape string, radius float64) {
	b := img.Bounds()
	w := float64(b.Dx())
	h := float64(b.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	rf := radius / math.Min(w, h)
	aspect := w / h
	for y := 0; y < b.Dy(); y++ {
		v := (float64(y) + 0.5) / h
		for x := 0; x < b.Dx(); x++ {
			u := (float64(x) + 0.5) / w
			if !canvasContains(shape, u, v, rf, aspect) {
				img.Pix[img.PixOffset(x, y)+3] = 0
			}
		}
	}
}

// drawCanvasBorder traccia il bordo lungo il contorno della scheda.
func drawCanvasBorder(img *image.NRGBA, st Style, radius, modulePx float64) {
	b := img.Bounds()
	w := float64(b.Dx())
	h := float64(b.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	bw := math.Max(1, st.Border.Width*modulePx)
	if bw*2 >= math.Min(w, h) {
		return
	}
	rf := radius / math.Min(w, h)
	aspect := w / h
	sx := 1 - 2*bw/w
	sy := 1 - 2*bw/h
	innerR := math.Max(0, radius-bw) / math.Min(w, h)
	r, g, bl, a := st.Border.Color.RGBA()
	c := color.NRGBA{r, g, bl, a}
	for y := 0; y < b.Dy(); y++ {
		v := (float64(y) + 0.5) / h
		for x := 0; x < b.Dx(); x++ {
			u := (float64(x) + 0.5) / w
			if !canvasContains(st.CanvasShape, u, v, rf, aspect) {
				continue
			}
			iu := 0.5 + (u-0.5)/sx
			iv := 0.5 + (v-0.5)/sy
			if canvasContains(st.CanvasShape, iu, iv, innerR, aspect) {
				continue
			}
			if st.Border.Dashed {
				ang := math.Atan2(v-0.5, u-0.5)
				t := (ang + math.Pi) / (2 * math.Pi)
				if int(t*40)%2 == 1 {
					continue
				}
			}
			blendPixel(img, x, y, c.R, c.G, c.B, c.A)
		}
	}
}

// applyCanvasShadow disegna l'ombra sfocata sotto la scheda.
func applyCanvasShadow(img *image.NRGBA, st Style, modulePx, radius float64) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	off := int(math.Round(st.Shadow.OffsetY * modulePx))
	rf := radius / math.Min(float64(w), float64(h))
	aspect := float64(w) / float64(h)
	mask := make([]float32, w*h)
	for y := 0; y < h; y++ {
		my := y - off
		if my < 0 || my >= h {
			continue
		}
		v := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			if canvasContains(st.CanvasShape, u, v, rf, aspect) {
				mask[my*w+x] = 1
			}
		}
	}
	blurMask(mask, w, h, st.Shadow.Blur*modulePx)
	r, g, bl, _ := st.Shadow.Color.RGBA()
	for i, m := range mask {
		if m <= 0.002 {
			continue
		}
		x, y := i%w, i/w
		if img.Pix[img.PixOffset(x, y)+3] != 0 {
			// Non coprire il contenuto della scheda: l'ombra resta dietro.
			continue
		}
		a := float64(m) * st.Shadow.Opacity
		if a > 1 {
			a = 1
		}
		blendPixel(img, x, y, r, g, bl, uint8(a*255+0.5))
	}
}

// blurMask applica tre passate di box blur separabile. La maschera è float32:
// la precisione è più che sufficiente per l'alpha e dimezza la memoria.
func blurMask(mask []float32, w, h int, radius float64) {
	r := int(math.Round(radius))
	if r < 1 {
		return
	}
	tmp := make([]float32, len(mask))
	for pass := 0; pass < 3; pass++ {
		boxBlurH(mask, tmp, w, h, r)
		boxBlurV(tmp, mask, w, h, r)
	}
}

func boxBlurH(src, dst []float32, w, h, r int) {
	win := float32(2*r + 1)
	for y := 0; y < h; y++ {
		row := y * w
		sum := float32(0)
		for x := 0; x <= r && x < w; x++ {
			sum += src[row+x]
		}
		for x := 0; x < w; x++ {
			dst[row+x] = sum / win
			if x-r >= 0 {
				sum -= src[row+x-r]
			}
			if x+r+1 < w {
				sum += src[row+x+r+1]
			}
		}
	}
}

func boxBlurV(src, dst []float32, w, h, r int) {
	win := float32(2*r + 1)
	for x := 0; x < w; x++ {
		sum := float32(0)
		for y := 0; y <= r && y < h; y++ {
			sum += src[y*w+x]
		}
		for y := 0; y < h; y++ {
			dst[y*w+x] = sum / win
			if y-r >= 0 {
				sum -= src[(y-r)*w+x]
			}
			if y+r+1 < h {
				sum += src[(y+r+1)*w+x]
			}
		}
	}
}

func fillRect(img *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	stddraw.Draw(img, r, &image.Uniform{C: c}, image.Point{}, stddraw.Src)
}

func blendPixel(img *image.NRGBA, x, y int, r, g, b, a uint8) {
	if a == 0 {
		return
	}
	if !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	i := img.PixOffset(x, y)
	if a == 255 {
		img.Pix[i] = r
		img.Pix[i+1] = g
		img.Pix[i+2] = b
		img.Pix[i+3] = 255
		return
	}
	sa := float64(a) / 255
	da := float64(img.Pix[i+3]) / 255
	oa := sa + da*(1-sa)
	if oa == 0 {
		return
	}
	img.Pix[i] = uint8((float64(r)*sa+float64(img.Pix[i])*da*(1-sa))/oa + 0.5)
	img.Pix[i+1] = uint8((float64(g)*sa+float64(img.Pix[i+1])*da*(1-sa))/oa + 0.5)
	img.Pix[i+2] = uint8((float64(b)*sa+float64(img.Pix[i+2])*da*(1-sa))/oa + 0.5)
	img.Pix[i+3] = uint8(oa*255 + 0.5)
}

func drawFrameText(img *image.NRGBA, st Style, total int, frameH, modulePx, frameTop float64) error {
	if err := loadFonts(); err != nil {
		return err
	}
	title := frameText(st.Frame.Text, st.Frame.Uppercase)
	sub := frameText(st.Frame.Subtitle, st.Frame.Uppercase)
	if title == "" && sub == "" {
		return nil
	}
	frameHeightPx := frameH * modulePx
	r, g, b, a := st.Frame.TextColor.RGBA()
	c := color.NRGBA{r, g, b, a}

	if sub != "" {
		ts := math.Max(8, frameHeightPx*0.28*st.Frame.FontScale)
		ss := math.Max(7, frameHeightPx*0.22*st.Frame.FontScale)
		if err := drawTextLine(img, st.Frame.Font, title, ts, st.Frame.LetterSpacing,
			frameTop+frameHeightPx*0.38, st.Frame.Align, c); err != nil {
			return err
		}
		return drawTextLine(img, st.Frame.Font, sub, ss, st.Frame.LetterSpacing,
			frameTop+frameHeightPx*0.72, st.Frame.Align, c)
	}
	fs := math.Max(8, frameHeightPx*0.36*st.Frame.FontScale)
	return drawTextLine(img, st.Frame.Font, title, fs, st.Frame.LetterSpacing,
		frameTop+frameHeightPx*0.64, st.Frame.Align, c)
}

// drawTextLine disegna una riga centrata verticalmente sulla baseline
// indicata, ridimensionandola se non entra nella larghezza.
func drawTextLine(img *image.NRGBA, fontName, text string, size, spacingRatio, baseline float64, align string, c color.NRGBA) error {
	if text == "" {
		return nil
	}
	if err := loadFonts(); err != nil {
		return err
	}
	f := sdfFont(fontName)
	if f == nil {
		return errors.New("font non disponibile")
	}
	maxWidth := float64(img.Bounds().Dx()) * 0.88
	var raster *sdfTextRaster
	spacing := 0.0
	for {
		raster = newSDFTextRaster(f, size)
		spacing = spacingRatio * size
		if raster.advance(text, spacing) <= maxWidth || size <= 8 {
			break
		}
		size *= 0.92
	}

	adv := raster.advance(text, spacing)
	var x float64
	switch align {
	case "left":
		x = float64(img.Bounds().Dx()) * 0.06
	case "right":
		x = float64(img.Bounds().Dx())*0.94 - adv
	default:
		x = (float64(img.Bounds().Dx()) - adv) / 2
	}
	raster.drawLine(img, text, spacing, x, baseline, c)
	return nil
}

func compositeLogo(img *image.NRGBA, st Style, total int, modulePx, yOffsetPx float64) error {
	src, err := decodeImageData(st.Logo.Data)
	if err != nil {
		return err
	}
	size, x, y, pad := logoGeometryAt(st, total, yOffsetPx/modulePx)
	// Coordinate in pixel dell'immagine (già sovracampionata).
	pxSize := size * modulePx
	pxX := x * modulePx
	pxY := y * modulePx
	pxPad := pad * modulePx
	if pxSize < 4 {
		return errors.New("logo troppo piccolo")
	}

	// Sfondo.
	if st.Logo.UseBackground {
		bs := pxSize + 2*pxPad
		bx := pxX - pxPad
		by := pxY - pxPad
		rr := bs * logoShapeRadius(st.Logo.Shape, st.Logo.Radius)
		r, g, b, a := st.Logo.Background.RGBA()
		fillRoundRect(img, bx, by, bs, bs, rr, rr, rr, rr, color.NRGBA{r, g, b, a})
	}

	target := int(math.Round(pxSize))
	if target < 1 {
		return errors.New("logo troppo piccolo")
	}
	dst := scaleImageHQ(src, target)

	applyLogoMask(dst, st.Logo.Shape, st.Logo.Radius)
	if st.Logo.Opacity < 1 {
		applyOpacity(dst, st.Logo.Opacity)
	}

	stddraw.Draw(img, image.Rect(int(pxX), int(pxY), int(pxX)+target, int(pxY)+target),
		dst, image.Point{}, stddraw.Over)

	if st.Logo.RingWidth > 0 {
		ringBox := pxSize
		ringX, ringY := pxX, pxY
		if st.Logo.UseBackground {
			ringBox = pxSize + 2*pxPad
			ringX -= pxPad
			ringY -= pxPad
		}
		r, g, b, a := st.Logo.RingColor.RGBA()
		drawLogoRing(img, st.Logo.Shape, st.Logo.Radius, ringX, ringY, ringBox, ringBox*st.Logo.RingWidth,
			color.NRGBA{r, g, b, a})
	}
	return nil
}

func logoContains(shape string, u, v, radius float64) bool {
	switch shape {
	case "circle":
		dx, dy := u-0.5, v-0.5
		return dx*dx+dy*dy <= 0.25
	case "square":
		return true
	default:
		r := clamp(radius, 0, 0.5)
		return roundRectContains(u, v, 0, 0, 1, 1, r, r, r, r)
	}
}

func drawLogoRing(img *image.NRGBA, shape string, radius, x, y, box, thickness float64, c color.NRGBA) {
	if thickness <= 0 || box <= 0 {
		return
	}
	inner := box - 2*thickness
	if inner < 0 {
		inner = 0
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	x1, y1 := int(math.Ceil(x+box)), int(math.Ceil(y+box))
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			u := (float64(px) + 0.5 - x) / box
			v := (float64(py) + 0.5 - y) / box
			if u < 0 || u > 1 || v < 0 || v > 1 {
				continue
			}
			if !logoContains(shape, u, v, radius) {
				continue
			}
			if inner > 0 {
				iu := (float64(px) + 0.5 - (x + thickness)) / inner
				iv := (float64(py) + 0.5 - (y + thickness)) / inner
				if iu >= 0 && iu <= 1 && iv >= 0 && iv <= 1 && logoContains(shape, iu, iv, radius) {
					continue
				}
			}
			blendPixel(img, px, py, c.R, c.G, c.B, c.A)
		}
	}
}

func logoShapeRadius(shape string, radius float64) float64 {
	switch shape {
	case "circle":
		return 0.5
	case "square":
		return 0
	default:
		return radius
	}
}

func applyOpacity(img *image.NRGBA, opacity float64) {
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = uint8(float64(img.Pix[i])*opacity + 0.5)
	}
}

func applyLogoMask(img *image.NRGBA, shape string, radius float64) {
	if shape == "" || shape == "square" {
		return
	}
	w := float64(img.Bounds().Dx())
	h := float64(img.Bounds().Dy())
	r := logoShapeRadius(shape, radius)
	for y := 0; y < img.Bounds().Dy(); y++ {
		v := (float64(y) + 0.5) / h
		for x := 0; x < img.Bounds().Dx(); x++ {
			u := (float64(x) + 0.5) / w
			inside := false
			if shape == "circle" {
				dx, dy := u-0.5, v-0.5
				inside = dx*dx+dy*dy <= 0.25
			} else {
				inside = roundRectContains(u, v, 0, 0, 1, 1, r, r, r, r)
			}
			if !inside {
				img.Pix[img.PixOffset(x, y)+3] = 0
			}
		}
	}
}

func fillRoundRect(img *image.NRGBA, x, y, w, h, rTL, rTR, rBR, rBL float64, c color.NRGBA) {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	x1, y1 := int(math.Ceil(x+w)), int(math.Ceil(y+h))
	// I raggi arrivano in pixel: normalizziamoli sul box.
	nTL, nTR := rTL/w, rTR/w
	nBR, nBL := rBR/w, rBL/w
	for py := y0; py < y1; py++ {
		for pxx := x0; pxx < x1; pxx++ {
			u := (float64(pxx) + 0.5 - x) / w
			v := (float64(py) + 0.5 - y) / h
			if u < 0 || u > 1 || v < 0 || v > 1 {
				continue
			}
			if !roundRectContains(u, v, 0, 0, 1, 1, nTL, nTR, nBR, nBL) {
				continue
			}
			blendPixel(img, pxx, py, c.R, c.G, c.B, c.A)
		}
	}
}

func fillRoundedRect(img *image.NRGBA, x, y, w, h, r float64, c color.NRGBA) {
	fillRoundRect(img, x, y, w, h, r, r, r, r, c)
}

// scaleImageHQ riduce un'immagine con Catmull-Rom e, per riduzioni forti,
// costruisce prima una catena di mipmap. Evita l'aliasing dei loghi grandi.
func scaleImageHQ(src image.Image, size int) *image.NRGBA {
	if size < 1 {
		size = 1
	}
	cur := src
	for {
		b := cur.Bounds()
		if b.Dx() <= size*2 || b.Dy() <= size*2 {
			break
		}
		w := b.Dx() / 2
		h := b.Dy() / 2
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		next := image.NewNRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(next, next.Bounds(), cur, b, stddraw.Src, nil)
		cur = next
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), cur, cur.Bounds(), stddraw.Src, nil)
	return dst
}

// scaleImageHQCanvas è la variante float di scaleImageHQ: converte l'immagine
// in un canvas del motore, costruisce mipmap con Catmull-Rom e restituisce il
// risultato senza quantizzazione a 8 bit. Usata dal logo per evitare bande e
// perdita di dettaglio prima del compositing.
func scaleImageHQCanvas(src image.Image, size int) *engine.Canvas {
	if size < 1 {
		size = 1
	}
	b := src.Bounds()
	cur := engine.NewCanvas(b.Dx(), b.Dy())
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, g, bl, a := engine.RGBA(src.At(b.Min.X+x, b.Min.Y+y))
			cur.Set(x, y, r, g, bl, a)
		}
	}
	for {
		if cur.W <= size*2 || cur.H <= size*2 {
			break
		}
		w := cur.W / 2
		h := cur.H / 2
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		cur = cur.Resize(w, h)
	}
	return cur.Resize(size, size)
}

func decodeImageData(data string) (image.Image, error) {
	data = strings.TrimSpace(data)
	raw := data
	if strings.HasPrefix(data, "data:") {
		if i := strings.Index(data, ","); i >= 0 {
			raw = data[i+1:]
		}
	}
	key := imageKey(raw)
	if img, ok := images.get(key); ok {
		return img, nil
	}
	dec, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		// Prova senza padding o con URL encoding.
		dec, err = base64.RawStdEncoding.DecodeString(raw)
		if err != nil {
			return nil, err
		}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(dec))
	if err != nil {
		return nil, err
	}
	if err := engine.ValidateImageSize(cfg.Width, cfg.Height); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(dec))
	if err != nil {
		return nil, err
	}
	images.put(key, img)
	return img, nil
}

// Registra i decoder usati per i loghi.
var (
	_ = gif.Decode
	_ = jpeg.Decode
	_ = png.Decode
)
