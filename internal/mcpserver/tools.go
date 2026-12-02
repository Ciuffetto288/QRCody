package mcpserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Ciuffetto288/QRCody/internal/generate"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// ---------------------------------------------------------------------------
// Input e output dei tool
// ---------------------------------------------------------------------------

type generateInput struct {
	Content string         `json:"content,omitempty" jsonschema:"Text or URL to encode. Use either content or data."`
	Data    map[string]any `json:"data,omitempty" jsonschema:"Typed content object with a type field: url, text, wifi, vcard, email, sms, tel, geo, event, social, crypto, whatsapp or payment. Partial fields are allowed."`

	Preset   string         `json:"preset,omitempty" jsonschema:"Ready style: classic, minimal, soft, ocean, violet, gold, mint, neon, rings."`
	Template string         `json:"template,omitempty" jsonschema:"Industry template id from qrcody://templates."`
	Style    map[string]any `json:"style,omitempty" jsonschema:"Partial qr.Style override; only the fields you want to change."`

	Format string  `json:"format,omitempty" jsonschema:"png, svg, pdf, jpg or tiff. Inferred from output when omitted."`
	Size   int     `json:"size,omitempty" jsonschema:"Raster side in pixels (default 1024, max 6000)."`
	MM     float64 `json:"mm,omitempty" jsonschema:"Print width in millimeters; overrides size."`
	DPI    int     `json:"dpi,omitempty" jsonschema:"DPI used with mm (default 300)."`

	Verify      string `json:"verify,omitempty" jsonschema:"off, warn or strict. Default warn: write the file but report unreadable codes. strict fails instead."`
	VerifyLevel string `json:"verify_level,omitempty" jsonschema:"relaxed, normal or strict camera severity (default normal)."`

	Output      string `json:"output,omitempty" jsonschema:"Destination file. Defaults to a deterministic file under the OS temp directory."`
	LogoPath    string `json:"logo,omitempty" jsonschema:"Local image path for the center logo."`
	MaskPath    string `json:"mask,omitempty" jsonschema:"Local grayscale PNG path for the creative mask."`
	ReturnImage *bool  `json:"return_image,omitempty" jsonschema:"Embed the rendered image in the response (default true for png/jpg)."`

	PDF *pdfInput `json:"pdf,omitempty" jsonschema:"PDF layout, used when format is pdf."`
}

type pdfInput struct {
	PerPage   int    `json:"per_page,omitempty" jsonschema:"QR codes per page: 1, 2, 4, 6, 9, 12, 16, 24."`
	PageSize  string `json:"page_size,omitempty" jsonschema:"A4, A3, A5, Letter or Legal."`
	Label     *bool  `json:"label,omitempty" jsonschema:"Caption below each QR code."`
	CropMarks *bool  `json:"crop_marks,omitempty" jsonschema:"Draw crop marks."`
	Title     string `json:"title,omitempty" jsonschema:"Document title."`
	Vector    *bool  `json:"vector,omitempty" jsonschema:"Vector PDF when the style allows it."`
}

type generateOutput struct {
	Path          string   `json:"path"`
	Format        string   `json:"format"`
	MIMEType      string   `json:"mimeType"`
	Bytes         int      `json:"bytes"`
	Payload       string   `json:"payload"`
	Score         int      `json:"score"`
	Grade         string   `json:"grade"`
	CameraOK      bool     `json:"cameraOk"`
	Readable      int      `json:"readableProfiles"`
	Warnings      []string `json:"warnings,omitempty"`
	Modules       int      `json:"modules"`
	QRVersion     int      `json:"qrVersion"`
	ECC           string   `json:"ecc"`
	Width         int      `json:"width"`
	Height        int      `json:"height"`
	ImageIncluded bool     `json:"imageIncluded"`
}

type checkInput struct {
	Content     string         `json:"content,omitempty" jsonschema:"Text or URL to check. Use either content or data."`
	Data        map[string]any `json:"data,omitempty" jsonschema:"Typed content object to check."`
	Preset      string         `json:"preset,omitempty" jsonschema:"Ready style to check."`
	Template    string         `json:"template,omitempty" jsonschema:"Industry template id."`
	Style       map[string]any `json:"style,omitempty" jsonschema:"Partial qr.Style override."`
	Size        int            `json:"size,omitempty" jsonschema:"Reference raster side in pixels (default 1024)."`
	MM          float64        `json:"mm,omitempty" jsonschema:"Print width in millimeters."`
	DPI         int            `json:"dpi,omitempty" jsonschema:"DPI used with mm (default 300)."`
	VerifyLevel string         `json:"verify_level,omitempty" jsonschema:"relaxed, normal or strict (default normal)."`
}

type checkOutput struct {
	OK             bool               `json:"ok"`
	Score          int                `json:"score"`
	Grade          string             `json:"grade"`
	Summary        string             `json:"summary"`
	Recommendation string             `json:"recommendation,omitempty"`
	Warnings       []qr.Warning       `json:"warnings,omitempty"`
	Camera         *qr.ScanReport     `json:"camera"`
	Margins        *qr.MarginReport   `json:"margins,omitempty"`
	Print          qr.PrintAssessment `json:"print"`
	Modules        int                `json:"modules"`
	QRVersion      int                `json:"qrVersion"`
	ECC            string             `json:"ecc"`
	Size           int                `json:"size"`
}

type fixInput struct {
	Content     string         `json:"content,omitempty" jsonschema:"Text or URL to fix. Use either content or data."`
	Data        map[string]any `json:"data,omitempty" jsonschema:"Typed content object to fix."`
	Preset      string         `json:"preset,omitempty" jsonschema:"Ready style to fix."`
	Template    string         `json:"template,omitempty" jsonschema:"Industry template id."`
	Style       map[string]any `json:"style,omitempty" jsonschema:"Partial qr.Style override to fix."`
	Size        int            `json:"size,omitempty" jsonschema:"Reference raster side in pixels (default 1024)."`
	VerifyLevel string         `json:"verify_level,omitempty" jsonschema:"relaxed, normal or strict (default normal)."`
	Generate    bool           `json:"generate,omitempty" jsonschema:"Also render the corrected QR and return its path."`
	Output      string         `json:"output,omitempty" jsonschema:"Destination file when generate is true."`
	Format      string         `json:"format,omitempty" jsonschema:"Output format when generate is true (default png)."`
}

type fixOutput struct {
	Changed  bool            `json:"changed"`
	Changes  []string        `json:"changes,omitempty"`
	OK       bool            `json:"ok"`
	Score    int             `json:"score"`
	Grade    string          `json:"grade"`
	Message  string          `json:"message"`
	Style    qr.Style        `json:"style"`
	Warnings []string        `json:"warnings,omitempty"`
	Result   *generateOutput `json:"result,omitempty"`
}

type scanInput struct {
	Image       string `json:"image" jsonschema:"Local path to a PNG, JPG, GIF or TIFF image containing a QR code."`
	Expected    string `json:"expected,omitempty" jsonschema:"Optional expected content; adds a mismatch check."`
	VerifyLevel string `json:"verify_level,omitempty" jsonschema:"relaxed, normal or strict (default normal)."`
}

type scanOutput struct {
	OK         bool     `json:"ok"`
	Score      int      `json:"score"`
	Grade      string   `json:"grade"`
	Text       string   `json:"text"`
	Expected   string   `json:"expected,omitempty"`
	Match      bool     `json:"match"`
	ECC        string   `json:"ecc,omitempty"`
	Readable   int      `json:"readableProfiles"`
	Warnings   []string `json:"warnings,omitempty"`
	Diagnosis  string   `json:"diagnosis,omitempty"`
	Confidence int      `json:"confidence"`
}

type batchInput struct {
	CSV     string `json:"csv,omitempty" jsonschema:"Inline CSV content. Use either csv or csv_path."`
	CSVPath string `json:"csv_path,omitempty" jsonschema:"Path to a CSV file."`

	Preset   string         `json:"preset,omitempty" jsonschema:"Ready style for every row."`
	Template string         `json:"template,omitempty" jsonschema:"Industry template id for every row."`
	Style    map[string]any `json:"style,omitempty" jsonschema:"Partial qr.Style override for every row."`

	Format  string `json:"format,omitempty" jsonschema:"both, png, svg, jpg or pdf (default both)."`
	Size    int    `json:"size,omitempty" jsonschema:"PNG side in pixels (default 1024)."`
	Column  string `json:"content_column,omitempty" jsonschema:"CSV column holding the content (default content)."`
	Pattern string `json:"filename_pattern,omitempty" jsonschema:"File name pattern with {{column}} variables."`
	Resume  bool   `json:"resume,omitempty" jsonschema:"Skip files already generated."`
	Verify  bool   `json:"verify,omitempty" jsonschema:"Check every row with camera profiles and skip unreadable ones."`
	Output  string `json:"output" jsonschema:"Destination ZIP or PDF."`

	PDF *pdfInput `json:"pdf,omitempty" jsonschema:"PDF layout, used when format is pdf."`
}

type batchOutput struct {
	Path      string       `json:"path"`
	Bytes     int          `json:"bytes"`
	Total     int          `json:"total"`
	Succeeded int          `json:"succeeded"`
	Failed    int          `json:"failed"`
	Skipped   int          `json:"skipped"`
	Rows      []rowSummary `json:"rows,omitempty"`
}

type rowSummary struct {
	Row      int    `json:"row"`
	Filename string `json:"filename"`
	OK       bool   `json:"ok"`
	Skipped  bool   `json:"skipped,omitempty"`
	Error    string `json:"error,omitempty"`
	Score    int    `json:"score,omitempty"`
	Grade    string `json:"grade,omitempty"`
}

// ---------------------------------------------------------------------------
// Registrazione
// ---------------------------------------------------------------------------

func registerTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:  "generate_qr",
		Title: "Generate QR code",
		Description: "Generate one QR code locally (PNG, SVG, PDF, JPG or TIFF) and verify its readability. " +
			"Accepts plain content or typed data (wifi, vcard, event, payment...). Returns the file path, score, grade and warnings. " +
			"Verification defaults to warn: the file is written even when the score is low. Use strict to fail instead.",
	}, generateQR)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "check_qr",
		Title: "Check QR readability",
		Description: "Run the full diagnostic on a style and content without writing files: camera profiles, margins, " +
			"minimum print size, JPEG quality and print assessment. Use it before generating or when a score is low.",
	}, checkQR)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "fix_qr",
		Title: "Fix an unreadable QR",
		Description: "Progressively repair a risky style (contrast, quiet zone, density, logo, effects) and re-verify it. " +
			"Returns the corrected style; pass it back to generate_qr, or set generate=true to render it immediately.",
	}, fixQR)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "scan_qr",
		Title: "Scan a QR image",
		Description: "Decode and score a local QR image (PNG, JPG, GIF, TIFF). Useful to validate a designer's export " +
			"or a photo before printing.",
	}, scanQR)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "generate_batch",
		Title: "Generate QR codes from CSV",
		Description: "Generate many QR codes from inline CSV or a CSV file and pack them into a ZIP (or lay them out in a PDF). " +
			"Returns per-row results, including failures.",
	}, generateBatch)
}

// ---------------------------------------------------------------------------
// Implementazioni
// ---------------------------------------------------------------------------

func generateQR(ctx context.Context, _ *mcp.CallToolRequest, in generateInput) (*mcp.CallToolResult, generateOutput, error) {
	var out generateOutput

	payload, err := resolvePayload(in.Content, in.Data)
	if err != nil {
		return nil, out, err
	}
	style, err := generate.ResolveStyle(in.Preset, in.Style, in.Template)
	if err != nil {
		return nil, out, err
	}
	if err := applyAssets(&style, in.LogoPath, in.MaskPath); err != nil {
		return nil, out, err
	}

	format := generate.ResolveFormat(in.Format, in.Output)
	if !generate.ValidFormat(format) {
		return nil, out, fmt.Errorf("unsupported format %q", format)
	}
	output := in.Output
	if output == "" {
		output = defaultPath(payload, style, format)
	}

	verify := strings.TrimSpace(in.Verify)
	if verify == "" {
		verify = "warn"
	}

	req := generate.Request{
		Payload:     payload,
		Style:       style,
		Format:      format,
		Size:        in.Size,
		MM:          in.MM,
		DPI:         in.DPI,
		Verify:      verify,
		VerifyLevel: in.VerifyLevel,
		OutputPath:  output,
	}
	if in.PDF != nil {
		req.PDF = in.PDF.options()
	}

	res, err := generate.Generate(ctx, req)
	if res != nil {
		out = summarize(res)
	}
	if err != nil {
		return nil, out, err
	}

	content := []mcp.Content{&mcp.TextContent{Text: describe(res)}}
	if wantImage(in.ReturnImage, res) && len(res.Bytes) <= 8<<20 {
		content = append(content, &mcp.ImageContent{MIMEType: res.MIME, Data: res.Bytes})
		out.ImageIncluded = true
	}

	return &mcp.CallToolResult{Content: content}, out, nil
}

func checkQR(_ context.Context, _ *mcp.CallToolRequest, in checkInput) (*mcp.CallToolResult, checkOutput, error) {
	var out checkOutput

	payload, err := resolvePayload(in.Content, in.Data)
	if err != nil {
		return nil, out, err
	}
	style, err := generate.ResolveStyle(in.Preset, in.Style, in.Template)
	if err != nil {
		return nil, out, err
	}

	size := in.Size
	if size <= 0 {
		size = 1024
	}
	level := in.VerifyLevel
	if strings.TrimSpace(level) == "" {
		level = "normal"
	}

	diag, err := qr.BuildDiagnosticsLevel(payload, style, size, in.MM, in.DPI, level)
	if err != nil {
		return nil, out, err
	}

	out = checkOutput{
		Summary:        diag.Summary,
		Recommendation: diag.Recommendation,
		Warnings:       diag.Warnings,
		Camera:         diag.Camera,
		Margins:        diag.Margins,
		Print:          diag.Print,
		Modules:        diag.Modules,
		QRVersion:      diag.QRVersion,
		ECC:            diag.ECC,
		Size:           diag.Size,
	}
	if diag.Camera != nil {
		out.OK = diag.Camera.OK
		out.Score = diag.Camera.Score
		out.Grade = diag.Camera.Grade
	}

	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: diag.Summary}}}, out, nil
}

func fixQR(ctx context.Context, _ *mcp.CallToolRequest, in fixInput) (*mcp.CallToolResult, fixOutput, error) {
	var out fixOutput

	payload, err := resolvePayload(in.Content, in.Data)
	if err != nil {
		return nil, out, err
	}
	style, err := generate.ResolveStyle(in.Preset, in.Style, in.Template)
	if err != nil {
		return nil, out, err
	}

	size := in.Size
	if size <= 0 {
		size = 1024
	}
	fix, err := qr.SuggestFix(payload, style, size)
	if err != nil {
		return nil, out, err
	}
	if fix.Report != nil && strings.TrimSpace(in.VerifyLevel) != "" {
		// Re-run the suggestion at the requested severity when it differs.
		if report, rerr := qr.CameraCheckLevel(payload, fix.Style, size, in.VerifyLevel); rerr == nil {
			fix.Report = report
			fix.Score = report.Score
			fix.Grade = report.Grade
			fix.OK = report.OK
		}
	}

	out = fixOutput{
		Changed: len(fix.Changes) > 0,
		Changes: fix.Changes,
		OK:      fix.OK,
		Score:   fix.Score,
		Grade:   fix.Grade,
		Message: fix.Message,
		Style:   fix.Style,
	}
	if fix.Report != nil {
		out.Warnings = fix.Report.Warnings
	}

	text := fmt.Sprintf("Corrected style: score %d (%s). %s", fix.Score, fix.Grade, fix.Message)
	if len(fix.Changes) > 0 {
		text += " Changes: " + strings.Join(fix.Changes, "; ") + "."
	}

	if in.Generate {
		format := generate.ResolveFormat(in.Format, in.Output)
		output := in.Output
		if output == "" {
			output = defaultPath(payload, fix.Style, format)
		}
		res, err := generate.Generate(ctx, generate.Request{
			Payload:    payload,
			Style:      fix.Style,
			Format:     format,
			Size:       size,
			Verify:     "warn",
			OutputPath: output,
		})
		if err != nil {
			return nil, out, err
		}
		summary := summarize(res)
		out.Result = &summary
		text += " Written to " + res.Path + "."
	}

	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, out, nil
}

func scanQR(_ context.Context, _ *mcp.CallToolRequest, in scanInput) (*mcp.CallToolResult, scanOutput, error) {
	var out scanOutput
	if strings.TrimSpace(in.Image) == "" {
		return nil, out, errors.New("image is required")
	}

	report, err := generate.ScanFile(in.Image, in.VerifyLevel)
	if err != nil {
		return nil, out, err
	}

	match := true
	if strings.TrimSpace(in.Expected) != "" {
		match = strings.TrimSpace(report.Text) == strings.TrimSpace(in.Expected)
	}
	out = scanOutput{
		OK:         report.OK,
		Score:      report.Score,
		Grade:      report.Grade,
		Text:       report.Text,
		Expected:   in.Expected,
		Match:      match,
		ECC:        report.ECC,
		Readable:   report.Readable,
		Warnings:   report.Warnings,
		Diagnosis:  report.Diagnosis,
		Confidence: report.Confidence,
	}

	text := fmt.Sprintf("Scan %s: score %d (%s), %d readable profiles.", in.Image, report.Score, report.Grade, report.Readable)
	if report.Text != "" {
		text += " Content: " + report.Text
	}
	if !match {
		text += " Content does not match the expected value."
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, out, nil
}

func generateBatch(_ context.Context, _ *mcp.CallToolRequest, in batchInput) (*mcp.CallToolResult, batchOutput, error) {
	var out batchOutput

	if strings.TrimSpace(in.CSV) == "" && strings.TrimSpace(in.CSVPath) == "" {
		return nil, out, errors.New("csv or csv_path is required")
	}
	style, err := generate.ResolveStyle(in.Preset, in.Style, in.Template)
	if err != nil {
		return nil, out, err
	}

	format := strings.ToLower(strings.TrimSpace(in.Format))
	if format == "" {
		format = "both"
	}
	output := strings.TrimSpace(in.Output)
	if output == "" {
		ext := ".zip"
		if format == "pdf" {
			ext = ".pdf"
		}
		output = defaultPath(in.CSV+in.CSVPath, style, strings.TrimPrefix(ext, ".")+"-batch")
		output = strings.TrimSuffix(output, filepath.Ext(output)) + ext
	}

	pdf := qr.DefaultPDFOptions()
	if in.PDF != nil {
		pdf = in.PDF.options()
	}

	res, err := generate.RunBatch(generate.BatchRequest{
		CSV:             in.CSV,
		CSVPath:         in.CSVPath,
		Style:           style,
		Format:          format,
		Size:            in.Size,
		ContentColumn:   in.Column,
		FilenamePattern: in.Pattern,
		Resume:          in.Resume,
		Verify:          in.Verify,
		PDF:             pdf,
		OutputPath:      output,
	})
	if err != nil {
		return nil, out, err
	}

	out = batchOutput{
		Path:      res.Path,
		Bytes:     res.Bytes,
		Total:     res.Report.Total,
		Succeeded: res.Report.Succeeded,
		Failed:    res.Report.Failed,
		Skipped:   res.Report.Skipped,
	}
	for _, row := range res.Report.Rows {
		out.Rows = append(out.Rows, rowSummary{
			Row: row.Row, Filename: row.Filename, OK: row.OK,
			Skipped: row.Skipped, Error: row.Error, Score: row.Score, Grade: row.Grade,
		})
	}

	text := fmt.Sprintf("Batch %s: %d succeeded, %d failed, %d skipped.", res.Path, res.Report.Succeeded, res.Report.Failed, res.Report.Skipped)
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, out, nil
}

// ---------------------------------------------------------------------------
// Aiutanti
// ---------------------------------------------------------------------------

func resolvePayload(raw string, data map[string]any) (string, error) {
	var content *qr.Content
	if len(data) > 0 {
		buf, err := json.Marshal(data)
		if err != nil {
			return "", fmt.Errorf("data: %w", err)
		}
		content = &qr.Content{}
		if err := json.Unmarshal(buf, content); err != nil {
			return "", fmt.Errorf("data: %w", err)
		}
	}
	return generate.Payload(raw, content)
}

func applyAssets(style *qr.Style, logoPath, maskPath string) error {
	if logoPath != "" {
		data, err := generate.ImageDataURL(logoPath)
		if err != nil {
			return fmt.Errorf("logo: %w", err)
		}
		style.Logo.Enabled = true
		style.Logo.Data = data
	}
	if maskPath != "" {
		data, err := generate.ImageDataURL(maskPath)
		if err != nil {
			return fmt.Errorf("mask: %w", err)
		}
		style.Creative.Enabled = true
		style.Creative.Mask = data
	}
	return nil
}

func (p *pdfInput) options() qr.PDFOptions {
	opt := qr.DefaultPDFOptions()
	if p == nil {
		return opt
	}
	if p.PerPage > 0 {
		opt.PerPage = p.PerPage
	}
	if p.PageSize != "" {
		opt.PageSize = p.PageSize
	}
	if p.Label != nil {
		opt.Label = *p.Label
	}
	if p.CropMarks != nil {
		opt.CropMarks = *p.CropMarks
	}
	if p.Title != "" {
		opt.Title = p.Title
	}
	if p.Vector != nil {
		opt.Vector = *p.Vector
	}
	return opt
}

func summarize(res *generate.Result) generateOutput {
	out := generateOutput{
		Path:      res.Path,
		Format:    res.Format,
		MIMEType:  res.MIME,
		Bytes:     len(res.Bytes),
		Payload:   res.Payload,
		Score:     res.Score,
		Grade:     res.Grade,
		Warnings:  res.Warnings,
		Modules:   res.Modules,
		QRVersion: res.Version,
		ECC:       res.ECC,
		Width:     res.Width,
		Height:    res.Height,
	}
	if res.Camera != nil {
		out.CameraOK = res.Camera.OK
		out.Readable = res.Camera.Readable
	}
	return out
}

func describe(res *generate.Result) string {
	text := fmt.Sprintf("Generated %s (%s, %d bytes). Score %d (%s).",
		res.Path, res.MIME, len(res.Bytes), res.Score, res.Grade)
	if res.Camera != nil {
		text += fmt.Sprintf(" %d/%d camera profiles readable.", res.Camera.Readable, len(res.Camera.Passes))
	}
	if res.Version > 0 {
		text += fmt.Sprintf(" Version %d, %d modules, ECC %s.", res.Version, res.Modules, res.ECC)
	}
	if len(res.Warnings) > 0 {
		text += " Warnings: " + strings.Join(res.Warnings, "; ") + "."
	}
	return text
}

func wantImage(requested *bool, res *generate.Result) bool {
	if requested != nil {
		return *requested
	}
	return res.MIME == "image/png" || res.MIME == "image/jpeg"
}

func defaultPath(seed string, style qr.Style, format string) string {
	sum := sha256.Sum256([]byte(seed + "\x00" + format + "\x00" + fmt.Sprint(style)))
	name := "qr-" + hex.EncodeToString(sum[:8]) + generate.Ext(format)
	return filepath.Join(os.TempDir(), "qrcody", name)
}

func presetsList() []generate.Preset {
	return generate.Presets()
}

func styleNames() map[string][]string {
	return generate.StyleNames()
}
