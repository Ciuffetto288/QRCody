package qr

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
	"strings"

	"github.com/Ciuffetto288/QRCody/engine"
)

// layout descrive la disposizione verticale di QR e cornice in moduli.
type layout struct {
	total  int
	frameH float64
	totalH float64
	qrTop  float64
}

func computeLayout(style Style, m *Matrix) layout {
	total := m.Size + 2*style.QuietZone
	frameH := 0.0
	if style.Frame.Enabled && (strings.TrimSpace(style.Frame.Text) != "" || strings.TrimSpace(style.Frame.Subtitle) != "") {
		frameH = style.Frame.Height
	}
	qrTop := 0.0
	if frameH > 0 && style.Frame.Position == "top" {
		qrTop = frameH
	}
	return layout{total: total, frameH: frameH, totalH: float64(total) + frameH, qrTop: qrTop}
}

func pixelSupersample(px, height int) int {
	// Le forme sono disegnate con copertura analitica (SDF), quindi servono
	// pochi campioni extra: un supersampling alto rendeva l'anteprima lenta
	// senza miglioramenti visibili. Lo usiamo solo per le immagini piccole.
	ss := 1
	switch {
	case px <= 512:
		ss = 3
	case px <= 900:
		ss = 2
	}
	for ss > 1 && int64(px*ss)*int64(height*ss) > 36_000_000 {
		ss--
	}
	return ss
}

type moduleKey struct{ X, Y int }

type creativeEngine struct {
	style       Style
	m           *Matrix
	lay         layout
	modulePx    float64
	qrTopPx     float64
	W, H        int
	sampler     *gradientSampler
	fg          [3]float32
	texImg      image.Image
	mask        *maskSampler
	over        map[moduleKey]ModuleOverride
	workers     int
	maxMargin   float64
	tiles       int
	tileOriginX int
	tileOriginY int
	ctx         *engine.Context
}

func resolveWorkers(n int) int {
	if n <= 0 {
		n = runtime.GOMAXPROCS(0)
	}
	if n < 1 {
		n = 1
	}
	return n
}

func (e *creativeEngine) warn(format string, args ...any) {
	if e.ctx != nil {
		e.ctx.Warn(format, args...)
	}
}

func (e *creativeEngine) canceled() bool {
	return e.ctx != nil && e.ctx.Canceled()
}

// rows distribuisce le righe su più worker. Le righe sono indipendenti e
// ogni scrittura resta confinata alla propria riga.
func (e *creativeEngine) rows(n int, fn func(y int)) {
	if n <= 0 {
		return
	}
	if e.workers <= 1 || n < 2 {
		for y := 0; y < n; y++ {
			if e.canceled() {
				return
			}
			fn(y)
		}
		return
	}
	engine.ParallelFor(e.workers, n, func(y int) {
		if e.canceled() {
			return
		}
		fn(y)
	})
}

// renderEngine produce il canvas finale (già ridimensionato) e la matrice.
func renderEngine(payload string, style Style, px int) (*Canvas, *Matrix, int, int, error) {
	c, m, w, h, _, err := renderEngineReport(payload, style, px, 0)
	return c, m, w, h, err
}

// renderEngineReport esegue la pipeline del motore e restituisce anche il
// report con i tempi dei singoli stage. workers <= 0 usa tutti i core.
func renderEngineReport(payload string, style Style, px int, workers int) (*Canvas, *Matrix, int, int, engine.Report, error) {
	return renderEngineReportContext(context.Background(), payload, style, px, workers)
}

// renderEngineReportContext è la variante annullabile usata dall'anteprima:
// quando l'utente cambia stile, il rendering precedente si ferma ai confini
// di stage e di tile invece di consumare CPU fino in fondo.
func renderEngineReportContext(run context.Context, payload string, style Style, px int, workers int) (*Canvas, *Matrix, int, int, engine.Report, error) {
	if run == nil {
		run = context.Background()
	}
	m, err := Encode(payload, style.ECC)
	if err != nil {
		return nil, nil, 0, 0, engine.Report{}, err
	}
	lay := computeLayout(style, m)
	height := int(math.Round(float64(px) * lay.totalH / float64(lay.total)))
	if height < 1 {
		height = 1
	}
	ss := pixelSupersample(px, height)
	W, H := px*ss, height*ss
	if err := engine.ValidateSize(W, H); err != nil {
		return nil, nil, 0, 0, engine.Report{}, err
	}
	ctx := &engine.Context{Ctx: run}
	fr, fgc, fb, _ := style.FG.RGBA()
	e := &creativeEngine{
		style:     style,
		m:         m,
		lay:       lay,
		modulePx:  float64(W) / float64(lay.total),
		qrTopPx:   lay.qrTop * (float64(W) / float64(lay.total)),
		W:         W,
		H:         H,
		sampler:   newGradientSampler(style.Gradient),
		fg:        [3]float32{float32(fr) / 255, float32(fgc) / 255, float32(fb) / 255},
		over:      make(map[moduleKey]ModuleOverride, len(style.Creative.Overrides)),
		workers:   resolveWorkers(workers),
		maxMargin: moduleDrawMargin(style),
		tiles:     1,
		ctx:       ctx,
	}
	for _, o := range style.Creative.Overrides {
		e.over[moduleKey{o.X, o.Y}] = o
	}
	if style.Creative.Enabled && style.Creative.Texture.Type == "image" && style.Creative.Texture.Data != "" {
		if img, err := decodeImageData(style.Creative.Texture.Data); err == nil {
			e.texImg = img
		} else {
			ctx.Warn("texture immagine ignorata: %v", err)
		}
	}
	if style.Creative.Enabled && style.Creative.Mask != "" {
		if img, err := decodeImageData(style.Creative.Mask); err == nil {
			e.mask = &maskSampler{img: img, mode: style.Creative.MaskMode}
		} else {
			ctx.Warn("maschera ignorata: %v", err)
		}
	}

	// La pipeline è dichiarativa: l'ordine degli stage è l'ordine di
	// compositing e può essere ispezionato/testato senza eseguire il render.
	stage := func(name string, draw func(*Canvas)) engine.Stage {
		return engine.StageFunc{
			StageName: name,
			Fn: func(c *Canvas, run *engine.Context) error {
				if err := run.Err(); err != nil {
					return err
				}
				e.ctx = run
				draw(c)
				return run.Err()
			},
		}
	}
	pipeline := engine.NewPipeline(
		stage("background", e.drawBackground),
		stage("pattern", e.drawPattern),
		stage("modules", e.drawModules),
		stage("mask", e.drawPaintMask),
		stage("eyes", e.drawEyes),
		stage("logo", e.drawLogo),
		stage("frame", e.drawFrame),
		stage("finish", e.finishCanvas),
	)

	renderer := &engine.Renderer{Width: px, Height: height, Supersample: ss, Pipeline: pipeline}
	canvas, report, err := renderer.Render(ctx)
	if err != nil {
		return nil, nil, 0, 0, report, err
	}
	report.Tiles = e.tiles
	report.Workers = e.workers
	return canvas, m, px, height, report, nil
}

func (e *creativeEngine) drawBackground(c *Canvas) {
	st := e.style
	if st.Transparent {
		return
	}
	if st.BGradient.Enabled && len(st.BGradient.Stops) > 0 {
		sampler := newGradientSampler(st.BGradient)
		e.rows(c.H, func(y int) {
			v := (float64(y) + 0.5) / float64(c.H)
			for x := 0; x < c.W; x++ {
				u := (float64(x) + 0.5) / float64(c.W)
				r, g, b := sampler.at(u, v)
				c.Set(x, y, float32(r)/255, float32(g)/255, float32(b)/255, 1)
			}
		})
		return
	}
	r, g, b, a := st.BG.RGBA()
	c.Fill(color.NRGBA{R: r, G: g, B: b, A: a})
}

func (e *creativeEngine) drawPattern(c *Canvas) {
	p := e.style.Pattern
	if p.Type == "none" {
		return
	}
	spacing := math.Max(0.8, 2*p.Scale) * e.modulePx
	if spacing < 2 {
		spacing = 2
	}
	r, g, b, _ := p.Color.RGBA()
	alpha := float32(clamp(p.Opacity, 0, 1))
	if alpha <= 0 {
		return
	}
	cr, cg, cb := float32(r)/255, float32(g)/255, float32(b)/255
	W, H := float64(c.W), float64(c.H)
	switch p.Type {
	case "dots":
		radius := math.Max(1.2, spacing*0.12)
		for cy := spacing / 2; cy < H; cy += spacing {
			for cx := spacing / 2; cx < W; cx += spacing {
				e.dot(c, cx, cy, radius, cr, cg, cb, alpha)
			}
		}
	case "grid":
		t := math.Max(1, spacing*0.05)
		for x := 0.0; x <= W; x += spacing {
			e.rect(c, x, 0, t, H, cr, cg, cb, alpha)
		}
		for y := 0.0; y <= H; y += spacing {
			e.rect(c, 0, y, W, t, cr, cg, cb, alpha)
		}
	case "diagonal":
		t := math.Max(1, spacing*0.06)
		for start := -H; start < W; start += spacing {
			e.line(c, start, 0, start+H, H, t, cr, cg, cb, alpha)
		}
	case "scanlines":
		t := math.Max(1, spacing*0.07)
		for y := spacing / 2; y < H; y += spacing {
			e.rect(c, 0, y, W, t, cr, cg, cb, alpha)
		}
	case "waves":
		t := math.Max(1, spacing*0.07)
		amp := spacing * 0.42
		step := math.Max(1, spacing/7)
		for baseY := spacing / 2; baseY < H+amp; baseY += spacing {
			prevX, prevY := 0.0, baseY
			for x := step; x <= W+step; x += step {
				y := baseY + amp*math.Sin(x/(spacing*2.2)*math.Pi*2)
				e.line(c, prevX, prevY, x, y, t, cr, cg, cb, alpha)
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
					e.line(c, pts[i][0], pts[i][1], pts[j][0], pts[j][1], t, cr, cg, cb, alpha)
				}
			}
			row++
		}
	}
}

func (e *creativeEngine) dot(c *Canvas, cx, cy, radius float64, r, g, b, a float32) {
	x0 := int(math.Floor(cx - radius))
	y0 := int(math.Floor(cy - radius))
	x1 := int(math.Ceil(cx + radius))
	y1 := int(math.Ceil(cy + radius))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy <= radius*radius {
				c.Blend(x, y, r, g, b, a)
			}
		}
	}
}

func (e *creativeEngine) rect(c *Canvas, x, y, w, h float64, r, g, b, a float32) {
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := int(math.Ceil(x + w))
	y1 := int(math.Ceil(y + h))
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			c.Blend(px, py, r, g, b, a)
		}
	}
}

func (e *creativeEngine) line(c *Canvas, x0, y0, x1, y1, width float64, r, g, b, a float32) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0)))
	if steps <= 0 {
		return
	}
	half := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x0 + (x1-x0)*t
		y := y0 + (y1-y0)*t
		e.rect(c, x-half, y-half, width, width, r, g, b, a)
	}
}

const moduleTileCorePx = 512

type moduleTile struct {
	core   image.Rectangle
	padded image.Rectangle
	canvas *Canvas
}

func (e *creativeEngine) drawModules(c *Canvas) {
	if e.workers <= 1 {
		e.drawModuleRows(c, 0, e.m.Size)
		return
	}
	corePx := chooseTileCore(c.W, c.H, e.workers)
	tilesX := (c.W + corePx - 1) / corePx
	tilesY := (c.H + corePx - 1) / corePx
	if tilesX*tilesY < 2 {
		e.drawModuleRows(c, 0, e.m.Size)
		return
	}
	pad := int(math.Ceil(e.maxMargin*e.modulePx)) + 2
	tiles := make([]moduleTile, 0, tilesX*tilesY)
	for ty := 0; ty < tilesY; ty++ {
		for tx := 0; tx < tilesX; tx++ {
			core := image.Rect(tx*corePx, ty*corePx,
				min((tx+1)*corePx, c.W), min((ty+1)*corePx, c.H))
			padded := image.Rect(core.Min.X-pad, core.Min.Y-pad,
				core.Max.X+pad, core.Max.Y+pad).Intersect(c.Bounds())
			tiles = append(tiles, moduleTile{core: core, padded: padded})
		}
	}
	e.tiles = len(tiles)

	engine.ParallelFor(e.workers, len(tiles), func(i int) {
		if e.canceled() {
			return
		}
		t := &tiles[i]
		tc := engine.NewCanvas(t.padded.Dx(), t.padded.Dy())
		local := *e
		local.tileOriginX = t.padded.Min.X
		local.tileOriginY = t.padded.Min.Y
		for y := 0; y < local.m.Size; y++ {
			if local.canceled() {
				return
			}
			for x := 0; x < local.m.Size; x++ {
				if !local.m.At(x, y) || inFinder(x, y, local.m.Size) {
					continue
				}
				if !local.moduleRect(x, y).Overlaps(t.padded) {
					continue
				}
				local.drawModule(tc, x, y, local.over[moduleKey{x, y}])
			}
		}
		t.canvas = tc
	})

	// I tile coprono regioni disgiunte: il compositing resta deterministico
	// e indipendente dal numero di worker.
	for _, t := range tiles {
		if t.canvas == nil {
			continue
		}
		rel := t.core.Sub(t.padded.Min)
		c.CompositeRect(t.canvas, rel, t.core.Min.X, t.core.Min.Y, 1)
	}
}

func (e *creativeEngine) drawModuleRows(c *Canvas, fromY, toY int) {
	for y := fromY; y < toY; y++ {
		if e.canceled() {
			return
		}
		for x := 0; x < e.m.Size; x++ {
			if !e.m.At(x, y) || inFinder(x, y, e.m.Size) {
				continue
			}
			e.drawModule(c, x, y, e.over[moduleKey{x, y}])
		}
	}
}

// chooseTileCore riduce il tile quando i core disponibili sono più dei tile
// prodotti dalla dimensione predefinita, senza scendere sotto 256 px.
func chooseTileCore(w, h, workers int) int {
	core := moduleTileCorePx
	if workers <= 1 {
		return core
	}
	for core > 256 {
		tx := (w + core - 1) / core
		ty := (h + core - 1) / core
		if tx*ty >= workers {
			break
		}
		switch core {
		case 512:
			core = 384
		case 384:
			core = 256
		default:
			core = 256
		}
	}
	return core
}

// moduleRect è il rettangolo, in pixel, che un modulo può colorare
// includendo effetti, rotazione e jitter.
func (e *creativeEngine) moduleRect(x, y int) image.Rectangle {
	qz := float64(e.style.QuietZone)
	x0 := (float64(x) + qz) * e.modulePx
	y0 := e.qrTopPx + (float64(y)+qz)*e.modulePx
	pad := e.maxMargin * e.modulePx
	return image.Rect(
		int(math.Floor(x0-pad)),
		int(math.Floor(y0-pad)),
		int(math.Ceil(x0+e.modulePx+pad)),
		int(math.Ceil(y0+e.modulePx+pad)),
	)
}

// moduleDrawMargin calcola il margine massimo usato da drawModule per lo
// stile corrente. Il tiling deve coprire almeno questo margine, altrimenti
// un effetto che attraversa il bordo del tile verrebbe tagliato.
func moduleDrawMargin(st Style) float64 {
	m := 0.06
	if st.Creative.Enabled {
		m = effectDrawMargin(st.Creative.Effect.Type, st.Creative.Effect.Radius)
		for _, ov := range st.Creative.Overrides {
			if ov.Effect != "" {
				if mm := effectDrawMargin(ov.Effect, st.Creative.Effect.Radius); mm > m {
					m = mm
				}
			}
		}
		if st.ModuleRotation != 0 || st.ModuleJitter > 0 || st.Creative.RotationJitter > 0 || st.Creative.ScaleJitter > 0 {
			if m < 0.22 {
				m = 0.22
			}
		}
		for _, ov := range st.Creative.Overrides {
			if ov.Rotation != 0 || ov.Scale > 1 {
				if m < 0.22 {
					m = 0.22
				}
			}
		}
	} else if st.ModuleRotation != 0 || st.ModuleJitter > 0 {
		m = 0.22
	}
	return m + 0.03
}

func effectDrawMargin(kind string, radius float64) float64 {
	switch kind {
	case "outerGlow", "neon":
		return 0.15 + radius*3
	case "outline":
		return 0.15 + radius*2
	case "shadow":
		return 0.25
	default:
		return 0.06
	}
}

func (e *creativeEngine) drawModule(c *Canvas, x, y int, ov ModuleOverride) {
	st := e.style
	p := st.Creative

	shape := st.ModuleShape
	if ov.Shape != "" {
		shape = ov.Shape
	}
	scale := st.ModuleScale
	if ov.Scale > 0 {
		scale *= ov.Scale
	}
	rotation := float64(st.ModuleRotation) + float64(ov.Rotation)
	offX, offY := ov.OffsetX, ov.OffsetY
	opacity := float32(1)
	if ov.Opacity > 0 {
		opacity = float32(ov.Opacity)
	}
	if p.Enabled {
		seed := p.Seed
		if p.ShapeMix > 0 && len(p.AltShapes) > 0 {
			if engine.HashUnit(int64(x), int64(y), seed) < p.ShapeMix {
				idx := int(engine.Hash2(int64(x), int64(y), seed+9) % uint64(len(p.AltShapes)))
				shape = p.AltShapes[idx]
			}
		}
		if p.ScaleJitter > 0 {
			scale *= 1 - p.ScaleJitter*engine.HashUnit(int64(x), int64(y), seed+1)
		}
		if p.RotationJitter > 0 {
			rotation += (engine.HashUnit(int64(x), int64(y), seed+2) - 0.5) * 2 * p.RotationJitter
		}
		offX += (engine.HashUnit(int64(x), int64(y), seed+3) - 0.5) * 0.05
		offY += (engine.HashUnit(int64(x), int64(y), seed+4) - 0.5) * 0.05
	}
	if scale < 0.3 {
		scale = 0.3
	}
	if scale > 1.6 {
		scale = 1.6
	}
	gap := st.ModuleGap + (1 - scale)
	if gap < 0 {
		gap = 0
	}
	if gap > 0.6 {
		gap = 0.6
	}

	if st.ModuleJitter > 0 {
		dx, dy, rot := moduleJitter(x, y, st.ModuleJitter)
		offX += dx
		offY += dy
		rotation += rot
	}

	var sdf func(u, v float64) float64
	if st.Connected {
		hasN := y > 0 && e.m.At(x, y-1) && !inFinder(x, y-1, e.m.Size)
		hasS := y < e.m.Size-1 && e.m.At(x, y+1) && !inFinder(x, y+1, e.m.Size)
		hasW := x > 0 && e.m.At(x-1, y) && !inFinder(x-1, y, e.m.Size)
		hasE := x < e.m.Size-1 && e.m.At(x+1, y) && !inFinder(x+1, y, e.m.Size)
		rTL, rTR, rBR, rBL := connectedRadii(hasN, hasS, hasW, hasE)
		rotation = 0
		offX, offY = 0, 0
		sdf = func(u, v float64) float64 {
			return engine.SDRoundBox4(u-0.5, v-0.5, 0.5, rTL, rTR, rBR, rBL)
		}
	} else {
		sdf = shapeSDF(shape, gap, st.ModuleRadius)
	}
	if p.Enabled && p.Pixelate > 0 {
		n := float64(p.Pixelate)
		base := sdf
		sdf = func(u, v float64) float64 {
			uu := (math.Floor(u*n) + 0.5) / n
			vv := (math.Floor(v*n) + 0.5) / n
			return base(uu, vv)
		}
	}

	effect := p.Effect.Type
	if ov.Effect != "" {
		effect = ov.Effect
	}
	eff := p.Effect
	if ov.Effect != "" {
		eff.Type = ov.Effect
	}
	tex := p.Texture
	if ov.Texture != "" {
		tex.Type = ov.Texture
	}

	x0 := float64(x+st.QuietZone) * e.modulePx
	y0 := e.qrTopPx + float64(y+st.QuietZone)*e.modulePx
	unit := e.modulePx
	margin := 0.06
	switch effect {
	case "outerGlow", "neon":
		margin = 0.15 + eff.Radius*3
	case "outline":
		margin = 0.15 + eff.Radius*2
	case "shadow":
		margin = 0.25
	}
	if rotation != 0 || st.ModuleJitter > 0 || (p.Enabled && p.RotationJitter > 0) {
		if margin < 0.22 {
			margin = 0.22
		}
	}

	// Colore piatto: se non c'è gradiente (o c'è un override) il colore base
	// e la modulazione tono/jitter sono costanti per tutto il modulo.
	flat := !e.style.Gradient.Enabled || ov.Color != ""
	var flatBase [3]float32
	if flat {
		if ov.Color != "" {
			r, g, b, _ := ov.Color.RGBA()
			flatBase = [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
		} else {
			flatBase = e.fg
		}
		if p.Enabled {
			flatBase = engine.ApplyTone(flatBase, p.Contrast, p.Brightness)
			flatBase = engine.JitterColor(flatBase, p.ColorJitter, int64(x), int64(y), p.Seed)
		}
	}
	hasTexture := tex.Type != "" && tex.Type != "none" && tex.Opacity > 0

	colorAt := func(ou, ovv float64) ([3]float32, float32) {
		var base [3]float32
		if flat {
			base = flatBase
		} else {
			gx := (float64(x) + ou + float64(st.QuietZone)) / float64(e.lay.total)
			gy := (float64(y) + ovv + float64(st.QuietZone)) / float64(e.lay.total)
			base = e.baseColorAt(gx, gy)
			if p.Enabled {
				base = engine.ApplyTone(base, p.Contrast, p.Brightness)
				base = engine.JitterColor(base, p.ColorJitter, int64(x), int64(y), p.Seed)
			}
		}
		if hasTexture {
			tx := (float64(x) + ou) / float64(e.m.Size)
			ty := (float64(y) + ovv) / float64(e.m.Size)
			base = applyTexture(tex, e.texImg, tx, ty, base)
		}
		alpha := opacity
		if e.mask != nil && p.MaskMode == "cut" && !isFunctionModule(x, y, e.m.Size) {
			ms := p.MaskScale
			mx := 0.5 + ((float64(x)+ou)/float64(e.m.Size)-0.5)/ms
			my := 0.5 + ((float64(y)+ovv)/float64(e.m.Size)-0.5)/ms
			alpha *= float32(1 - e.mask.at(mx, my))
		}
		return base, alpha
	}

	// Ombra per-modulo.
	if effect == "shadow" {
		e.drawModulePass(c, x0, y0, unit, margin, func(tu, tv float64) (float64, [3]float32, float32) {
			d := sdf(tu-0.08, tv-0.08)
			r, g, b, _ := eff.Color.RGBA()
			return d, [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}, float32(eff.Strength * 0.55)
		}, "normal", offX, offY, rotation, nil)
	}

	colorFn := func(ou, ovv float64) ([3]float32, float32) {
		return colorAt(ou, ovv)
	}
	effectColor := func() [3]float32 {
		r, g, b, _ := eff.Color.RGBA()
		return [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
	}
	customEffect := lookupEffect(effect)
	if effect == "neon" {
		e.drawModulePass(c, x0, y0, unit, margin, func(tu, tv float64) (float64, [3]float32, float32) {
			return sdf(tu, tv), effectColor(), 1
		}, "outerGlow", offX, offY, rotation, &eff)
	}
	e.drawModulePass(c, x0, y0, unit, margin, func(tu, tv float64) (float64, [3]float32, float32) {
		d := sdf(tu, tv)
		col, alpha := colorFn(tu, tv)
		switch effect {
		case "emboss", "engrave":
			col = e.shade(col, sdf, tu, tv, eff, effect == "engrave")
		case "bevel":
			col = e.shade(col, sdf, tu, tv, eff, false)
			edge := e.edgeFactor(d, unit, eff.Radius)
			col = engine.MixColor(col, [3]float32{1, 1, 1}, float32(edge*eff.Strength*0.55))
		case "gloss":
			dx := (tu - 0.32) / 0.34
			dy := (tv - 0.30) / 0.23
			spec := math.Exp(-(dx*dx + dy*dy) * 2.4)
			col = engine.MixColor(col, effectColor(), float32(clamp(spec*eff.Strength, 0, 1)*0.9))
		case "innerGlow", "neon", "innerShadow":
			if d < 0 {
				rad := math.Max(0.01, eff.Radius) * unit
				glow := math.Exp(d*unit/rad) * eff.Strength
				if effect == "innerShadow" {
					col = engine.MixColor(col, effectColor(), float32(clamp(glow, 0, 1)))
				} else {
					col = engine.MixColor(col, effectColor(), float32(clamp(glow*0.85, 0, 1)))
				}
			}
		default:
			if customEffect != nil {
				col = customEffect(e, col, d, tu, tv, eff)
			}
		}
		return d, col, alpha
	}, effect, offX, offY, rotation, &eff)
}

// drawModulePass disegna una passata della forma con copertura dipendente
// dall'effetto (bagliore esterno, contorno, ecc.).
func (e *creativeEngine) drawModulePass(c *Canvas, x0, y0, unit float64, margin float64,
	fn func(tu, tv float64) (float64, [3]float32, float32), effect string, offX, offY, rotation float64, eff *Effect) {
	pad := unit * margin
	ix0 := int(math.Floor(x0 - pad))
	iy0 := int(math.Floor(y0 - pad))
	ix1 := int(math.Ceil(x0 + unit + pad))
	iy1 := int(math.Ceil(y0 + unit + pad))
	for py := iy0; py < iy1; py++ {
		ly := py - e.tileOriginY
		if ly < 0 || ly >= c.H {
			continue
		}
		ov := (float64(py) + 0.5 - y0) / unit
		for px := ix0; px < ix1; px++ {
			lx := px - e.tileOriginX
			if lx < 0 || lx >= c.W {
				continue
			}
			ou := (float64(px) + 0.5 - x0) / unit
			tu, tv := ou-offX, ov-offY
			tu, tv = rotateUnit(tu, tv, rotation)
			d, col, alpha := fn(tu, tv)
			cov := float32(clamp(0.5-d*unit, 0, 1))
			switch effect {
			case "outerGlow":
				if d > 0 && eff != nil {
					rad := math.Max(0.01, eff.Radius) * unit
					cov = float32(math.Exp(-d*unit/rad) * eff.Strength)
				}
			case "outline":
				if eff != nil {
					stroke := math.Max(0.01, eff.Radius) * unit
					cov = float32(clamp(1-math.Abs(d)*unit/stroke, 0, 1))
				}
			}
			if cov <= 0 || alpha <= 0 {
				continue
			}
			c.Blend(lx, ly, col[0], col[1], col[2], alpha*cov)
		}
	}
}

func (e *creativeEngine) shade(base [3]float32, sdf func(u, v float64) float64, u, v float64, eff Effect, invert bool) [3]float32 {
	const eps = 0.01
	dx := sdf(u+eps, v) - sdf(u-eps, v)
	dy := sdf(u, v+eps) - sdf(u, v-eps)
	l := math.Hypot(dx, dy)
	if l <= 1e-6 {
		return base
	}
	ang := eff.Angle * math.Pi / 180
	lx, ly := math.Cos(ang), math.Sin(ang)
	shade := (dx*lx + dy*ly) / l
	if invert {
		shade = -shade
	}
	f := float32(1 + shade*eff.Strength*0.8)
	return [3]float32{
		engine.Clamp32(base[0]*f, 0, 1),
		engine.Clamp32(base[1]*f, 0, 1),
		engine.Clamp32(base[2]*f, 0, 1),
	}
}

// edgeFactor vale 1 sul bordo della forma e decade verso l'interno.
func (e *creativeEngine) edgeFactor(d, unit, radius float64) float64 {
	if d >= 0 {
		return 0
	}
	rad := math.Max(0.02, radius) * unit
	return clamp(1+d*unit/rad, 0, 1)
}

func (e *creativeEngine) baseColorAt(gx, gy float64) [3]float32 {
	if e.style.Gradient.Enabled {
		r, g, b := e.sampler.at(gx, gy)
		return [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
	}
	return e.fg
}

func (e *creativeEngine) drawPaintMask(c *Canvas) {
	p := e.style.Creative
	if !p.Enabled || e.mask == nil || p.MaskMode != "paint" {
		return
	}
	qz := e.style.QuietZone
	x0 := float64(qz) * e.modulePx
	y0 := e.qrTopPx + float64(qz)*e.modulePx
	side := float64(e.m.Size) * e.modulePx
	n := e.m.Size
	py0 := int(math.Floor(y0))
	py1 := int(math.Ceil(y0 + side))
	e.rows(py1-py0, func(i int) {
		py := py0 + i
		if py < 0 || py >= c.H {
			return
		}
		my := (float64(py) + 0.5 - y0) / side
		for px := int(math.Floor(x0)); px < int(math.Ceil(x0+side)); px++ {
			if px < 0 || px >= c.W {
				continue
			}
			mx := (float64(px) + 0.5 - x0) / side
			smx := 0.5 + (mx-0.5)/p.MaskScale
			smy := 0.5 + (my-0.5)/p.MaskScale
			mv := e.mask.at(smx, smy)
			if mv <= 0 {
				continue
			}
			cellX := int(mx * float64(n))
			cellY := int(my * float64(n))
			if cellX < 0 {
				cellX = 0
			}
			if cellY < 0 {
				cellY = 0
			}
			if cellX >= n {
				cellX = n - 1
			}
			if cellY >= n {
				cellY = n - 1
			}
			if isFunctionModule(cellX, cellY, n) {
				continue
			}
			u := mx*float64(n) - float64(cellX)
			v := my*float64(n) - float64(cellY)
			gx := (float64(cellX) + u + float64(qz)) / float64(e.lay.total)
			gy := (float64(cellY) + v + float64(qz)) / float64(e.lay.total)
			base := e.baseColorAt(gx, gy)
			base = engine.ApplyTone(base, p.Contrast, p.Brightness)
			base = applyTexture(p.Texture, e.texImg, mx, my, base)
			c.Blend(px, py, base[0], base[1], base[2], float32(mv))
		}
	})
}

func (e *creativeEngine) drawEyes(c *Canvas) {
	st := e.style
	p := st.Creative
	outerSDF := shapeSDF(st.EyeFrame, 0, 0.35)
	ballSDF := shapeSDF(st.EyeBall, 0, 0.35)
	t := clamp(st.EyeThickness, 0.9, 1.1)
	holeScale := (7 - 2*t) / 7
	holeOff := t / 7
	origins := eyeOrigins(e.m.Size)
	engine.ParallelFor(e.workers, len(origins), func(i int) {
		if e.canceled() {
			return
		}
		o := origins[i]
		ox := o[0] + st.QuietZone
		oy := o[1] + st.QuietZone
		x0 := float64(ox) * e.modulePx
		y0 := e.qrTopPx + float64(oy)*e.modulePx
		unit := 7 * e.modulePx
		rot := float64(st.EyeRotation)

		outerFlat := st.UseEyeColors || !e.style.Gradient.Enabled
		var outerBase [3]float32
		if st.UseEyeColors {
			r, g, b, _ := st.EyeOuter.RGBA()
			outerBase = [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
		} else {
			outerBase = e.fg
		}
		if p.Enabled {
			outerBase = engine.ApplyTone(outerBase, p.Contrast, p.Brightness)
			outerBase = engine.JitterColor(outerBase, p.ColorJitter*0.5, int64(ox), int64(oy), p.Seed)
		}
		hasTex := p.Texture.Type != "" && p.Texture.Type != "none" && p.Texture.Opacity > 0

		outerColor := func(ou, ovv float64) ([3]float32, float32) {
			var base [3]float32
			if outerFlat {
				base = outerBase
			} else {
				gx := (float64(ox) + ou*7) / float64(e.lay.total)
				gy := (float64(oy) + ovv*7) / float64(e.lay.total)
				base = e.baseColorAt(gx, gy)
				if p.Enabled {
					base = engine.ApplyTone(base, p.Contrast, p.Brightness)
					base = engine.JitterColor(base, p.ColorJitter*0.5, int64(ox), int64(oy), p.Seed)
				}
			}
			if hasTex {
				tx := (float64(ox) + ou*7) / float64(e.m.Size)
				ty := (float64(oy) + ovv*7) / float64(e.m.Size)
				base = applyTexture(p.Texture, e.texImg, tx, ty, base)
			}
			return base, 1
		}
		e.drawModulePass(c, x0, y0, unit, 0.08, func(tu, tv float64) (float64, [3]float32, float32) {
			u, v := rotateUnit(tu, tv, rot)
			dOuter := outerSDF(u, v)
			hu := (u - holeOff) / holeScale
			hv := (v - holeOff) / holeScale
			dHole := outerSDF(hu, hv) * holeScale
			col, alpha := outerColor(tu, tv)
			return math.Max(dOuter, -dHole), col, alpha
		}, "normal", 0, 0, 0, nil)

		ballFlat := st.UseEyeColors || !e.style.Gradient.Enabled
		var ballBase [3]float32
		if st.UseEyeColors {
			r, g, b, _ := st.EyeInner.RGBA()
			ballBase = [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
		} else {
			ballBase = e.fg
		}
		if p.Enabled {
			ballBase = engine.ApplyTone(ballBase, p.Contrast, p.Brightness)
			ballBase = engine.JitterColor(ballBase, p.ColorJitter*0.5, int64(ox), int64(oy), p.Seed+1)
		}

		ballColor := func(ou, ovv float64) ([3]float32, float32) {
			var base [3]float32
			if ballFlat {
				base = ballBase
			} else {
				gx := (float64(ox+2) + ou*3) / float64(e.lay.total)
				gy := (float64(oy+2) + ovv*3) / float64(e.lay.total)
				base = e.baseColorAt(gx, gy)
				if p.Enabled {
					base = engine.ApplyTone(base, p.Contrast, p.Brightness)
					base = engine.JitterColor(base, p.ColorJitter*0.5, int64(ox), int64(oy), p.Seed+1)
				}
			}
			if hasTex {
				tx := (float64(ox+2) + ou*3) / float64(e.m.Size)
				ty := (float64(oy+2) + ovv*3) / float64(e.m.Size)
				base = applyTexture(p.Texture, e.texImg, tx, ty, base)
			}
			return base, 1
		}
		e.drawModulePass(c, x0, y0, unit, 0.05, func(tu, tv float64) (float64, [3]float32, float32) {
			u, v := rotateUnit(tu, tv, rot)
			hu := (u*7 - 2) / 3
			hv := (v*7 - 2) / 3
			col, alpha := ballColor(tu, tv)
			return ballSDF(hu, hv) * 3 / 7, col, alpha
		}, "normal", 0, 0, 0, nil)
	})
}

func (e *creativeEngine) drawLogo(c *Canvas) {
	st := e.style
	if !st.Logo.Enabled || st.Logo.Data == "" {
		return
	}
	src, err := decodeImageData(st.Logo.Data)
	if err != nil {
		e.warn("logo ignorato: %v", err)
		return
	}
	size, x, y, pad := logoGeometryAt(st, e.lay.total, e.lay.qrTop)
	pxSize := size * e.modulePx
	pxX := x * e.modulePx
	pxY := y * e.modulePx
	pxPad := pad * e.modulePx
	if pxSize < 4 {
		return
	}
	boxSDF := func(u, v float64) float64 {
		return logoBoxSDF(st.Logo.Shape, st.Logo.Radius, u, v)
	}
	if st.Logo.UseBackground {
		bs := pxSize + 2*pxPad
		bx := pxX - pxPad
		by := pxY - pxPad
		r, g, b, a := st.Logo.Background.RGBA()
		col := [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
		e.drawModulePass(c, bx, by, bs, 0.01, func(tu, tv float64) (float64, [3]float32, float32) {
			return boxSDF(tu, tv), col, float32(a) / 255
		}, "normal", 0, 0, 0, nil)
	}

	target := int(math.Round(pxSize))
	if target < 1 {
		return
	}
	logo := scaleImageHQCanvas(src, target)
	applyLogoMaskCanvas(logo, st.Logo.Shape, st.Logo.Radius)
	c.BlendCanvas(logo, pxX, pxY, pxSize, pxSize, st.Logo.Opacity)

	if st.Logo.RingWidth > 0 {
		ringBox := pxSize
		ringX, ringY := pxX, pxY
		if st.Logo.UseBackground {
			ringBox = pxSize + 2*pxPad
			ringX -= pxPad
			ringY -= pxPad
		}
		thickness := ringBox * st.Logo.RingWidth
		inner := ringBox - 2*thickness
		r, g, b, a := st.Logo.RingColor.RGBA()
		col := [3]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255}
		alpha := float32(a) / 255
		e.drawModulePass(c, ringX, ringY, ringBox, 0.02, func(tu, tv float64) (float64, [3]float32, float32) {
			dOuter := boxSDF(tu, tv)
			if inner <= 0 {
				return dOuter, col, alpha
			}
			scale := inner / ringBox
			off := thickness / ringBox
			hu := (tu - off) / scale
			hv := (tv - off) / scale
			dInner := boxSDF(hu, hv) * scale
			return math.Max(dOuter, -dInner), col, alpha
		}, "normal", 0, 0, 0, nil)
	}
}

func logoBoxSDF(shape string, radius, u, v float64) float64 {
	switch shape {
	case "circle":
		return engine.SDCircle(u-0.5, v-0.5, 0.5)
	case "square":
		return engine.SDBox(u-0.5, v-0.5, 0.5, 0.5)
	default:
		r := clamp(radius, 0, 0.5)
		inner := 0.5 - r
		if inner < 0.01 {
			inner = 0.01
		}
		return engine.SDBox(u-0.5, v-0.5, inner, inner) - r
	}
}

// applyLogoMaskCanvas applica la maschera di forma direttamente sul canvas
// float, con copertura analitica sul bordo.
func applyLogoMaskCanvas(c *engine.Canvas, shape string, radius float64) {
	if c == nil || shape == "" || shape == "square" {
		return
	}
	w := float64(c.W)
	h := float64(c.H)
	unit := float64(min(c.W, c.H))
	for y := 0; y < c.H; y++ {
		v := (float64(y) + 0.5) / h
		for x := 0; x < c.W; x++ {
			u := (float64(x) + 0.5) / w
			cov := engine.Coverage(logoBoxSDF(shape, radius, u, v), unit)
			if cov >= 1 {
				continue
			}
			i := (y*c.W + x) * 4
			c.Pix[i+3] *= cov
		}
	}
}

func (e *creativeEngine) drawFrame(c *Canvas) {
	st := e.style
	if e.lay.frameH <= 0 {
		return
	}
	r, g, b, a := st.Frame.Background.RGBA()
	col := color.NRGBA{R: r, G: g, B: b, A: a}
	rr := e.lay.frameH * e.modulePx * st.Frame.Radius
	if st.Frame.Position == "top" {
		e.roundRect(c, 0, 0, float64(c.W), e.lay.frameH*e.modulePx, 0, 0, rr, rr, col)
	} else {
		frameTop := float64(e.lay.total) * e.modulePx
		e.roundRect(c, 0, frameTop, float64(c.W), e.lay.frameH*e.modulePx, rr, rr, 0, 0, col)
	}

	frameTop := float64(e.lay.total) * e.modulePx
	if st.Frame.Position == "top" {
		frameTop = 0
	}
	bandTop := int(math.Floor(frameTop))
	bandH := int(math.Ceil(e.lay.frameH * e.modulePx))
	if bandH < 1 {
		bandH = 1
	}
	if bandTop < 0 {
		bandTop = 0
	}
	if bandTop+bandH > c.H {
		bandH = c.H - bandTop
	}
	if bandH <= 0 {
		return
	}
	tmp := image.NewNRGBA(image.Rect(0, 0, c.W, bandH))
	if err := drawFrameText(tmp, st, e.lay.total, e.lay.frameH, e.modulePx, frameTop-float64(bandTop)); err != nil {
		return
	}
	blendNRGBAAt(c, tmp, 0, bandTop)
}

func (e *creativeEngine) roundRect(c *Canvas, x, y, w, h, rTL, rTR, rBR, rBL float64, col color.NRGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	nTL, nTR := rTL/w, rTR/w
	nBR, nBL := rBR/w, rBL/w
	// col è un color.NRGBA: RGBA() restituisce valori a 16 bit premoltiplicati.
	cr, cg, cb, ca := engine.RGBA(col)
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := int(math.Ceil(x + w))
	y1 := int(math.Ceil(y + h))
	for py := y0; py < y1; py++ {
		v := (float64(py) + 0.5 - y) / h
		if v < 0 || v > 1 {
			continue
		}
		for px := x0; px < x1; px++ {
			u := (float64(px) + 0.5 - x) / w
			if u < 0 || u > 1 {
				continue
			}
			if !roundRectContains(u, v, 0, 0, 1, 1, nTL, nTR, nBR, nBL) {
				continue
			}
			c.Blend(px, py, cr, cg, cb, ca)
		}
	}
}

func blendNRGBAAt(c *Canvas, img *image.NRGBA, offX, offY int) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := img.PixOffset(x, y)
			a := img.Pix[i+3]
			if a == 0 {
				continue
			}
			c.Blend(offX+x, offY+y, float32(img.Pix[i])/255, float32(img.Pix[i+1])/255, float32(img.Pix[i+2])/255, float32(a)/255)
		}
	}
}

func (e *creativeEngine) finishCanvas(c *Canvas) {
	st := e.style
	if st.CanvasShape == "square" {
		return
	}
	w := float64(c.W)
	h := float64(c.H)
	radius := 0.0
	if st.CanvasRadius > 0 {
		radius = math.Min(w, h) * st.CanvasRadius
	}
	rf := radius / math.Min(w, h)
	aspect := w / h
	e.rows(c.H, func(y int) {
		v := (float64(y) + 0.5) / h
		for x := 0; x < c.W; x++ {
			u := (float64(x) + 0.5) / w
			if !canvasContains(st.CanvasShape, u, v, rf, aspect) {
				c.Pix[(y*c.W+x)*4+3] = 0
			}
		}
	})
	if st.Shadow.Enabled && !st.Transparent {
		e.drawCanvasShadow(c, radius)
	}
	if st.Border.Enabled {
		e.drawCanvasBorder(c, radius)
	}
}

func (e *creativeEngine) drawCanvasShadow(c *Canvas, radius float64) {
	st := e.style
	w, h := c.W, c.H
	off := int(math.Round(st.Shadow.OffsetY * e.modulePx))
	rf := radius / math.Min(float64(w), float64(h))
	aspect := float64(w) / float64(h)
	mask := make([]float32, w*h)
	e.rows(h, func(y int) {
		my := y - off
		if my < 0 || my >= h {
			return
		}
		v := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			if canvasContains(st.CanvasShape, u, v, rf, aspect) {
				mask[my*w+x] = 1
			}
		}
	})
	blurMask(mask, w, h, st.Shadow.Blur*e.modulePx)
	r, g, b, _ := st.Shadow.Color.RGBA()
	cr, cg, cb := float32(r)/255, float32(g)/255, float32(b)/255
	e.rows(h, func(y int) {
		for x := 0; x < w; x++ {
			i := y*w + x
			m := mask[i]
			if m <= 0.002 {
				continue
			}
			if c.Pix[i*4+3] != 0 {
				continue
			}
			a := float64(m) * st.Shadow.Opacity
			if a > 1 {
				a = 1
			}
			c.Blend(x, y, cr, cg, cb, float32(a))
		}
	})
}

func (e *creativeEngine) drawCanvasBorder(c *Canvas, radius float64) {
	st := e.style
	w := float64(c.W)
	h := float64(c.H)
	bw := math.Max(1, st.Border.Width*e.modulePx)
	if bw*2 >= math.Min(w, h) {
		return
	}
	rf := radius / math.Min(w, h)
	aspect := w / h
	sx := 1 - 2*bw/w
	sy := 1 - 2*bw/h
	innerR := math.Max(0, radius-bw) / math.Min(w, h)
	r, g, b, a := st.Border.Color.RGBA()
	cr, cg, cb, ca := float32(r)/255, float32(g)/255, float32(b)/255, float32(a)/255
	e.rows(c.H, func(y int) {
		v := (float64(y) + 0.5) / h
		for x := 0; x < c.W; x++ {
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
			c.Blend(x, y, cr, cg, cb, ca)
		}
	})
}

// RenderPNG rasterizza il QR con il Motore creativo. px è la larghezza
// in pixel dell'immagine finale.
func RenderPNG(payload string, style Style, px int) (*Result, []byte, error) {
	return RenderPNGContext(context.Background(), payload, style, px)
}

// RenderPNGContext è la variante annullabile di RenderPNG.
func RenderPNGContext(run context.Context, payload string, style Style, px int) (*Result, []byte, error) {
	style.Normalize()
	if px < 64 {
		px = 64
	}
	if px > 6000 {
		px = 6000
	}
	canvas, m, width, height, _, err := renderEngineReportContext(run, payload, style, px, 0)
	if err != nil {
		return nil, nil, err
	}
	img := canvas.ToNRGBA()
	if style.Dither {
		img = canvas.ToNRGBADither(uint64(style.Creative.Seed) + 1)
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, nil, err
	}
	res := &Result{
		Matrix:       m,
		Warnings:     style.CheckQuality(m),
		Content:      payload,
		TotalModules: m.Size + 2*style.QuietZone,
		Version:      m.Version,
		ECC:          m.Level,
		Width:        width,
		Height:       height,
		Pixelated:    style.Creative.Enabled,
	}
	return res, buf.Bytes(), nil
}

// RenderCanvas espone il Motore creativo (utile a test e strumenti).
func RenderCanvas(payload string, style Style, px int) (*Canvas, *Matrix, error) {
	c, m, _, err := RenderCanvasReport(payload, style, px)
	return c, m, err
}

// RenderCanvasReport espone canvas, matrice e tempi degli stage del motore.
func RenderCanvasReport(payload string, style Style, px int) (*Canvas, *Matrix, engine.Report, error) {
	style.Normalize()
	if px < 64 {
		px = 64
	}
	if px > 6000 {
		px = 6000
	}
	c, m, _, _, report, err := renderEngineReport(payload, style, px, 0)
	return c, m, report, err
}

// errEmptyLogo è usato internamente quando un logo non può essere letto.
var errEmptyLogo = errors.New("logo non valido")
