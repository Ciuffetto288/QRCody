package qr

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestVectorPDF(t *testing.T) {
	st := DefaultStyle()
	st.ModuleShape = "rounded"
	opt := DefaultPDFOptions()
	opt.Vector = true
	data, err := RenderPDF("https://esempio.it/vector", st, opt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("output non PDF")
	}
	if bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("il PDF vettoriale contiene immagini raster")
	}
	if len(data) == 0 {
		t.Fatalf("PDF vuoto")
	}
}

func TestVectorPDFFallsBackForCreative(t *testing.T) {
	st := DefaultStyle()
	st.Creative.Enabled = true
	opt := DefaultPDFOptions()
	opt.Vector = true
	data, err := RenderPDF("https://esempio.it/pixel", st, opt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("il Motore creativo deve ricadere sull'immagine raster")
	}
}

// TestVectorPDFPolygonShapes verifica che le forme poligonali restino
// vettoriali e che i gradienti non rappresentabili ricadano sul raster.
func TestVectorPDFPolygonShapes(t *testing.T) {
	opt := DefaultPDFOptions()
	opt.Vector = true
	for _, shape := range []string{"star", "plus", "triangle", "octagon", "burst"} {
		st := DefaultStyle()
		st.ModuleShape = shape
		data, err := RenderPDF("https://esempio.it/"+shape, st, opt)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("/Subtype /Image")) {
			t.Fatalf("%s: il PDF vettoriale contiene un'immagine", shape)
		}
	}
	st := DefaultStyle()
	st.Gradient.Enabled = true
	st.Gradient.Type = "conic"
	data, err := RenderPDF("https://esempio.it/conic", st, opt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatal("il gradiente conico deve ricadere sul raster")
	}
}

func TestIndustryTemplates(t *testing.T) {
	list := IndustryTemplates()
	if len(list) < 10 {
		t.Fatalf("attesi almeno 10 modelli, trovati %d", len(list))
	}
	seen := map[string]bool{}
	for _, tpl := range list {
		if tpl.ID == "" || tpl.Name == "" {
			t.Fatalf("modello incompleto: %+v", tpl)
		}
		if seen[tpl.ID] {
			t.Fatalf("id duplicato: %s", tpl.ID)
		}
		seen[tpl.ID] = true
		if _, err := tpl.Content.Payload(); err != nil {
			t.Fatalf("contenuto di %s non valido: %v", tpl.ID, err)
		}
		st := tpl.Style
		st.Normalize()
		if st.ModuleShape == "" || st.EyeFrame == "" {
			t.Fatalf("stile di %s non normalizzato: %+v", tpl.ID, st)
		}
		if _, ok := moduleShapes[st.ModuleShape]; !ok {
			t.Fatalf("forma moduli non valida in %s: %s", tpl.ID, st.ModuleShape)
		}
		if _, ok := eyeShapes[st.EyeFrame]; !ok {
			t.Fatalf("forma occhi non valida in %s: %s", tpl.ID, st.EyeFrame)
		}
	}
	if _, ok := IndustryTemplateByID("ristorante"); !ok {
		t.Fatalf("modello ristorante mancante")
	}
}

func TestCalibrateImages(t *testing.T) {
	dir := t.TempDir()
	res, data, err := RenderPNG("https://esempio.it/calibrate", DefaultStyle(), 800)
	if err != nil {
		t.Fatal(err)
	}
	_ = res
	path := filepath.Join(dir, "qr.png")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CalibrateImages([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 1 || report.Readable != 1 {
		t.Fatalf("calibrazione inattesa: %+v", report)
	}
	if report.MinWidth <= 0 {
		t.Fatalf("larghezza minima non rilevata: %+v", report)
	}
	if report.PassRate != 100 {
		t.Fatalf("pass rate = %d", report.PassRate)
	}
}

func TestCalibrateDirEmpty(t *testing.T) {
	dir := t.TempDir()
	if _, err := CalibrateDir(dir); err == nil {
		t.Fatal("atteso errore su cartella vuota")
	}
}

func TestVectorShapeCoverage(t *testing.T) {
	// Le forme poligonali devono essere stampabili in vettoriale.
	for _, shape := range []string{"star", "plus", "triangle", "cross", "octagon", "notch", "burst", "cut"} {
		st := DefaultStyle()
		st.ModuleShape = shape
		st.Normalize()
		if !canVector(st) {
			t.Fatalf("la forma %s dovrebbe essere vettoriale", shape)
		}
	}
	// I gradienti non rappresentabili in SVG/PDF ricadono sul raster.
	st := DefaultStyle()
	st.Gradient.Enabled = true
	st.Gradient.Type = "conic"
	st.Normalize()
	if canVector(st) {
		t.Fatal("il gradiente conico non deve essere vettoriale")
	}
	// Gli effetti del Motore creativo restano raster.
	st = DefaultStyle()
	st.Creative.Enabled = true
	st.Normalize()
	if canVector(st) {
		t.Fatal("il Motore creativo non deve essere vettoriale")
	}
}
