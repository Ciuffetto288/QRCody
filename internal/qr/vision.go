package qr

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/liyue201/goqr"
	"github.com/makiuchi-d/gozxing"

	"github.com/Ciuffetto288/QRCody/engine"
	"github.com/makiuchi-d/gozxing/qrcode"
	xdraw "golang.org/x/image/draw"
)

// CameraProfile descrive una condizione di ripresa simulata.
type CameraProfile struct {
	Name        string  `json:"name"`
	Label       string  `json:"label"`
	Blur        float64 `json:"blur"`        // sigma in pixel
	Noise       float64 `json:"noise"`       // ampiezza 0..1
	Exposure    float64 `json:"exposure"`    // 1 = normale
	Perspective float64 `json:"perspective"` // 0..0.2
	Rotate      float64 `json:"rotate"`      // gradi
	JPEG        int     `json:"jpeg"`        // qualità 0..100, 0 = nessuna
	MaxWidth    int     `json:"maxWidth"`    // larghezza di arrivo, 0 = originale
	Glare       float64 `json:"glare"`       // riflesso 0..1
	Cast        float64 `json:"cast"`        // bilanciamento: negativo freddo, positivo caldo
	Vignette    float64 `json:"vignette"`    // caduta di luce ai bordi 0..1
	Moire       float64 `json:"moire"`       // interferenza da schermo 0..1
	Motion      float64 `json:"motion"`      // scia di movimento in pixel
	MotionAngle float64 `json:"motionAngle"` // direzione della scia in gradi
	Barrel      float64 `json:"barrel"`      // distorsione ottica 0..1
	Curve       float64 `json:"curve"`       // superficie curva (bottiglia/tazza) 0..1
	Ink         float64 `json:"ink"`         // sanguinamento inchiostro 0..1
	Paper       float64 `json:"paper"`       // grana e fibre della carta 0..1
	Damage      float64 `json:"damage"`      // graffi e usura 0..1
	Flash       float64 `json:"flash"`       // flash diretto 0..1
	Rolling     float64 `json:"rolling"`     // rolling shutter 0..1
	Banding     float64 `json:"banding"`     // bande da schermo 0..1
	Occlude     float64 `json:"occlude"`     // ostruzione parziale 0..1
	Fold        float64 `json:"fold"`        // piega della carta 0..1
	Weight      float64 `json:"weight"`
	Essential   bool    `json:"essential"`
	Category    string  `json:"category"`
	Difficulty  int     `json:"difficulty"`
}

// ScanPass è l'esito della lettura per un profilo.
type ScanPass struct {
	Profile    string `json:"profile"`
	Label      string `json:"label"`
	OK         bool   `json:"ok"`
	Text       string `json:"text"`
	Attempt    string `json:"attempt"`
	Millis     int64  `json:"millis"`
	Error      string `json:"error,omitempty"`
	Mismatch   bool   `json:"mismatch,omitempty"`
	Category   string `json:"category"`
	Essential  bool   `json:"essential"`
	Difficulty int    `json:"difficulty"`
}

// ScanReport è il risultato completo della verifica da fotocamera.
type ScanReport struct {
	OK              bool           `json:"ok"`
	Score           int            `json:"score"`
	Grade           string         `json:"grade"`
	Text            string         `json:"text"`
	Expected        string         `json:"expected"`
	ECC             string         `json:"ecc,omitempty"`
	Passes          []ScanPass     `json:"passes"`
	Warnings        []string       `json:"warnings"`
	Categories      map[string]int `json:"categories"`
	EssentialFailed []string       `json:"essentialFailed,omitempty"`
	WorstScore      int            `json:"worstScore"`
	WorstCategory   string         `json:"worstCategory,omitempty"`
	Confidence      int            `json:"confidence"`
	Level           string         `json:"level,omitempty"`
	Diagnosis       string         `json:"diagnosis,omitempty"`
	Readable        int            `json:"readable"`
	Size            int            `json:"size"`
	Modules         int            `json:"modules"`
	Millis          int64          `json:"millis"`
}

// CameraProfiles restituisce l'elenco deterministico dei profili usati.
func CameraProfiles() []CameraProfile {
	out := make([]CameraProfile, len(cameraProfiles))
	copy(out, cameraProfiles)
	return out
}

var cameraProfiles = []CameraProfile{
	{Name: "clean", Label: "Nitido", Exposure: 1, Weight: 1.2, Essential: true, Category: "print", Difficulty: 1},
	{Name: "phone", Label: "Smartphone", Blur: 1, Noise: 0.02, Exposure: 1, Rotate: 1.2, JPEG: 82, MaxWidth: 720, Glare: 0.08, Weight: 1.1, Essential: true, Category: "camera", Difficulty: 2},
	{Name: "print", Label: "Stampa", Blur: 0.6, Noise: 0.02, Exposure: 1, JPEG: 88, MaxWidth: 900, Weight: 1, Essential: true, Category: "print", Difficulty: 1},
	{Name: "tilt", Label: "Inclinato", Blur: 0.8, Noise: 0.025, Exposure: 1, Perspective: 0.12, Rotate: -3, JPEG: 80, MaxWidth: 680, Glare: 0.12, Weight: 0.9, Category: "position", Difficulty: 3},
	{Name: "lowlight", Label: "Poca luce", Blur: 1.4, Noise: 0.075, Exposure: 0.62, Rotate: 0.8, JPEG: 62, MaxWidth: 640, Glare: 0.15, Weight: 1, Category: "environment", Difficulty: 4},
	{Name: "motion", Label: "Movimento", Blur: 2.5, Noise: 0.025, Exposure: 1, JPEG: 72, MaxWidth: 620, Weight: 0.9, Category: "camera", Difficulty: 4},
	{Name: "far", Label: "Distanza", Blur: 0.9, Noise: 0.025, Exposure: 1, JPEG: 70, MaxWidth: 280, Glare: 0.2, Weight: 1, Essential: true, Category: "position", Difficulty: 4},
	{Name: "compressed", Label: "Compresso", Blur: 0.5, Noise: 0.02, Exposure: 1, JPEG: 28, MaxWidth: 520, Weight: 0.8, Category: "print", Difficulty: 3},
	{Name: "glare", Label: "Riflesso", Blur: 0.6, Noise: 0.02, Exposure: 1, JPEG: 86, MaxWidth: 700, Glare: 0.45, Weight: 0.8, Category: "environment", Difficulty: 3},
	{Name: "screen", Label: "Schermo", Blur: 0.7, Noise: 0.015, Exposure: 1, JPEG: 86, MaxWidth: 760, Glare: 0.2, Moire: 0.24, Cast: 0.08, Weight: 0.9, Category: "display", Difficulty: 3},
	{Name: "warm", Label: "Luce calda", Blur: 0.8, Noise: 0.035, Exposure: 0.9, JPEG: 78, MaxWidth: 700, Cast: 0.45, Vignette: 0.12, Weight: 0.8, Category: "environment", Difficulty: 3},
	{Name: "vignette", Label: "Vignettatura", Blur: 0.7, Noise: 0.03, Exposure: 1, JPEG: 78, MaxWidth: 680, Vignette: 0.5, Weight: 0.8, Category: "environment", Difficulty: 3},
	{Name: "skewed", Label: "Prospettiva", Blur: 0.9, Noise: 0.03, Exposure: 1, Perspective: 0.2, Rotate: 7, JPEG: 76, MaxWidth: 660, Barrel: 0.03, Weight: 0.8, Category: "position", Difficulty: 5},
	{Name: "smudge", Label: "Lente sporca", Blur: 1.2, Noise: 0.05, Exposure: 1, JPEG: 70, MaxWidth: 620, Motion: 2.4, MotionAngle: 22, Vignette: 0.2, Weight: 0.7, Category: "camera", Difficulty: 4},
	{Name: "curved", Label: "Superficie curva", Blur: 0.9, Noise: 0.03, Exposure: 0.96, JPEG: 78, MaxWidth: 700, Glare: 0.18, Curve: 0.12, Weight: 0.7, Category: "position", Difficulty: 5},
	{Name: "printdefect", Label: "Difetto di stampa", Blur: 0.7, Noise: 0.03, Exposure: 1, JPEG: 76, MaxWidth: 760, Ink: 0.6, Paper: 0.55, Weight: 0.7, Category: "print", Difficulty: 4},
	{Name: "worn", Label: "Usura e pieghe", Blur: 0.8, Noise: 0.04, Exposure: 1, JPEG: 62, MaxWidth: 680, Ink: 0.25, Damage: 0.5, Fold: 0.55, Weight: 0.6, Category: "print", Difficulty: 5},
	{Name: "screenshot", Label: "Screenshot", Blur: 0.4, Noise: 0.01, Exposure: 1, JPEG: 92, MaxWidth: 900, Moire: 0.18, Banding: 0.4, Cast: -0.05, Weight: 0.6, Category: "display", Difficulty: 3},
	{Name: "flash", Label: "Flash diretto", Blur: 0.7, Noise: 0.02, Exposure: 1.06, JPEG: 82, MaxWidth: 720, Flash: 0.6, Glare: 0.25, Weight: 0.6, Category: "environment", Difficulty: 4},
	{Name: "rolling", Label: "Rolling shutter", Blur: 1.1, Noise: 0.03, Exposure: 1, JPEG: 74, MaxWidth: 680, Rolling: 0.55, Motion: 1.1, MotionAngle: 8, Weight: 0.6, Category: "camera", Difficulty: 4},
	{Name: "occlusion", Label: "Ostruzione", Blur: 0.8, Noise: 0.03, Exposure: 1, JPEG: 78, MaxWidth: 700, Occlude: 0.18, Weight: 0.6, Category: "environment", Difficulty: 5},
}

// CameraCheck renderizza il QR con il motore reale e lo sottopone ai profili
// fotocamera. La dimensione viene alzata automaticamente per i codici densi.
func CameraCheck(payload string, style Style, px int) (*ScanReport, error) {
	return CameraCheckLevel(payload, style, px, "normal")
}

// CameraCheckLevel applica la verifica con una severità configurabile:
// relaxed, normal oppure strict.
func CameraCheckLevel(payload string, style Style, px int, level string) (*ScanReport, error) {
	st := style
	st.Normalize()
	m, err := Encode(payload, st.ECC)
	if err != nil {
		return nil, err
	}
	need := (m.Size + 2*st.QuietZone) * 8
	if px < need {
		px = need
	}
	if px < 320 {
		px = 320
	}
	if px > 2000 {
		px = 2000
	}
	start := time.Now()
	_, data, err := RenderPNG(payload, st, px)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("immagine non valida: %w", err)
	}
	report := ScanImageLevel(img, payload, level)
	report.Modules = m.Size
	report.ECC = m.Level
	report.Millis = time.Since(start).Milliseconds()
	return report, nil
}

// ScanPNG verifica un PNG già renderizzato.
func ScanPNG(data []byte, expected string) (*ScanReport, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("immagine non valida: %w", err)
	}
	return ScanImage(img, expected), nil
}

// ScanImage applica tutti i profili fotocamera a un'immagine.
func ScanImage(img image.Image, expected string) *ScanReport {
	return ScanImageLevel(img, expected, "normal")
}

// ScanImageLevel verifica un'immagine con la severità richiesta.
func ScanImageLevel(img image.Image, expected, level string) *ScanReport {
	level = normalizeLevel(level)
	src := flattenWhite(img)
	b := src.Bounds()
	report := &ScanReport{
		Expected: expected,
		Size:     b.Dx(),
	}
	type result struct {
		pass ScanPass
	}
	results := make([]result, len(cameraProfiles))

	// I profili sono indipendenti: li eseguiamo in parallelo mantenendo
	// l'ordine dei risultati.
	var wg sync.WaitGroup
	for i, prof := range cameraProfiles {
		wg.Add(1)
		go func(i int, prof CameraProfile) {
			defer wg.Done()
			started := time.Now()
			degraded := degradeImage(src, prof)
			text, attempt, err := decodeRobust(degraded)
			pass := ScanPass{
				Profile:    prof.Name,
				Label:      prof.Label,
				Attempt:    attempt,
				Millis:     time.Since(started).Milliseconds(),
				Text:       text,
				Category:   prof.Category,
				Essential:  prof.Essential,
				Difficulty: prof.Difficulty,
			}
			if err != nil {
				pass.Error = err.Error()
			} else if expected != "" && text != expected {
				pass.Mismatch = true
				pass.Error = "contenuto letto diverso da quello atteso"
			} else {
				pass.OK = true
			}
			results[i] = result{pass: pass}
		}(i, prof)
	}
	wg.Wait()

	weighted := 0.0
	total := 0.0
	essentialFail := false
	failed := make([]string, 0, len(cameraProfiles))
	categoryWeighted := make(map[string]float64)
	categoryTotal := make(map[string]float64)
	for i, prof := range cameraProfiles {
		pass := results[i].pass
		report.Passes = append(report.Passes, pass)
		if report.Text == "" && pass.Text != "" {
			report.Text = pass.Text
		}
		total += prof.Weight
		categoryTotal[prof.Category] += prof.Weight
		if pass.OK {
			weighted += prof.Weight
			report.Readable++
			categoryWeighted[prof.Category] += prof.Weight
		} else {
			failed = append(failed, prof.Label)
			if prof.Essential {
				essentialFail = true
				report.EssentialFailed = append(report.EssentialFailed, prof.Label)
			}
		}
	}
	if total > 0 {
		report.Score = int(math.Round(weighted / total * 100))
	}
	report.Categories = make(map[string]int, len(categoryTotal))
	for cat, tot := range categoryTotal {
		if tot <= 0 {
			continue
		}
		report.Categories[cat] = int(math.Round(categoryWeighted[cat] / tot * 100))
	}
	report.Grade = scoreGrade(report.Score)
	report.Level = level
	report.WorstScore = 100
	for cat, pct := range report.Categories {
		if pct < report.WorstScore {
			report.WorstScore = pct
			report.WorstCategory = cat
		}
	}
	if len(cameraProfiles) > 0 {
		report.Confidence = int(math.Round(float64(report.Readable) / float64(len(cameraProfiles)) * 100))
	}
	threshold := 65
	switch level {
	case "relaxed":
		threshold = 55
	case "strict":
		threshold = 78
	}
	report.OK = !essentialFail && report.Score >= threshold
	if level == "strict" && (report.WorstScore < 60 || report.Confidence < 85) {
		report.OK = false
	}

	report.Warnings = scanWarnings(report, failed, essentialFail)
	report.Diagnosis = scanDiagnosis(report, failed, essentialFail)
	return report
}

func normalizeLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "relaxed", "permissivo":
		return "relaxed"
	case "strict", "rigido":
		return "strict"
	default:
		return "normal"
	}
}

// scanDiagnosis spiega in italiano la causa più probabile del fallimento.
func scanDiagnosis(report *ScanReport, failed []string, essentialFail bool) string {
	if report.OK {
		return "Nessun problema rilevato: il codice supera tutte le condizioni essenziali."
	}
	has := func(name string) bool {
		for _, p := range report.Passes {
			if p.Profile == name && !p.OK {
				return true
			}
		}
		return false
	}
	switch {
	case has("far"):
		return "I moduli sono troppo piccoli o il codice è inquadrato da troppo lontano: aumenta la dimensione di stampa o riduci la densità."
	case has("lowlight") || has("flash"):
		return "Illuminazione insufficiente o troppo contrastata: serve più luce diffusa e meno riflessi diretti."
	case has("motion") || has("rolling") || has("smudge"):
		return "Movimento o sfocatura: tieni il telefono fermo e pulisci la lente."
	case has("glare") || has("curved") || has("occlusion"):
		return "Riflessi, superficie curva o ostruzione coprono parte del codice: cambia angolazione o usa una superficie piana."
	case has("curved") || has("occlusion"):
		return "La superficie non è piana o parte del codice è coperta: prova da un'altra angolazione."
	case has("printdefect") || has("worn") || has("compressed"):
		return "La stampa è degradata o compressa: aumenta qualità, contrasto e dimensione dei moduli."
	case has("screenshot") || has("screen"):
		return "Il codice è visualizzato su uno schermo: riduci moiré e bande aumentando luminosità e dimensione."
	case essentialFail:
		return "Una condizione essenziale non è superata: semplifica texture, effetti e personalizzazioni."
	default:
		return "Il margine di sicurezza è ridotto: semplifica lo stile e riverifica prima di stampare."
	}
}

// scoreGrade converte il punteggio in una lettera leggibile.
// ScoreGrade converte un punteggio 0..100 nel grado A+..F.
func ScoreGrade(score int) string { return scoreGrade(score) }

func scoreGrade(score int) string {
	switch {
	case score >= 95:
		return "A+"
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	}
	return "F"
}

func scanWarnings(report *ScanReport, failed []string, essentialFail bool) []string {
	var out []string
	if expected := report.Expected; expected != "" {
		for _, p := range report.Passes {
			if p.Text != "" && p.Text != expected {
				out = append(out, fmt.Sprintf("Il profilo %q ha letto un contenuto diverso: controllo del payload necessario", p.Label))
			}
		}
	}
	if essentialFail {
		out = append(out, "Il codice non supera una condizione essenziale: semplifica texture, effetti o riduci la personalizzazione")
	}
	if len(report.EssentialFailed) > 0 {
		out = append(out, "Profili essenziali non superati: "+strings.Join(report.EssentialFailed, ", "))
	}
	if len(failed) > 0 {
		out = append(out, "Profili non superati: "+strings.Join(failed, ", "))
	}
	for _, p := range report.Passes {
		if p.OK {
			continue
		}
		switch p.Profile {
		case "lowlight":
			out = append(out, "Poca luce: aumenta il contrasto tra moduli e sfondo")
		case "far":
			out = append(out, "Distanza: il codice è troppo piccolo o i moduli troppo sottili")
		case "compressed":
			out = append(out, "Compressione: evita texture fotografiche e micro-dettagli")
		case "motion", "smudge":
			out = append(out, "Movimento: bordi morbidi, servono forme più piene e contrastate")
		case "tilt", "skewed":
			out = append(out, "Inclinazione: mantieni proporzioni regolari e pattern di allineamento liberi")
		case "glare":
			out = append(out, "Riflesso: aumenta il contrasto ed evita colori chiari sui moduli")
		case "screen":
			out = append(out, "Schermo: riduci i micro-dettagli e aumenta il contrasto per il moiré")
		case "warm", "vignette":
			out = append(out, "Luce non uniforme: usa colori più saturi e un bordo di silenzio ampio")
		}
	}
	if report.Score < 75 && !essentialFail {
		out = append(out, "Valuta la correzione errori H e almeno 4 moduli di zona di silenzio")
	}
	if report.Score < 50 && !essentialFail {
		out = append(out, "Punteggio basso: il codice è a rischio con fotocamere reali")
	}
	return dedupeStrings(out)
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := in[:0]
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// decodeBasic prova i binarizzatori principali senza pre-elaborazioni
// costose. È il nucleo usato sia dalla verifica sia dalla stima dei margini.
func decodeBasic(img image.Image) (string, string, error) {
	base, ok := img.(*image.NRGBA)
	if !ok {
		base = flattenWhite(img)
	}
	src := gozxing.NewLuminanceSourceFromImage(base)
	inv := gozxing.NewInvertedLuminanceSource(src)
	hints := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER: true,
	}
	reader := qrcode.NewQRCodeReader()
	attempts := []struct {
		name   string
		source gozxing.LuminanceSource
		bin    func(gozxing.LuminanceSource) gozxing.Binarizer
	}{
		{"ibrida", src, gozxing.NewHybridBinarizer},
		{"globale", src, gozxing.NewGlobalHistgramBinarizer},
		{"otsu", src, newOtsuBinarizer},
		{"sauvola", src, newSauvolaBinarizer},
		{"wolf", src, newWolfBinarizer},
		{"invertita", inv, gozxing.NewHybridBinarizer},
	}
	var errs []string
	for _, a := range attempts {
		bmp, err := gozxing.NewBinaryBitmap(a.bin(a.source))
		if err != nil {
			errs = append(errs, a.name+": "+err.Error())
			continue
		}
		res, err := reader.Decode(bmp, hints)
		if err == nil {
			return res.GetText(), a.name, nil
		}
		errs = append(errs, a.name+": "+err.Error())
	}

	// Secondo motore indipendente (goqr): decodifica con un algoritmo
	// diverso e copre casi in cui i binarizzatori di gozxing falliscono.
	if text, err := decodeGoQR(base); err == nil {
		return text, "goqr", nil
	} else {
		errs = append(errs, "goqr: "+err.Error())
	}
	return "", "nessuno", fmt.Errorf("%s", strings.Join(errs, "; "))
}

// decodeGoQR usa un secondo decoder puro Go. Il recover evita che un'immagine
// anomala possa interrompere la verifica.
func decodeGoQR(img image.Image) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("decoder goqr: %v", r)
		}
	}()
	codes, err := goqr.Recognize(img)
	if err != nil {
		return "", err
	}
	for _, code := range codes {
		if len(code.Payload) > 0 {
			return string(code.Payload), nil
		}
	}
	return "", fmt.Errorf("nessun payload")
}

// decodeRobust prova più binarizzatori, pre-elaborazioni e l'immagine
// invertita. Le strategie costose vengono eseguite solo se le prime falliscono,
// così il caso pulito resta veloce.
func decodeRobust(img image.Image) (string, string, error) {
	base, ok := img.(*image.NRGBA)
	if !ok {
		base = flattenWhite(img)
	}
	if text, attempt, err := decodeBasic(base); err == nil {
		return text, attempt, nil
	}

	// Fallback: contrasto adattivo, nitidezza e ingrandimento per i codici
	// piccoli o sfocati. Ogni passaggio è deterministico.
	secondary := []struct {
		name string
		img  *image.NRGBA
	}{
		{"contrasto", enhanceContrast(base)},
		{"nitidezza", sharpenImage(base, 0.55)},
	}
	if base.Bounds().Dx() < 900 {
		secondary = append(secondary, struct {
			name string
			img  *image.NRGBA
		}{"ingrandita", upscaleImage(base, 2)})
	}
	if base.Bounds().Dx() < 560 {
		secondary = append(secondary, struct {
			name string
			img  *image.NRGBA
		}{"ingrandita3", upscaleImage(base, 3)})
	}
	var errs []string
	for _, pass := range secondary {
		source := gozxing.NewLuminanceSourceFromImage(pass.img)
		for _, a := range []struct {
			name   string
			source gozxing.LuminanceSource
			bin    func(gozxing.LuminanceSource) gozxing.Binarizer
		}{
			{pass.name + "+ibrida", source, gozxing.NewHybridBinarizer},
			{pass.name + "+otsu", source, newOtsuBinarizer},
			{pass.name + "+sauvola", source, newSauvolaBinarizer},
			{pass.name + "+niblack", source, newNiblackBinarizer},
		} {
			bmp, err := gozxing.NewBinaryBitmap(a.bin(a.source))
			if err != nil {
				errs = append(errs, a.name+": "+err.Error())
				continue
			}
			res, err := qrcode.NewQRCodeReader().Decode(bmp, map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true})
			if err == nil {
				return res.GetText(), a.name, nil
			}
			errs = append(errs, a.name+": "+err.Error())
		}
	}
	return "", "nessuno", fmt.Errorf("%s", strings.Join(errs, "; "))
}

// otsuBinarizer è un binarizzatore globale con soglia di Otsu. Aiuta i codici
// con illuminazione non uniforme o con un fondo che il binarizzatore ibrido
// interpreta male.
type otsuBinarizer struct {
	source gozxing.LuminanceSource
	matrix *gozxing.BitMatrix
}

func newOtsuBinarizer(source gozxing.LuminanceSource) gozxing.Binarizer {
	return &otsuBinarizer{source: source}
}

func (b *otsuBinarizer) GetLuminanceSource() gozxing.LuminanceSource { return b.source }
func (b *otsuBinarizer) GetWidth() int                               { return b.source.GetWidth() }
func (b *otsuBinarizer) GetHeight() int                              { return b.source.GetHeight() }

func (b *otsuBinarizer) CreateBinarizer(source gozxing.LuminanceSource) gozxing.Binarizer {
	return newOtsuBinarizer(source)
}

func (b *otsuBinarizer) GetBlackRow(y int, row *gozxing.BitArray) (*gozxing.BitArray, error) {
	matrix, err := b.GetBlackMatrix()
	if err != nil {
		return nil, err
	}
	if y < 0 || y >= matrix.GetHeight() {
		return nil, fmt.Errorf("riga %d fuori intervallo", y)
	}
	return matrix.GetRow(y, row), nil
}

func (b *otsuBinarizer) GetBlackMatrix() (*gozxing.BitMatrix, error) {
	if b.matrix != nil {
		return b.matrix, nil
	}
	w, h := b.source.GetWidth(), b.source.GetHeight()
	lum := b.source.GetMatrix()
	if w <= 0 || h <= 0 || len(lum) < w*h {
		return nil, fmt.Errorf("sorgente non valida")
	}
	var hist [256]int
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			hist[lum[row+x]]++
		}
	}
	total := w * h
	sum := 0.0
	for i := 0; i < 256; i++ {
		sum += float64(i) * float64(hist[i])
	}
	sumB, wB := 0.0, 0
	maxVar, threshold := 0.0, 128
	for t := 0; t < 256; t++ {
		wB += hist[t]
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}
		sumB += float64(t) * float64(hist[t])
		mB := sumB / float64(wB)
		mF := (sum - sumB) / float64(wF)
		d := mB - mF
		variance := float64(wB) * float64(wF) * d * d
		if variance > maxVar {
			maxVar = variance
			threshold = t
		}
	}
	matrix, err := gozxing.NewBitMatrix(w, h)
	if err != nil {
		return nil, err
	}
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			if int(lum[row+x]) <= threshold {
				matrix.Set(x, y)
			}
		}
	}
	b.matrix = matrix
	return matrix, nil
}

// enhanceContrast stira l'istogramma tra il 2° e il 98° percentile.
func enhanceContrast(src *image.NRGBA) *image.NRGBA {
	var hist [256]int
	for i := 0; i < len(src.Pix); i += 4 {
		lum := (299*int(src.Pix[i]) + 587*int(src.Pix[i+1]) + 114*int(src.Pix[i+2])) / 1000
		hist[lum]++
	}
	total := src.Bounds().Dx() * src.Bounds().Dy()
	loCut, hiCut := total/50, total-total/50
	lo, hi := 0, 255
	acc := 0
	for i := 0; i < 256; i++ {
		acc += hist[i]
		if acc >= loCut {
			lo = i
			break
		}
	}
	acc = 0
	for i := 255; i >= 0; i-- {
		acc += hist[i]
		if acc >= hiCut {
			hi = i
			break
		}
	}
	if hi-lo < 8 {
		return src
	}
	var lut [256]uint8
	for i := 0; i < 256; i++ {
		v := float64(i-lo) / float64(hi-lo) * 255
		lut[i] = uint8(clamp(v, 0, 255) + 0.5)
	}
	out := image.NewNRGBA(src.Bounds())
	for i := 0; i < len(src.Pix); i += 4 {
		out.Pix[i] = lut[src.Pix[i]]
		out.Pix[i+1] = lut[src.Pix[i+1]]
		out.Pix[i+2] = lut[src.Pix[i+2]]
		out.Pix[i+3] = src.Pix[i+3]
	}
	return out
}

// sharpenImage applica una maschera di contrasto leggera.
func sharpenImage(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	at := func(x, y, c int) float64 {
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if x >= w {
			x = w - 1
		}
		if y >= h {
			y = h - 1
		}
		return float64(src.Pix[(y*w+x)*4+c])
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			for c := 0; c < 3; c++ {
				v := at(x, y, c)*(1+4*amount) -
					amount*(at(x-1, y, c)+at(x+1, y, c)+at(x, y-1, c)+at(x, y+1, c))
				out.Pix[i+c] = uint8(clamp(v, 0, 255) + 0.5)
			}
		}
	}
	return out
}

func upscaleImage(src *image.NRGBA, factor int) *image.NRGBA {
	if factor < 2 {
		return src
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx()*factor, b.Dy()*factor))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	return dst
}

// ---------- Degradazioni deterministiche ----------

func degradeImage(src *image.NRGBA, p CameraProfile) *image.NRGBA {
	img := src
	if p.MaxWidth > 0 && img.Bounds().Dx() > p.MaxWidth {
		img = scaleToWidth(img, p.MaxWidth)
	}
	if p.Barrel > 0 {
		img = applyBarrel(img, p.Barrel)
	}
	if p.Curve > 0 {
		img = applyCurve(img, p.Curve)
	}
	if p.Perspective > 0 {
		img = warpPerspective(img, p.Perspective)
	}
	if p.Rotate != 0 {
		img = rotateImage(img, p.Rotate)
	}
	if p.Rolling > 0 {
		img = applyRolling(img, p.Rolling)
	}
	if p.Ink > 0 {
		img = applyInk(img, p.Ink)
	}
	if p.Paper > 0 {
		img = applyPaper(img, p.Paper)
	}
	if p.Fold > 0 {
		img = applyFold(img, p.Fold)
	}
	if p.Damage > 0 {
		img = applyDamage(img, p.Damage)
	}
	if p.Motion > 0 {
		img = motionBlurImage(img, p.Motion, p.MotionAngle)
	}
	if p.Blur > 0 {
		img = blurImage(img, p.Blur)
	}
	if p.Exposure > 0 && p.Exposure != 1 {
		img = applyExposure(img, p.Exposure)
	}
	if p.Cast != 0 {
		img = applyColorCast(img, p.Cast)
	}
	if p.Vignette > 0 {
		img = applyVignette(img, p.Vignette)
	}
	if p.Moire > 0 {
		img = applyMoire(img, p.Moire)
	}
	if p.Banding > 0 {
		img = applyBanding(img, p.Banding)
	}
	if p.Flash > 0 {
		img = applyFlash(img, p.Flash)
	}
	if p.Noise > 0 {
		img = addNoise(img, p.Noise)
	}
	if p.Glare > 0 {
		img = applyGlare(img, p.Glare)
	}
	if p.Occlude > 0 {
		img = applyOcclusion(img, p.Occlude)
	}
	if p.JPEG > 0 {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: p.JPEG}); err == nil {
			if decoded, _, err := image.Decode(&buf); err == nil {
				img = flattenWhite(decoded)
			}
		}
	}
	return img
}

func flattenWhite(img image.Image) *image.NRGBA {
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, g, bl, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			af := float64(a) / 65535
			// RGBA() restituisce valori premoltiplicati: il colore va
			// composto su bianco per simulare la carta.
			vr := float64(r) / 65535 * 255
			vg := float64(g) / 65535 * 255
			vb := float64(bl) / 65535 * 255
			i := dst.PixOffset(x, y)
			dst.Pix[i] = uint8(clamp(vr+255*(1-af), 0, 255) + 0.5)
			dst.Pix[i+1] = uint8(clamp(vg+255*(1-af), 0, 255) + 0.5)
			dst.Pix[i+2] = uint8(clamp(vb+255*(1-af), 0, 255) + 0.5)
			dst.Pix[i+3] = 255
		}
	}
	return dst
}

func scaleToWidth(src *image.NRGBA, width int) *image.NRGBA {
	b := src.Bounds()
	if width < 1 {
		width = 1
	}
	height := int(math.Round(float64(b.Dy()) * float64(width) / float64(b.Dx())))
	if height < 1 {
		height = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, width, height))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	return dst
}

func blurImage(src *image.NRGBA, sigma float64) *image.NRGBA {
	r := int(math.Round(sigma * 1.6))
	if r < 1 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	a := make([]uint8, len(src.Pix))
	copy(a, src.Pix)
	b := make([]uint8, len(src.Pix))
	for pass := 0; pass < 3; pass++ {
		boxBlurBytesH(a, b, w, h, r)
		boxBlurBytesV(b, a, w, h, r)
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	copy(out.Pix, a)
	return out
}

func boxBlurBytesH(src, dst []uint8, w, h, r int) {
	win := 2*r + 1
	for y := 0; y < h; y++ {
		row := y * w * 4
		for c := 0; c < 4; c++ {
			sum := 0
			for x := 0; x <= r && x < w; x++ {
				sum += int(src[row+x*4+c])
			}
			for x := 0; x < w; x++ {
				dst[row+x*4+c] = uint8(sum / win)
				if x-r >= 0 {
					sum -= int(src[row+(x-r)*4+c])
				}
				if x+r+1 < w {
					sum += int(src[row+(x+r+1)*4+c])
				}
			}
		}
	}
}

func boxBlurBytesV(src, dst []uint8, w, h, r int) {
	win := 2*r + 1
	for x := 0; x < w; x++ {
		for c := 0; c < 4; c++ {
			sum := 0
			for y := 0; y <= r && y < h; y++ {
				sum += int(src[(y*w+x)*4+c])
			}
			for y := 0; y < h; y++ {
				dst[(y*w+x)*4+c] = uint8(sum / win)
				if y-r >= 0 {
					sum -= int(src[((y-r)*w+x)*4+c])
				}
				if y+r+1 < h {
					sum += int(src[((y+r+1)*w+x)*4+c])
				}
			}
		}
	}
}

func applyExposure(src *image.NRGBA, exposure float64) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	lift := (1 - exposure) * 22
	for i := 0; i < len(src.Pix); i += 4 {
		for c := 0; c < 3; c++ {
			v := float64(src.Pix[i+c])*exposure + lift
			out.Pix[i+c] = uint8(clamp(v, 0, 255) + 0.5)
		}
		out.Pix[i+3] = src.Pix[i+3]
	}
	return out
}

// applyColorCast simula un bilanciamento del bianco imperfetto.
func applyColorCast(src *image.NRGBA, amount float64) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	for i := 0; i < len(out.Pix); i += 4 {
		r := float64(out.Pix[i]) + amount*28
		g := float64(out.Pix[i+1]) + amount*8
		b := float64(out.Pix[i+2]) - amount*30
		out.Pix[i] = uint8(clamp(r, 0, 255) + 0.5)
		out.Pix[i+1] = uint8(clamp(g, 0, 255) + 0.5)
		out.Pix[i+2] = uint8(clamp(b, 0, 255) + 0.5)
	}
	return out
}

// applyVignette scurisce i bordi come un obiettivo reale.
func applyVignette(src *image.NRGBA, amount float64) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	cx, cy := float64(w)/2, float64(h)/2
	maxR := math.Hypot(cx, cy)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / maxR
			t := clamp((r-0.35)/0.65, 0, 1)
			f := 1 - amount*t*t
			i := src.PixOffset(x, y)
			out.Pix[i] = uint8(clamp(float64(src.Pix[i])*f, 0, 255) + 0.5)
			out.Pix[i+1] = uint8(clamp(float64(src.Pix[i+1])*f, 0, 255) + 0.5)
			out.Pix[i+2] = uint8(clamp(float64(src.Pix[i+2])*f, 0, 255) + 0.5)
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyMoire aggiunge l'interferenza tipica di uno schermo fotografato.
func applyMoire(src *image.NRGBA, amount float64) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fx := math.Sin(float64(x)*0.94+float64(y)*0.17) * 0.5
			fy := math.Sin(float64(y)*0.81-float64(x)*0.11) * 0.5
			mod := (fx + fy) * amount * 26
			i := src.PixOffset(x, y)
			out.Pix[i] = uint8(clamp(float64(src.Pix[i])+mod, 0, 255) + 0.5)
			out.Pix[i+1] = uint8(clamp(float64(src.Pix[i+1])+mod, 0, 255) + 0.5)
			out.Pix[i+2] = uint8(clamp(float64(src.Pix[i+2])+mod, 0, 255) + 0.5)
			out.Pix[i+3] = 255
		}
	}
	return out
}

// motionBlurImage applica una scia direzionale, distinta dalla sfocatura isotropa.
func motionBlurImage(src *image.NRGBA, length, angle float64) *image.NRGBA {
	if length <= 0.2 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	rad := angle * math.Pi / 180
	dx, dy := math.Cos(rad), math.Sin(rad)
	steps := int(math.Max(2, math.Round(length*2)))
	half := (length - 1) / 2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sr, sg, sb float64
			valid := 0
			for s := 0; s < steps; s++ {
				t := -half + length*float64(s)/float64(steps-1)
				sx := float64(x) + 0.5 + dx*t
				sy := float64(y) + 0.5 + dy*t
				if sx < 0 || sy < 0 || sx >= float64(w) || sy >= float64(h) {
					sr += 255
					sg += 255
					sb += 255
					valid++
					continue
				}
				r, g, b := bilinear(src, sx, sy)
				sr += float64(r)
				sg += float64(g)
				sb += float64(b)
				valid++
			}
			i := out.PixOffset(x, y)
			if valid > 0 {
				out.Pix[i] = uint8(clamp(sr/float64(valid), 0, 255) + 0.5)
				out.Pix[i+1] = uint8(clamp(sg/float64(valid), 0, 255) + 0.5)
				out.Pix[i+2] = uint8(clamp(sb/float64(valid), 0, 255) + 0.5)
			}
			out.Pix[i+3] = 255
		}
	}
	return out
}

// applyBarrel simula la distorsione radiale di un obiettivo.
func applyBarrel(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)/2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5 - cx) / cx
			v := (float64(y) + 0.5 - cy) / cy
			r2 := u*u + v*v
			f := 1 + amount*r2
			sx := cx + u*f*cx
			sy := cy + v*f*cy
			r, g, b := bilinear(src, sx, sy)
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = r, g, b, 255
		}
	}
	return out
}

// applyGlare aggiunge un riflesso morbido che schiarisce una zona
// dell'immagine, simulando una luce o uno schermo.
func applyGlare(src *image.NRGBA, amount float64) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	cx, cy := 0.18, 0.22
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x)+0.5)/float64(w) - cx
			dy := (float64(y)+0.5)/float64(h) - cy
			d := math.Hypot(dx, dy*0.85)
			spot := math.Max(0, 1-d/0.85)
			spot *= spot
			add := spot * amount * 210
			i := src.PixOffset(x, y)
			out.Pix[i] = uint8(clamp(float64(src.Pix[i])+add, 0, 255) + 0.5)
			out.Pix[i+1] = uint8(clamp(float64(src.Pix[i+1])+add, 0, 255) + 0.5)
			out.Pix[i+2] = uint8(clamp(float64(src.Pix[i+2])+add, 0, 255) + 0.5)
			out.Pix[i+3] = 255
		}
	}
	return out
}

func addNoise(src *image.NRGBA, amount float64) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	w := src.Bounds().Dx()
	amp := amount * 255
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < w; x++ {
			i := src.PixOffset(x, y)
			// Rumore di luminanza con lieve componente cromatica.
			n := (engine.HashUnit(int64(x), int64(y), 73) - 0.5) * 2 * amp
			nr := n + (engine.HashUnit(int64(x), int64(y), 91)-0.5)*amp*0.25
			nb := n + (engine.HashUnit(int64(x), int64(y), 113)-0.5)*amp*0.25
			out.Pix[i] = uint8(clamp(float64(src.Pix[i])+nr, 0, 255) + 0.5)
			out.Pix[i+1] = uint8(clamp(float64(src.Pix[i+1])+n, 0, 255) + 0.5)
			out.Pix[i+2] = uint8(clamp(float64(src.Pix[i+2])+nb, 0, 255) + 0.5)
			out.Pix[i+3] = 255
		}
	}
	return out
}

func rotateImage(src *image.NRGBA, degrees float64) *image.NRGBA {
	if degrees == 0 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)/2
	rad := degrees * math.Pi / 180
	cosA, sinA := math.Cos(rad), math.Sin(rad)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			sx := cx + dx*cosA - dy*sinA
			sy := cy + dx*sinA + dy*cosA
			r, g, b := bilinear(src, sx, sy)
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = r, g, b, 255
		}
	}
	return out
}

func warpPerspective(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w < 2 || h < 2 || amount <= 0 {
		return src
	}
	// Il lato superiore si restringe, quello inferiore resta pieno.
	half := amount * 0.5
	quad := [4][2]float64{
		{half, 0},
		{1 - half, 0},
		{1, 1},
		{0, 1},
	}
	m := squareToQuad(quad)
	inv := invert3(m)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		v := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			sx, sy, sw := apply3(inv, u, v)
			if sw == 0 {
				continue
			}
			sx /= sw
			sy /= sw
			r, g, b := bilinear(src, sx*float64(w), sy*float64(h))
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = r, g, b, 255
		}
	}
	return out
}

// squareToQuad restituisce la matrice che mappa il quadrato unitario sul
// quadrilatero indicato (angoli in senso orario da in alto a sinistra).
func squareToQuad(q [4][2]float64) [3][3]float64 {
	x0, y0 := q[0][0], q[0][1]
	x1, y1 := q[1][0], q[1][1]
	x2, y2 := q[2][0], q[2][1]
	x3, y3 := q[3][0], q[3][1]
	dx1, dx2 := x1-x2, x3-x2
	dy1, dy2 := y1-y2, y3-y2
	dx3 := x0 - x1 + x2 - x3
	dy3 := y0 - y1 + y2 - y3
	if dx3 == 0 && dy3 == 0 {
		return [3][3]float64{
			{x1 - x0, x3 - x0, x0},
			{y1 - y0, y3 - y0, y0},
			{0, 0, 1},
		}
	}
	den := dx1*dy2 - dx2*dy1
	if math.Abs(den) < 1e-12 {
		return [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	}
	g := (dx3*dy2 - dx2*dy3) / den
	hh := (dx1*dy3 - dx3*dy1) / den
	return [3][3]float64{
		{x1 - x0 + g*x1, x3 - x0 + hh*x3, x0},
		{y1 - y0 + g*y1, y3 - y0 + hh*y3, y0},
		{g, hh, 1},
	}
}

func invert3(m [3][3]float64) [3][3]float64 {
	det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	if math.Abs(det) < 1e-12 {
		return [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	}
	id := 1 / det
	return [3][3]float64{
		{(m[1][1]*m[2][2] - m[1][2]*m[2][1]) * id, (m[0][2]*m[2][1] - m[0][1]*m[2][2]) * id, (m[0][1]*m[1][2] - m[0][2]*m[1][1]) * id},
		{(m[1][2]*m[2][0] - m[1][0]*m[2][2]) * id, (m[0][0]*m[2][2] - m[0][2]*m[2][0]) * id, (m[0][2]*m[1][0] - m[0][0]*m[1][2]) * id},
		{(m[1][0]*m[2][1] - m[1][1]*m[2][0]) * id, (m[0][1]*m[2][0] - m[0][0]*m[2][1]) * id, (m[0][0]*m[1][1] - m[0][1]*m[1][0]) * id},
	}
}

func apply3(m [3][3]float64, x, y float64) (float64, float64, float64) {
	return m[0][0]*x + m[0][1]*y + m[0][2],
		m[1][0]*x + m[1][1]*y + m[1][2],
		m[2][0]*x + m[2][1]*y + m[2][2]
}

func bilinear(img *image.NRGBA, x, y float64) (uint8, uint8, uint8) {
	b := img.Bounds()
	fx := x - 0.5
	fy := y - 0.5
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	sample := func(px, py int, c int) float64 {
		if px < 0 || py < 0 || px >= b.Dx() || py >= b.Dy() {
			return 255
		}
		return float64(img.Pix[img.PixOffset(px, py)+c])
	}
	mix := func(c int) uint8 {
		v00 := sample(x0, y0, c)
		v10 := sample(x0+1, y0, c)
		v01 := sample(x0, y0+1, c)
		v11 := sample(x0+1, y0+1, c)
		top := v00 + (v10-v00)*tx
		bot := v01 + (v11-v01)*tx
		return uint8(clamp(top+(bot-top)*ty, 0, 255) + 0.5)
	}
	return mix(0), mix(1), mix(2)
}

// ScanReportSummary produce un messaggio breve per l'interfaccia.
func (r *ScanReport) Summary() string {
	if r == nil {
		return ""
	}
	if r.OK {
		return fmt.Sprintf("Supera la verifica fotocamera con %d%% (%d/%d profili, grado %s)", r.Score, countOK(r.Passes), len(r.Passes), r.Grade)
	}
	if r.Grade == "" {
		return fmt.Sprintf("Verifica fotocamera: %d%%, profili critici non superati", r.Score)
	}
	return fmt.Sprintf("Verifica fotocamera: %d%% (grado %s), profili critici non superati", r.Score, r.Grade)
}

// ReadableProfiles restituisce i profili superati, utile all'interfaccia.
func (r *ScanReport) ReadableProfiles() []string {
	if r == nil {
		return nil
	}
	out := make([]string, 0, len(r.Passes))
	for _, p := range r.Passes {
		if p.OK {
			out = append(out, p.Label)
		}
	}
	sort.Strings(out)
	return out
}

func countOK(passes []ScanPass) int {
	n := 0
	for _, p := range passes {
		if p.OK {
			n++
		}
	}
	return n
}
