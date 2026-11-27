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

	"qrcody/internal/batch"
	"qrcody/internal/qr"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "batch" {
		if err := runBatch(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "errore:", err)
			os.Exit(1)
		}
		return
	}
	if err := runSingle(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "errore:", err)
		os.Exit(1)
	}
}

type styleFlags struct {
	style qr.Style
}

func bindStyle(fs *flag.FlagSet, sf *styleFlags) {
	st := &sf.style
	*st = qr.DefaultStyle()
	fs.StringVar(&st.ModuleShape, "shape", st.ModuleShape, "forma moduli: square, rounded, dot, classy, diamond, star, plus, triangle, hexagon, squircle, cross, leaf, shield, cut, extra, octagon, notch, burst")
	fs.StringVar(&st.EyeFrame, "eye-frame", st.EyeFrame, "forma cornice occhi")
	fs.StringVar(&st.EyeBall, "eye-ball", st.EyeBall, "forma pupilla")
	fs.Func("fg", "colore moduli (#RRGGBB)", func(v string) error { st.FG = qr.Color(v); return nil })
	fs.Func("bg", "colore sfondo (#RRGGBB)", func(v string) error { st.BG = qr.Color(v); return nil })
	fs.StringVar(&st.ECC, "ecc", st.ECC, "correzione errori: L, M, Q, H")
	fs.Float64Var(&st.ModuleGap, "gap", st.ModuleGap, "spazio tra i moduli (0..0.3)")
	fs.Float64Var(&st.ModuleRadius, "radius", st.ModuleRadius, "arrotondamento moduli (0..0.5)")
	fs.Float64Var(&st.ModuleScale, "scale", st.ModuleScale, "dimensione moduli (0.55..1)")
	fs.Float64Var(&st.ModuleJitter, "jitter", st.ModuleJitter, "irregolarità artistica (0..0.2)")
	fs.BoolVar(&st.Connected, "connected", false, "unisci i moduli vicini")
	fs.Float64Var(&st.EyeThickness, "eye-thickness", st.EyeThickness, "spessore cornice occhi (0.9..1.1)")
	fs.IntVar(&st.QuietZone, "quiet", st.QuietZone, "zona di silenzio in moduli")
	fs.BoolVar(&st.Transparent, "transparent", false, "sfondo trasparente (PNG/SVG)")
	fs.BoolVar(&st.Dither, "dither", false, "dithering deterministico nella conversione a 8 bit")
	fs.StringVar(&st.Gradient.Type, "gradient-type", st.Gradient.Type, "gradiente moduli: linear, radial, conic, repeating-linear, repeating-radial")
	fs.Float64Var(&st.Gradient.Angle, "gradient-angle", st.Gradient.Angle, "angolo del gradiente (0..360)")
	fs.Float64Var(&st.Gradient.Repeat, "gradient-repeat", st.Gradient.Repeat, "ripetizioni dei gradienti repeating (1..16)")
	fs.Func("gradient", "colori del gradiente separati da virgola (#RRGGBB,#RRGGBB[,...])", func(v string) error {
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
			return fmt.Errorf("servono almeno due colori")
		}
		st.Gradient.Enabled = true
		st.Gradient.Stops = stops
		return nil
	})
	fs.StringVar(&st.Frame.Text, "frame", st.Frame.Text, "testo della cornice")
	fs.StringVar(&st.Frame.Subtitle, "subtitle", st.Frame.Subtitle, "sottotitolo della cornice")
	fs.StringVar(&st.Frame.Position, "frame-position", st.Frame.Position, "posizione cornice: top, bottom")
	fs.StringVar(&st.Frame.Font, "frame-font", st.Frame.Font, "carattere cornice: sans, mono, italic")
	fs.StringVar(&st.Frame.Align, "frame-align", st.Frame.Align, "allineamento cornice: left, center, right")
	fs.StringVar(&st.CanvasShape, "canvas", st.CanvasShape, "forma scheda: square, rounded, circle, squircle, arch, ticket, hexagon")
	fs.Float64Var(&st.CanvasRadius, "canvas-radius", st.CanvasRadius, "angoli della scheda (0..0.5)")
	fs.BoolVar(&st.Border.Enabled, "border", false, "bordo lungo il contorno della scheda")
	fs.Float64Var(&st.Border.Width, "border-width", st.Border.Width, "spessore del bordo in moduli")
	fs.Func("border-color", "colore del bordo (#RRGGBB)", func(v string) error { st.Border.Color = qr.Color(v); return nil })
	fs.BoolVar(&st.Border.Dashed, "border-dashed", false, "bordo tratteggiato")
	fs.BoolVar(&st.Shadow.Enabled, "shadow", false, "ombra esterna della scheda")
	fs.Func("shadow-color", "colore dell'ombra (#RRGGBB)", func(v string) error { st.Shadow.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Shadow.Opacity, "shadow-opacity", st.Shadow.Opacity, "opacità dell'ombra (0..0.7)")
	fs.Float64Var(&st.Shadow.Blur, "shadow-blur", st.Shadow.Blur, "sfocatura dell'ombra")
	fs.Float64Var(&st.Shadow.OffsetY, "shadow-offset", st.Shadow.OffsetY, "scostamento verticale dell'ombra")

	// Motore creativo.
	fs.BoolVar(&st.Creative.Enabled, "creative", false, "attiva il Motore creativo")
	fs.BoolVar(&st.Creative.Enabled, "pixel", false, "deprecato: usa -creative")
	fs.Int64Var(&st.Creative.Seed, "creative-seed", st.Creative.Seed, "seme deterministico del Motore creativo")
	fs.Int64Var(&st.Creative.Seed, "pixel-seed", st.Creative.Seed, "deprecato: usa -creative-seed")
	fs.StringVar(&st.Creative.Texture.Type, "texture", st.Creative.Texture.Type, "texture: none, noise, dots, stripes, checker, grid, halftone, waves, bricks, scanlines, speckle, rings, image")
	fs.Func("texture-color", "colore della texture (#RRGGBB)", func(v string) error { st.Creative.Texture.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Creative.Texture.Opacity, "texture-opacity", st.Creative.Texture.Opacity, "opacità texture (0..1)")
	fs.Float64Var(&st.Creative.Texture.Scale, "texture-scale", st.Creative.Texture.Scale, "scala texture (0.25..8)")
	fs.StringVar(&st.Creative.Texture.Blend, "texture-blend", st.Creative.Texture.Blend, "fusione: over, multiply, screen, overlay, softlight")
	fs.StringVar(&st.Creative.Effect.Type, "effect", st.Creative.Effect.Type, "effetto: none, emboss, engrave, bevel, gloss, innerGlow, outerGlow, neon, innerShadow, outline, shadow")
	fs.Func("effect-color", "colore dell'effetto (#RRGGBB)", func(v string) error { st.Creative.Effect.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Creative.Effect.Strength, "effect-strength", st.Creative.Effect.Strength, "intensità effetto (0..1)")
	fs.Float64Var(&st.Creative.Effect.Radius, "effect-radius", st.Creative.Effect.Radius, "raggio effetto (0.01..1)")
	fs.Float64Var(&st.Creative.Effect.Angle, "effect-angle", st.Creative.Effect.Angle, "direzione della luce (0..360)")
	fs.Float64Var(&st.Creative.ShapeMix, "shape-mix", st.Creative.ShapeMix, "mix di forme alternative (0..1)")
	fs.Func("alt-shapes", "forme alternative separate da virgola", func(v string) error {
		st.Creative.AltShapes = nil
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				st.Creative.AltShapes = append(st.Creative.AltShapes, s)
			}
		}
		return nil
	})
	fs.Float64Var(&st.Creative.ColorJitter, "color-jitter", st.Creative.ColorJitter, "variazione colore (0..1)")
	fs.Float64Var(&st.Creative.ScaleJitter, "scale-jitter", st.Creative.ScaleJitter, "variazione dimensione (0..0.6)")
	fs.Float64Var(&st.Creative.RotationJitter, "rotation-jitter", st.Creative.RotationJitter, "variazione rotazione in gradi (0..180)")
	fs.IntVar(&st.Creative.Pixelate, "pixelate", st.Creative.Pixelate, "pixelatura dei moduli (0..12)")
	fs.Float64Var(&st.Creative.Contrast, "creative-contrast", st.Creative.Contrast, "contrasto locale (0.5..2)")
	fs.Float64Var(&st.Creative.Contrast, "pixel-contrast", st.Creative.Contrast, "deprecato: usa -creative-contrast")
	fs.Float64Var(&st.Creative.Brightness, "creative-brightness", st.Creative.Brightness, "luminosità locale (-0.5..0.5)")
	fs.Float64Var(&st.Creative.Brightness, "pixel-brightness", st.Creative.Brightness, "deprecato: usa -creative-brightness")
	fs.BoolVar(&st.Creative.SafeMode, "creative-safe", st.Creative.SafeMode, "limita texture, effetti e variazioni per proteggere la leggibilità")
	fs.BoolVar(&st.Creative.SafeMode, "pixel-safe", st.Creative.SafeMode, "deprecato: usa -creative-safe")
}

func runSingle(args []string) error {
	fs := flag.NewFlagSet("qrcody-cli", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: qrcody-cli [opzioni] <contenuto>")
		fmt.Fprintln(os.Stderr, "     qrcody-cli batch [opzioni]")
		fmt.Fprintln(os.Stderr, "\nOpzioni:")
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
	)
	sf := &styleFlags{}
	bindStyle(fs, sf)
	fs.StringVar(&content, "content", "", "contenuto da codificare (alternativa all'argomento)")
	fs.StringVar(&out, "o", "qrcode.png", "file di destinazione")
	fs.StringVar(&format, "format", "", "svg, png, pdf, jpg, tiff (dedotto da -o)")
	fs.IntVar(&size, "size", 1024, "lato in pixel per PNG/JPG/TIFF")
	fs.Float64Var(&mm, "mm", 0, "larghezza di stampa in millimetri")
	fs.IntVar(&dpi, "dpi", 300, "DPI per il calcolo in millimetri")
	fs.StringVar(&logoPath, "logo", "", "immagine da inserire al centro")
	fs.StringVar(&maskPath, "mask", "", "maschera PNG in scala di grigi per il Motore creativo")
	fs.BoolVar(&verify, "verify", false, "verifica con i profili fotocamera e blocca l'export se non leggibile")
	fs.StringVar(&verifyLevel, "verify-level", "normal", "severità della verifica: relaxed, normal o strict")
	fs.BoolVar(&margins, "margins", false, "stima larghezza minima, qualità JPEG minima e dimensione di stampa consigliata")
	fs.StringVar(&reportPath, "report", "", "scrive un report diagnostico JSON (usa - per stdout)")
	fs.IntVar(&perPage, "pdf-per-page", 4, "QR per pagina nel PDF (1,2,4,6,9,12,16,24)")
	fs.StringVar(&pageSize, "pdf-page", "A4", "formato pagina PDF: A4, A3, A5, Letter, Legal")
	fs.BoolVar(&pdfLabel, "pdf-labels", true, "didascalia sotto i QR nel PDF")
	fs.BoolVar(&pdfCrop, "pdf-crop", true, "segni di taglio nel PDF")
	fs.StringVar(&pdfTitle, "pdf-title", "", "titolo del documento PDF")
	fs.BoolVar(&pdfVector, "pdf-vector", true, "PDF vettoriale quando lo stile lo consente")
	fs.StringVar(&calibrate, "calibrate", "", "calibra su foto reali: file o cartella di immagini")
	fs.StringVar(&calibReport, "calibrate-report", "", "scrive il report di calibrazione JSON (usa - per stdout)")
	fs.StringVar(&templateID, "template", "", "modello di settore (es. ristorante): imposta contenuto e stile")
	fs.BoolVar(&engineStats, "engine-stats", false, "stampa i tempi degli stage del motore grafico")

	if err := fs.Parse(args); err != nil {
		return err
	}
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
			return fmt.Errorf("modello sconosciuto: %s", templateID)
		}
		if payload == "" {
			payload, _ = tpl.Content.Payload()
		}
		templateStyle = &tpl.Style
	}
	if payload == "" {
		fs.Usage()
		return errors.New("specifica un contenuto da codificare")
	}

	st := sf.style
	if templateStyle != nil {
		if reflect.DeepEqual(sf.style, qr.DefaultStyle()) {
			st = *templateStyle
		} else {
			fmt.Fprintln(os.Stderr, "nota: il modello imposta lo stile solo se non usi altri flag di stile")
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
		fmt.Fprintf(os.Stderr, "motore: %dx%d px, supersampling %dx, %d core, %d tile, %.1f ms, %d moduli\n",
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
		fmt.Fprintf(os.Stderr, "  %-10s %.1f MB in %d allocazioni, cache %d%% (%d hit, %d miss)\n",
			"memoria", float64(profile.AllocBytes)/(1<<20), profile.Allocations, cacheRate,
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
			fmt.Fprintln(os.Stderr, "margini: il codice non è leggibile con la degradazione di riferimento")
		} else {
			fmt.Fprintf(os.Stderr, "margini: minimo %d px (%.1f px/modulo), consigliato %d px (%.1f mm a 300 DPI), JPEG >= %d, riduzione max %d%%\n",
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
			fmt.Fprintf(os.Stderr, "report: %s (%d byte)\n", reportPath, len(data))
		}
		fmt.Fprintf(os.Stderr, "diagnostica: %s\n", diagnostics.Summary)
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
		fmt.Fprintf(os.Stderr, "verifica fotocamera: %s (%d ms)\n", camera.Summary(), camera.Millis)
		if !camera.OK {
			return fmt.Errorf("il codice non supera la verifica fotocamera (punteggio %d): %s", camera.Score, strings.Join(camera.Warnings, "; "))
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
		return fmt.Errorf("formato non supportato: %s", format)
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
	fmt.Printf("calibrazione: %s\n", report.Summary)
	fmt.Printf("severità consigliata: %s\n", report.SuggestedLevel)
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
	)
	sf := &styleFlags{}
	bindStyle(fs, sf)
	fs.StringVar(&csvPath, "csv", "", "file CSV di input")
	fs.StringVar(&out, "o", "qrcody-batch.zip", "file di output (ZIP o PDF)")
	fs.StringVar(&format, "format", "both", "both, png, svg, jpg, pdf")
	fs.IntVar(&size, "size", 1024, "lato PNG in pixel")
	fs.StringVar(&column, "column", "content", "colonna con il contenuto")
	fs.StringVar(&pattern, "pattern", "", "nome file, con variabili {{colonna}}")
	fs.BoolVar(&resume, "resume", false, "salta i file già generati")
	fs.BoolVar(&verify, "verify", false, "verifica ogni riga con i profili fotocamera e scarta quelle illeggibili")
	fs.StringVar(&verifyLevel, "verify-level", "normal", "severità della verifica: relaxed, normal o strict")
	fs.IntVar(&perPage, "pdf-per-page", 4, "QR per pagina nel PDF")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if csvPath == "" {
		return errors.New("specifica il file CSV con -csv")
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
	fmt.Printf("%s · %d riusciti, %d falliti, %d saltati\n", out, report.Succeeded, report.Failed, report.Skipped)
	if report.Failed > 0 {
		return fmt.Errorf("%d righe non valide: controlla report.csv", report.Failed)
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
		return "", errors.New("logo troppo grande (massimo 2 MB)")
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return "", errors.New("il logo deve essere un'immagine PNG, JPG, GIF o WebP")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
