package generate

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"strings"

	_ "golang.org/x/image/tiff"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// ImageDataURL legge un'immagine locale e la converte in data URL, il formato
// usato da logo e maschera creativa.
func ImageDataURL(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) > 2<<20 {
		return "", errors.New("image too large (max 2 MB)")
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return "", errors.New("the file must be a PNG, JPG, GIF or WebP image")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// ScanFile decodifica un'immagine e restituisce il report di lettura.
func ScanFile(path, level string) (*qr.ScanReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("invalid image: %w", err)
	}
	return qr.ScanImageLevel(img, "", level), nil
}

// Analyze esegue la verifica fotocamera e l'analisi dei margini senza
// scrivere file.
func Analyze(payload string, style qr.Style, level string) (*qr.Diagnostics, error) {
	style.Normalize()
	return qr.BuildDiagnosticsLevel(payload, style, 1024, 0, 300, level)
}
