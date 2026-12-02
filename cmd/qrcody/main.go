// Command qrcody è il binario unico di QRcody: genera QR da terminale,
// processa batch CSV, verifica immagini e avvia il server MCP per gli agenti.
//
//	qrcody gen "https://esempio.it" -o qr.png
//	qrcody batch -csv contatti.csv -o qr.zip
//	qrcody verify foto.png
//	qrcody mcp
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"

	"github.com/Ciuffetto288/QRCody/internal/applang"
	"github.com/Ciuffetto288/QRCody/internal/cliflags"
	"github.com/Ciuffetto288/QRCody/internal/generate"
	"github.com/Ciuffetto288/QRCody/internal/mcpserver"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

const version = "1.1.0"

func main() {
	log.SetOutput(os.Stderr)

	if lang := langFromArgs(os.Args[1:]); lang != "" {
		applang.Set(lang)
	}

	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "gen":
		err = runGen(os.Args[2:])
	case "batch":
		err = runBatch(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "calibrate":
		err = runCalibrate(os.Args[2:])
	case "mcp":
		err = mcpserver.Run(context.Background(), version)
	case "version", "-v", "--version":
		fmt.Printf("qrcody %s\n", version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "%s %q\n\n", applang.T("sottocomando sconosciuto:", "unknown subcommand:"), os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, applang.T("errore:", "error:"), err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, applang.T(`QRcody — QR offline, leggibili, per umani e agenti.

Uso:
  qrcody gen [opzioni] <contenuto>     genera un QR
  qrcody batch [opzioni]               CSV -> ZIP o PDF
  qrcody verify [opzioni] <immagine>   decodifica e valuta un'immagine
  qrcody calibrate [opzioni] <percorso> calibra su foto reali
  qrcody mcp                           server MCP su stdio per agenti AI
  qrcody version                       versione
  qrcody help                          questo aiuto

Esempi:
  qrcody gen "https://esempio.it" -o qr.png
  qrcody gen -format svg -shape rounded -frame "SCAN ME" "Ciao!"
  qrcody gen -preset ocean -verify "https://esempio.it"
  qrcody gen -template ristorante -o menu.png
  qrcody batch -csv contatti.csv -o qr.zip -pattern 'qr-{{nome}}'
  qrcody mcp

Per il set completo di flag storici: qrcody-cli (legacy).
`, `QRcody — offline, readable QR codes for humans and agents.

Usage:
  qrcody gen [options] <content>       generate one QR code
  qrcody batch [options]               CSV -> ZIP or PDF
  qrcody verify [options] <image>      decode and score an image
  qrcody calibrate [options] <path>    calibrate on real photos
  qrcody mcp                           MCP server over stdio for AI agents
  qrcody version                       version
  qrcody help                          this help

Examples:
  qrcody gen "https://example.com" -o qr.png
  qrcody gen -format svg -shape rounded -frame "SCAN ME" "Hello!"
  qrcody gen -preset ocean -verify "https://example.com"
  qrcody gen -template ristorante -o menu.png
  qrcody batch -csv contacts.csv -o qr.zip -pattern 'qr-{{name}}'
  qrcody mcp

For the full legacy flag set: qrcody-cli.
`))
}

func runGen(args []string) error {
	fs := flag.NewFlagSet("qrcody gen", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		content     string
		out         string
		format      string
		size        int
		mm          float64
		dpi         int
		preset      string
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

	var style qr.Style
	cliflags.Bind(fs, &style)

	fs.StringVar(&lang, "lang", applang.Current(), applang.T("lingua dei messaggi: it, en", "message language: it, en"))
	fs.StringVar(&content, "content", "", applang.T("contenuto da codificare (alternativa all'argomento)", "content to encode (alternative to the argument)"))
	fs.StringVar(&out, "o", "qrcode.png", applang.T("file di destinazione", "destination file"))
	fs.StringVar(&format, "format", "", applang.T("svg, png, pdf, jpg, tiff (dedotto da -o)", "svg, png, pdf, jpg, tiff (inferred from -o)"))
	fs.IntVar(&size, "size", 1024, applang.T("lato in pixel per PNG/JPG/TIFF", "pixel side for PNG/JPG/TIFF"))
	fs.Float64Var(&mm, "mm", 0, applang.T("larghezza di stampa in millimetri", "print width in millimeters"))
	fs.IntVar(&dpi, "dpi", 300, applang.T("DPI per il calcolo in millimetri", "DPI for millimeter calculation"))
	fs.StringVar(&preset, "preset", "", applang.T("stile pronto: classic, minimal, soft, ocean, violet, gold, mint, neon, rings", "ready style: classic, minimal, soft, ocean, violet, gold, mint, neon, rings"))
	fs.StringVar(&logoPath, "logo", "", applang.T("immagine da inserire al centro", "image to place in the center"))
	fs.StringVar(&maskPath, "mask", "", applang.T("maschera PNG in scala di grigi per il Motore creativo", "grayscale PNG mask for the creative engine"))
	fs.BoolVar(&verify, "verify", false, applang.T("verifica con i profili fotocamera e blocca l'export se non leggibile", "check with camera profiles and block export if unreadable"))
	fs.StringVar(&verifyLevel, "verify-level", "normal", applang.T("severità della verifica: relaxed, normal o strict", "check severity: relaxed, normal or strict"))
	fs.BoolVar(&margins, "margins", false, applang.T("stima larghezza minima, qualità JPEG minima e dimensione di stampa consigliata", "estimate minimum width, minimum JPEG quality and recommended print size"))
	fs.StringVar(&reportPath, "report", "", applang.T("scrive un report diagnostico JSON (usa - per stdout)", "write a JSON diagnostic report (use - for stdout)"))
	fs.IntVar(&perPage, "pdf-per-page", 4, applang.T("QR per pagina nel PDF (1,2,4,6,9,12,16,24)", "QR codes per PDF page (1,2,4,6,9,12,16,24)"))
	fs.StringVar(&pageSize, "pdf-page", "A4", applang.T("formato pagina PDF: A4, A3, A5, Letter, Legal", "PDF page size: A4, A3, A5, Letter, Legal"))
	fs.BoolVar(&pdfLabel, "pdf-labels", true, applang.T("didascalia sotto i QR nel PDF", "caption below the QR codes in the PDF"))
	fs.BoolVar(&pdfCrop, "pdf-crop", true, applang.T("segni di taglio nel PDF", "crop marks in the PDF"))
	fs.StringVar(&pdfTitle, "pdf-title", "", applang.T("titolo del documento PDF", "PDF document title"))
	fs.BoolVar(&pdfVector, "pdf-vector", true, applang.T("PDF vettoriale quando lo stile lo consente", "vector PDF when the style allows it"))
	fs.StringVar(&calibrate, "calibrate", "", applang.T("calibra su foto reali: file o cartella di immagini", "calibrate on real photos: image file or folder"))
	fs.StringVar(&calibReport, "calibrate-report", "", applang.T("scrive il report di calibrazione JSON (usa - per stdout)", "write the JSON calibration report (use - for stdout)"))
	fs.StringVar(&templateID, "template", "", applang.T("modello di settore (es. ristorante): imposta contenuto e stile", "industry template (e.g. restaurant): sets content and style"))
	fs.BoolVar(&engineStats, "engine-stats", false, applang.T("stampa i tempi degli stage del motore grafico", "print graphics engine stage timings"))

	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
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
			return fmt.Errorf(applang.T("modello sconosciuto: %s", "unknown template: %s"), templateID)
		}
		if payload == "" {
			payload, _ = tpl.Content.Payload()
		}
		templateStyle = &tpl.Style
	}
	if payload == "" {
		fs.Usage()
		return errors.New(applang.T("specifica un contenuto da codificare", "specify content to encode"))
	}

	if preset != "" {
		p, ok := generate.FindPreset(preset)
		if !ok {
			return fmt.Errorf(applang.T("preset sconosciuto: %s", "unknown preset: %s"), preset)
		}
		style = p
	} else if templateStyle != nil && reflect.DeepEqual(style, qr.DefaultStyle()) {
		style = *templateStyle
	}

	if logoPath != "" {
		data, err := generate.ImageDataURL(logoPath)
		if err != nil {
			return err
		}
		style.Logo.Enabled = true
		style.Logo.Data = data
	}
	if maskPath != "" {
		data, err := generate.ImageDataURL(maskPath)
		if err != nil {
			return err
		}
		style.Creative.Enabled = true
		style.Creative.Mask = data
	}
	if strings.TrimSpace(style.Frame.Text) != "" || strings.TrimSpace(style.Frame.Subtitle) != "" {
		style.Frame.Enabled = true
	}
	style.Normalize()

	size = generate.ResolveSize(size, mm, dpi)

	if engineStats {
		profile, err := qr.AnalyzeEngine(payload, style, size)
		if err != nil {
			return err
		}
		tiles := profile.Tiles
		if tiles < 1 {
			tiles = 1
		}
		fmt.Fprintf(os.Stderr, applang.T("motore: %dx%d px, supersampling %dx, %d core, %d tile, %.1f ms, %d moduli\n", "engine: %dx%d px, supersampling %dx, %d core, %d tile, %.1f ms, %d modules\n"),
			profile.Width, profile.Height, profile.Supersample, profile.Workers, tiles,
			profile.TotalMillis, profile.Modules)
		for _, stage := range profile.Stages {
			fmt.Fprintf(os.Stderr, "  %-10s %.1f ms\n", stage.Name, stage.Millis)
		}
		for _, warning := range profile.Warnings {
			fmt.Fprintf(os.Stderr, "  warning: %s\n", warning)
		}
	}

	if margins {
		report, err := qr.AnalyzeMargins(payload, style)
		if err != nil {
			return err
		}
		if !report.OK {
			fmt.Fprintln(os.Stderr, applang.T("margini: il codice non è leggibile con la degradazione di riferimento", "margins: the code is not readable with the reference degradation"))
		} else {
			fmt.Fprintf(os.Stderr, applang.T("margini: minimo %d px (%.1f px/modulo), consigliato %d px (%.1f mm a 300 DPI), JPEG >= %d, riduzione max %d%%\n", "margins: minimum %d px (%.1f px/module), recommended %d px (%.1f mm at 300 DPI), JPEG >= %d, max reduction %d%%\n"),
				report.MinWidth, report.MinModulePx, report.ComfortWidth, report.ComfortPrintMM, report.MinJPEG, report.Shrink)
		}
		for _, note := range report.Notes {
			fmt.Fprintln(os.Stderr, "  - "+note)
		}
	}

	if reportPath != "" {
		diagnostics, err := qr.BuildDiagnosticsLevel(payload, style, size, mm, dpi, verifyLevel)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(diagnostics, "", "  ")
		if err != nil {
			return err
		}
		if reportPath == "-" {
			fmt.Println(string(data))
		} else if err := os.WriteFile(reportPath, data, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, applang.T("diagnostica: %s\n", "diagnostics: %s\n"), diagnostics.Summary)
	}

	verifyMode := "off"
	if verify {
		verifyMode = "strict"
	}

	result, err := generate.Generate(context.Background(), generate.Request{
		Payload:     payload,
		Style:       style,
		Format:      format,
		Size:        size,
		MM:          mm,
		DPI:         dpi,
		Verify:      verifyMode,
		VerifyLevel: verifyLevel,
		PDF: qr.PDFOptions{
			PerPage: perPage, PageSize: pageSize, Label: pdfLabel,
			CropMarks: pdfCrop, Title: pdfTitle, DPI: dpi, Vector: pdfVector,
		},
		OutputPath: out,
	})
	if result != nil && result.Camera != nil {
		fmt.Fprintf(os.Stderr, applang.T("verifica fotocamera: punteggio %d (%s), %d profili leggibili\n", "camera check: score %d (%s), %d readable profiles\n"),
			result.Camera.Score, result.Camera.Grade, result.Camera.Readable)
	}
	if err != nil {
		return err
	}

	fmt.Printf("%s · %s · %d byte · %d/%s\n", result.Path, result.Format, len(result.Bytes), result.Score, result.Grade)
	return nil
}

func runBatch(args []string) error {
	fs := flag.NewFlagSet("qrcody batch", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		csvPath     string
		out         string
		format      string
		size        int
		preset      string
		column      string
		pattern     string
		resume      bool
		verify      bool
		verifyLevel string
		perPage     int
		lang        string
	)

	var style qr.Style
	cliflags.Bind(fs, &style)

	fs.StringVar(&lang, "lang", applang.Current(), applang.T("lingua dei messaggi: it, en", "message language: it, en"))
	fs.StringVar(&csvPath, "csv", "", applang.T("file CSV di input", "input CSV file"))
	fs.StringVar(&out, "o", "qrcody-batch.zip", applang.T("file di output (ZIP o PDF)", "output file (ZIP or PDF)"))
	fs.StringVar(&format, "format", "both", "both, png, svg, jpg, pdf")
	fs.IntVar(&size, "size", 1024, applang.T("lato PNG in pixel", "PNG side in pixels"))
	fs.StringVar(&preset, "preset", "", applang.T("stile pronto per tutte le righe", "ready style for every row"))
	fs.StringVar(&column, "column", "content", applang.T("colonna con il contenuto", "content column"))
	fs.StringVar(&pattern, "pattern", "", applang.T("nome file, con variabili {{colonna}}", "file name, with {{column}} variables"))
	fs.BoolVar(&resume, "resume", false, applang.T("salta i file già generati", "skip files already generated"))
	fs.BoolVar(&verify, "verify", false, applang.T("verifica ogni riga con i profili fotocamera e scarta quelle illeggibili", "check every row with camera profiles and skip unreadable ones"))
	fs.StringVar(&verifyLevel, "verify-level", "normal", applang.T("severità della verifica: relaxed, normal o strict", "check severity: relaxed, normal or strict"))
	fs.IntVar(&perPage, "pdf-per-page", 4, applang.T("QR per pagina nel PDF", "QR codes per PDF page"))

	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		return err
	}
	applang.Set(lang)

	if csvPath == "" {
		return errors.New(applang.T("specifica il file CSV con -csv", "specify the CSV file with -csv"))
	}
	if preset != "" {
		p, ok := generate.FindPreset(preset)
		if !ok {
			return fmt.Errorf(applang.T("preset sconosciuto: %s", "unknown preset: %s"), preset)
		}
		style = p
	}

	pdf := qr.DefaultPDFOptions()
	pdf.PerPage = perPage

	result, err := generate.RunBatch(generate.BatchRequest{
		CSVPath:         csvPath,
		Style:           style,
		Format:          format,
		Size:            size,
		ContentColumn:   column,
		FilenamePattern: pattern,
		Resume:          resume,
		Verify:          verify,
		VerifyLevel:     verifyLevel,
		PDF:             pdf,
		OutputPath:      out,
	})
	if err != nil {
		return err
	}

	fmt.Printf(applang.T("%s · %d riusciti, %d falliti, %d saltati\n", "%s · %d succeeded, %d failed, %d skipped\n"),
		result.Path, result.Report.Succeeded, result.Report.Failed, result.Report.Skipped)
	if result.Report.Failed > 0 {
		return fmt.Errorf(applang.T("%d righe non valide: controlla report.csv", "%d invalid rows: check report.csv"), result.Report.Failed)
	}
	return nil
}

func runVerify(args []string) error {
	fs := flag.NewFlagSet("qrcody verify", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		level  string
		asJSON bool
	)
	fs.StringVar(&level, "level", "normal", applang.T("severità: relaxed, normal o strict", "severity: relaxed, normal or strict"))
	fs.BoolVar(&asJSON, "json", false, applang.T("stampa il report completo in JSON", "print the full JSON report"))
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(applang.T("specifica un'immagine da verificare", "specify an image to verify"))
	}

	report, err := generate.ScanFile(fs.Arg(0), level)
	if err != nil {
		return err
	}
	if asJSON {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
	} else {
		fmt.Printf("%s · %s · %d/%s · %d profili leggibili\n", fs.Arg(0), report.Summary(), report.Score, report.Grade, report.Readable)
		if report.Text != "" {
			fmt.Printf("%s %s\n", applang.T("contenuto:", "content:"), report.Text)
		}
		for _, warning := range report.Warnings {
			fmt.Println("  - " + warning)
		}
	}
	if !report.OK {
		return errors.New(applang.T("il codice non è leggibile", "the code is not readable"))
	}
	return nil
}

func runCalibrate(args []string) error {
	fs := flag.NewFlagSet("qrcody calibrate", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var reportPath string
	fs.StringVar(&reportPath, "report", "", applang.T("scrive il report JSON (usa - per stdout)", "write the JSON report (use - for stdout)"))
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(applang.T("specifica una foto o una cartella", "specify a photo or a directory"))
	}
	return runCalibration(fs.Arg(0), reportPath)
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
	fmt.Printf(applang.T("calibrazione: %s\n", "calibration: %s\n"), report.Summary)
	fmt.Printf(applang.T("severità consigliata: %s\n", "recommended severity: %s\n"), report.SuggestedLevel)
	for _, note := range report.Notes {
		fmt.Printf("  - %s\n", note)
	}
	return nil
}

// reorderArgs sposta gli argomenti posizionali in fondo, così il pacchetto
// flag non interrompe l'analisi quando il contenuto precede le opzioni
// (es. "qrcody gen https://esempio.it -o qr.png").
func reorderArgs(fs *flag.FlagSet, args []string) []string {
	var flags, positional []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			positional = append(positional, arg)
			continue
		}

		name := strings.TrimLeft(arg, "-")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			flags = append(flags, arg)
			continue
		}

		f := fs.Lookup(name)
		flags = append(flags, arg)
		if f == nil || !takesValue(f.Value) {
			continue
		}
		if i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}

	return append(flags, positional...)
}

// takesValue indica se un flag consuma l'argomento successivo.
func takesValue(value flag.Value) bool {
	if b, ok := value.(interface{ IsBoolFlag() bool }); ok {
		return !b.IsBoolFlag()
	}
	return true
}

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
