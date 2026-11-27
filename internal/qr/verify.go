package qr

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

// Verify decodifica il PNG generato e confronta il contenuto.
// Restituisce il testo letto e un eventuale errore.
func Verify(pngData []byte, expected string) (string, error) {
	img, _, err := image.Decode(bytes.NewReader(pngData))
	if err != nil {
		return "", fmt.Errorf("immagine non valida: %w", err)
	}
	text, _, err := decodeRobust(img)
	if err != nil {
		return "", fmt.Errorf("il QR non è leggibile: %w", err)
	}
	if expected != "" && text != expected {
		return text, fmt.Errorf("contenuto decodificato diverso da quello atteso")
	}
	return text, nil
}

// SelfCheck genera il PNG e lo sottopone alla verifica da fotocamera.
// La dimensione viene alzata automaticamente per i QR molto densi.
func SelfCheck(payload string, style Style, px int) (bool, string, error) {
	report, err := CameraCheck(payload, style, px)
	if err != nil {
		return false, "", err
	}
	if report.OK {
		return true, report.Text, nil
	}
	msg := "verifica fotocamera non superata"
	if len(report.Warnings) > 0 {
		msg = strings.Join(report.Warnings, "; ")
	}
	return false, report.Text, fmt.Errorf("%s", msg)
}

// SelfCheckReport restituisce il report completo della verifica da fotocamera.
func SelfCheckReport(payload string, style Style, px int) (*ScanReport, error) {
	return CameraCheck(payload, style, px)
}

// SelfCheckReportLevel restituisce il report con la severità richiesta.
func SelfCheckReportLevel(payload string, style Style, px int, level string) (*ScanReport, error) {
	return CameraCheckLevel(payload, style, px, level)
}
