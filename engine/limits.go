package engine

import "fmt"

// MaxCanvasPixels è il limite di sicurezza per un canvas float RGBA.
// 40 milioni di pixel corrispondono a circa 640 MB: abbastanza per un export
// 6000×6000, troppo per un input accidentale o malevolo.
const MaxCanvasPixels = 40_000_000

// MaxImagePixels limita le immagini decodificate (logo, texture, maschere).
const MaxImagePixels = 40_000_000

// ValidateSize controlla che un canvas sia rappresentabile e sotto il limite.
func ValidateSize(w, h int) error {
	if w < 1 || h < 1 {
		return fmt.Errorf("engine: dimensioni canvas non valide: %dx%d", w, h)
	}
	if w > 100_000 || h > 100_000 {
		return fmt.Errorf("engine: canvas troppo grande: %dx%d", w, h)
	}
	if int64(w)*int64(h) > MaxCanvasPixels {
		return fmt.Errorf("engine: canvas oltre il limite di %d pixel: %dx%d", MaxCanvasPixels, w, h)
	}
	return nil
}

// ValidateImageSize controlla le dimensioni dichiarate da un'immagine prima
// della decodifica completa.
func ValidateImageSize(w, h int) error {
	if w < 1 || h < 1 {
		return fmt.Errorf("engine: immagine non valida: %dx%d", w, h)
	}
	if int64(w)*int64(h) > MaxImagePixels {
		return fmt.Errorf("engine: immagine oltre il limite di %d pixel: %dx%d", MaxImagePixels, w, h)
	}
	return nil
}
