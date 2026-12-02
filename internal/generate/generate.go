// Package generate è il core condiviso da CLI e server MCP: risolve il
// contenuto, applica lo stile, verifica la leggibilità e produce i byte del
// file. Non conosce né i flag da terminale né il protocollo MCP.
package generate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// Request descrive una singola generazione.
type Request struct {
	Payload  string
	Content  *qr.Content
	Style    qr.Style
	Format   string // png | svg | pdf | jpg | tiff (vuoto: dedotto da OutputPath)
	Size     int    // lato in pixel per i formati raster
	MM       float64
	DPI      int
	LogoData string // data URL
	MaskData string // data URL
	Verify   string // off | warn | strict (vuoto = off)
	// VerifyLevel è la severità della verifica: relaxed | normal | strict.
	VerifyLevel string
	PDF         qr.PDFOptions
	OutputPath  string // vuoto: non scrive su disco
}

// Result è l'esito di una generazione.
type Result struct {
	Format   string
	MIME     string
	Ext      string
	Bytes    []byte
	Path     string
	Payload  string
	Score    int
	Grade    string
	Warnings []string
	Camera   *qr.ScanReport
	Margins  *qr.MarginReport
	Modules  int
	Version  int
	ECC      string
	Width    int
	Height   int
}

// Generate produce un QR secondo la richiesta.
func Generate(ctx context.Context, req Request) (*Result, error) {
	payload, err := Payload(req.Payload, req.Content)
	if err != nil {
		return nil, err
	}

	style := req.Style
	style.Normalize()

	format := ResolveFormat(req.Format, req.OutputPath)
	if !ValidFormat(format) {
		return nil, fmt.Errorf("unsupported format: %s", format)
	}

	size := ResolveSize(req.Size, req.MM, req.DPI)

	res := &Result{
		Format:  format,
		MIME:    MIME(format),
		Ext:     Ext(format),
		Payload: payload,
		ECC:     style.ECC,
	}

	verify := NormalizeVerify(req.Verify)
	verified := verify != "off"
	if verified {
		report, err := qr.CameraCheckLevel(payload, style, 720, req.VerifyLevel)
		if err != nil {
			return res, err
		}
		res.Camera = report
		res.Score = report.Score
		res.Grade = report.Grade
		res.Warnings = append(res.Warnings, report.Warnings...)
		if verify == "strict" && !report.OK {
			return res, fmt.Errorf("QR code is not readable (score %d): %s", report.Score, strings.Join(report.Warnings, "; "))
		}
	}

	var (
		render *qr.Result
		data   []byte
	)

	switch format {
	case "svg":
		render, err = qr.RenderSVGContext(ctx, payload, style, size)
		if err == nil {
			data = []byte(render.SVG)
		}
	case "png":
		render, data, err = qr.RenderPNGContext(ctx, payload, style, size)
	case "jpg", "tiff":
		var pngData []byte
		render, pngData, err = qr.RenderPNGContext(ctx, payload, style, size)
		if err == nil {
			data, err = qr.EncodeRaster(pngData, format, style.BG)
		}
	case "pdf":
		opt := req.PDF
		if opt.PerPage == 0 {
			opt = qr.DefaultPDFOptions()
		}
		if opt.DPI <= 0 {
			opt.DPI = 300
		}
		data, err = qr.RenderPDF(payload, style, opt)
		if err == nil {
			render, err = renderMeta(payload, style, size)
		}
	}
	if err != nil {
		return res, err
	}

	res.Bytes = data
	if render != nil {
		res.Width = render.Width
		res.Height = render.Height
		res.Modules = render.TotalModules
		res.Version = render.Version
		if render.ECC != "" {
			res.ECC = render.ECC
		}
		if !verified && render.Matrix != nil {
			res.Score = style.Score(render.Matrix)
			res.Grade = qr.ScoreGrade(res.Score)
		}
		for _, w := range render.Warnings {
			if !verified {
				res.Warnings = appendUnique(res.Warnings, w.Message)
			}
		}
	}
	if res.Grade == "" {
		res.Grade = qr.ScoreGrade(res.Score)
	}

	if req.OutputPath != "" {
		if dir := filepath.Dir(req.OutputPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return res, err
			}
		}
		if err := os.WriteFile(req.OutputPath, data, 0o644); err != nil {
			return res, err
		}
		res.Path = req.OutputPath
	}

	return res, nil
}

// renderMeta recupera la matrice per calcolare punteggio e metadati anche per
// i formati che non restituiscono un qr.Result (PDF).
func renderMeta(payload string, style qr.Style, size int) (*qr.Result, error) {
	m, err := qr.Encode(payload, style.ECC)
	if err != nil {
		return nil, err
	}
	return &qr.Result{
		Matrix:       m,
		Content:      payload,
		TotalModules: m.Size,
		Version:      m.Version,
		ECC:          style.ECC,
		Width:        size,
		Height:       size,
	}, nil
}

// Payload risolve il testo da codificare a partire da una stringa o da un
// contenuto tipizzato.
func Payload(raw string, content *qr.Content) (string, error) {
	if content != nil {
		if strings.TrimSpace(content.Type) == "" {
			return "", errors.New("content.type is required")
		}
		return content.Payload()
	}
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("content is empty")
	}
	return raw, nil
}

// ResolveFormat deduce il formato dall'estensione quando non è indicato.
func ResolveFormat(format, out string) string {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		switch strings.ToLower(filepath.Ext(out)) {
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

// ValidFormat indica se il formato è supportato.
func ValidFormat(format string) bool {
	switch format {
	case "png", "svg", "pdf", "jpg", "tiff":
		return true
	}
	return false
}

// ResolveSize calcola il lato in pixel da millimetri e DPI, con limiti sani.
func ResolveSize(size int, mm float64, dpi int) int {
	if mm > 0 {
		if dpi <= 0 {
			dpi = 300
		}
		size = int(mm/25.4*float64(dpi) + 0.5)
	}
	if size < 64 {
		size = 1024
	}
	if size > 6000 {
		size = 6000
	}
	return size
}

// NormalizeVerify riporta la modalità di verifica ai valori ammessi.
func NormalizeVerify(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "off", "none", "false":
		return "off"
	case "warn", "warning":
		return "warn"
	case "strict", "block", "error":
		return "strict"
	default:
		return "warn"
	}
}

// MIME restituisce il tipo MIME del formato.
func MIME(format string) string {
	switch format {
	case "svg":
		return "image/svg+xml"
	case "pdf":
		return "application/pdf"
	case "jpg":
		return "image/jpeg"
	case "tiff":
		return "image/tiff"
	default:
		return "image/png"
	}
}

// Ext restituisce l'estensione del formato.
func Ext(format string) string {
	switch format {
	case "jpg":
		return ".jpg"
	case "tiff":
		return ".tiff"
	default:
		return "." + format
	}
}

func appendUnique(list []string, values ...string) []string {
	for _, v := range values {
		if v == "" {
			continue
		}
		found := false
		for _, existing := range list {
			if existing == v {
				found = true
				break
			}
		}
		if !found {
			list = append(list, v)
		}
	}
	return list
}
