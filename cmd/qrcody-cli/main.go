// Command qrcody-cli genera codici QR da terminale con lo stesso motore
// dell'app QRcody. Tutto avviene in locale, senza rete.
//
// Esempi:
//
//	qrcody-cli -o biglietto.png "https://esempio.it"
//	qrcody-cli -format svg -frame "SCANSIONAMI" -shape rounded "Ciao!"
//	qrcody-cli -mm 40 -dpi 300 -o etichetta.png "Tavolo 7"
//	qrcody-cli batch -csv contatti.csv -o qr.zip -pattern 'qr-{{nome}}'
package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/Ciuffetto288/QRCody/internal/applang"
	"github.com/Ciuffetto288/QRCody/internal/batch"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

func t(it, en string) string {
	if applang.Current() == "it" {
		return it
	}
	return en
}

// langFromArgs legge --lang prima del parsing dei flag del comando.
func langFromArgs(args []string) string {
	lang := ""
	for i, arg := range args {
		switch {
		case arg == "-lang" || arg == "--lang":
			if i+1 < len(args) {
				lang = args[i+1]
			}
		case strings.HasPrefix(arg, "-lang="):
			lang = strings.TrimPrefix(arg, "-lang=")
		case strings.HasPrefix(arg, "--lang="):
			lang = strings.TrimPrefix(arg, "--lang=")
		}
	}
	return lang
}

func main() {
	if lang := langFromArgs(os.Args[1:]); lang != "" {
		applang.Set(lang)
	}
	if len(os.Args) > 1 && os.Args[1] == "batch" {
		if err := runBatch(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, t("errore:", "error:"), err)
			os.Exit(1)
		}
		return
	}
	if err := runSingle(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, t("errore:", "error:"), err)
		os.Exit(1)
	}
}

type styleFlags struct {
	style qr.Style
}

func bindStyle(fs *flag.FlagSet, sf *styleFlags) {
	st := &sf.style
	*st = qr.DefaultStyle()
	fs.StringVar(&st.ModuleShape, "shape", st.ModuleShape, t("forma moduli: square, rounded, dot, classy, diamond, star, plus, triangle, hexagon, squircle, cross, leaf, shield, cut, extra, octagon, notch, burst", "module shape: square, rounded, dot, classy, diamond, star, plus, triangle, hexagon, squircle, cross, leaf, shield, cut, extra, octagon, notch, burst"))
	fs.StringVar(&st.EyeFrame, "eye-frame", st.EyeFrame, t("forma cornice occhi", "eye frame shape"))
	fs.StringVar(&st.EyeBall, "eye-ball", st.EyeBall, t("forma pupilla", "pupil shape"))
	fs.Func("fg", t("colore moduli (#RRGGBB)", "module color (#RRGGBB)"), func(v string) error { st.FG = qr.Color(v); return nil })
	fs.Func("bg", t("colore sfondo (#RRGGBB)", "background color (#RRGGBB)"), func(v string) error { st.BG = qr.Color(v); return nil })
	fs.StringVar(&st.ECC, "ecc", st.ECC, t("correzione errori: L, M, Q, H", "error correction: L, M, Q, H"))
	fs.Float64Var(&st.ModuleGap, "gap", st.ModuleGap, t("spazio tra i moduli (0..0.3)", "module spacing (0..0.3)"))
	fs.Float64Var(&st.ModuleRadius, "radius", st.ModuleRadius, t("arrotondamento moduli (0..0.5)", "module corner radius (0..0.5)"))
	fs.Float64Var(&st.ModuleScale, "scale", st.ModuleScale, t("dimensione moduli (0.55..1)", "module size (0.55..1)"))
	fs.Float64Var(&st.ModuleJitter, "jitter", st.ModuleJitter, t("irregolarità artistica (0..0.2)", "artistic irregularity (0..0.2)"))
	fs.BoolVar(&st.Connected, "connected", false, t("unisci i moduli vicini", "merge adjacent modules"))
	fs.Float64Var(&st.EyeThickness, "eye-thickness", st.EyeThickness, t("spessore cornice occhi (0.9..1.1)", "eye frame thickness (0.9..1.1)"))
	fs.IntVar(&st.QuietZone, "quiet", st.QuietZone, t("zona di silenzio in moduli", "quiet zone in modules"))
	fs.BoolVar(&st.Transparent, "transparent", false, t("sfondo trasparente (PNG/SVG)", "transparent background (PNG/SVG)"))
	fs.BoolVar(&st.Dither, "dither", false, t("dithering deterministico nella conversione a 8 bit", "deterministic dithering in 8-bit conversion"))
	fs.StringVar(&st.Gradient.Type, "gradient-type", st.Gradient.Type, t("gradiente moduli: linear, radial, conic, repeating-linear, repeating-radial", "module gradient: linear, radial, conic, repeating-linear, repeating-radial"))
	fs.Float64Var(&st.Gradient.Angle, "gradient-angle", st.Gradient.Angle, t("angolo del gradiente (0..360)", "gradient angle (0..360)"))
	fs.Float64Var(&st.Gradient.Repeat, "gradient-repeat", st.Gradient.Repeat, t("ripetizioni dei gradienti repeating (1..16)", "repeating gradient repeats (1..16)"))
	fs.Func("gradient", t("colori del gradiente separati da virgola (#RRGGBB,#RRGGBB[,...])", "comma-separated gradient colors (#RRGGBB,#RRGGBB[,...])"), func(v string) error {
		stops := []qr.GradientStop{}
		parts := strings.Split(v, ",")
		for i, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			off := 0.0
			if len(parts) > 1 {
				off = float64(i) / float64(len(parts)-1)
			}
			stops = append(stops, qr.GradientStop{Offset: off, Color: qr.Color(part)})
		}
		if len(stops) < 2 {
			return errors.New(t("servono almeno due colori", "at least two colors are required"))
		}
		st.Gradient.Enabled = true
		st.Gradient.Stops = stops
		return nil
	})
	fs.StringVar(&st.Frame.Text, "frame", st.Frame.Text, t("testo della cornice", "frame text"))
	fs.StringVar(&st.Frame.Subtitle, "subtitle", st.Frame.Subtitle, t("sottotitolo della cornice", "frame subtitle"))
	fs.StringVar(&st.Frame.Position, "frame-position", st.Frame.Position, t("posizione cornice: top, bottom", "frame position: top, bottom"))
	fs.StringVar(&st.Frame.Font, "frame-font", st.Frame.Font, t("carattere cornice: sans, mono, italic", "frame font: sans, mono, italic"))
	fs.StringVar(&st.Frame.Align, "frame-align", st.Frame.Align, t("allineamento cornice: left, center, right", "frame alignment: left, center, right"))
	fs.StringVar(&st.CanvasShape, "canvas", st.CanvasShape, t("forma scheda: square, rounded, circle, squircle, arch, ticket, hexagon", "card shape: square, rounded, circle, squircle, arch, ticket, hexagon"))
	fs.Float64Var(&st.CanvasRadius, "canvas-radius", st.CanvasRadius, t("angoli della scheda (0..0.5)", "card corners (0..0.5)"))
	fs.BoolVar(&st.Border.Enabled, "border", false, t("bordo lungo il contorno della scheda", "border along the card outline"))
	fs.Float64Var(&st.Border.Width, "border-width", st.Border.Width, t("spessore del bordo in moduli", "border width in modules"))
	fs.Func("border-color", t("colore del bordo (#RRGGBB)", "border color (#RRGGBB)"), func(v string) error { st.Border.Color = qr.Color(v); return nil })
	fs.BoolVar(&st.Border.Dashed, "border-dashed", false, t("bordo tratteggiato", "dashed border"))
	fs.BoolVar(&st.Shadow.Enabled, "shadow", false, t("ombra esterna della scheda", "outer card shadow"))
	fs.Func("shadow-color", t("colore dell'ombra (#RRGGBB)", "shadow color (#RRGGBB)"), func(v string) error { st.Shadow.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Shadow.Opacity, "shadow-opacity", st.Shadow.Opacity, t("opacità dell'ombra (0..0.7)", "shadow opacity (0..0.7)"))
	fs.Float64Var(&st.Shadow.Blur, "shadow-blur", st.Shadow.Blur, t("sfocatura dell'ombra", "shadow blur"))
	fs.Float64Var(&st.Shadow.OffsetY, "shadow-offset", st.Shadow.OffsetY, t("scostamento verticale dell'ombra", "vertical shadow offset"))

	// Motore creativo.
	fs.BoolVar(&st.Creative.Enabled, "creative", false, t("attiva il Motore creativo", "enable the creative engine"))
	fs.BoolVar(&st.Creative.Enabled, "pixel", false, t("deprecato: usa -creative", "deprecated: use -creative"))
	fs.Int64Var(&st.Creative.Seed, "creative-seed", st.Creative.Seed, t("seme deterministico del Motore creativo", "deterministic creative engine seed"))
	fs.Int64Var(&st.Creative.Seed, "pixel-seed", st.Creative.Seed, t("deprecato: usa -creative-seed", "deprecated: use -creative-seed"))
	fs.StringVar(&st.Creative.Texture.Type, "texture", st.Creative.Texture.Type, t("texture: none, noise, dots, stripes, checker, grid, halftone, waves, bricks, scanlines, speckle, rings, image", "texture: none, noise, dots, stripes, checker, grid, halftone, waves, bricks, scanlines, speckle, rings, image"))
	fs.Func("texture-color", t("colore della texture (#RRGGBB)", "texture color (#RRGGBB)"), func(v string) error { st.Creative.Texture.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Creative.Texture.Opacity, "texture-opacity", st.Creative.Texture.Opacity, t("opacità texture (0..1)", "texture opacity (0..1)"))
	fs.Float64Var(&st.Creative.Texture.Scale, "texture-scale", st.Creative.Texture.Scale, t("scala texture (0.25..8)", "texture scale (0.25..8)"))
	fs.StringVar(&st.Creative.Texture.Blend, "texture-blend", st.Creative.Texture.Blend, t("fusione: over, multiply, screen, overlay, softlight", "blend: over, multiply, screen, overlay, softlight"))
	fs.StringVar(&st.Creative.Effect.Type, "effect", st.Creative.Effect.Type, t("effetto: none, emboss, engrave, bevel, gloss, innerGlow, outerGlow, neon, innerShadow, outline, shadow", "effect: none, emboss, engrave, bevel, gloss, innerGlow, outerGlow, neon, innerShadow, outline, shadow"))
	fs.Func("effect-color", t("colore dell'effetto (#RRGGBB)", "effect color (#RRGGBB)"), func(v string) error { st.Creative.Effect.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Creative.Effect.Strength, "effect-strength", st.Creative.Effect.Strength, t("intensità effetto (0..1)", "effect strength (0..1)"))
	fs.Float64Var(&st.Creative.Effect.Radius, "effect-radius", st.Creative.Effect.Radius, t("raggio effetto (0.01..1)", "effect radius (0.01..1)"))
	fs.Float64Var(&st.Creative.Effect.Angle, "effect-angle", st.Creative.Effect.Angle, t("direzione della luce (0..360)", "light direction (0..360)"))
	fs.Float64Var(&st.Creative.ShapeMix, "shape-mix", st.Creative.ShapeMix, t("mix di forme alternative (0..1)", "alternative shape mix (0..1)"))
	fs.Func("alt-shapes", t("forme alternative separate da virgola", "comma-separated alternative shapes"), func(v string) error {
		st.Creative.AltShapes = nil
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				st.Creative.AltShapes = append(st.Creative.AltShapes, s)
			}
		}
		return nil
	})
	fs.Float64Var(&st.Creative.ColorJitter, "color-jitter", st.Creative.ColorJitter, t("variazione colore (0..1)", "color variation (0..1)"))
	fs.Float64Var(&st.Creative.ScaleJitter, "scale-jitter", st.Creative.ScaleJitter, t("variazione dimensione (0..0.6)", "size variation (0..0.6)"))
	fs.Float64Var(&st.Creative.RotationJitter, "rotation-jitter", st.Creative.RotationJitter, t("variazione rotazione in gradi (0..180)", "rotation variation in degrees (0..180)"))
	fs.IntVar(&st.Creative.Pixelate, "pixelate", st.Creative.Pixelate, t("pixelatura dei moduli (0..12)", "module pixelation (0..12)"))
	fs.Float64Var(&st.Creative.Contrast, "creative-contrast", st.Creative.Contrast, t("contrasto locale (0.5..2)", "local contrast (0.5..2)"))
	fs.Float64Var(&st.Creative.Contrast, "pixel-contrast", st.Creative.Contrast, t("deprecato: usa -creative-contrast", "deprecated: use -creative-contrast"))
	fs.Float64Var(&st.Creative.Brightness, "creative-brightness", st.Creative.Brightness, t("luminosità locale (-0.5..0.5)", "local brightness (-0.5..0.5)"))
	fs.Float64Var(&st.Creative.Brightness, "pixel-brightness", st.Creative.Brightness, t("deprecato: usa -creative-brightness", "deprecated: use -creative-brightness"))
	fs.BoolVar(&st.Creative.SafeMode, "creative-safe", st.Creative.SafeMode, t("limita texture, effetti e variazioni per proteggere la leggibilità", "limit textures, effects and variations to protect readability"))
	fs.BoolVar(&st.Creative.SafeMode, "pixel-safe", st.Creative.SafeMode, t("deprecato: usa -creative-safe", "deprecated: use -creative-safe"))
}

func runSingle(args []string) error {
	fs := flag.NewFlagSet("qrcody-cli", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, t("Uso: qrcody-cli [opzioni] <contenuto>", "Usage: qrcody-cli [options] <content>"))
		fmt.Fprintln(os.Stderr, t("     qrcody-cli batch [opzioni]", "     qrcody-cli batch [options]"))
		fmt.Fprintln(os.Stderr, t("\nOpzioni:", "\nOptions:"))
		fs.PrintDefaults()
	}
	var (
		content     string
		out         string
		format      string
		size        int
		mm          float64
		dpi         int
		logoPath    string
		maskPath    string
		verify      bool
		verifyLevel string
		margins     bool
		reportPath  string
		perPage     int
		pageSize    string
		pdfLabel    bool
		pdfCrop     bool
		pdfTitle    string
		pdfVector   bool
		calibrate   string
		calibReport string
		templateID  string
		engineStats bool
		lang        string
	)
	sf := &styleFlags{}
	bindStyle(fs, sf)
	fs.StringVar(&lang, "lang", applang.Current(), t("lingua dei messaggi: it, en", "message language: it, en"))
	fs.StringVar(&content, "content", "", t("contenuto da codificare (alternativa all'argomento)", "content to encode (alternative to the argument)"))
	fs.StringVar(&out, "o", "qrcode.png", t("file di destinazione", "destination file"))
	fs.StringVar(&format, "format", "", t("svg, png, pdf, jpg, tiff (dedotto da -o)", "svg, png, pdf, jpg, tiff (inferred from -o)"))
	fs.IntVar(&size, "size", 1024, t("lato in pixel per PNG/JPG/TIFF", "pixel side for PNG/JPG/TIFF"))
	fs.Float64Var(&mm, "mm", 0, t("larghezza di stampa in millimetri", "print width in millimeters"))
	fs.IntVar(&dpi, "dpi", 300, t("DPI per il calcolo in millimetri", "DPI for millimeter calculation"))
	fs.StringVar(&logoPath, "logo", "", t("immagine da inserire al centro", "image to place in the center"))
	fs.StringVar(&maskPath, "mask", "", t("maschera PNG in scala di grigi per il Motore creativo", "grayscale PNG mask for the creative engine"))
	fs.BoolVar(&verify, "verify", false, t("verifica con i profili fotocamera e blocca l'export se non leggibile", "check with camera profiles and block export if unreadable"))
	fs.StringVar(&verifyLevel, "verify-level", "normal", t("severità della verifica: relaxed, normal o strict", "check severity: relaxed, normal or strict"))
	fs.BoolVar(&margins, "margins", false, t("stima larghezza minima, qualità JPEG minima e dimensione di stampa consigliata", "estimate minimum width, minimum JPEG quality and recommended print size"))
	fs.StringVar(&reportPath, "report", "", t("scrive un report diagnostico JSON (usa - per stdout)", "write a JSON diagnostic report (use - for stdout)"))
	fs.IntVar(&perPage, "pdf-per-page", 4, t("QR per pagina nel PDF (1,2,4,6,9,12,16,24)", "QR codes per PDF page (1,2,4,6,9,12,16,24)"))
	fs.StringVar(&pageSize, "pdf-page", "A4", t("formato pagina PDF: A4, A3, A5, Letter, Legal", "PDF page size: A4, A3, A5, Letter, Legal"))
	fs.BoolVar(&pdfLabel, "pdf-labels", true, t("didascalia sotto i QR nel PDF", "caption below the QR codes in the PDF"))
	fs.BoolVar(&pdfCrop, "pdf-crop", true, t("segni di taglio nel PDF", "crop marks in the PDF"))
	fs.StringVar(&pdfTitle, "pdf-title", "", t("titolo del documento PDF", "PDF document title"))
	fs.BoolVar(&pdfVector, "pdf-vector", true, t("PDF vettoriale quando lo stile lo consente", "vector PDF when the style allows it"))
	fs.StringVar(&calibrate, "calibrate", "", t("calibra su foto reali: file o cartella di immagini", "calibrate on real photos: image file or folder"))
	fs.StringVar(&calibReport, "calibrate-report", "", t("scrive il report di calibrazione JSON (usa - per stdout)", "write the JSON calibration report (use - for stdout)"))
	fs.StringVar(&templateID, "template", "", t("modello di settore (es. ristorante): imposta contenuto e stile", "industry template (e.g. restaurant): sets content and style"))
	fs.BoolVar(&engineStats, "engine-stats", false, t("stampa i tempi degli stage del motore grafico", "print graphics engine stage timings"))

	if err := fs.Parse(args); err != nil {
		return err
	}
	applang.Set(lang)
	if calibrate != "" {
		return runCalibration(calibrate, calibReport)
	}
	payload := strings.TrimSpace(content)
	if payload == "" {
		payload = strings.TrimSpace(strings.Join(fs.Args(), " "))
	}
	var templateStyle *qr.Style
	if templateID != "" {
		tpl, ok := qr.IndustryTemplateByID(templateID)
		if !ok {
			return fmt.Errorf(t("modello sconosciuto: %s", "unknown template: %s"), templateID)
		}
		if payload == "" {
			payload, _ = tpl.Content.Payload()
		}
		templateStyle = &tpl.Style
	}
	if payload == "" {
		fs.Usage()
		return errors.New(t("specifica un contenuto da codificare", "specify content to encode"))
	}

	st := sf.style
	if templateStyle != nil {
		if reflect.DeepEqual(sf.style, qr.DefaultStyle()) {
			st = *templateStyle
		} else {
			fmt.Fprintln(os.Stderr, t("nota: il modello imposta lo stile solo se non usi altri flag di stile", "note: the template sets the style only when no other style flags are used"))
		}
	}
	if logoPath != "" {
		data, err := readLogo(logoPath)
		if err != nil {
			return err
		}
		st.Logo.Enabled = true
		st.Logo.Data = data
	}
	if maskPath != "" {
		data, err := readLogo(maskPath)
		if err != nil {
			return err
		}
		st.Creative.Enabled = true
		st.Creative.Mask = data
	}
	if strings.TrimSpace(st.Frame.Text) != "" || strings.TrimSpace(st.Frame.Subtitle) != "" {
		st.Frame.Enabled = true
	}
	st.Normalize()

	if engineStats {
		statsSize := size
		if mm > 0 {
			statsDPI := dpi
			if statsDPI <= 0 {
				statsDPI = 300
			}
			statsSize = int(mm/25.4*float64(statsDPI) + 0.5)
		}
		profile, err := qr.AnalyzeEngine(payload, st, statsSize)
		if err != nil {
			return err
		}
		tiles := profile.Tiles
		if tiles < 1 {
			tiles = 1
		}
		fmt.Fprintf(os.Stderr, t("motore: %dx%d px, supersampling %dx, %d core, %d tile, %.1f ms, %d moduli\n", "engine: %dx%d px, supersampling %dx, %d core, %d tile, %.1f ms, %d modules\n"),
			profile.Width, profile.Height, profile.Supersample, profile.Workers, tiles,
			profile.TotalMillis, profile.Modules)
		for _, stage := range profile.Stages {
			fmt.Fprintf(os.Stderr, "  %-10s %.1f ms\n", stage.Name, stage.Millis)
		}
		cacheTotal := profile.CacheHits + profile.CacheMisses
		cacheRate := 0
		if cacheTotal > 0 {
			cacheRate = int(profile.CacheHits * 100 / cacheTotal)
		}
		fmt.Fprintf(os.Stderr, t("  %-10s %.1f MB in %d allocazioni, cache %d%% (%d hit, %d miss)\n", "  %-10s %.1f MB in %d allocations, cache %d%% (%d hit, %d miss)\n"),
			t("memoria", "memory"), float64(profile.AllocBytes)/(1<<20), profile.Allocations, cacheRate,
			profile.CacheHits, profile.CacheMisses)
		for _, warning := range profile.Warnings {
			fmt.Fprintf(os.Stderr, "  warning: %s\n", warning)
		}
	}

	if margins {
		report, err := qr.AnalyzeMargins(payload, st)
		if err != nil {
			return err
		}
		if !report.OK {
			fmt.Fprintln(os.Stderr, t("margini: il codice non è leggibile con la degradazione di riferimento", "margins: the code is not readable with the reference degradation"))
		} else {
			fmt.Fprintf(os.Stderr, t("margini: minimo %d px (%.1f px/modulo), consigliato %d px (%.1f mm a 300 DPI), JPEG >= %d, riduzione max %d%%\n", "margins: minimum %d px (%.1f px/module), recommended %d px (%.1f mm at 300 DPI), JPEG >= %d, max reduction %d%%\n"),
				report.MinWidth, report.MinModulePx, report.ComfortWidth, report.ComfortPrintMM, report.MinJPEG, report.Shrink)
		}
		for _, note := range report.Notes {
			fmt.Fprintln(os.Stderr, "  - "+note)
		}
	}

	var (
		diagnostics *qr.Diagnostics
		err         error
	)
	if reportPath != "" {
		reportSize := size
		if mm > 0 {
			reportDPI := dpi
			if reportDPI <= 0 {
				reportDPI = 300
			}
			reportSize = int(mm/25.4*float64(reportDPI) + 0.5)
		}
		diagnostics, err = qr.BuildDiagnosticsLevel(payload, st, reportSize, mm, dpi, verifyLevel)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(diagnostics, "", "  ")
		if err != nil {
			return err
		}
		if reportPath == "-" {
			fmt.Println(string(data))
		} else {
			if err := os.WriteFile(reportPath, data, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, t("report: %s (%d byte)\n", "report: %s (%d bytes)\n"), reportPath, len(data))
		}
		fmt.Fprintf(os.Stderr, t("diagnostica: %s\n", "diagnostics: %s\n"), diagnostics.Summary)
	}

	if verify {
		var camera *qr.ScanReport
		if diagnostics != nil {
			camera = diagnostics.Camera
		} else {
			camera, err = qr.CameraCheckLevel(payload, st, 720, verifyLevel)
			if err != nil {
				return err
			}
		}
		fmt.Fprintf(os.Stderr, t("verifica fotocamera: %s (%d ms)\n", "camera check: %s (%d ms)\n"), camera.Summary(), camera.Millis)
		if !camera.OK {
			return fmt.Errorf(t("il codice non supera la verifica fotocamera (punteggio %d): %s", "the code does not pass the camera check (score %d): %s"), camera.Score, strings.Join(camera.Warnings, "; "))
		}
	}

	format = resolveFormat(format, out)
	if mm > 0 {
		if dpi <= 0 {
			dpi = 300
		}
		size = int(mm/25.4*float64(dpi) + 0.5)
	}
	if size < 64 {
		size = 1024
	}

	var data []byte
	switch format {
	case "svg":
		res, rerr := qr.RenderSVG(payload, st, size)
		if rerr != nil {
			return rerr
		}
		data = []byte(res.SVG)
	case "png":
		_, data, err = qr.RenderPNG(payload, st, size)
	case "jpg", "tiff":
		var pngData []byte
		_, pngData, err = qr.RenderPNG(payload, st, size)
		if err == nil {
			data, err = qr.EncodeRaster(pngData, format, st.BG)
		}
	case "pdf":
		data, err = qr.RenderPDF(payload, st, qr.PDFOptions{
			PerPage: perPage, PageSize: pageSize, Label: pdfLabel,
			CropMarks: pdfCrop, Title: pdfTitle, DPI: dpi, Vector: pdfVector,
		})
	default:
		return fmt.Errorf(t("formato non supportato: %s", "unsupported format: %s"), format)
	}
	if err != nil {
		return err
	}
	if dir := filepath.Dir(out); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s · %s · %d byte\n", out, format, len(data))
	return nil
}

func runCalibration(target, reportPath string) error {
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	var report *qr.CalibrationReport
	if info.IsDir() {
		report, err = qr.CalibrateDir(target)
	} else {
		report, err = qr.CalibrateImages([]string{target})
	}
	if err != nil {
		return err
	}
	if reportPath != "" {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		if reportPath == "-" {
			fmt.Println(string(data))
		} else if err := os.WriteFile(reportPath, data, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf(t("calibrazione: %s\n", "calibration: %s\n"), report.Summary)
	fmt.Printf(t("severità consigliata: %s\n", "recommended severity: %s\n"), report.SuggestedLevel)
	for _, note := range report.Notes {
		fmt.Printf("  - %s\n", note)
	}
	return nil
}

func runBatch(args []string) error {
	fs := flag.NewFlagSet("qrcody-cli batch", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		csvPath     string
		out         string
		format      string
		size        int
		column      string
		pattern     string
		resume      bool
		verify      bool
		verifyLevel string
		perPage     int
		lang        string
	)
	sf := &styleFlags{}
	bindStyle(fs, sf)
	fs.StringVar(&lang, "lang", applang.Current(), t("lingua dei messaggi: it, en", "message language: it, en"))
	fs.StringVar(&csvPath, "csv", "", t("file CSV di input", "input CSV file"))
	fs.StringVar(&out, "o", "qrcody-batch.zip", t("file di output (ZIP o PDF)", "output file (ZIP or PDF)"))
	fs.StringVar(&format, "format", "both", "both, png, svg, jpg, pdf")
	fs.IntVar(&size, "size", 1024, t("lato PNG in pixel", "PNG side in pixels"))
	fs.StringVar(&column, "column", "content", t("colonna con il contenuto", "content column"))
	fs.StringVar(&pattern, "pattern", "", t("nome file, con variabili {{colonna}}", "file name, with {{column}} variables"))
	fs.BoolVar(&resume, "resume", false, t("salta i file già generati", "skip files already generated"))
	fs.BoolVar(&verify, "verify", false, t("verifica ogni riga con i profili fotocamera e scarta quelle illeggibili", "check every row with camera profiles and skip unreadable ones"))
	fs.StringVar(&verifyLevel, "verify-level", "normal", t("severità della verifica: relaxed, normal o strict", "check severity: relaxed, normal or strict"))
	fs.IntVar(&perPage, "pdf-per-page", 4, t("QR per pagina nel PDF", "QR codes per PDF page"))
	if err := fs.Parse(args); err != nil {
		return err
	}
	applang.Set(lang)
	if csvPath == "" {
		return errors.New(t("specifica il file CSV con -csv", "specify the CSV file with -csv"))
	}
	if format == "pdf" && !strings.HasSuffix(strings.ToLower(out), ".pdf") {
		out = strings.TrimSuffix(out, filepath.Ext(out)) + ".pdf"
	}
	in, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer in.Close()

	opt := batch.Options{
		Format:          format,
		Size:            size,
		Style:           sf.style,
		BaseDir:         filepath.Dir(csvPath),
		ContentColumn:   column,
		FilenamePattern: pattern,
		Resume:          resume,
		Verify:          verify,
		VerifyLevel:     verifyLevel,
		PDF:             qr.DefaultPDFOptions(),
	}
	opt.PDF.PerPage = perPage
	if resume {
		opt.ResumePath = strings.TrimSuffix(out, filepath.Ext(out)) + ".progress.txt"
	}
	tmp := out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	report, runErr := batch.Run(in, f, opt, func(done, total int) {
		fmt.Fprintf(os.Stderr, "\r%d/%d", done, total)
	})
	closeErr := f.Close()
	if runErr == nil && closeErr != nil {
		runErr = closeErr
	}
	if runErr != nil {
		os.Remove(tmp)
		return runErr
	}
	if err := os.Rename(tmp, out); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "\r")
	fmt.Printf(t("%s · %d riusciti, %d falliti, %d saltati\n", "%s · %d succeeded, %d failed, %d skipped\n"), out, report.Succeeded, report.Failed, report.Skipped)
	if report.Failed > 0 {
		return fmt.Errorf(t("%d righe non valide: controlla report.csv", "%d invalid rows: check report.csv"), report.Failed)
	}
	return nil
}

func resolveFormat(format, out string) string {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		ext := strings.ToLower(filepath.Ext(out))
		switch ext {
		case ".svg":
			return "svg"
		case ".pdf":
			return "pdf"
		case ".jpg", ".jpeg":
			return "jpg"
		case ".tif", ".tiff":
			return "tiff"
		default:
			return "png"
		}
	}
	switch format {
	case "jpeg":
		return "jpg"
	case "tif":
		return "tiff"
	}
	return format
}

func readLogo(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) > 2<<20 {
		return "", errors.New(t("logo troppo grande (massimo 2 MB)", "logo too large (max 2 MB)"))
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return "", errors.New(t("il logo deve essere un'immagine PNG, JPG, GIF o WebP", "the logo must be a PNG, JPG, GIF or WebP image"))
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
