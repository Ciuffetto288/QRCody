package qr

import (
	"strings"
	"testing"
)

func TestCameraCheckReadable(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/verifica"
	st := DefaultStyle()
	st.ECC = "H"
	report, err := CameraCheck(payload, st, 720)
	if err != nil {
		t.Fatalf("CameraCheck: %v", err)
	}
	if !report.OK {
		t.Fatalf("il QR di base deve superare la verifica: score=%d warnings=%v", report.Score, report.Warnings)
	}
	if report.Score < 90 {
		t.Fatalf("punteggio troppo basso per uno stile pulito: %d", report.Score)
	}
	if report.Text != payload {
		t.Fatalf("testo letto %q, atteso %q", report.Text, payload)
	}
	for _, p := range report.Passes {
		if !p.OK {
			t.Errorf("profilo %s non superato: %s", p.Profile, p.Error)
		}
	}
	if got := report.Summary(); !strings.Contains(got, "Supera") || !strings.Contains(got, "grado") {
		t.Errorf("riepilogo inatteso: %q", got)
	}
	if report.Readable != len(report.Passes) {
		t.Errorf("profili leggibili %d su %d", report.Readable, len(report.Passes))
	}
	if report.Grade != "A+" {
		t.Errorf("grado inatteso per uno stile pulito: %q", report.Grade)
	}
	for _, cat := range []string{"print", "camera", "position", "environment", "display"} {
		if report.Categories[cat] != 100 {
			t.Errorf("categoria %s a %d%%, attesa 100%%", cat, report.Categories[cat])
		}
	}
}

func TestCameraCheckStylized(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/stile"
	st := DefaultStyle()
	st.ECC = "H"
	st.ModuleShape = "dot"
	st.ModuleGap = 0.1
	st.EyeFrame = "rounded"
	st.EyeBall = "rounded"
	st.Gradient.Enabled = true
	st.Gradient.Angle = 55
	st.Gradient.Stops = []GradientStop{{0, "#0F172A"}, {1, "#2563EB"}}
	st.Frame.Enabled = true
	st.Frame.Text = "SCANSIONAMI"
	st.CanvasShape = "rounded"
	st.CanvasRadius = 0.08
	st.Border.Enabled = true
	report, err := CameraCheck(payload, st, 720)
	if err != nil {
		t.Fatalf("CameraCheck: %v", err)
	}
	if !report.OK {
		t.Fatalf("lo stile personalizzato deve restare leggibile: score=%d warnings=%v", report.Score, report.Warnings)
	}
}

func TestCameraCheckFlagsLowContrast(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/debole"
	st := DefaultStyle()
	st.ECC = "H"
	st.FG = "#CCCCCC"
	st.BG = "#FFFFFF"
	report, err := CameraCheck(payload, st, 720)
	if err != nil {
		t.Fatalf("CameraCheck: %v", err)
	}
	if report.OK {
		t.Fatalf("un contrasto così basso non deve passare: score=%d", report.Score)
	}
	if report.Score >= 75 {
		t.Fatalf("punteggio troppo alto per un QR a basso contrasto: %d", report.Score)
	}
	found := false
	for _, w := range report.Warnings {
		if strings.Contains(strings.ToLower(w), "luce") || strings.Contains(strings.ToLower(w), "contrasto") {
			found = true
		}
	}
	if !found {
		t.Fatalf("manca un avviso sul contrasto: %v", report.Warnings)
	}
}

func TestCameraCheckHeavyCreativeStyle(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/pixel"
	st := DefaultStyle()
	st.ECC = "H"
	st.Creative.Enabled = true
	st.Creative.ShapeMix = 0.7
	st.Creative.Texture = Texture{Type: "stripes", Color: "#FFFFFF", Opacity: 0.6, Scale: 2, Blend: "screen"}
	st.Creative.Effect = Effect{Type: "outerGlow", Color: "#FFFFFF", Strength: 0.8, Radius: 0.5, Angle: 135}
	st.Creative.Pixelate = 5
	st.Creative.ColorJitter = 0.6
	st.Creative.ScaleJitter = 0.45
	st.Creative.RotationJitter = 12
	st.Creative.ShapeMix = 1
	report, err := CameraCheck(payload, st, 720)
	if err != nil {
		t.Fatalf("CameraCheck: %v", err)
	}
	if report.OK {
		t.Fatalf("uno stile creativo estremo non deve passare senza avvisi: score=%d", report.Score)
	}
}

func TestCameraMismatchDetected(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/atteso"
	st := DefaultStyle()
	st.ECC = "H"
	_, data, err := RenderPNG(payload, st, 600)
	if err != nil {
		t.Fatal(err)
	}
	report, err := ScanPNG(data, "https://altro.example")
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("un contenuto diverso da quello atteso deve fallire")
	}
	if report.Text != payload {
		t.Fatalf("testo letto %q, atteso %q", report.Text, payload)
	}
	mismatch := false
	for _, p := range report.Passes {
		if p.Mismatch {
			mismatch = true
		}
	}
	if !mismatch {
		t.Fatal("nessun profilo ha segnalato la discrepanza di contenuto")
	}
}

func TestCameraProfiles(t *testing.T) {
	profiles := CameraProfiles()
	if len(profiles) < 21 {
		t.Fatalf("servono almeno 21 profili, trovati %d", len(profiles))
	}
	essential := 0
	seen := map[string]bool{}
	categories := map[string]bool{}
	for _, p := range profiles {
		if p.Name == "" || p.Label == "" {
			t.Errorf("profilo incompleto: %+v", p)
		}
		if seen[p.Name] {
			t.Errorf("profilo duplicato: %s", p.Name)
		}
		seen[p.Name] = true
		if p.Exposure <= 0 {
			t.Errorf("esposizione non valida per %s: %v", p.Name, p.Exposure)
		}
		if p.Weight <= 0 {
			t.Errorf("peso non valido per %s", p.Name)
		}
		if p.Category == "" {
			t.Errorf("categoria mancante per %s", p.Name)
		}
		categories[p.Category] = true
		if p.Difficulty < 1 || p.Difficulty > 5 {
			t.Errorf("difficoltà non valida per %s: %d", p.Name, p.Difficulty)
		}
		if p.Essential {
			essential++
		}
	}
	if essential < 4 {
		t.Fatalf("servono almeno 4 profili essenziali, trovati %d", essential)
	}
	if len(categories) < 4 {
		t.Fatalf("categorie troppo poche: %v", categories)
	}
}

func TestCameraProfilesCoverNewConditions(t *testing.T) {
	need := map[string]bool{"screen": false, "warm": false, "vignette": false, "skewed": false, "smudge": false}
	for _, p := range CameraProfiles() {
		if _, ok := need[p.Name]; ok {
			need[p.Name] = true
		}
	}
	for name, found := range need {
		if !found {
			t.Errorf("manca il profilo %s", name)
		}
	}
}

func TestSelfCheckUsesCameraProfiles(t *testing.T) {
	st := DefaultStyle()
	st.ECC = "H"
	ok, text, err := SelfCheck("https://qrcody.ciuffetto.dev/selfcheck", st, 640)
	if err != nil {
		t.Fatalf("SelfCheck: %v", err)
	}
	if !ok {
		t.Fatal("SelfCheck deve superare la verifica per lo stile di base")
	}
	if text != "https://qrcody.ciuffetto.dev/selfcheck" {
		t.Fatalf("testo inatteso: %q", text)
	}
}
