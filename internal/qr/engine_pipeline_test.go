package qr

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestEngineGoldenPixels blocca il rendering del motore a livello visivo.
// I riferimenti sono PNG in testdata: il confronto tollera le differenze di
// arrotondamento tra architetture (arm64, amd64), ma fallisce se cambiano
// forme, colori, texture o compositing.
//
// Per rigenerare i riferimenti dopo una modifica voluta:
//
//	UPDATE_GOLDEN=1 go test ./internal/qr -run TestEngineGoldenPixels
func TestEngineGoldenPixels(t *testing.T) {
	clean := DefaultStyle()
	clean.ECC = "H"
	clean.ModuleShape = "dot"
	clean.Gradient.Enabled = true
	clean.Gradient.Stops = []GradientStop{{0, "#0F172A"}, {1, "#2563EB"}}
	c, _, err := RenderCanvas("https://qrcody.ciuffetto.dev/golden-clean", clean, 1024)
	if err != nil {
		t.Fatal(err)
	}
	assertGolden(t, "golden-clean.png", c)

	pixel := creativeTestStyle()
	pixel.Creative.Seed = 42
	c2, _, err := RenderCanvas("https://qrcody.ciuffetto.dev/golden-pixel", pixel, 800)
	if err != nil {
		t.Fatal(err)
	}
	assertGolden(t, "golden-creative.png", c2)
}

// assertGolden confronta il canvas con il PNG di riferimento. La tolleranza
// copre solo il rumore di arrotondamento tra piattaforme: al massimo 2 livelli
// per canale e pochi pixel diversi. Un cambiamento reale supera questi limiti.
func assertGolden(t *testing.T, name string, c *Canvas) {
	t.Helper()
	got := c.ToNRGBA()
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, got); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		return
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("golden %s mancante: %v", name, err)
	}
	defer f.Close()
	ref, err := png.Decode(f)
	if err != nil {
		t.Fatalf("golden %s non valido: %v", name, err)
	}
	want := image.NewNRGBA(got.Bounds())
	draw.Draw(want, want.Bounds(), ref, ref.Bounds().Min, draw.Src)

	const maxChannelDiff = 2
	maxDiffPixels := (c.W * c.H) / 10000
	if maxDiffPixels < 8 {
		maxDiffPixels = 8
	}
	var maxDiff, diffPixels int
	var sum int64
	for i := 0; i < len(got.Pix); i += 4 {
		d := 0
		for k := 0; k < 4; k++ {
			v := int(got.Pix[i+k]) - int(want.Pix[i+k])
			if v < 0 {
				v = -v
			}
			if v > d {
				d = v
			}
			sum += int64(v)
		}
		if d > 0 {
			diffPixels++
		}
		if d > maxDiff {
			maxDiff = d
		}
	}
	mean := float64(sum) / float64(len(got.Pix))
	if maxDiff > maxChannelDiff || diffPixels > maxDiffPixels || mean > 0.001 {
		t.Fatalf("golden %s cambiato: maxDiff=%d, pixel diversi=%d (limite %d), media=%.5f",
			name, maxDiff, diffPixels, maxDiffPixels, mean)
	}
}

func TestEnginePipelineStages(t *testing.T) {
	st := creativeTestStyle()
	c, m, report, err := RenderCanvasReport("https://qrcody.ciuffetto.dev/pipeline", st, 512)
	if err != nil {
		t.Fatal(err)
	}
	if c.W != 512 || m == nil {
		t.Fatalf("canvas o matrice mancanti: %dx%d", c.W, c.H)
	}
	want := []string{"background", "pattern", "modules", "mask", "eyes", "logo", "frame", "finish"}
	if len(report.Stages) != len(want) {
		t.Fatalf("stage eseguiti: %v", report.Stages)
	}
	for i, name := range want {
		if report.Stages[i].Name != name {
			t.Fatalf("ordine stage: atteso %s, ottenuto %s", name, report.Stages[i].Name)
		}
		if _, ok := report.Stage(name); !ok {
			t.Fatalf("stage %s assente dal report", name)
		}
	}
	if report.Width != 512 || report.Supersample < 1 {
		t.Fatalf("report incoerente: %+v", report)
	}
}

// TestPreviewExportParity verifica che l'anteprima SVG con Motore creativo
// incorpori esattamente il PNG dell'export, invece di ridisegnare una variante.
func TestPreviewExportParity(t *testing.T) {
	st := creativeTestStyle()
	payload := "https://qrcody.ciuffetto.dev/parita"
	res, err := RenderSVG(payload, st, 480)
	if err != nil {
		t.Fatal(err)
	}
	_, pngData, err := RenderPNG(payload, st, 480)
	if err != nil {
		t.Fatal(err)
	}
	const marker = "data:image/png;base64,"
	start := strings.Index(res.SVG, marker)
	if start < 0 {
		t.Fatal("l'anteprima del Motore creativo non incorpora il raster")
	}
	start += len(marker)
	end := strings.Index(res.SVG[start:], `"`)
	if end < 0 {
		t.Fatal("data URL non terminato")
	}
	embedded, err := base64.StdEncoding.DecodeString(res.SVG[start : start+end])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(embedded, pngData) {
		t.Fatal("anteprima ed export non sono lo stesso rendering")
	}
}

// TestParallelTilesMatchSequential verifica che il rendering a tile produca
// lo stesso risultato del percorso sequenziale (a meno dell'arrotondamento
// float del compositing) e che il numero di worker non cambi l'immagine.
func TestParallelTilesMatchSequential(t *testing.T) {
	st := creativeTestStyle()
	st.Creative.Effect = Effect{Type: "outerGlow", Color: "#66CCFF", Strength: 0.5, Radius: 0.4}
	st.Creative.Overrides = []ModuleOverride{{X: 10, Y: 12, Shape: "dot", Rotation: 25, Scale: 1.1, Opacity: 1}}
	st.Normalize()
	payload := "https://qrcody.ciuffetto.dev/tile"

	seq, _, _, _, _, err := renderEngineReport(payload, st, 800, 1)
	if err != nil {
		t.Fatal(err)
	}
	two, _, _, _, _, err := renderEngineReport(payload, st, 800, 2)
	if err != nil {
		t.Fatal(err)
	}
	eight, _, _, _, _, err := renderEngineReport(payload, st, 800, 8)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(two.Pix, eight.Pix) {
		t.Fatal("il numero di worker ha cambiato l'immagine")
	}
	if seq.W != two.W || seq.H != two.H {
		t.Fatalf("dimensioni diverse: %dx%d vs %dx%d", seq.W, seq.H, two.W, two.H)
	}
	maxDiff := float32(0)
	for i := range seq.Pix {
		d := seq.Pix[i] - two.Pix[i]
		if d < 0 {
			d = -d
		}
		if d > maxDiff {
			maxDiff = d
		}
	}
	if maxDiff > 1.5/255 {
		t.Fatalf("differenza eccessiva tra sequenziale e tile: %v", maxDiff)
	}
}

// TestAnalyzeEngineProfile verifica il report usato dalla scheda "Motore":
// dimensioni, parallelismo, tile e ordine degli stage devono essere reali.
func TestAnalyzeEngineProfile(t *testing.T) {
	st := creativeTestStyle()
	st.Normalize()
	profile, err := AnalyzeEngine("https://qrcody.ciuffetto.dev/engine-profile", st, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Width != 1024 {
		t.Fatalf("larghezza inattesa: %d", profile.Width)
	}
	if profile.Height < profile.Width {
		t.Fatalf("altezza inattesa: %d", profile.Height)
	}
	if profile.Supersample < 1 || profile.Workers < 1 || profile.Tiles < 1 {
		t.Fatalf("report incompleto: %+v", profile)
	}
	if profile.Modules < 21 {
		t.Fatalf("moduli inattesi: %d", profile.Modules)
	}
	if profile.TotalMillis <= 0 {
		t.Fatal("tempo totale non misurato")
	}
	want := []string{"background", "pattern", "modules", "mask", "eyes", "logo", "frame", "finish"}
	if len(profile.Stages) != len(want) {
		t.Fatalf("stage: %d, attesi %d", len(profile.Stages), len(want))
	}
	for i, name := range want {
		if profile.Stages[i].Name != name {
			t.Fatalf("stage %d: %s, atteso %s", i, profile.Stages[i].Name, name)
		}
		if profile.Stages[i].Millis < 0 {
			t.Fatalf("tempo negativo per %s", name)
		}
	}
	if profile.Tiles < 2 {
		t.Fatalf("a 1024 px il rendering dovrebbe usare più tile, trovati %d", profile.Tiles)
	}
}
