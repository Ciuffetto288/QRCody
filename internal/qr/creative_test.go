package qr

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func maskDataURL(fn func(x, y int) bool) string {
	const n = 16
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if fn(x, y) {
				img.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 255})
			} else {
				img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
			}
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func creativeTestStyle() Style {
	st := DefaultStyle()
	st.ECC = "H"
	st.Creative.Enabled = true
	st.Creative.Texture = Texture{Type: "dots", Color: "#FFFFFF", Opacity: 0.22, Scale: 1.5, Blend: "over"}
	st.Creative.Effect = Effect{Type: "emboss", Color: "#FFFFFF", Strength: 0.35, Radius: 0.12, Angle: 135}
	st.Creative.ShapeMix = 0.2
	st.Creative.ColorJitter = 0.12
	st.Creative.ScaleJitter = 0.06
	st.Creative.RotationJitter = 8
	st.Creative.Pixelate = 2
	st.Creative.Contrast = 1.05
	st.Creative.Brightness = 0.01
	return st
}

func TestCreativeEngineReadable(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/creative-engine"
	st := creativeTestStyle()
	_, data, err := RenderPNG(payload, st, 900)
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	if _, err := Verify(data, payload); err != nil {
		t.Fatalf("il Motore creativo non resta leggibile: %v", err)
	}
	cam, err := CameraCheck(payload, st, 900)
	if err != nil {
		t.Fatalf("CameraCheck: %v", err)
	}
	if !cam.OK {
		t.Fatalf("lo stile creativo moderato deve passare la verifica: score=%d warnings=%v", cam.Score, cam.Warnings)
	}
}

func TestCreativeEngineDeterministic(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/deterministico"
	st := creativeTestStyle()
	st.Creative.Seed = 42
	_, a, err := RenderPNG(payload, st, 700)
	if err != nil {
		t.Fatal(err)
	}
	_, b, err := RenderPNG(payload, st, 700)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("lo stesso stile e lo stesso seme devono produrre lo stesso PNG")
	}
}

func TestCreativeEngineSVGFallback(t *testing.T) {
	st := creativeTestStyle()
	res, err := RenderSVG("https://qrcody.ciuffetto.dev/svg", st, 640)
	if err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !res.Pixelated {
		t.Fatal("con il Motore creativo attivo l'SVG deve dichiararsi rasterizzato")
	}
	if !strings.Contains(res.SVG, "data:image/png;base64,") {
		t.Fatal("l'SVG deve incorporare il raster per garantire la parità")
	}
}

func TestCreativeEngineMask(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/maschera"
	st := DefaultStyle()
	st.ECC = "H"
	st.Creative.Enabled = true
	st.Creative.Mask = maskDataURL(func(x, y int) bool { return x%11 == 0 && y%11 == 0 })
	st.Creative.MaskMode = "cut"
	_, data, err := RenderPNG(payload, st, 800)
	if err != nil {
		t.Fatalf("RenderPNG con maschera: %v", err)
	}
	if _, err := Verify(data, payload); err != nil {
		t.Fatalf("la maschera a righe sottili non deve distruggere il codice: %v", err)
	}

	st.Creative.MaskMode = "paint"
	_, painted, err := RenderPNG(payload, st, 800)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(data, painted) {
		t.Fatal("le modalità ritaglia e disegna devono produrre risultati diversi")
	}
}

func TestCreativeEngineOverrides(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/override"
	base := DefaultStyle()
	base.ECC = "H"
	_, basePNG, err := RenderPNG(payload, base, 800)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Encode(payload, "H")
	if err != nil {
		t.Fatal(err)
	}
	x, y := -1, -1
	for yy := 8; yy < m.Size-8 && y < 0; yy++ {
		for xx := 8; xx < m.Size-8; xx++ {
			if m.At(xx, yy) && !inFinder(xx, yy, m.Size) {
				x, y = xx, yy
				break
			}
		}
	}
	if x < 0 {
		t.Fatal("nessun modulo disponibile per il test")
	}
	st := base
	st.Creative.Enabled = true
	st.Creative.Overrides = []ModuleOverride{{
		X: x, Y: y, Shape: "dot", Color: "#FF3366", Scale: 1.2, Rotation: 45, Opacity: 1,
	}}
	_, over, err := RenderPNG(payload, st, 800)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(basePNG, over) {
		t.Fatal("l'override di un modulo deve cambiare l'immagine")
	}
}

func TestRenderCanvasDimensions(t *testing.T) {
	st := DefaultStyle()
	st.Frame.Enabled = true
	st.Frame.Text = "TITOLO"
	c, m, err := RenderCanvas("https://qrcody.ciuffetto.dev/canvas", st, 512)
	if err != nil {
		t.Fatal(err)
	}
	if c.W != 512 || c.H <= 512 {
		t.Fatalf("dimensioni canvas inattese: %dx%d", c.W, c.H)
	}
	if m == nil || m.Size == 0 {
		t.Fatal("matrice mancante")
	}
	if len(c.Pix) != c.W*c.H*4 {
		t.Fatalf("buffer RGBA incoerente: %d", len(c.Pix))
	}
}

func TestTextureImageSampling(t *testing.T) {
	st := creativeTestStyle()
	st.Creative.Texture = Texture{Type: "image", Color: "#FFFFFF", Opacity: 0.5, Scale: 1, Blend: "over", Data: "data:image/png;base64," + testLogoBase64}
	_, data, err := RenderPNG("https://qrcody.ciuffetto.dev/texture", st, 700)
	if err != nil {
		t.Fatalf("texture immagine: %v", err)
	}
	if _, err := Verify(data, "https://qrcody.ciuffetto.dev/texture"); err != nil {
		t.Fatalf("texture immagine illeggibile: %v", err)
	}
}

func TestModuleOverrideNormalize(t *testing.T) {
	st := DefaultStyle()
	st.Creative.Enabled = true
	st.Creative.Overrides = []ModuleOverride{{X: 3, Y: 4, Rotation: -45, Scale: 0.9, Opacity: 1}}
	st.Normalize()
	if len(st.Creative.Overrides) != 1 {
		t.Fatalf("override perso: %d", len(st.Creative.Overrides))
	}
	ov := st.Creative.Overrides[0]
	if ov.Rotation != -45 {
		t.Fatalf("la rotazione negativa deve essere conservata, ottenuto %d", ov.Rotation)
	}
	if ov.Scale != 0.9 {
		t.Fatalf("scala inattesa: %v", ov.Scale)
	}
}

func TestCreativeEngineNewShapesDecodable(t *testing.T) {
	for _, shape := range []string{"octagon", "notch", "burst"} {
		t.Run(shape, func(t *testing.T) {
			payload := "https://qrcody.ciuffetto.dev/forma-" + shape
			st := DefaultStyle()
			st.ECC = "H"
			st.ModuleShape = shape
			st.ModuleGap = 0.06
			_, data, err := RenderPNG(payload, st, 800)
			if err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			if _, err := Verify(data, payload); err != nil {
				t.Fatalf("la forma %s deve restare leggibile: %v", shape, err)
			}
		})
	}
}

func TestCreativeEngineNewTexturesAndEffects(t *testing.T) {
	textures := []string{"waves", "bricks", "scanlines", "speckle", "rings"}
	for _, tex := range textures {
		t.Run("texture-"+tex, func(t *testing.T) {
			payload := "https://qrcody.ciuffetto.dev/texture-" + tex
			st := DefaultStyle()
			st.ECC = "H"
			st.Creative.Enabled = true
			st.Creative.Texture = Texture{Type: tex, Color: "#FFFFFF", Opacity: 0.28, Scale: 1.5, Blend: "over"}
			_, data, err := RenderPNG(payload, st, 800)
			if err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			if _, err := Verify(data, payload); err != nil {
				t.Fatalf("la texture %s deve restare leggibile: %v", tex, err)
			}
		})
	}
	effects := []string{"bevel", "gloss", "innerShadow", "neon"}
	for _, eff := range effects {
		t.Run("effect-"+eff, func(t *testing.T) {
			payload := "https://qrcody.ciuffetto.dev/effetto-" + eff
			st := DefaultStyle()
			st.ECC = "H"
			st.Creative.Enabled = true
			st.Creative.Effect = Effect{Type: eff, Color: "#FFFFFF", Strength: 0.4, Radius: 0.15, Angle: 135}
			_, data, err := RenderPNG(payload, st, 800)
			if err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			if _, err := Verify(data, payload); err != nil {
				t.Fatalf("l'effetto %s deve restare leggibile: %v", eff, err)
			}
		})
	}
}

func TestCreativeSafeModeClampsRiskyValues(t *testing.T) {
	st := creativeTestStyle()
	st.Creative.SafeMode = true
	st.Creative.Texture.Opacity = 0.95
	st.Creative.Effect.Strength = 0.95
	st.Creative.ShapeMix = 0.9
	st.Creative.ScaleJitter = 0.55
	st.Creative.RotationJitter = 170
	st.Creative.Pixelate = 10
	st.Creative.Contrast = 1.9
	st.Creative.Brightness = 0.4
	st.Normalize()

	if st.Creative.Texture.Opacity > 0.32 {
		t.Fatalf("opacità texture non limitata: %v", st.Creative.Texture.Opacity)
	}
	if st.Creative.Effect.Strength > 0.5 {
		t.Fatalf("intensità effetto non limitata: %v", st.Creative.Effect.Strength)
	}
	if st.Creative.ShapeMix > 0.25 || st.Creative.ScaleJitter > 0.2 || st.Creative.RotationJitter > 45 {
		t.Fatalf("variazioni non limitate: mix=%v scala=%v rot=%v", st.Creative.ShapeMix, st.Creative.ScaleJitter, st.Creative.RotationJitter)
	}
	if st.Creative.Pixelate > 2 {
		t.Fatalf("pixelatura non limitata: %d", st.Creative.Pixelate)
	}
	if st.Creative.Contrast > 1.2 || st.Creative.Brightness > 0.08 {
		t.Fatalf("tono non limitato: contrasto=%v luminosità=%v", st.Creative.Contrast, st.Creative.Brightness)
	}
	found := false
	for _, w := range st.CheckQuality(nil) {
		if w.Code == "creative-safe" {
			found = true
		}
	}
	if !found {
		t.Fatal("manca l'avviso della modalità protetta")
	}
}

func TestCreativePatternsRender(t *testing.T) {
	for _, pattern := range []string{"waves", "hex", "scanlines"} {
		st := DefaultStyle()
		st.Pattern = Pattern{Type: pattern, Color: "#CBD5E1", Opacity: 0.3, Scale: 1}
		_, data, err := RenderPNG("https://qrcody.ciuffetto.dev/pattern-"+pattern, st, 480)
		if err != nil {
			t.Fatalf("%s: %v", pattern, err)
		}
		if len(data) == 0 {
			t.Fatalf("%s: PNG vuoto", pattern)
		}
	}
}

func TestTransparentBackgroundKeepsAlpha(t *testing.T) {
	st := DefaultStyle()
	st.Transparent = true
	_, data, err := RenderPNG("https://qrcody.ciuffetto.dev/trasparente", st, 320)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	r, g, bl, a := img.At(b.Min.X, b.Min.Y).RGBA()
	if a != 0 {
		t.Fatalf("angolo trasparente: alpha=%d rgb=%d,%d,%d", a, r, g, bl)
	}
	opaque := false
	for y := b.Min.Y; y < b.Max.Y && !opaque; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, aa := img.At(x, y).RGBA(); aa == 0xFFFF {
				opaque = true
				break
			}
		}
	}
	if !opaque {
		t.Fatal("nessun modulo opaco nel PNG trasparente")
	}
}
