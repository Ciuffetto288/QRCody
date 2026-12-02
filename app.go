package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Ciuffetto288/QRCody/internal/applang"
	"github.com/Ciuffetto288/QRCody/internal/batch"
	"github.com/Ciuffetto288/QRCody/internal/project"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// App è il ponte tra interfaccia e motore QR.
type App struct {
	ctx   context.Context
	store *project.Store

	batchRunning atomic.Bool
	batchDone    atomic.Int64
	batchTotal   atomic.Int64
	batchMu      sync.Mutex
	batchReport  *batch.Report
	batchErr     string
	batchOut     string

	renderMu     sync.Mutex
	renderCancel context.CancelFunc
	renderGen    atomic.Int64
}

func NewApp() *App {
	store, err := project.NewStore()
	if err != nil {
		store = &project.Store{Dir: os.TempDir()}
	}
	return &App{store: store}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SetLanguage imposta la lingua usata dai testi nativi (dialoghi e filtri).
func (a *App) SetLanguage(code string) {
	applang.Set(code)
}

// ---------- Rendering ----------

type RenderRequest struct {
	Content     qr.Content `json:"content"`
	Style       qr.Style   `json:"style"`
	Size        int        `json:"size"`
	VerifyLevel string     `json:"verifyLevel,omitempty"`
}

type RenderResponse struct {
	SVG      string       `json:"svg"`
	Payload  string       `json:"payload"`
	Warnings []qr.Warning `json:"warnings"`
	Version  int          `json:"version"`
	ECC      string       `json:"ecc"`
	Modules  int          `json:"modules"`
	Width    int          `json:"width"`
	Height   int          `json:"height"`
	Bytes    int          `json:"bytes"`
	Score    int          `json:"score"`
	Error    string       `json:"error"`
}

// ModuleGridResponse espone la matrice del QR per l'editor dei singoli moduli.
type ModuleGridResponse struct {
	Size      int      `json:"size"`
	Rows      []string `json:"rows"`
	Locked    []string `json:"locked"`
	QuietZone int      `json:"quietZone"`
	Error     string   `json:"error"`
}

// ModuleGrid restituisce la matrice in forma compatta ("0"/"1") così
// l'interfaccia può mostrare una griglia cliccabile per gli override per-modulo.
func (a *App) ModuleGrid(req RenderRequest) ModuleGridResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return ModuleGridResponse{Error: err.Error()}
	}
	style := req.Style
	style.Normalize()
	m, err := qr.Encode(payload, style.ECC)
	if err != nil {
		return ModuleGridResponse{Error: err.Error()}
	}
	rows := make([]string, m.Size)
	locked := make([]string, m.Size)
	for y := 0; y < m.Size; y++ {
		var b, l strings.Builder
		b.Grow(m.Size)
		l.Grow(m.Size)
		for x := 0; x < m.Size; x++ {
			if m.At(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
			if qr.FunctionModule(x, y, m.Size) {
				l.WriteByte('1')
			} else {
				l.WriteByte('0')
			}
		}
		rows[y] = b.String()
		locked[y] = l.String()
	}
	return ModuleGridResponse{Size: m.Size, Rows: rows, Locked: locked, QuietZone: style.QuietZone}
}

// Render produce l'anteprima SVG e i metadati del codice.
func (a *App) Render(req RenderRequest) RenderResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return RenderResponse{Error: err.Error()}
	}
	size := req.Size
	if size < 128 || size > 4096 {
		size = 1024
	}
	style := req.Style
	style.Normalize()

	// Ogni anteprima annulla la precedente: se l'utente trascina uno slider,
	// il rendering vecchio si ferma invece di contendersi i core.
	gen := a.renderGen.Add(1)
	a.renderMu.Lock()
	if a.renderCancel != nil {
		a.renderCancel()
	}
	run, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	a.renderCancel = cancel
	a.renderMu.Unlock()
	defer cancel()

	res, err := qr.RenderSVGContext(run, payload, style, size)
	if err != nil {
		if gen != a.renderGen.Load() {
			return RenderResponse{Error: applang.T("anteprima annullata", "preview cancelled")}
		}
		return RenderResponse{Error: err.Error()}
	}
	if gen != a.renderGen.Load() {
		return RenderResponse{Error: applang.T("anteprima annullata", "preview cancelled")}
	}
	return RenderResponse{
		SVG:      res.SVG,
		Payload:  payload,
		Warnings: res.Warnings,
		Version:  res.Version,
		ECC:      res.ECC,
		Modules:  res.TotalModules,
		Width:    res.Width,
		Height:   res.Height,
		Bytes:    len(res.SVG),
		Score:    style.Score(res.Matrix),
	}
}

// EngineStatsResponse è il report del motore grafico esposto alla UI.
type EngineStatsResponse struct {
	Error       string           `json:"error,omitempty"`
	Width       int              `json:"width"`
	Height      int              `json:"height"`
	Supersample int              `json:"supersample"`
	Workers     int              `json:"workers"`
	Tiles       int              `json:"tiles"`
	Modules     int              `json:"modules"`
	TotalMillis float64          `json:"totalMillis"`
	AllocBytes  uint64           `json:"allocBytes"`
	Allocations uint64           `json:"allocations"`
	CacheHits   int64            `json:"cacheHits"`
	CacheMisses int64            `json:"cacheMisses"`
	Warnings    []string         `json:"warnings,omitempty"`
	Stages      []qr.EngineStage `json:"stages"`
}

// EngineStats renderizza lo stile corrente e restituisce i tempi degli stage.
func (a *App) EngineStats(req RenderRequest) EngineStatsResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return EngineStatsResponse{Error: err.Error()}
	}
	size := req.Size
	if size < 128 || size > 4096 {
		size = 1024
	}
	profile, err := qr.AnalyzeEngine(payload, req.Style, size)
	if err != nil {
		return EngineStatsResponse{Error: err.Error()}
	}
	return EngineStatsResponse{
		Width:       profile.Width,
		Height:      profile.Height,
		Supersample: profile.Supersample,
		Workers:     profile.Workers,
		Tiles:       profile.Tiles,
		Modules:     profile.Modules,
		TotalMillis: profile.TotalMillis,
		AllocBytes:  profile.AllocBytes,
		Allocations: profile.Allocations,
		CacheHits:   profile.CacheHits,
		CacheMisses: profile.CacheMisses,
		Warnings:    profile.Warnings,
		Stages:      profile.Stages,
	}
}

// CompareRequest confronta più varianti dello stesso contenuto.
type CompareRequest struct {
	Content     qr.Content    `json:"content"`
	Items       []CompareItem `json:"items"`
	Size        int           `json:"size"`
	Verify      bool          `json:"verify"`
	VerifyLevel string        `json:"verifyLevel,omitempty"`
}

// CompareItem è una variante da confrontare.
type CompareItem struct {
	Name  string   `json:"name"`
	Style qr.Style `json:"style"`
}

// CompareResult è il risultato di una variante.
type CompareResult struct {
	Name     string       `json:"name"`
	SVG      string       `json:"svg"`
	Payload  string       `json:"payload,omitempty"`
	Score    int          `json:"score"`
	Style    int          `json:"styleScore"`
	Grade    string       `json:"grade,omitempty"`
	OK       bool         `json:"ok"`
	Summary  string       `json:"summary,omitempty"`
	Warnings []qr.Warning `json:"warnings,omitempty"`
	Error    string       `json:"error,omitempty"`
}

type CompareResponse struct {
	Results []CompareResult `json:"results"`
}

// Compare renderizza da 1 a 4 varianti e, se richiesto, le verifica.
func (a *App) Compare(req CompareRequest) CompareResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return CompareResponse{Results: []CompareResult{{Error: err.Error()}}}
	}
	size := req.Size
	if size < 256 || size > 2048 {
		size = 640
	}
	items := req.Items
	if len(items) > 4 {
		items = items[:4]
	}
	results := make([]CompareResult, 0, len(items))
	for _, it := range items {
		st := it.Style
		st.Normalize()
		res, err := qr.RenderSVG(payload, st, size)
		if err != nil {
			results = append(results, CompareResult{Name: it.Name, Error: err.Error()})
			continue
		}
		cr := CompareResult{
			Name:     it.Name,
			SVG:      res.SVG,
			Payload:  payload,
			Style:    st.Score(res.Matrix),
			Score:    st.Score(res.Matrix),
			Warnings: res.Warnings,
		}
		if req.Verify {
			report, err := qr.CameraCheckLevel(payload, st, 640, req.VerifyLevel)
			if err == nil && report != nil {
				cr.Score = report.Score
				cr.Grade = report.Grade
				cr.OK = report.OK
				cr.Summary = report.Summary()
			}
		} else {
			cr.Grade = qr.ScoreGrade(cr.Score)
			cr.OK = cr.Score >= 65
		}
		results = append(results, cr)
	}
	return CompareResponse{Results: results}
}

type CheckResponse struct {
	OK      bool           `json:"ok"`
	Message string         `json:"message"`
	Text    string         `json:"text"`
	Millis  int64          `json:"millis"`
	Score   int            `json:"score"`
	Camera  *qr.ScanReport `json:"camera,omitempty"`
}

// SelfCheck genera un PNG e lo sottopone ai profili fotocamera simulati.
func (a *App) SelfCheck(req RenderRequest) CheckResponse {
	start := time.Now()
	payload, err := req.Content.Payload()
	if err != nil {
		return CheckResponse{Message: err.Error()}
	}
	style := req.Style
	style.Normalize()
	report, err := qr.SelfCheckReportLevel(payload, style, 640, req.VerifyLevel)
	ms := time.Since(start).Milliseconds()
	if err != nil {
		return CheckResponse{Message: err.Error(), Millis: ms, Score: minInt(style.Score(nil), 25)}
	}
	score := minInt(style.Score(nil), report.Score)
	if !report.OK {
		score = minInt(score, 60)
	}
	resp := CheckResponse{
		OK:      report.OK,
		Text:    report.Text,
		Millis:  ms,
		Score:   score,
		Camera:  report,
		Message: report.Summary(),
	}
	if !report.OK && len(report.Warnings) > 0 {
		resp.Message = report.Warnings[0]
	}
	return resp
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Margins misura il margine di sicurezza del codice con una degradazione
// moderata da smartphone, senza scrivere file.
func (a *App) Margins(content qr.Content, style qr.Style) (*qr.MarginReport, error) {
	payload, err := content.Payload()
	if err != nil {
		return nil, err
	}
	return qr.AnalyzeMargins(payload, style)
}

// CameraSamples genera le anteprime degradate dei profili fotocamera.
func (a *App) CameraSamples(req RenderRequest) CameraSamplesResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return CameraSamplesResponse{Error: err.Error()}
	}
	size := req.Size
	if size < 320 {
		size = 640
	}
	samples, err := qr.CameraSamples(payload, req.Style, size)
	if err != nil {
		return CameraSamplesResponse{Error: err.Error()}
	}
	return CameraSamplesResponse{Samples: samples}
}

// AutoFix corregge lo stile e riverifica il codice.
func (a *App) AutoFix(req RenderRequest) (*qr.FixResult, error) {
	payload, err := req.Content.Payload()
	if err != nil {
		return nil, err
	}
	size := req.Size
	if size < 320 {
		size = 640
	}
	return qr.SuggestFix(payload, req.Style, size)
}

// SaveDiagnostics esporta il report completo in JSON.
func (a *App) SaveDiagnostics(req ExportRequest) ExportResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return ExportResponse{Error: err.Error()}
	}
	path := req.Path
	if path == "" {
		path, err = a.saveDialog("json", req.Name)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
		if path == "" {
			return ExportResponse{Cancelled: true}
		}
	}
	report, err := qr.BuildDiagnosticsLevel(payload, req.Style, req.Size, req.Millimeters, req.DPI, req.VerifyLevel)
	if err != nil {
		return ExportResponse{Error: err.Error()}
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return ExportResponse{Error: err.Error()}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return ExportResponse{Error: err.Error()}
	}
	return ExportResponse{Path: path, Bytes: len(data), Score: report.StyleScore, Summary: report.Summary}
}

// ---------- Export ----------

type ExportRequest struct {
	Content     qr.Content    `json:"content"`
	Style       qr.Style      `json:"style"`
	Format      string        `json:"format"`
	Path        string        `json:"path"`
	Size        int           `json:"size"`
	Millimeters float64       `json:"millimeters"`
	DPI         int           `json:"dpi"`
	PDF         qr.PDFOptions `json:"pdf"`
	Name        string        `json:"name"`
	Verify      bool          `json:"verify"`
	Force       bool          `json:"force"`
	VerifySize  int           `json:"verifySize"`
	VerifyLevel string        `json:"verifyLevel,omitempty"`
}

type ExportResponse struct {
	Path       string   `json:"path"`
	Bytes      int      `json:"bytes"`
	Cancelled  bool     `json:"cancelled"`
	Blocked    bool     `json:"blocked"`
	Score      int      `json:"score"`
	Grade      string   `json:"grade"`
	Summary    string   `json:"summary,omitempty"`
	Warnings   []string `json:"warnings,omitempty"`
	Advice     []string `json:"advice,omitempty"`
	Diagnosis  string   `json:"diagnosis,omitempty"`
	WorstScore int      `json:"worstScore,omitempty"`
	Confidence int      `json:"confidence,omitempty"`
	Error      string   `json:"error"`
}

// CameraSamplesResponse restituisce le immagini viste dai profili.
type CameraSamplesResponse struct {
	Samples []qr.CameraSample `json:"samples"`
	Error   string            `json:"error"`
}

// Export salva il QR nel formato richiesto.
func (a *App) Export(req ExportRequest) ExportResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return ExportResponse{Error: err.Error()}
	}
	format := strings.ToLower(req.Format)
	switch format {
	case "svg", "png", "pdf", "jpg", "jpeg", "tiff", "tif":
	default:
		format = "png"
	}
	if format == "jpeg" {
		format = "jpg"
	}
	if format == "tif" {
		format = "tiff"
	}
	size := req.Size
	if req.Millimeters > 0 {
		dpi := req.DPI
		if dpi <= 0 {
			dpi = 300
		}
		size = int(math.Round(req.Millimeters / 25.4 * float64(dpi)))
	}
	if size < 64 {
		size = 1024
	}
	if req.Verify {
		verifySize := req.VerifySize
		if verifySize <= 0 {
			verifySize = 720
		}
		report, err := qr.CameraCheckLevel(payload, req.Style, verifySize, req.VerifyLevel)
		if err != nil {
			return ExportResponse{Error: applang.T("verifica fotocamera: ", "camera check: ") + err.Error()}
		}
		if !report.OK && !req.Force {
			return ExportResponse{
				Blocked:  true,
				Score:    report.Score,
				Grade:    report.Grade,
				Summary:  report.Summary(),
				Warnings: report.Warnings,
				Error:    applang.T("il codice non supera la verifica fotocamera", "the code does not pass the camera check"),
			}
		}
	}
	path := req.Path
	if path == "" {
		path, err = a.saveDialog(format, req.Name)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
		if path == "" {
			return ExportResponse{Cancelled: true}
		}
	}

	var data []byte
	switch format {
	case "svg":
		res, err := qr.RenderSVG(payload, req.Style, size)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
		data = []byte(res.SVG)
	case "png":
		_, pngData, err := qr.RenderPNG(payload, req.Style, size)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
		data = pngData
	case "jpg", "tiff":
		_, pngData, err := qr.RenderPNG(payload, req.Style, size)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
		data, err = qr.EncodeRaster(pngData, format, req.Style.BG)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
	case "pdf":
		pdf, err := qr.RenderPDF(payload, req.Style, req.PDF)
		if err != nil {
			return ExportResponse{Error: err.Error()}
		}
		data = pdf
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return ExportResponse{Error: err.Error()}
	}
	return ExportResponse{Path: path, Bytes: len(data), Advice: exportAdvice(payload, req.Style, size, req.Millimeters, req.DPI)}
}

// exportAdvice segnala i rischi fisici dell'output senza bloccare l'export.
func exportAdvice(payload string, style qr.Style, size int, millimeters float64, dpi int) []string {
	st := style
	st.Normalize()
	m, err := qr.Encode(payload, st.ECC)
	if err != nil {
		return nil
	}
	if dpi <= 0 {
		dpi = 300
	}
	widthMM := millimeters
	if widthMM <= 0 {
		widthMM = float64(size) / float64(dpi) * 25.4
	}
	moduleMM := widthMM / float64(m.Size+2*st.QuietZone)
	var out []string
	switch {
	case moduleMM < 0.28:
		if applang.Current() == "it" {
			out = append(out, fmt.Sprintf("Moduli molto piccoli (%.2f mm): sotto 0,28 mm la stampa è a rischio", moduleMM))
		} else {
			out = append(out, fmt.Sprintf("Very small modules (%.2f mm): below 0.28 mm printing is risky", moduleMM))
		}
	case moduleMM < 0.45:
		if applang.Current() == "it" {
			out = append(out, fmt.Sprintf("Moduli piccoli (%.2f mm): meglio almeno 0,45 mm", moduleMM))
		} else {
			out = append(out, fmt.Sprintf("Small modules (%.2f mm): at least 0.45 mm is better", moduleMM))
		}
	}
	if m.Version >= 20 {
		if applang.Current() == "it" {
			out = append(out, fmt.Sprintf("QR molto denso (versione %d): aumenta la dimensione di stampa", m.Version))
		} else {
			out = append(out, fmt.Sprintf("Very dense QR (version %d): increase the print size", m.Version))
		}
	}
	if st.Logo.Enabled && st.Logo.Scale > 0.22 {
		out = append(out, applang.T("Logo grande: usa la verifica fotocamera prima della stampa", "Large logo: run the camera check before printing"))
	}
	return out
}

func (a *App) saveDialog(format, name string) (string, error) {
	if name == "" {
		name = "qrcode"
	}
	name = safeFilename(strings.TrimSuffix(name, filepath.Ext(name)))
	var filter runtime.FileFilter
	switch format {
	case "svg":
		filter = runtime.FileFilter{DisplayName: applang.T("SVG vettoriale (*.svg)", "Vector SVG (*.svg)"), Pattern: "*.svg"}
	case "pdf":
		filter = runtime.FileFilter{DisplayName: "PDF (*.pdf)", Pattern: "*.pdf"}
	case "jpg":
		filter = runtime.FileFilter{DisplayName: "JPEG (*.jpg)", Pattern: "*.jpg"}
	case "tiff":
		filter = runtime.FileFilter{DisplayName: "TIFF (*.tif)", Pattern: "*.tif"}
	case "json":
		filter = runtime.FileFilter{DisplayName: applang.T("Report JSON (*.json)", "JSON report (*.json)"), Pattern: "*.json"}
	default:
		filter = runtime.FileFilter{DisplayName: "PNG (*.png)", Pattern: "*.png"}
	}
	ext := format
	if format == "tiff" {
		ext = "tif"
	}
	if format == "json" {
		ext = "json"
	}
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           applang.T("Esporta QR", "Export QR"),
		DefaultFilename: name + "." + ext,
		Filters:         []runtime.FileFilter{filter},
	})
}

// ---------- Batch ----------

type BatchRequest struct {
	CSVPath string        `json:"csvPath"`
	OutPath string        `json:"outPath"`
	Options batch.Options `json:"options"`
}

type BatchStatus struct {
	Running bool          `json:"running"`
	Done    int64         `json:"done"`
	Total   int64         `json:"total"`
	Error   string        `json:"error"`
	Report  *batch.Report `json:"report"`
	OutPath string        `json:"outPath"`
}

// StartBatch avvia la generazione in background.
func (a *App) StartBatch(req BatchRequest) BatchStatus {
	if a.batchRunning.Load() {
		return a.BatchStatus()
	}
	csvPath := req.CSVPath
	if csvPath == "" {
		var err error
		csvPath, err = runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title:   applang.T("Scegli il file CSV", "Choose the CSV file"),
			Filters: []runtime.FileFilter{{DisplayName: "CSV (*.csv)", Pattern: "*.csv"}},
		})
		if err != nil || csvPath == "" {
			return BatchStatus{Error: applang.T("nessun file selezionato", "no file selected")}
		}
	}
	opt := req.Options
	if opt.PDF.PerPage == 0 {
		opt.PDF = qr.DefaultPDFOptions()
	}
	outPath := req.OutPath
	if outPath == "" {
		var err error
		outPath, err = a.chooseBatchOutput(opt.Format)
		if err != nil || outPath == "" {
			return BatchStatus{Error: applang.T("salvataggio annullato", "save cancelled")}
		}
	}
	opt.BaseDir = filepath.Dir(csvPath)
	if opt.Resume && opt.ResumePath == "" {
		base := strings.TrimSuffix(outPath, filepath.Ext(outPath))
		opt.ResumePath = base + ".progress.txt"
	}
	if !opt.Resume {
		opt.ResumePath = ""
	}

	a.batchMu.Lock()
	a.batchReport = nil
	a.batchErr = ""
	a.batchOut = outPath
	a.batchDone.Store(0)
	a.batchTotal.Store(0)
	a.batchMu.Unlock()
	a.batchRunning.Store(true)

	go func() {
		defer a.batchRunning.Store(false)
		in, err := os.Open(csvPath)
		if err != nil {
			a.setBatchError(err)
			return
		}
		defer in.Close()
		out, err := os.Create(outPath)
		if err != nil {
			a.setBatchError(err)
			return
		}
		report, runErr := batch.Run(in, out, opt, func(done, total int) {
			a.batchDone.Store(int64(done))
			a.batchTotal.Store(int64(total))
		})
		closeErr := out.Close()
		a.batchMu.Lock()
		a.batchReport = &report
		if runErr != nil {
			a.batchErr = runErr.Error()
		} else if closeErr != nil {
			a.batchErr = closeErr.Error()
		}
		a.batchMu.Unlock()
	}()

	return a.BatchStatus()
}

func (a *App) chooseBatchOutput(format string) (string, error) {
	if format == "pdf" {
		return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           applang.T("Salva il PDF del batch", "Save the batch PDF"),
			DefaultFilename: "qrcody-batch.pdf",
			Filters:         []runtime.FileFilter{{DisplayName: "PDF (*.pdf)", Pattern: "*.pdf"}},
		})
	}
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           applang.T("Salva archivio ZIP", "Save ZIP archive"),
		DefaultFilename: "qrcody-batch.zip",
		Filters:         []runtime.FileFilter{{DisplayName: applang.T("Archivio ZIP (*.zip)", "ZIP archive (*.zip)"), Pattern: "*.zip"}},
	})
}

// ChooseBatchOut apre il dialogo di salvataggio adatto al formato.
func (a *App) ChooseBatchOut(format string) string {
	path, _ := a.chooseBatchOutput(format)
	return path
}

// ValidateBatch controlla il CSV senza generare nulla.
func (a *App) ValidateBatch(req BatchRequest) ([]batch.Issue, error) {
	in, err := os.Open(req.CSVPath)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	opt := req.Options
	opt.BaseDir = filepath.Dir(req.CSVPath)
	return batch.ValidateCSV(in, opt)
}

func (a *App) setBatchError(err error) {
	a.batchMu.Lock()
	a.batchErr = err.Error()
	a.batchMu.Unlock()
}

// BatchStatus riporta il progresso corrente.
func (a *App) BatchStatus() BatchStatus {
	a.batchMu.Lock()
	defer a.batchMu.Unlock()
	return BatchStatus{
		Running: a.batchRunning.Load(),
		Done:    a.batchDone.Load(),
		Total:   a.batchTotal.Load(),
		Error:   a.batchErr,
		Report:  a.batchReport,
		OutPath: a.batchOut,
	}
}

// ChooseCSV apre il selettore file per un CSV.
func (a *App) ChooseCSV() string {
	path, _ := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   applang.T("Scegli il file CSV", "Choose the CSV file"),
		Filters: []runtime.FileFilter{{DisplayName: "CSV (*.csv)", Pattern: "*.csv"}},
	})
	return path
}

// ChooseZip apre il selettore per il file ZIP di destinazione.
func (a *App) ChooseZip() string {
	path, _ := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           applang.T("Salva archivio ZIP", "Save ZIP archive"),
		DefaultFilename: "qrcody-batch.zip",
		Filters:         []runtime.FileFilter{{DisplayName: applang.T("Archivio ZIP (*.zip)", "ZIP archive (*.zip)"), Pattern: "*.zip"}},
	})
	return path
}

// ---------- Pacchetti ----------

// PackageSummary descrive l'esito di esportazione o importazione.
type PackageSummary struct {
	Path      string `json:"path,omitempty"`
	Name      string `json:"name,omitempty"`
	Projects  int    `json:"projects"`
	Presets   int    `json:"presets"`
	BrandKits int    `json:"brandKits"`
	Error     string `json:"error,omitempty"`
}

// ExportPackage raccoglie progetto corrente, preset e brand kit in un archivio.
func (a *App) ExportPackage(req ProjectRequest) PackageSummary {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           applang.T("Esporta pacchetto", "Export package"),
		DefaultFilename: safeFilename(req.Name) + ".qrcodypack",
		Filters:         []runtime.FileFilter{{DisplayName: applang.T("Pacchetto QRcody (*.qrcodypack)", "QRcody package (*.qrcodypack)"), Pattern: "*.qrcodypack"}},
	})
	if err != nil {
		return PackageSummary{Error: err.Error()}
	}
	if path == "" {
		return PackageSummary{}
	}
	presets, _ := a.store.Presets()
	kits, _ := a.store.BrandKits()
	current := project.Project{Name: req.Name, Content: req.Content, Style: req.Style}
	pkg := project.Package{
		Name:      req.Name,
		Projects:  []project.Project{current},
		Presets:   presets,
		BrandKits: kits,
	}
	if err := project.ExportPackage(path, pkg); err != nil {
		return PackageSummary{Error: err.Error()}
	}
	return PackageSummary{Path: path, Name: req.Name, Projects: 1, Presets: len(presets), BrandKits: len(kits)}
}

// ImportPackage legge un archivio e unisce progetti, preset e brand kit.
func (a *App) ImportPackage(path string) PackageSummary {
	if path == "" {
		var err error
		path, err = runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title:   applang.T("Importa pacchetto", "Import package"),
			Filters: []runtime.FileFilter{{DisplayName: applang.T("Pacchetto QRcody (*.qrcodypack)", "QRcody package (*.qrcodypack)"), Pattern: "*.qrcodypack;*.zip"}},
		})
		if err != nil {
			return PackageSummary{Error: err.Error()}
		}
		if path == "" {
			return PackageSummary{}
		}
	}
	pkg, err := project.ImportPackage(path)
	if err != nil {
		return PackageSummary{Error: err.Error()}
	}
	projects, presets, kits, err := a.store.Merge(pkg)
	if err != nil {
		return PackageSummary{Path: path, Name: pkg.Name, Error: err.Error()}
	}
	return PackageSummary{Path: path, Name: pkg.Name, Projects: projects, Presets: presets, BrandKits: kits}
}

// ---------- Progetti ----------

type ProjectRequest struct {
	Name    string     `json:"name"`
	Content qr.Content `json:"content"`
	Style   qr.Style   `json:"style"`
	Path    string     `json:"path"`
}

type ProjectResponse struct {
	Project *project.Project `json:"project"`
	Path    string           `json:"path"`
	Error   string           `json:"error"`
}

// SaveProject salva il progetto corrente.
func (a *App) SaveProject(req ProjectRequest) ProjectResponse {
	path := req.Path
	if path == "" {
		var err error
		path, err = runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           applang.T("Salva progetto", "Save project"),
			DefaultFilename: safeFilename(req.Name) + ".qrcody",
			Filters:         []runtime.FileFilter{{DisplayName: applang.T("Progetto QRcody (*.qrcody)", "QRcody project (*.qrcody)"), Pattern: "*.qrcody"}},
		})
		if err != nil {
			return ProjectResponse{Error: err.Error()}
		}
		if path == "" {
			return ProjectResponse{}
		}
	}
	p := &project.Project{Name: req.Name, Content: req.Content, Style: req.Style}
	if err := project.Save(p, path); err != nil {
		return ProjectResponse{Error: err.Error()}
	}
	_ = a.store.AddRecent(p.Name, path)
	return ProjectResponse{Project: p, Path: path}
}

// OpenProject carica un progetto (con dialogo se path è vuoto).
func (a *App) OpenProject(path string) ProjectResponse {
	if path == "" {
		var err error
		path, err = runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title:   applang.T("Apri progetto", "Open project"),
			Filters: []runtime.FileFilter{{DisplayName: applang.T("Progetto QRcody (*.qrcody)", "QRcody project (*.qrcody)"), Pattern: "*.qrcody"}},
		})
		if err != nil {
			return ProjectResponse{Error: err.Error()}
		}
		if path == "" {
			return ProjectResponse{}
		}
	}
	p, err := project.Load(path)
	if err != nil {
		return ProjectResponse{Error: err.Error()}
	}
	_ = a.store.AddRecent(p.Name, path)
	return ProjectResponse{Project: p, Path: path}
}

// NewProject restituisce un progetto vuoto.
func (a *App) NewProject() *project.Project {
	return project.New()
}

// ListPresets restituisce i preset salvati.
func (a *App) ListPresets() ([]project.Preset, error) {
	return a.store.Presets()
}

// SavePreset salva uno stile con un nome.
func (a *App) SavePreset(name string, style qr.Style) error {
	return a.store.SavePreset(name, style)
}

// DeletePreset elimina un preset.
func (a *App) DeletePreset(name string) error {
	return a.store.DeletePreset(name)
}

// ListBrandKits restituisce i brand kit salvati.
func (a *App) ListBrandKits() ([]project.BrandKit, error) {
	return a.store.BrandKits()
}

// SaveBrandKit salva o sostituisce un brand kit.
func (a *App) SaveBrandKit(kit project.BrandKit) error {
	return a.store.SaveBrandKit(kit)
}

// DeleteBrandKit elimina un brand kit.
func (a *App) DeleteBrandKit(name string) error {
	return a.store.DeleteBrandKit(name)
}

// ApplyBrandKit applica un brand kit a uno stile e restituisce lo stile risultante.
func (a *App) ApplyBrandKit(name string, style qr.Style) (qr.Style, error) {
	kits, err := a.store.BrandKits()
	if err != nil {
		return style, err
	}
	for _, k := range kits {
		if k.Name == name {
			return k.Apply(style), nil
		}
	}
	return style, errors.New(applang.T("brand kit non trovato", "brand kit not found"))
}

// ListRecents restituisce la cronologia dei progetti.
func (a *App) ListRecents() ([]project.Recent, error) {
	return a.store.Recents()
}

// ---------- Utility ----------

// IndustryTemplates restituisce i modelli di settore inclusi.
func (a *App) IndustryTemplates() []qr.IndustryTemplate {
	return qr.IndustryTemplates()
}

// ChooseLogo apre un'immagine e la restituisce come data URL.
func (a *App) ChooseLogo() string {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: applang.T("Scegli un logo", "Choose a logo"),
		Filters: []runtime.FileFilter{
			{DisplayName: applang.T("Immagini (*.png;*.jpg;*.jpeg;*.gif)", "Images (*.png;*.jpg;*.jpeg;*.gif)"), Pattern: "*.png;*.jpg;*.jpeg;*.gif"},
		},
	})
	if err != nil || path == "" {
		return ""
	}
	return imageDataURL(path)
}

// ChooseAsset apre il selettore per texture o maschere del Motore creativo.
func (a *App) ChooseAsset(kind string) string {
	title := applang.T("Scegli un'immagine", "Choose an image")
	switch kind {
	case "texture":
		title = applang.T("Scegli una texture", "Choose a texture")
	case "mask":
		title = applang.T("Scegli una maschera in scala di grigi", "Choose a grayscale mask")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: applang.T("Immagini (*.png;*.jpg;*.jpeg;*.gif;*.webp)", "Images (*.png;*.jpg;*.jpeg;*.gif;*.webp)"), Pattern: "*.png;*.jpg;*.jpeg;*.gif;*.webp"},
		},
	})
	if err != nil || path == "" {
		return ""
	}
	return imageDataURL(path)
}

// LoadLogo converte un'immagine locale in data URL (usato dal drag & drop).
func (a *App) LoadLogo(path string) string {
	return imageDataURL(path)
}

func imageDataURL(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
	default:
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 2<<20 {
		return ""
	}
	mime := "image/png"
	switch ext {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".gif":
		mime = "image/gif"
	case ".webp":
		mime = "image/webp"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
}

// CopyText copia del testo negli appunti.
func (a *App) CopyText(s string) {
	runtime.ClipboardSetText(a.ctx, s)
}

// CopyImage copia il QR in PNG negli appunti di sistema.
func (a *App) CopyImage(req RenderRequest) ExportResponse {
	payload, err := req.Content.Payload()
	if err != nil {
		return ExportResponse{Error: err.Error()}
	}
	size := req.Size
	if size < 64 || size > 4096 {
		size = 1024
	}
	style := req.Style
	style.Normalize()
	_, data, err := qr.RenderPNG(payload, style, size)
	if err != nil {
		return ExportResponse{Error: err.Error()}
	}
	if err := setClipboardPNG(data); err != nil {
		return ExportResponse{Error: err.Error()}
	}
	return ExportResponse{Bytes: len(data)}
}

// PaletteFromLogo estrae i colori dominanti dal logo caricato.
func (a *App) PaletteFromLogo(data string) []string {
	colors := qr.ExtractPalette(data, 4)
	out := make([]string, 0, len(colors))
	for _, c := range colors {
		out = append(out, c.Hex())
	}
	return out
}

// ThemeResponse contiene uno stile esportato o importato.
type ThemeResponse struct {
	Style qr.Style `json:"style"`
	Path  string   `json:"path"`
	Name  string   `json:"name"`
	Error string   `json:"error"`
}

// SaveTheme esporta lo stile corrente in un file .qrcodytheme.
func (a *App) SaveTheme(name string, style qr.Style) ThemeResponse {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           applang.T("Esporta tema di stile", "Export style theme"),
		DefaultFilename: safeFilename(name) + ".qrcodytheme",
		Filters:         []runtime.FileFilter{{DisplayName: applang.T("Tema QRcody (*.qrcodytheme)", "QRcody theme (*.qrcodytheme)"), Pattern: "*.qrcodytheme"}},
	})
	if err != nil {
		return ThemeResponse{Error: err.Error()}
	}
	if path == "" {
		return ThemeResponse{}
	}
	style.Normalize()
	payload := struct {
		Version int      `json:"version"`
		Name    string   `json:"name"`
		Style   qr.Style `json:"style"`
	}{Version: 1, Name: name, Style: style}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return ThemeResponse{Error: err.Error()}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return ThemeResponse{Error: err.Error()}
	}
	return ThemeResponse{Path: path, Name: name, Style: style}
}

// LoadTheme importa uno stile da un file .qrcodytheme.
func (a *App) LoadTheme() ThemeResponse {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   applang.T("Importa tema di stile", "Import style theme"),
		Filters: []runtime.FileFilter{{DisplayName: applang.T("Tema QRcody (*.qrcodytheme)", "QRcody theme (*.qrcodytheme)"), Pattern: "*.qrcodytheme"}},
	})
	if err != nil {
		return ThemeResponse{Error: err.Error()}
	}
	if path == "" {
		return ThemeResponse{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ThemeResponse{Error: err.Error()}
	}
	var payload struct {
		Version int      `json:"version"`
		Name    string   `json:"name"`
		Style   qr.Style `json:"style"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return ThemeResponse{Error: applang.T("file del tema non valido", "invalid theme file")}
	}
	payload.Style.Normalize()
	return ThemeResponse{Path: path, Name: payload.Name, Style: payload.Style}
}

// DataDir restituisce la cartella dei dati, per la UI.
func (a *App) DataDir() string {
	return a.store.Dir
}

func safeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "qrcode"
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "qrcode"
	}
	return out
}
