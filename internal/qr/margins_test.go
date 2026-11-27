package qr

import "testing"

func TestAnalyzeMarginsCleanStyle(t *testing.T) {
	st := DefaultStyle()
	st.ECC = "H"
	report, err := AnalyzeMargins("https://qrcody.ciuffetto.dev/margini", st)
	if err != nil {
		t.Fatalf("AnalyzeMargins: %v", err)
	}
	if !report.OK {
		t.Fatalf("un codice pulito deve avere margini: %+v", report.Notes)
	}
	if report.MinWidth <= 0 || report.ComfortWidth < report.MinWidth {
		t.Fatalf("larghezze incoerenti: min=%d comfort=%d", report.MinWidth, report.ComfortWidth)
	}
	if report.MinWidth >= report.BaseWidth {
		t.Fatalf("la larghezza minima non può coincidere con la base: %d", report.MinWidth)
	}
	if report.MinJPEG <= 0 {
		t.Fatalf("qualità JPEG minima non misurata: %d", report.MinJPEG)
	}
	if report.MinPrintMM <= 0 || report.ComfortPrintMM <= report.MinPrintMM {
		t.Fatalf("misure di stampa incoerenti: min=%.1f comfort=%.1f", report.MinPrintMM, report.ComfortPrintMM)
	}
	if len(report.Trials) == 0 || len(report.Notes) == 0 {
		t.Fatalf("report incompleto: %+v", report)
	}
	for _, trial := range report.Trials {
		if trial.Width <= 0 {
			t.Fatalf("tentativo senza larghezza: %+v", trial)
		}
	}
}

func TestAnalyzeMarginsUnreadableStyle(t *testing.T) {
	st := DefaultStyle()
	st.FG = "#FFFFFF"
	st.BG = "#FFFFFF"
	report, err := AnalyzeMargins("https://qrcody.ciuffetto.dev/invisibile", st)
	if err != nil {
		t.Fatalf("AnalyzeMargins: %v", err)
	}
	if report.OK {
		t.Fatal("un QR bianco su bianco non può avere margini di lettura")
	}
	if len(report.Notes) == 0 {
		t.Fatal("manca la spiegazione del fallimento")
	}
}

func TestAnalyzeMarginsStylizedKeepsMargin(t *testing.T) {
	st := DefaultStyle()
	st.ECC = "H"
	st.Creative.Enabled = true
	st.Creative.SafeMode = true
	st.Creative.Texture = Texture{Type: "waves", Color: "#FFFFFF", Opacity: 0.22, Scale: 1.5, Blend: "over"}
	st.Creative.Effect = Effect{Type: "bevel", Color: "#FFFFFF", Strength: 0.4, Radius: 0.15, Angle: 135}
	report, err := AnalyzeMargins("https://qrcody.ciuffetto.dev/margini", st)
	if err != nil {
		t.Fatalf("AnalyzeMargins: %v", err)
	}
	if !report.OK {
		t.Fatalf("con la modalità protetta deve restare leggibile: %+v", report.Notes)
	}
	if report.ComfortPrintMM <= 0 {
		t.Fatalf("larghezza di stampa non calcolata: %+v", report)
	}
}
