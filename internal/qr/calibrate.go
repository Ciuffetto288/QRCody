package qr

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// CalibrationPhoto è il risultato su una singola foto reale.
type CalibrationPhoto struct {
	File     string `json:"file"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Readable bool   `json:"readable"`
	Attempt  string `json:"attempt,omitempty"`
	MinWidth int    `json:"minWidth,omitempty"`
	MinJPEG  int    `json:"minJpeg,omitempty"`
	Error    string `json:"error,omitempty"`
}

// CalibrationReport riassume la calibrazione su un insieme di foto reali.
// Serve a confrontare i profili sintetici con condizioni effettive e a
// suggerire la larghezza minima da usare in produzione.
type CalibrationReport struct {
	Photos         []CalibrationPhoto `json:"photos"`
	Total          int                `json:"total"`
	Readable       int                `json:"readable"`
	PassRate       int                `json:"passRate"`
	MinWidth       int                `json:"minWidth"`
	RecommendedW   int                `json:"recommendedWidth"`
	MinJPEG        int                `json:"minJpeg"`
	Generated      string             `json:"generated"`
	Summary        string             `json:"summary"`
	SuggestedLevel string             `json:"suggestedLevel"`
	Notes          []string           `json:"notes,omitempty"`
}

var calibrationWidths = []int{1600, 1200, 900, 720, 560, 420, 320, 240, 180, 140, 110, 90}
var calibrationJPEGs = []int{90, 80, 70, 60, 50, 40, 30, 20}

// CalibrateImages analizza un elenco di foto reali e misura leggibilità,
// larghezza minima e qualità JPEG minima.
func CalibrateImages(paths []string) (*CalibrationReport, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("nessuna foto da analizzare")
	}
	sort.Strings(paths)
	report := &CalibrationReport{Total: len(paths), Generated: time.Now().Format(time.RFC3339)}
	minJPEGOverall := 101
	for _, path := range paths {
		photo := calibratePhoto(path)
		report.Photos = append(report.Photos, photo)
		if photo.Readable {
			report.Readable++
			report.MinWidth = maxInt(report.MinWidth, photo.MinWidth)
			if photo.MinJPEG > 0 && photo.MinJPEG < minJPEGOverall {
				minJPEGOverall = photo.MinJPEG
			}
		}
	}
	if report.Total > 0 {
		report.PassRate = int(float64(report.Readable) / float64(report.Total) * 100)
	}
	if report.MinWidth > 0 {
		report.RecommendedW = int(float64(report.MinWidth) * 1.8)
	}
	if minJPEGOverall > 100 {
		minJPEGOverall = 0
	}
	report.MinJPEG = minJPEGOverall
	report.SuggestedLevel = "normal"
	switch {
	case report.PassRate < 60:
		report.SuggestedLevel = "strict"
		report.Notes = append(report.Notes, "Molte foto non sono leggibili: alza la severità della verifica.")
	case report.PassRate >= 95 && report.MinWidth > 0 && report.MinWidth < 220:
		report.SuggestedLevel = "relaxed"
		report.Notes = append(report.Notes, "I codici sono leggibili anche molto piccoli: puoi allentare la verifica.")
	}
	if report.MinWidth > 0 {
		report.Notes = append(report.Notes, fmt.Sprintf("Larghezza minima osservata: %d px (consigliata %d px).", report.MinWidth, report.RecommendedW))
	}
	if report.MinJPEG > 0 {
		report.Notes = append(report.Notes, fmt.Sprintf("Qualità JPEG minima osservata: %d.", report.MinJPEG))
	}
	report.Summary = fmt.Sprintf("%d/%d foto leggibili (%d%%), larghezza minima %d px, JPEG ≥ %d",
		report.Readable, report.Total, report.PassRate, report.MinWidth, report.MinJPEG)
	return report, nil
}

// CalibrateDir analizza tutte le immagini di una cartella.
func CalibrateDir(dir string) (*CalibrationReport, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif":
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("nessuna immagine trovata in %s", dir)
	}
	return CalibrateImages(paths)
}

func calibratePhoto(path string) CalibrationPhoto {
	photo := CalibrationPhoto{File: filepath.Base(path)}
	data, err := os.ReadFile(path)
	if err != nil {
		photo.Error = err.Error()
		return photo
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		photo.Error = "immagine non valida"
		return photo
	}
	src := flattenWhite(img)
	photo.Width = src.Bounds().Dx()
	photo.Height = src.Bounds().Dy()

	// Prova prima l'immagine originale.
	if _, attempt, err := decodeRobust(src); err == nil {
		photo.Readable = true
		photo.Attempt = attempt
	} else {
		photo.Error = err.Error()
	}

	// Larghezza minima: riduci finché resta leggibile.
	bestWidth := 0
	for _, w := range calibrationWidths {
		if w >= photo.Width {
			continue
		}
		scaled := scaleToWidth(src, w)
		if _, _, err := decodeRobust(scaled); err == nil {
			bestWidth = w
		} else if bestWidth > 0 {
			break
		}
	}
	photo.MinWidth = bestWidth
	if bestWidth > 0 {
		photo.Readable = true
	}

	// Qualità JPEG minima a larghezza piena (o ridotta se enorme).
	probe := src
	if probe.Bounds().Dx() > 1400 {
		probe = scaleToWidth(probe, 1400)
	}
	bestJPEG := 0
	for _, q := range calibrationJPEGs {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, probe, &jpeg.Options{Quality: q}); err != nil {
			continue
		}
		decoded, _, err := image.Decode(&buf)
		if err != nil {
			continue
		}
		if _, _, err := decodeRobust(flattenWhite(decoded)); err == nil {
			bestJPEG = q
		} else if bestJPEG > 0 {
			break
		}
	}
	photo.MinJPEG = bestJPEG
	return photo
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
