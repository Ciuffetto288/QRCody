package qr

import (
	"context"
	"encoding/base64"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Result contiene l'output di un rendering e i metadati del codice.
type Result struct {
	SVG          string    `json:"svg"`
	Matrix       *Matrix   `json:"-"`
	Warnings     []Warning `json:"warnings"`
	Content      string    `json:"content"`
	TotalModules int       `json:"totalModules"`
	Version      int       `json:"version"`
	ECC          string    `json:"ecc"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	Pixelated    bool      `json:"pixelated"`
}

// RenderSVG genera l'SVG vettoriale del QR.
// needsRasterGradient indica i gradienti che SVG non sa rappresentare in
// modo esatto. In quel caso l'SVG incorpora il raster, così anteprima ed
// export restano identici.
func needsRasterGradient(st Style) bool {
	for _, g := range []Gradient{st.Gradient, st.BGradient} {
		if !g.Enabled {
			continue
		}
		switch g.Type {
		case "conic", "repeating-linear", "repeating-radial":
			return true
		}
	}
	return false
}

func RenderSVG(payload string, style Style, px int) (*Result, error) {
	return RenderSVGContext(context.Background(), payload, style, px)
}

// RenderSVGContext è la variante annullabile di RenderSVG usata dall'anteprima.
func RenderSVGContext(run context.Context, payload string, style Style, px int) (*Result, error) {
	if run == nil {
		run = context.Background()
	}
	if err := run.Err(); err != nil {
		return nil, err
	}
	style.Normalize()
	if px < 64 {
		px = 64
	}
	if px > 8192 {
		px = 8192
	}
	if style.Creative.Enabled || needsRasterGradient(style) {
		res, pngData, err := RenderPNGContext(run, payload, style, px)
		if err != nil {
			return nil, err
		}
		b64 := base64.StdEncoding.EncodeToString(pngData)
		res.SVG = fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Codice QR"><image width="%d" height="%d" preserveAspectRatio="xMidYMid meet" href="data:image/png;base64,%s"/></svg>`,
			res.Width, res.Height, res.Width, res.Height, res.Width, res.Height, b64)
		res.Pixelated = true
		return res, nil
	}
	m, err := Encode(payload, style.ECC)
	if err != nil {
		return nil, err
	}
	total := m.Size + 2*style.QuietZone
	frameH := 0.0
	if style.Frame.Enabled && strings.TrimSpace(style.Frame.Text) != "" {
		frameH = style.Frame.Height
	}
	totalH := float64(total) + frameH
	qrTop := 0.0
	if frameH > 0 && style.Frame.Position == "top" {
		qrTop = frameH
	}
	height := int(math.Round(float64(px) * totalH / float64(total)))

	canvasShape := style.CanvasShape
	canvasR := canvasRadius(style, total, totalH)
	effGap := style.ModuleGap + (1 - style.ModuleScale)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %s" role="img" aria-label="Codice QR">`,
		px, height, total, f(totalH))
	b.WriteString("<defs>")
	if style.Gradient.Enabled {
		b.WriteString(gradientDef(style.Gradient, "qrGradient", total, qrTop, qrTop+float64(total)))
	}
	if style.BGradient.Enabled && len(style.BGradient.Stops) > 0 {
		b.WriteString(gradientDef(style.BGradient, "qrBGradient", total, 0, totalH))
	}
	if style.Pattern.Type != "none" {
		b.WriteString(patternDef(style.Pattern, "qrPattern"))
	}
	if style.Logo.Enabled && style.Logo.Data != "" {
		logoSize, logoX, logoY, _ := logoGeometryAt(style, total, qrTop)
		fmt.Fprintf(&b, `<clipPath id="logoClip"><path d="%s"/></clipPath>`,
			logoShapePath(style.Logo.Shape, logoX, logoY, logoSize, style.Logo.Radius))
	}
	if canvasShape != "square" {
		fmt.Fprintf(&b, `<clipPath id="canvasClip"><path d="%s"/></clipPath>`,
			canvasPath(canvasShape, float64(total), totalH, canvasR))
	}
	if style.Shadow.Enabled && !style.Transparent {
		fmt.Fprintf(&b, `<filter id="canvasShadow" x="-30%%" y="-30%%" width="160%%" height="160%%">`+
			`<feGaussianBlur in="SourceAlpha" stdDeviation="%s"/>`+
			`<feOffset dx="0" dy="%s" result="off"/>`+
			`<feFlood flood-color="%s" flood-opacity="%s"/>`+
			`<feComposite in2="off" operator="in"/>`+
			`<feMerge><feMergeNode/><feMergeNode in="SourceGraphic"/></feMerge></filter>`,
			f(style.Shadow.Blur), f(style.Shadow.OffsetY),
			style.Shadow.Color.Hex(), f(style.Shadow.Opacity))
	}
	b.WriteString("</defs>")

	bgPath := canvasPath(canvasShape, float64(total), totalH, canvasR)
	if !style.Transparent {
		bgFill := style.BG.Hex()
		if style.BGradient.Enabled && len(style.BGradient.Stops) > 0 {
			bgFill = "url(#qrBGradient)"
		}
		filter := ""
		if style.Shadow.Enabled {
			filter = ` filter="url(#canvasShadow)"`
		}
		fmt.Fprintf(&b, `<path d="%s" fill="%s"%s/>`, bgPath, bgFill, filter)
	}
	if style.Pattern.Type != "none" {
		fmt.Fprintf(&b, `<rect width="%d" height="%s" fill="url(#qrPattern)" opacity="%s"%s/>`,
			total, f(totalH), f(style.Pattern.Opacity), canvasClipAttr(style))
	}
	if style.Border.Enabled && canvasShape != "square" {
		bw := style.Border.Width
		innerW := float64(total) - bw
		innerH := totalH - bw
		innerR := canvasR - bw/2
		if innerR < 0 {
			innerR = 0
		}
		dash := ""
		if style.Border.Dashed {
			dash = fmt.Sprintf(` stroke-dasharray="%s %s"`, f(bw*2.2), f(bw*1.6))
		}
		fmt.Fprintf(&b, `<g transform="translate(%s %s)"><path d="%s" fill="none" stroke="%s" stroke-width="%s"%s/></g>`,
			f(bw/2), f(bw/2), canvasPath(canvasShape, innerW, innerH, innerR),
			style.Border.Color.Hex(), f(bw), dash)
	}

	fill := style.FG.Hex()
	if style.Gradient.Enabled {
		fill = "url(#qrGradient)"
	}
	clip := canvasClipAttr(style)

	// Moduli (esclusi i tre finder, disegnati separatamente).
	var path strings.Builder
	jitter := style.ModuleJitter
	for y := 0; y < m.Size; y++ {
		for x := 0; x < m.Size; x++ {
			if !m.At(x, y) || inFinder(x, y, m.Size) {
				continue
			}
			hasN := y > 0 && m.At(x, y-1) && !inFinder(x, y-1, m.Size)
			hasS := y < m.Size-1 && m.At(x, y+1) && !inFinder(x, y+1, m.Size)
			hasW := x > 0 && m.At(x-1, y) && !inFinder(x-1, y, m.Size)
			hasE := x < m.Size-1 && m.At(x+1, y) && !inFinder(x+1, y, m.Size)
			var d string
			if style.Connected {
				d = connectedModulePath(x+style.QuietZone, y+style.QuietZone, hasN, hasS, hasW, hasE)
			} else {
				d = modulePathRot(style.ModuleShape, x+style.QuietZone, y+style.QuietZone, effGap, style.ModuleRadius, float64(style.ModuleRotation))
			}
			if jitter > 0 {
				dx, dy, rot := moduleJitter(x, y, jitter)
				cx := float64(x+style.QuietZone) + 0.5
				cy := float64(y+style.QuietZone) + 0.5
				fmt.Fprintf(&b, `<path d="%s" fill="%s" transform="translate(%s %s) rotate(%s %s %s)"%s%s/>`,
					d, fill, f(dx), f(dy), f(rot), f(cx), f(cy), svgTranslateY(qrTop), clip)
			} else {
				path.WriteString(d)
			}
		}
	}
	if path.Len() > 0 {
		fmt.Fprintf(&b, `<path d="%s" fill="%s" fill-rule="nonzero"%s%s/>`, path.String(), fill, svgTranslateY(qrTop), clip)
	}

	// Occhi.
	eyeFill := fill
	if style.UseEyeColors {
		eyeFill = style.EyeOuter.Hex()
	}
	ballFill := fill
	if style.UseEyeColors {
		ballFill = style.EyeInner.Hex()
	}
	if qrTop != 0 {
		fmt.Fprintf(&b, `<g transform="translate(0 %s)">`, f(qrTop))
	}
	for _, o := range eyeOrigins(m.Size) {
		ox := o[0] + style.QuietZone
		oy := o[1] + style.QuietZone
		rot := ""
		if style.EyeRotation != 0 {
			rot = fmt.Sprintf(` transform="rotate(%d %s %s)"`, style.EyeRotation, f(float64(ox)+3.5), f(float64(oy)+3.5))
		}
		fmt.Fprintf(&b, `<path d="%s" fill="%s" fill-rule="evenodd"%s%s/>`, eyeOuterPathT(style.EyeFrame, ox, oy, style.EyeThickness), eyeFill, rot, clip)
		fmt.Fprintf(&b, `<path d="%s" fill="%s"%s%s/>`, eyeBallPath(style.EyeBall, ox, oy), ballFill, rot, clip)
	}
	if qrTop != 0 {
		b.WriteString("</g>")
	}

	// Logo.
	if style.Logo.Enabled && style.Logo.Data != "" {
		logoSize, logoX, logoY, pad := logoGeometryAt(style, total, qrTop)
		href := normalizeImageData(style.Logo.Data)
		if href != "" {
			if style.Logo.UseBackground {
				bgSize := logoSize + 2*pad
				fmt.Fprintf(&b, `<path d="%s" fill="%s"/>`,
					logoShapePath(style.Logo.Shape, logoX-pad, logoY-pad, bgSize, style.Logo.Radius), style.Logo.Background.Hex())
			}
			if style.Logo.RingWidth > 0 {
				ringBox := logoSize
				ringX, ringY := logoX, logoY
				if style.Logo.UseBackground {
					ringBox = logoSize + 2*pad
					ringX -= pad
					ringY -= pad
				}
				fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="%s"/>`,
					logoShapePath(style.Logo.Shape, ringX, ringY, ringBox, style.Logo.Radius),
					style.Logo.RingColor.Hex(), f(ringBox*style.Logo.RingWidth))
			}
			opacity := ""
			if style.Logo.Opacity < 1 {
				opacity = ` opacity="` + f(style.Logo.Opacity) + `"`
			}
			fmt.Fprintf(&b, `<image x="%s" y="%s" width="%s" height="%s" preserveAspectRatio="xMidYMid meet" clip-path="url(#logoClip)" href="%s"%s/>`,
				f(logoX), f(logoY), f(logoSize), f(logoSize), href, opacity)
		}
	}

	// Cornice.
	if frameH > 0 {
		title := frameText(style.Frame.Text, style.Frame.Uppercase)
		sub := frameText(style.Frame.Subtitle, style.Frame.Uppercase)
		r := frameH * style.Frame.Radius
		frameY := float64(total)
		path := roundRectPath(0, frameY, float64(total), frameY+frameH, r, r, 0, 0)
		if style.Frame.Position == "top" {
			frameY = 0
			path = roundRectPath(0, 0, float64(total), frameH, 0, 0, r, r)
		}
		fmt.Fprintf(&b, `<path d="%s" fill="%s"%s/>`, path, style.Frame.Background.Hex(), canvasClipAttr(style))

		family, italic := frameFont(style.Frame.Font)
		x, anchor := frameAnchor(style.Frame.Align, total)
		styleAttr := ""
		if italic {
			styleAttr = ` font-style="italic"`
		}
		emit := func(text string, size, spacing, baseline float64) {
			if text == "" {
				return
			}
			ls := ""
			if spacing > 0 {
				ls = ` letter-spacing="` + f(spacing) + `"`
			}
			fmt.Fprintf(&b, `<text x="%s" y="%s" text-anchor="%s" font-family="%s" font-weight="600" font-size="%s" fill="%s"%s%s>%s</text>`,
				f(x), f(baseline), anchor, family, f(size), style.Frame.TextColor.Hex(), ls, styleAttr, xmlEscape(text))
		}
		if sub != "" {
			ts, tsp := fitFrameText(title, frameH*0.30*style.Frame.FontScale, style.Frame.LetterSpacing, float64(total))
			ss, ssp := fitFrameText(sub, frameH*0.20*style.Frame.FontScale, style.Frame.LetterSpacing, float64(total))
			emit(title, ts, tsp, frameY+frameH*0.44)
			emit(sub, ss, ssp, frameY+frameH*0.80)
		} else {
			fs, sp := fitFrameText(title, frameH*0.38*style.Frame.FontScale, style.Frame.LetterSpacing, float64(total))
			emit(title, fs, sp, frameY+frameH/2+fs*0.35)
		}
	}

	b.WriteString("</svg>")
	if err := run.Err(); err != nil {
		return nil, err
	}

	return &Result{
		SVG:          b.String(),
		Matrix:       m,
		Warnings:     style.CheckQuality(m),
		Content:      payload,
		TotalModules: total,
		Version:      m.Version,
		ECC:          m.Level,
		Width:        px,
		Height:       height,
	}, nil
}

func patternDef(p Pattern, id string) string {
	spacing := math.Max(0.8, 2*p.Scale)
	color := p.Color.Hex()
	var inner string
	switch p.Type {
	case "dots":
		inner = fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
			f(spacing/2), f(spacing/2), f(math.Max(0.08, spacing*0.12)), color)
	case "grid":
		inner = fmt.Sprintf(`<path d="M0 0H%sM0 0V%s" fill="none" stroke="%s" stroke-width="%s"/>`,
			f(spacing), f(spacing), color, f(math.Max(0.04, spacing*0.05)))
	case "diagonal":
		inner = fmt.Sprintf(`<path d="M0 %sL%s 0" fill="none" stroke="%s" stroke-width="%s"/>`,
			f(spacing), f(spacing), color, f(math.Max(0.05, spacing*0.06)))
	case "scanlines":
		inner = fmt.Sprintf(`<path d="M0 %sH%s" fill="none" stroke="%s" stroke-width="%s"/>`,
			f(spacing/2), f(spacing), color, f(math.Max(0.05, spacing*0.07)))
	case "waves":
		inner = fmt.Sprintf(`<path d="M0 %sC%s %s %s %s %s %s" fill="none" stroke="%s" stroke-width="%s"/>`,
			f(spacing/2), f(spacing/4), f(spacing*0.1), f(spacing*0.75), f(spacing*0.9),
			f(spacing), f(spacing/2), color, f(math.Max(0.05, spacing*0.07)))
	case "hex":
		r := spacing * 0.46
		var b strings.Builder
		for i := 0; i < 6; i++ {
			ang := math.Pi/3*float64(i) + math.Pi/6
			x := spacing/2 + r*math.Cos(ang)
			y := spacing/2 + r*math.Sin(ang)
			if i == 0 {
				fmt.Fprintf(&b, "M%s %s", f(x), f(y))
			} else {
				fmt.Fprintf(&b, "L%s %s", f(x), f(y))
			}
		}
		b.WriteString("Z")
		inner = fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="%s"/>`, b.String(), color, f(math.Max(0.05, spacing*0.06)))
	}
	return fmt.Sprintf(`<pattern id="%s" width="%s" height="%s" patternUnits="userSpaceOnUse">%s</pattern>`,
		id, f(spacing), f(spacing), inner)
}

func svgTranslateY(y float64) string {
	if y == 0 {
		return ""
	}
	return fmt.Sprintf(` transform="translate(0 %s)"`, f(y))
}

func canvasRadius(st Style, total int, totalH float64) float64 {
	base := math.Min(float64(total), totalH)
	return base * st.CanvasRadius
}

func canvasClipAttr(st Style) string {
	if st.CanvasShape != "square" {
		return ` clip-path="url(#canvasClip)"`
	}
	return ""
}

func frameText(s string, upper bool) string {
	s = strings.TrimSpace(s)
	if upper {
		s = strings.ToUpper(s)
	}
	return s
}

func frameFont(font string) (family string, italic bool) {
	switch font {
	case "mono":
		return "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace", false
	case "italic":
		return "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif", true
	}
	return "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif", false
}

func frameAnchor(align string, total int) (x float64, anchor string) {
	switch align {
	case "left":
		return float64(total) * 0.06, "start"
	case "right":
		return float64(total) * 0.94, "end"
	}
	return float64(total) / 2, "middle"
}

// fitFrameText riduce il testo finché entra nella larghezza disponibile.
func fitFrameText(text string, size, letterSpacing, total float64) (float64, float64) {
	if text == "" {
		return size, 0
	}
	runes := float64(len([]rune(text)))
	sp := letterSpacing * size
	est := runes*size*0.58 + math.Max(0, runes-1)*sp
	maxWidth := total * 0.88
	if est > maxWidth && est > 0 {
		size *= maxWidth / est
		sp = letterSpacing * size
	}
	return size, sp
}

func gradientDef(g Gradient, id string, total int, y0, y1 float64) string {
	var b strings.Builder
	if g.Type == "radial" {
		fmt.Fprintf(&b, `<radialGradient id="%s" gradientUnits="userSpaceOnUse" cx="%s" cy="%s" r="%s">`,
			id, f(float64(total)/2), f((y0+y1)/2), f(float64(total)/2))
	} else {
		rad := g.Angle * math.Pi / 180
		dx, dy := math.Cos(rad), math.Sin(rad)
		x1 := 0.5 - dx/2
		y1n := 0.5 - dy/2
		x2 := 0.5 + dx/2
		y2 := 0.5 + dy/2
		fmt.Fprintf(&b, `<linearGradient id="%s" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s">`,
			id, f(x1*float64(total)), f(y0+(y1-y0)*y1n), f(x2*float64(total)), f(y0+(y1-y0)*y2))
	}
	stops := append([]GradientStop(nil), g.Stops...)
	sort.Slice(stops, func(i, j int) bool { return stops[i].Offset < stops[j].Offset })
	for _, s := range stops {
		fmt.Fprintf(&b, `<stop offset="%s" stop-color="%s"/>`, f(s.Offset), s.Color.Hex())
	}
	if g.Type == "radial" {
		b.WriteString("</radialGradient>")
	} else {
		b.WriteString("</linearGradient>")
	}
	return b.String()
}

// gradientAt campiona il gradiente in coordinate normalizzate 0..1.
func gradientAt(g Gradient, u, v float64) (uint8, uint8, uint8) {
	return newGradientSampler(g).at(u, v)
}

type gradientSampler struct {
	g     Gradient
	stops []GradientStop
	lut   [][3]uint8
	dirX  float64
	dirY  float64
}

const gradientLUTSize = 1024

func newGradientSampler(g Gradient) *gradientSampler {
	stops := append([]GradientStop(nil), g.Stops...)
	sort.Slice(stops, func(i, j int) bool { return stops[i].Offset < stops[j].Offset })
	s := &gradientSampler{g: g, stops: stops}
	rad := g.Angle * math.Pi / 180
	s.dirX, s.dirY = math.Cos(rad), math.Sin(rad)
	if g.Enabled && len(stops) > 0 {
		s.lut = make([][3]uint8, gradientLUTSize+1)
		for i := 0; i <= gradientLUTSize; i++ {
			s.lut[i] = s.sampleStops(float64(i) / gradientLUTSize)
		}
	}
	return s
}

// at campiona il gradiente in coordinate normalizzate 0..1.
func (s *gradientSampler) at(u, v float64) (uint8, uint8, uint8) {
	g := s.g
	if !g.Enabled || len(s.stops) == 0 {
		return 17, 17, 17
	}
	var t float64
	switch g.Type {
	case "radial", "repeating-radial":
		dx, dy := u-0.5, v-0.5
		t = math.Sqrt(dx*dx+dy*dy) / 0.5
	case "conic":
		ang := math.Atan2(v-0.5, u-0.5) - g.Angle*math.Pi/180
		t = ang/(2*math.Pi) + 0.5
		t -= math.Floor(t)
	default:
		t = (u-0.5)*s.dirX + (v-0.5)*s.dirY + 0.5
	}
	if g.Type == "repeating-linear" || g.Type == "repeating-radial" {
		rep := g.Repeat
		if rep < 1 {
			rep = 1
		}
		t *= rep
		t -= math.Floor(t)
	} else {
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
	}
	pos := t * gradientLUTSize
	i := int(pos)
	if i >= gradientLUTSize {
		c := s.lut[gradientLUTSize]
		return c[0], c[1], c[2]
	}
	f := pos - float64(i)
	a, b := s.lut[i], s.lut[i+1]
	return uint8(float64(a[0]) + (float64(b[0])-float64(a[0]))*f + 0.5),
		uint8(float64(a[1]) + (float64(b[1])-float64(a[1]))*f + 0.5),
		uint8(float64(a[2]) + (float64(b[2])-float64(a[2]))*f + 0.5)
}

func (s *gradientSampler) sampleStops(t float64) [3]uint8 {
	stops := s.stops
	if t <= stops[0].Offset {
		r, g, b, _ := stops[0].Color.RGBA()
		return [3]uint8{r, g, b}
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].Offset {
			span := stops[i].Offset - stops[i-1].Offset
			lt := 1.0
			if span > 0 {
				lt = (t - stops[i-1].Offset) / span
			}
			r1, g1, b1, _ := stops[i-1].Color.RGBA()
			r2, g2, b2, _ := stops[i].Color.RGBA()
			return [3]uint8{lerp8(r1, r2, lt), lerp8(g1, g2, lt), lerp8(b1, b2, lt)}
		}
	}
	r, g, b, _ := stops[len(stops)-1].Color.RGBA()
	return [3]uint8{r, g, b}
}

func lerp8(a, b uint8, t float64) uint8 {
	return uint8(float64(a) + (float64(b)-float64(a))*t + 0.5)
}

// logoGeometry restituisce lato, posizione e padding del logo in unità modulo.
func logoGeometry(st Style, total int) (size, x, y, pad float64) {
	return logoGeometryAt(st, total, 0)
}

func logoGeometryAt(st Style, total int, yOffset float64) (size, x, y, pad float64) {
	qr := float64(total - 2*st.QuietZone)
	size = qr * st.Logo.Scale
	pad = size * st.Logo.Padding
	center := float64(total) / 2
	x = center - size/2
	y = yOffset + center - size/2
	return
}

func logoShapePath(shape string, x, y, box, radius float64) string {
	switch shape {
	case "square":
		return rectPath(x, y, x+box, y+box)
	case "circle":
		return circlePath(x+box/2, y+box/2, box/2)
	default:
		r := box * radius
		return roundRectPath(x, y, x+box, y+box, r, r, r, r)
	}
}

func normalizeImageData(data string) string {
	data = strings.TrimSpace(data)
	if strings.HasPrefix(data, "data:image/") {
		return data
	}
	if data == "" {
		return ""
	}
	return "data:image/png;base64," + data
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}
