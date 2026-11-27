package qr

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

func TestFunctionModulesProtected(t *testing.T) {
	cases := []struct {
		x, y, size int
		want       bool
		name       string
	}{
		{0, 0, 25, true, "finder alto sinistra"},
		{6, 12, 25, true, "timing verticale"},
		{12, 6, 25, true, "timing orizzontale"},
		{7, 7, 25, true, "separatore"},
		{8, 8, 25, true, "formato"},
		{18, 18, 25, true, "allineamento versione 2"},
		{11, 11, 25, false, "modulo dati"},
	}
	for _, c := range cases {
		if got := isFunctionModule(c.x, c.y, c.size); got != c.want {
			t.Errorf("%s: isFunctionModule(%d,%d)=%v, atteso %v", c.name, c.x, c.y, got, c.want)
		}
	}
}

func TestMaskKeepsFunctionModules(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/mask"
	st := DefaultStyle()
	st.ECC = "H"
	st.Creative.Enabled = true
	st.Creative.Mask = maskDataURL(func(x, y int) bool { return true })
	st.Creative.MaskMode = "cut"
	st.Normalize()

	_, data, err := RenderPNG(payload, st, 420)
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("immagine non valida: %v", err)
	}
	m, err := Encode(payload, st.ECC)
	if err != nil {
		t.Fatal(err)
	}
	unit := float64(img.Bounds().Dx()) / float64(m.Size+2*st.QuietZone)
	dark := func(x, y int) bool {
		px := int((float64(x+st.QuietZone) + 0.5) * unit)
		py := int((float64(y+st.QuietZone) + 0.5) * unit)
		r, g, b, _ := img.At(px, py).RGBA()
		return (r+g+b)/3 < 0x8000
	}
	if !dark(3, 3) {
		t.Fatal("il centro del finder deve restare scuro anche con una maschera che taglia tutto")
	}
	if !dark(6, 12) {
		t.Fatal("il timing pattern deve restare intatto")
	}
}

func TestDiagnosticsReport(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/diagnostica"
	st := DefaultStyle()
	st.ECC = "H"
	report, err := BuildDiagnostics(payload, st, 512, 25, 300)
	if err != nil {
		t.Fatalf("BuildDiagnostics: %v", err)
	}
	if report.Payload != payload {
		t.Fatalf("payload errato: %q", report.Payload)
	}
	if report.Camera == nil || report.Margins == nil {
		t.Fatal("il report deve includere verifica fotocamera e margini")
	}
	if report.Summary == "" || !strings.Contains(report.Summary, "Fotocamera") {
		t.Fatalf("riepilogo poco informativo: %q", report.Summary)
	}
	if report.Print.Level != "ok" {
		t.Fatalf("25 mm su un codice piccolo dovrebbe essere adeguato, livello %q", report.Print.Level)
	}
	if report.StyleScore <= 0 {
		t.Fatalf("punteggio stile non valido: %d", report.StyleScore)
	}
}

func TestDiagnosticsPrintWarning(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/stampa-molto-piccola?con=un-contenuto-lungo-per-aumentare-la-versione"
	report, err := BuildDiagnostics(payload, DefaultStyle(), 512, 12, 300)
	if err != nil {
		t.Fatalf("BuildDiagnostics: %v", err)
	}
	if report.Print.Level == "ok" {
		t.Fatalf("12 mm con un payload lungo deve produrre un avviso di stampa, moduli %.3f mm", report.Print.ModuleMM)
	}
	if report.Print.Message == "" {
		t.Fatal("manca il messaggio di stampa")
	}
}

func TestAutoFixRepairsHeavyStyle(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/autofix"
	st := DefaultStyle()
	st.ECC = "M"
	st.Creative.Enabled = true
	st.Creative.ShapeMix = 1
	st.Creative.Texture = Texture{Type: "stripes", Color: "#FFFFFF", Opacity: 0.9, Scale: 2, Blend: "screen"}
	st.Creative.Effect = Effect{Type: "outerGlow", Color: "#FFFFFF", Strength: 0.8, Radius: 0.5, Angle: 135}
	st.Creative.Pixelate = 5
	st.Creative.ColorJitter = 0.7
	st.Creative.ScaleJitter = 0.45
	st.Creative.RotationJitter = 12
	res, err := SuggestFix(payload, st, 640)
	if err != nil {
		t.Fatalf("SuggestFix: %v", err)
	}
	if !res.OK {
		t.Fatalf("la correzione automatica non ha reso leggibile il codice: %d %s", res.Score, res.Message)
	}
	if len(res.Changes) == 0 {
		t.Fatal("la correzione deve elencare le modifiche applicate")
	}
	if res.Style.ECC != "H" {
		t.Fatalf("la correzione deve alzare la correzione errori a H, trovato %q", res.Style.ECC)
	}
}

func TestCameraSamples(t *testing.T) {
	samples, err := CameraSamples("https://qrcody.ciuffetto.dev/camera", DefaultStyle(), 480)
	if err != nil {
		t.Fatalf("CameraSamples: %v", err)
	}
	if len(samples) != len(cameraProfiles) {
		t.Fatalf("attesi %d campioni, trovati %d", len(cameraProfiles), len(samples))
	}
	readable := 0
	for _, s := range samples {
		if s.Profile == "" || s.Label == "" {
			t.Fatal("ogni campione deve indicare profilo ed etichetta")
		}
		if !strings.HasPrefix(s.DataURL, "data:image/png;base64,") {
			t.Fatalf("immagine non incorporata per %s", s.Profile)
		}
		if s.OK {
			readable++
		}
	}
	if readable == 0 {
		t.Fatal("almeno il profilo pulito deve leggere il codice")
	}
}

func TestRenderDeterministic(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/deterministico"
	st := DefaultStyle()
	st.Creative.Enabled = true
	st.Creative.Seed = 4242
	st.Creative.Texture = Texture{Type: "noise", Color: "#FFFFFF", Opacity: 0.2, Scale: 1.4, Blend: "over"}
	st.Creative.ShapeMix = 0.3
	st.Normalize()

	_, first, err := RenderPNG(payload, st, 480)
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := RenderPNG(payload, st, 480)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("due render dello stesso stile devono produrre lo stesso PNG")
	}
	a, err := RenderSVG(payload, st, 480)
	if err != nil {
		t.Fatal(err)
	}
	b, err := RenderSVG(payload, st, 480)
	if err != nil {
		t.Fatal(err)
	}
	if a.SVG != b.SVG {
		t.Fatal("due render dello stesso stile devono produrre lo stesso SVG")
	}
}
