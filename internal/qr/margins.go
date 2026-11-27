package qr

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"time"
)

// MarginTrial è un singolo tentativo di lettura a una data larghezza.
type MarginTrial struct {
	Width   int    `json:"width"`
	OK      bool   `json:"ok"`
	Attempt string `json:"attempt,omitempty"`
	Millis  int64  `json:"millis"`
}

// QualityTrial è un tentativo di lettura a una data qualità JPEG.
type QualityTrial struct {
	Quality int    `json:"quality"`
	OK      bool   `json:"ok"`
	Attempt string `json:"attempt,omitempty"`
}

// MarginReport descrive il margine di sicurezza reale di un QR.
type MarginReport struct {
	OK              bool           `json:"ok"`
	MinWidth        int            `json:"minWidth"`
	ComfortWidth    int            `json:"comfortWidth"`
	BaseWidth       int            `json:"baseWidth"`
	Shrink          int            `json:"shrink"`
	MinJPEG         int            `json:"minJpeg"`
	MinModulePx     float64        `json:"minModulePx"`
	ComfortModulePx float64        `json:"comfortModulePx"`
	MinPrintMM      float64        `json:"minPrintMm"`
	ComfortPrintMM  float64        `json:"comfortPrintMm"`
	MinScanCm       float64        `json:"minScanCm"`
	ComfortScanCm   float64        `json:"comfortScanCm"`
	Modules         int            `json:"modules"`
	ECC             string         `json:"ecc"`
	Trials          []MarginTrial  `json:"trials"`
	JPEGTrials      []QualityTrial `json:"jpegTrials,omitempty"`
	Notes           []string       `json:"notes"`
	Millis          int64          `json:"millis"`
}

// AnalyzeMargins misura quanto un QR può essere rimpicciolito o compresso
// prima di diventare illeggibile. Usa lo stesso motore di render e la stessa
// decodifica robusta della verifica fotocamera, con una degradazione moderata
// da smartphone (leggera sfocatura, JPEG e rumore).
func AnalyzeMargins(payload string, style Style) (*MarginReport, error) {
	start := time.Now()
	st := style
	st.Normalize()
	m, err := Encode(payload, st.ECC)
	if err != nil {
		return nil, err
	}
	base := 1024
	need := (m.Size + 2*st.QuietZone) * 8
	if base < need {
		base = need
	}
	if base > 2000 {
		base = 2000
	}
	_, data, err := RenderPNG(payload, st, base)
	if err != nil {
		return nil, err
	}
	srcImg, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("immagine non valida: %w", err)
	}
	src := flattenWhite(srcImg)
	base = src.Bounds().Dx()

	profile := CameraProfile{
		Blur: 0.8, Noise: 0.016, Exposure: 1, JPEG: 72, Rotate: 0.7, Glare: 0.05,
	}
	qualityProfile := CameraProfile{
		Blur: 1.1, Noise: 0.03, Exposure: 0.95, Rotate: 1, Glare: 0.1,
	}

	report := &MarginReport{
		BaseWidth: base,
		Modules:   m.Size,
		ECC:       m.Level,
	}
	units := float64(m.Size + 2*st.QuietZone)

	probe := func(width int) (bool, string) {
		img := src
		if width < base {
			img = scaleToWidth(src, width)
		}
		degraded := degradeImage(img, profile)
		text, attempt, derr := decodeBasic(degraded)
		report.Trials = append(report.Trials, MarginTrial{Width: width, OK: derr == nil && (payload == "" || text == payload), Attempt: attempt})
		return derr == nil && (payload == "" || text == payload), attempt
	}

	// Ricerca binaria della larghezza minima leggibile.
	// Sotto 4 px per modulo la lettura diventa casuale: non ha senso
	// dichiarare leggibile un codice che nessuna fotocamera reale inquadra.
	lo := int(math.Max(120, units*4))
	hi := base
	best := 0
	for lo <= hi {
		mid := (lo + hi) / 2
		if ok, _ := probe(mid); ok {
			best = mid
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}
	if best == 0 {
		report.Notes = append(report.Notes, "Il codice si legge solo alla dimensione massima analizzata: margine praticamente nullo.")
		report.Millis = time.Since(start).Milliseconds()
		return report, nil
	}
	report.OK = true
	report.MinWidth = best
	report.MinModulePx = math.Round(float64(best)/units*100) / 100

	// La larghezza consigliata parte dal minimo misurato e da 8 px per
	// modulo, la stessa densità che la verifica fotocamera considera comoda.
	comfort := int(math.Ceil(float64(best) * 1.5 / 10 * 10))
	if floor := int(math.Ceil(units * 8 / 10 * 10)); comfort < floor {
		comfort = floor
	}
	if comfort > base {
		comfort = base
	}
	report.ComfortWidth = comfort
	report.ComfortModulePx = math.Round(float64(comfort)/units*100) / 100
	if base > 0 {
		report.Shrink = int(math.Round((1 - float64(best)/float64(base)) * 100))
	}
	report.MinPrintMM = math.Round(float64(best)/300*25.4*10) / 10
	report.ComfortPrintMM = math.Round(float64(comfort)/300*25.4*10) / 10

	// Qualità JPEG minima a una larghezza di riferimento (640 px), così la
	// misura dipende dalla compressione e non dalla dimensione ridotta.
	qualityWidth := comfort
	if qualityWidth < 640 {
		qualityWidth = 640
	}
	if qualityWidth > base {
		qualityWidth = base
	}
	comfortImg := src
	if qualityWidth < base {
		comfortImg = scaleToWidth(src, qualityWidth)
	}
	qualityProbe := func(quality int) bool {
		prof := qualityProfile
		prof.JPEG = quality
		degraded := degradeImage(comfortImg, prof)
		text, attempt, derr := decodeBasic(degraded)
		ok := derr == nil && (payload == "" || text == payload)
		report.JPEGTrials = append(report.JPEGTrials, QualityTrial{Quality: quality, OK: ok, Attempt: attempt})
		return ok
	}
	qLo, qHi, qBest := 10, 95, 0
	for qLo <= qHi {
		mid := (qLo + qHi) / 2
		if qualityProbe(mid) {
			qBest = mid
			qHi = mid - 1
		} else {
			qLo = mid + 1
		}
	}
	report.MinJPEG = qBest

	// Stima prudente della distanza di scansione: un lettore da smartphone
	// risolve comodamente un QR largo circa un decimo della distanza.
	report.MinScanCm = math.Round(report.MinPrintMM/10*10) / 10
	report.ComfortScanCm = math.Round(report.ComfortPrintMM/10*10) / 10

	report.Notes = marginNotes(*report)
	report.Millis = time.Since(start).Milliseconds()
	return report, nil
}

func marginNotes(r MarginReport) []string {
	var out []string
	if r.MinModulePx < 3 {
		out = append(out, fmt.Sprintf("Larghezza minima %d px (%.1f px per modulo): sotto questa soglia i moduli si fondono.", r.MinWidth, r.MinModulePx))
	} else {
		out = append(out, fmt.Sprintf("Larghezza minima %d px (%.1f px per modulo).", r.MinWidth, r.MinModulePx))
	}
	out = append(out, fmt.Sprintf("Per un uso comodo servono almeno %d px, cioè %.1f mm a 300 DPI.", r.ComfortWidth, r.ComfortPrintMM))
	out = append(out, fmt.Sprintf("Distanza di scansione stimata: fino a circa %.0f cm con margine, %.0f cm al limite.", r.ComfortScanCm, r.MinScanCm))
	switch {
	case r.MinJPEG <= 15:
		out = append(out, fmt.Sprintf("La compressione non è un problema: si legge anche a qualità JPEG %d di riferimento.", r.MinJPEG))
	case r.MinJPEG < 55:
		out = append(out, fmt.Sprintf("La compressione è il punto debole: sotto qualità JPEG %d il codice non si legge.", r.MinJPEG))
	default:
		out = append(out, fmt.Sprintf("Resiste bene alla compressione: qualità JPEG minima %d di riferimento.", r.MinJPEG))
	}
	if r.Shrink >= 40 {
		out = append(out, "Ottimo margine: il codice resta leggibile anche molto piccolo.")
	} else if r.Shrink <= 15 {
		out = append(out, "Margine ridotto: evita ridimensionamenti o stampe piccole, oppure semplifica lo stile.")
	}
	return out
}
