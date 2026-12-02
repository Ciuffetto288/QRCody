package generate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ciuffetto288/QRCody/internal/batch"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// BatchRequest descrive una generazione massiva da CSV.
type BatchRequest struct {
	CSV             string
	CSVPath         string
	Style           qr.Style
	Format          string // both | png | svg | jpg | pdf
	Size            int
	ContentColumn   string
	FilenamePattern string
	Resume          bool
	Verify          bool
	VerifyLevel     string
	PDF             qr.PDFOptions
	OutputPath      string // ZIP o PDF
}

// BatchResult è l'esito di un batch.
type BatchResult struct {
	Path   string
	Bytes  int
	Report batch.Report
}

// RunBatch genera molti QR da un CSV (inline o su file) e li impacchetta in
// uno ZIP oppure li impagina in un PDF.
func RunBatch(req BatchRequest) (*BatchResult, error) {
	if strings.TrimSpace(req.OutputPath) == "" {
		return nil, errors.New("output path is required")
	}
	if strings.TrimSpace(req.CSV) == "" && strings.TrimSpace(req.CSVPath) == "" {
		return nil, errors.New("csv or csv_path is required")
	}

	var (
		in      *os.File
		baseDir = "."
	)
	if req.CSVPath != "" {
		f, err := os.Open(req.CSVPath)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		in = f
		baseDir = filepath.Dir(req.CSVPath)
	}

	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "both"
	}
	if format == "pdf" && !strings.HasSuffix(strings.ToLower(req.OutputPath), ".pdf") {
		req.OutputPath = strings.TrimSuffix(req.OutputPath, filepath.Ext(req.OutputPath)) + ".pdf"
	}

	pdf := req.PDF
	if pdf.PerPage == 0 {
		pdf = qr.DefaultPDFOptions()
	}

	opt := batch.Options{
		Format:          format,
		Size:            req.Size,
		Style:           req.Style,
		BaseDir:         baseDir,
		ContentColumn:   req.ContentColumn,
		FilenamePattern: req.FilenamePattern,
		Resume:          req.Resume,
		Verify:          req.Verify,
		VerifyLevel:     req.VerifyLevel,
		PDF:             pdf,
	}
	if opt.Size <= 0 {
		opt.Size = 1024
	}
	if opt.ContentColumn == "" {
		opt.ContentColumn = "content"
	}
	if req.Resume {
		opt.ResumePath = strings.TrimSuffix(req.OutputPath, filepath.Ext(req.OutputPath)) + ".progress.txt"
	}

	if dir := filepath.Dir(req.OutputPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	tmp := req.OutputPath + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return nil, err
	}

	var reader *strings.Reader
	var report batch.Report
	if in != nil {
		report, err = batch.Run(in, out, opt, nil)
	} else {
		reader = strings.NewReader(req.CSV)
		report, err = batch.Run(reader, out, opt, nil)
	}
	closeErr := out.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp)
		return nil, err
	}
	if err := os.Rename(tmp, req.OutputPath); err != nil {
		os.Remove(tmp)
		return nil, err
	}

	info, _ := os.Stat(req.OutputPath)
	res := &BatchResult{Path: req.OutputPath, Report: report}
	if info != nil {
		res.Bytes = int(info.Size())
	}
	return res, nil
}
