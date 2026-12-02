package qr

import "github.com/Ciuffetto288/QRCody/engine"

// Canvas è il canvas RGBA del motore grafico. L'alias mantiene compatibile
// l'API storica del package qr mentre l'implementazione vive in engine.
type Canvas = engine.Canvas

func NewCanvas(w, h int) *Canvas {
	return engine.NewCanvas(w, h)
}
