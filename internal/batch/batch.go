// Package batch genera molti QR partendo da un CSV e li impacchetta in uno ZIP
// oppure li impagina in un unico PDF.
package batch

import (
	"archive/zip"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// Options configura la generazione batch.
type Options struct {
	Format          string        `json:"format"` // both | png | svg | pdf | jpg
	Size            int           `json:"size"`
	Style           qr.Style      `json:"style"`
	BaseDir         string        `json:"baseDir"`
	ContentColumn   string        `json:"contentColumn"`
	FilenamePattern string        `json:"filenamePattern"`
	Resume          bool          `json:"resume"`
	ResumePath      string        `json:"resumePath"`
	Verify          bool          `json:"verify"`
	VerifyLevel     string        `json:"verifyLevel,omitempty"`
	PDF             qr.PDFOptions `json:"pdf"`
}

// RowResult descrive l'esito di una riga.
type RowResult struct {
	Row      int    `json:"row"`
	Filename string `json:"filename"`
	OK       bool   `json:"ok"`
	Skipped  bool   `json:"skipped"`
	Error    string `json:"error"`
	Version  int    `json:"version"`
	ECC      string `json:"ecc"`
	Score    int    `json:"score"`
	Grade    string `json:"grade"`
}

// Report riassume l'elaborazione.
type Report struct {
	Total     int         `json:"total"`
	Succeeded int         `json:"succeeded"`
	Failed    int         `json:"failed"`
	Skipped   int         `json:"skipped"`
	Rows      []RowResult `json:"rows"`
}

// Issue è un problema rilevato durante la validazione del CSV.
type Issue struct {
	Row     int    `json:"row"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

type job struct {
	row      int
	payload  string
	filename string
	style    qr.Style
	size     int
}

type result struct {
	RowResult
	png []byte
	svg []byte
}

// Run legge il CSV da r e scrive ZIP o PDF su w.
func Run(r io.Reader, w io.Writer, opt Options, progress func(done, total int)) (Report, error) {
	opt = normalizeOptions(opt)
	jobs, skipped, err := parseCSV(r, opt)
	if err != nil {
		return Report{}, err
	}
	report := Report{Total: len(jobs) + len(skipped), Skipped: len(skipped), Rows: append([]RowResult(nil), skipped...)}

	if opt.Format == "pdf" {
		if len(jobs) == 0 {
			if len(skipped) > 0 {
				return report, nil
			}
			return report, errors.New("il CSV non contiene righe valide")
		}
		if err := runPDF(jobs, w, opt, &report, progress); err != nil {
			return report, err
		}
		sortRows(&report)
		return report, nil
	}

	if len(jobs) == 0 {
		if len(skipped) > 0 {
			// Tutto già generato: produciamo comunque un report.
			zw := zip.NewWriter(w)
			if err := addZip(zw, "report.csv", reportCSV(report)); err != nil {
				return report, err
			}
			return report, zw.Close()
		}
		return report, errors.New("il CSV non contiene righe valide")
	}

	zw := zip.NewWriter(w)
	defer zw.Close()

	results := make(chan result, len(jobs))
	jobCh := make(chan job)
	var wg sync.WaitGroup

	workers := 4
	if len(jobs) < workers {
		workers = len(jobs)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				results <- generate(j, opt)
			}
		}()
	}
	go func() {
		for _, j := range jobs {
			jobCh <- j
		}
		close(jobCh)
		wg.Wait()
		close(results)
	}()

	done := 0
	for res := range results {
		report.Rows = append(report.Rows, res.RowResult)
		if res.OK {
			report.Succeeded++
			if len(res.png) > 0 {
				ext := ".png"
				if opt.Format == "jpg" {
					ext = ".jpg"
				}
				if err := addZip(zw, res.Filename+ext, res.png); err != nil {
					return report, err
				}
			}
			if len(res.svg) > 0 {
				if err := addZip(zw, res.Filename+".svg", res.svg); err != nil {
					return report, err
				}
			}
			markResume(opt.ResumePath, res.Filename)
		} else {
			report.Failed++
		}
		done++
		if progress != nil {
			progress(done, len(jobs))
		}
	}

	sortRows(&report)
	if err := addZip(zw, "report.csv", reportCSV(report)); err != nil {
		return report, err
	}
	if err := zw.Close(); err != nil {
		return report, err
	}
	return report, nil
}

func runPDF(jobs []job, w io.Writer, opt Options, report *Report, progress func(done, total int)) error {
	items := make([]qr.PDFItem, 0, len(jobs))
	valid := make([]job, 0, len(jobs))
	for _, j := range jobs {
		if opt.Verify {
			res, err := qr.CameraCheckLevel(j.payload, j.style, 640, opt.VerifyLevel)
			if err != nil {
				report.Failed++
				report.Rows = append(report.Rows, RowResult{Row: j.row, Filename: j.filename, Error: "verifica fotocamera: " + err.Error()})
				continue
			}
			if !res.OK {
				report.Failed++
				report.Rows = append(report.Rows, RowResult{
					Row: j.row, Filename: j.filename,
					Score: res.Score, Grade: res.Grade,
					Error: fmt.Sprintf("verifica fotocamera non superata (%d/100): %s", res.Score, strings.Join(res.Warnings, "; ")),
				})
				continue
			}
		}
		items = append(items, qr.PDFItem{Payload: j.payload, Style: j.style, Label: j.filename})
		valid = append(valid, j)
	}
	if len(items) == 0 {
		sortRows(report)
		if progress != nil {
			progress(len(jobs), len(jobs))
		}
		return errors.New("nessuna riga supera la verifica fotocamera")
	}
	pdfOpt := opt.PDF
	if pdfOpt.PerPage == 0 {
		pdfOpt.PerPage = 4
	}
	data, err := qr.RenderPDFItems(items, pdfOpt, false)
	if err != nil {
		return err
	}
	for _, j := range valid {
		report.Succeeded++
		report.Rows = append(report.Rows, RowResult{Row: j.row, Filename: j.filename, OK: true})
		markResume(opt.ResumePath, j.filename)
	}
	if progress != nil {
		progress(len(jobs), len(jobs))
	}
	_, err = w.Write(data)
	return err
}

func generate(j job, opt Options) result {
	res := result{RowResult: RowResult{Row: j.row, Filename: j.filename}}
	if strings.TrimSpace(j.payload) == "" {
		res.Error = "contenuto vuoto"
		return res
	}
	svgRes, err := qr.RenderSVG(j.payload, j.style, 1024)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Version = svgRes.Version
	res.ECC = svgRes.ECC

	if opt.Verify {
		report, err := qr.CameraCheckLevel(j.payload, j.style, 640, opt.VerifyLevel)
		if err != nil {
			res.Error = "verifica fotocamera: " + err.Error()
			return res
		}
		res.Score = report.Score
		res.Grade = report.Grade
		if !report.OK {
			res.Error = fmt.Sprintf("verifica fotocamera non superata (%d/100): %s", report.Score, strings.Join(report.Warnings, "; "))
			return res
		}
	}

	if opt.Format == "both" || opt.Format == "svg" {
		res.svg = []byte(svgRes.SVG)
	}
	if opt.Format == "both" || opt.Format == "png" || opt.Format == "jpg" {
		_, pngData, err := qr.RenderPNG(j.payload, j.style, j.size)
		if err != nil {
			res.Error = err.Error()
			return res
		}
		if opt.Format == "jpg" {
			jpg, err := qr.EncodeRaster(pngData, "jpg", j.style.BG)
			if err != nil {
				res.Error = err.Error()
				return res
			}
			res.png = jpg
		} else {
			res.png = pngData
		}
	}
	res.OK = true
	return res
}

func addZip(zw *zip.Writer, name string, data []byte) error {
	f, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}

func normalizeOptions(opt Options) Options {
	switch opt.Format {
	case "png", "svg", "pdf", "jpg":
	default:
		opt.Format = "both"
	}
	if opt.Size < 64 {
		opt.Size = 1024
	}
	opt.Style.Normalize()
	if opt.ContentColumn == "" {
		opt.ContentColumn = "content"
	}
	return opt
}

var varPattern = regexp.MustCompile(`\{\{\s*([^}]+?)\s*\}\}`)

func substitute(s string, vars map[string]string) string {
	if s == "" || !strings.Contains(s, "{{") {
		return s
	}
	return varPattern.ReplaceAllStringFunc(s, func(m string) string {
		key := strings.ToLower(strings.TrimSpace(m[2 : len(m)-2]))
		if v, ok := vars[key]; ok {
			return v
		}
		return m
	})
}

func parseCSV(r io.Reader, opt Options) ([]job, []RowResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.LazyQuotes = true

	records, err := cr.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("CSV non valido: %w", err)
	}
	if len(records) == 0 {
		return nil, nil, errors.New("CSV vuoto")
	}

	idx := map[string]int{}
	start := 0
	if headerRow(records[0]) {
		for i, h := range records[0] {
			idx[strings.ToLower(strings.TrimSpace(h))] = i
		}
		start = 1
	}
	get := func(rec []string, key string) string {
		if i, ok := idx[key]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	rowVars := func(rec []string) map[string]string {
		vars := map[string]string{}
		for i, v := range rec {
			name := ""
			if start == 1 && i < len(records[0]) {
				name = strings.ToLower(strings.TrimSpace(records[0][i]))
			} else {
				name = fmt.Sprintf("col%d", i+1)
			}
			if name != "" {
				vars[name] = v
			}
		}
		return vars
	}

	done := loadResume(opt.ResumePath)
	var jobs []job
	var skipped []RowResult
	used := map[string]int{}
	contentCol := strings.ToLower(strings.TrimSpace(opt.ContentColumn))
	for i := start; i < len(records); i++ {
		rec := records[i]
		if len(rec) == 0 {
			continue
		}
		vars := rowVars(rec)
		payload := ""
		if _, ok := idx[contentCol]; ok {
			payload = get(rec, contentCol)
		} else if len(rec) > 0 {
			payload = strings.TrimSpace(rec[0])
		}
		payload = substitute(payload, vars)
		if strings.TrimSpace(payload) == "" {
			continue
		}

		st := opt.Style
		if v := get(rec, "ecc"); v != "" {
			st.ECC = strings.ToUpper(v)
		}
		if v := get(rec, "fg"); v != "" {
			st.FG = qr.Color(v)
		}
		if v := get(rec, "bg"); v != "" {
			st.BG = qr.Color(v)
		}
		if v := get(rec, "shape"); v != "" {
			st.ModuleShape = v
		}
		if v := get(rec, "radius"); v != "" {
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				st.CanvasRadius = n
				if n > 0 {
					st.CanvasShape = "rounded"
				}
			}
		}
		if v := get(rec, "frame"); v != "" {
			st.Frame.Enabled = true
			st.Frame.Text = substitute(v, vars)
		}
		if v := get(rec, "subtitle"); v != "" {
			st.Frame.Enabled = true
			st.Frame.Subtitle = substitute(v, vars)
		}
		if v := get(rec, "pattern"); v != "" {
			switch strings.ToLower(v) {
			case "dots", "grid", "diagonal":
				st.Pattern.Type = strings.ToLower(v)
			}
		}
		if v := get(rec, "border"); v != "" {
			st.Border.Enabled = true
			st.Border.Color = qr.Color(v)
		}
		if v := get(rec, "logo"); v != "" {
			if data := loadLogo(v, opt.BaseDir); data != "" {
				st.Logo.Enabled = true
				st.Logo.Data = data
			}
		}
		st.Normalize()

		size := opt.Size
		if v := get(rec, "size"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 64 && n <= 6000 {
				size = n
			}
		}

		name := ""
		if opt.FilenamePattern != "" {
			name = substitute(opt.FilenamePattern, vars)
		} else {
			name = get(rec, "filename")
			if name == "" {
				name = get(rec, "file")
			}
			name = substitute(name, vars)
		}
		if name == "" {
			name = fmt.Sprintf("qr-%03d", i-start+1)
		}
		name = safeName(name)
		if n, exists := used[name]; exists {
			used[name] = n + 1
			name = fmt.Sprintf("%s-%d", name, n+1)
		} else {
			used[name] = 1
		}

		if done[name] {
			skipped = append(skipped, RowResult{Row: i + 1, Filename: name, OK: true, Skipped: true})
			continue
		}
		jobs = append(jobs, job{row: i + 1, payload: payload, filename: name, style: st, size: size})
	}
	return jobs, skipped, nil
}

// ValidateCSV analizza il CSV senza generare nulla.
func ValidateCSV(r io.Reader, opt Options) ([]Issue, error) {
	opt = normalizeOptions(opt)
	jobs, _, err := parseCSV(r, opt)
	if err != nil {
		return nil, err
	}
	var issues []Issue
	names := map[string]int{}
	for _, j := range jobs {
		if prev, ok := names[j.filename]; ok {
			issues = append(issues, Issue{Row: j.row, Column: "filename", Message: fmt.Sprintf("nome file duplicato (già usato alla riga %d)", prev)})
		} else {
			names[j.filename] = j.row
		}
		if _, err := qr.Encode(j.payload, j.style.ECC); err != nil {
			issues = append(issues, Issue{Row: j.row, Column: "content", Message: err.Error()})
		}
		if j.style.ModuleGap > 0.3 {
			issues = append(issues, Issue{Row: j.row, Column: "shape", Message: "spazio tra i moduli troppo alto"})
		}
	}
	if len(issues) == 0 && len(jobs) == 0 {
		issues = append(issues, Issue{Row: 0, Column: "content", Message: "nessuna riga con contenuto valido"})
	}
	return issues, nil
}

func headerRow(rec []string) bool {
	for _, c := range rec {
		v := strings.ToLower(strings.TrimSpace(c))
		if v == "content" || v == "filename" || v == "contenuto" {
			return true
		}
	}
	return false
}

func safeName(s string) string {
	s = filepath.Base(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ', r == '.', r == '/', r == '\\':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "qr"
	}
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func loadLogo(value, baseDir string) string {
	if strings.HasPrefix(value, "data:") {
		return value
	}
	path := value
	if !filepath.IsAbs(path) && baseDir != "" {
		path = filepath.Join(baseDir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 2<<20 {
		return ""
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return ""
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func loadResume(path string) map[string]bool {
	done := map[string]bool{}
	if path == "" {
		return done
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return done
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			done[line] = true
		}
	}
	return done
}

func markResume(path, name string) {
	if path == "" || name == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, name)
}

func sortRows(r *Report) {
	sort.Slice(r.Rows, func(i, j int) bool { return r.Rows[i].Row < r.Rows[j].Row })
}

func reportCSV(r Report) []byte {
	var b strings.Builder
	b.WriteString("riga,file,esito,versione,ecc,punteggio,grado,errore\n")
	for _, row := range r.Rows {
		status := "ok"
		if !row.OK {
			status = "errore"
		} else if row.Skipped {
			status = "saltato"
		}
		fmt.Fprintf(&b, "%d,%s,%s,%d,%s,%d,%s,%s\n",
			row.Row, csvField(row.Filename), status, row.Version, row.ECC, row.Score, row.Grade, csvField(row.Error))
	}
	return []byte(b.String())
}

func csvField(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}
