package qr

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/go-pdf/fpdf"
)

// PDFOptions controlla l'impaginazione del PDF di stampa.
type PDFOptions struct {
	PerPage   int    `json:"perPage"` // 1, 2, 4, 6, 9, 12, 16, 24
	PageSize  string `json:"pageSize"`
	Label     bool   `json:"label"`
	CropMarks bool   `json:"cropMarks"`
	Title     string `json:"title"`
	DPI       int    `json:"dpi"`
	Vector    bool   `json:"vector"` // PDF vettoriale quando lo stile lo consente
}

// PDFItem è un QR da inserire in un foglio.
type PDFItem struct {
	Payload string `json:"payload"`
	Style   Style  `json:"style"`
	Label   string `json:"label"`
}

// DefaultPDFOptions restituisce un'impaginazione pronta per la stampa.
func DefaultPDFOptions() PDFOptions {
	return PDFOptions{PerPage: 4, PageSize: "A4", Label: true, CropMarks: true, DPI: 600, Vector: true}
}

var pdfPageSizes = map[string]bool{"A4": true, "A3": true, "A5": true, "Letter": true, "Legal": true}

// RenderPDF crea un PDF pronto per la stampa con il QR ripetuto sul foglio.
func RenderPDF(payload string, style Style, opt PDFOptions) ([]byte, error) {
	items := []PDFItem{{Payload: payload, Style: style}}
	return RenderPDFItems(items, opt, true)
}

// RenderPDFItems impagina uno o più QR su un foglio.
func RenderPDFItems(items []PDFItem, opt PDFOptions, repeat bool) ([]byte, error) {
	if len(items) == 0 {
		return nil, errors.New("nessun contenuto da stampare")
	}
	opt = normalizePDFOptions(opt)
	cols, rows := pdfGrid(opt.PerPage)
	perPage := cols * rows

	pdf := fpdf.New("P", "mm", opt.PageSize, "")
	margin := 12.0
	if opt.PerPage >= 12 {
		margin = 8
	}
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetTitle("QRcody", false)
	if opt.Title != "" {
		pdf.SetTitle(opt.Title, true)
	}

	// Prepara ogni elemento: vettoriale quando possibile, altrimenti raster.
	type prepared struct {
		name    string
		label   string
		vector  bool
		payload string
		style   Style
	}
	preps := make([]prepared, 0, len(items))
	rasterNames := map[string]string{}
	for i, it := range items {
		label := it.Label
		if label == "" {
			label = it.Payload
		}
		st := it.Style
		st.Transparent = false
		st.Normalize()

		if opt.Vector && canVector(st) {
			preps = append(preps, prepared{label: label, vector: true, payload: it.Payload, style: st})
			continue
		}

		key := it.Payload
		if !repeat {
			key = fmt.Sprintf("%d", i)
		}
		name, ok := rasterNames[key]
		if !ok {
			_, data, err := RenderPNG(it.Payload, st, 1600)
			if err != nil {
				return nil, err
			}
			name = fmt.Sprintf("qr%d", i)
			pdf.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(data))
			rasterNames[key] = name
		}
		preps = append(preps, prepared{name: name, label: label})
	}

	pdf.AddPage()
	pageW, pageH := pdf.GetPageSize()
	usableW := pageW - 2*margin
	usableH := pageH - 2*margin
	cellW := usableW / float64(cols)
	cellH := usableH / float64(rows)

	labelH := 0.0
	fontSize := 8.0
	if opt.Label {
		labelH = 8.0
		fontSize = 8
		if opt.PerPage >= 12 {
			labelH = 5
			fontSize = 6
		}
	}

	place := func(idx int, it prepared) {
		c := idx % cols
		r := (idx / cols) % rows
		cx := margin + float64(c)*cellW
		cy := margin + float64(r)*cellH
		size := math.Min(cellW-6, cellH-labelH-6)
		if size <= 0 {
			return
		}
		x := cx + (cellW-size)/2
		y := cy + (cellH-labelH-size)/2
		drawVector := false
		if it.vector {
			drawVector = drawVectorQR(pdf, it.payload, it.style, x, y, size)
		}
		if !drawVector {
			pdf.ImageOptions(it.name, x, y, size, size, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		}
		if opt.CropMarks {
			drawCropMarks(pdf, x, y, size)
		}
		if opt.Label && it.label != "" {
			pdf.SetFont("Helvetica", "", fontSize)
			pdf.SetTextColor(60, 60, 60)
			pdf.SetXY(cx, y+size+1.5)
			pdf.CellFormat(cellW, labelH-1.5, truncateLabel(it.label, 64), "", 0, "C", false, 0, "")
		}
	}

	// Quanti QR in totale: uno per elemento, oppure il foglio pieno se repeat.
	total := len(items)
	if repeat {
		total = perPage
	}
	slot := 0
	for i := 0; i < total; i++ {
		if slot >= perPage {
			pdf.AddPage()
			slot = 0
		}
		idx := i
		if repeat {
			idx = 0
		}
		place(slot, preps[idx])
		slot++
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("creazione PDF: %w", err)
	}
	return buf.Bytes(), nil
}

func normalizePDFOptions(opt PDFOptions) PDFOptions {
	switch opt.PerPage {
	case 1, 2, 4, 6, 9, 12, 16, 24:
	default:
		opt.PerPage = 4
	}
	if !pdfPageSizes[opt.PageSize] {
		opt.PageSize = "A4"
	}
	if opt.DPI <= 0 {
		opt.DPI = 600
	}
	return opt
}

func pdfGrid(perPage int) (cols, rows int) {
	switch perPage {
	case 1:
		return 1, 1
	case 2:
		return 1, 2
	case 4:
		return 2, 2
	case 6:
		return 2, 3
	case 9:
		return 3, 3
	case 12:
		return 3, 4
	case 16:
		return 4, 4
	case 24:
		return 3, 8
	}
	return 2, 2
}

func drawCropMarks(pdf *fpdf.Fpdf, x, y, size float64) {
	const gap, length = 1.5, 4.0
	pdf.SetDrawColor(160, 160, 160)
	pdf.SetLineWidth(0.2)
	// Angolo superiore sinistro.
	pdf.Line(x-gap-length, y, x-gap, y)
	pdf.Line(x, y-gap-length, x, y-gap)
	// Superiore destro.
	pdf.Line(x+size+gap, y, x+size+gap+length, y)
	pdf.Line(x+size, y-gap-length, x+size, y-gap)
	// Inferiore sinistro.
	pdf.Line(x-gap-length, y+size, x-gap, y+size)
	pdf.Line(x, y+size+gap, x, y+size+gap+length)
	// Inferiore destro.
	pdf.Line(x+size+gap, y+size, x+size+gap+length, y+size)
	pdf.Line(x+size, y+size+gap, x+size, y+size+gap+length)
}

func truncateLabel(s string, max int) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	if len([]rune(s)) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}
