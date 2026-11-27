package qr

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// PrintAssessment valuta la dimensione fisica dei moduli.
type PrintAssessment struct {
	WidthMM  float64 `json:"widthMm"`
	ModuleMM float64 `json:"moduleMm"`
	DPI      int     `json:"dpi"`
	Level    string  `json:"level"` // ok | warn | error
	Message  string  `json:"message"`
}

// Diagnostics è il report completo di un codice: stile, fotocamera, margini
// e idoneità alla stampa.
type Diagnostics struct {
	App            string          `json:"app"`
	Version        string          `json:"version"`
	Generated      string          `json:"generated"`
	Payload        string          `json:"payload"`
	ECC            string          `json:"ecc"`
	QRVersion      int             `json:"qrVersion"`
	Modules        int             `json:"modules"`
	QuietZone      int             `json:"quietZone"`
	Size           int             `json:"size"`
	StyleScore     int             `json:"styleScore"`
	Warnings       []Warning       `json:"warnings"`
	Print          PrintAssessment `json:"print"`
	Camera         *ScanReport     `json:"camera"`
	Margins        *MarginReport   `json:"margins"`
	Level          string          `json:"level,omitempty"`
	Recommendation string          `json:"recommendation,omitempty"`
	Summary        string          `json:"summary"`
	ElapsedMilli   int64           `json:"elapsedMilli"`
}

// BuildDiagnostics produce un report completo e riproducibile. La dimensione
// px viene usata se non è indicata una larghezza in millimetri.
func BuildDiagnostics(payload string, style Style, size int, millimeters float64, dpi int) (*Diagnostics, error) {
	return BuildDiagnosticsLevel(payload, style, size, millimeters, dpi, "normal")
}

// BuildDiagnosticsLevel produce il report con la severità richiesta.
func BuildDiagnosticsLevel(payload string, style Style, size int, millimeters float64, dpi int, level string) (*Diagnostics, error) {
	start := time.Now()
	st := style
	st.Normalize()
	m, err := Encode(payload, st.ECC)
	if err != nil {
		return nil, err
	}
	if size < 64 {
		size = 1024
	}
	if dpi <= 0 {
		dpi = 300
	}
	widthMM := millimeters
	if widthMM <= 0 {
		widthMM = float64(size) / float64(dpi) * 25.4
	}
	units := float64(m.Size + 2*st.QuietZone)
	moduleMM := widthMM / units
	assessment := PrintAssessment{
		WidthMM:  math.Round(widthMM*10) / 10,
		ModuleMM: math.Round(moduleMM*1000) / 1000,
		DPI:      dpi,
		Level:    "ok",
	}
	switch {
	case moduleMM < 0.28:
		assessment.Level = "error"
		assessment.Message = "Moduli troppo piccoli per la stampa: sotto 0,28 mm la lettura è molto difficile."
	case moduleMM < 0.45:
		assessment.Level = "warn"
		assessment.Message = "Moduli piccoli: meglio almeno 0,45 mm per una stampa robusta."
	default:
		assessment.Message = "Dimensione dei moduli adeguata per la stampa."
	}

	camera, err := CameraCheckLevel(payload, st, 720, level)
	if err != nil {
		return nil, err
	}
	margins, err := AnalyzeMargins(payload, st)
	if err != nil {
		return nil, err
	}
	report := &Diagnostics{
		App:        "QRcody",
		Version:    "2",
		Generated:  time.Now().Format(time.RFC3339),
		Payload:    payload,
		ECC:        m.Level,
		QRVersion:  m.Version,
		Modules:    m.Size,
		QuietZone:  st.QuietZone,
		Size:       size,
		StyleScore: st.Score(m),
		Warnings:   st.CheckQuality(m),
		Print:      assessment,
		Camera:     camera,
		Margins:    margins,
		Level:      camera.Level,
	}
	report.Recommendation = diagnosticsAdvice(*report)
	report.Summary = diagnosticsSummary(*report)
	report.ElapsedMilli = time.Since(start).Milliseconds()
	return report, nil
}

// diagnosticsAdvice suggerisce la correzione errori minima e le azioni più utili.
func diagnosticsAdvice(d Diagnostics) string {
	var parts []string
	if d.Camera != nil && !d.Camera.OK {
		if d.Camera.ECC != "H" && d.Camera.ECC != "" {
			parts = append(parts, "Porta la correzione errori a H")
		}
		if d.Camera.WorstCategory == "position" {
			parts = append(parts, "Aumenta la dimensione di stampa")
		}
		if d.Camera.WorstCategory == "environment" || d.Camera.WorstCategory == "camera" {
			parts = append(parts, "Semplifica texture ed effetti")
		}
	}
	if d.Print.Level != "ok" {
		parts = append(parts, "Ingrandisci i moduli oltre 0,45 mm")
	}
	if d.Margins != nil && d.Margins.OK && d.Margins.Shrink > 85 {
		parts = append(parts, "Evita riduzioni oltre l'85%")
	}
	if len(parts) == 0 {
		return "Configurazione pronta: nessuna correzione necessaria."
	}
	return strings.Join(parts, " · ")
}

func diagnosticsSummary(d Diagnostics) string {
	grade := ""
	if d.Camera != nil {
		grade = d.Camera.Grade
	}
	msg := "Fotocamera non disponibile"
	if d.Camera != nil {
		msg = fmt.Sprintf("Fotocamera %d/100 (grado %s)", d.Camera.Score, grade)
	}
	if d.Margins != nil && d.Margins.OK {
		msg += fmt.Sprintf(", minimo %d px, JPEG ≥ %d", d.Margins.MinWidth, d.Margins.MinJPEG)
	}
	msg += fmt.Sprintf(", moduli %.2f mm", d.Print.ModuleMM)
	return msg
}
