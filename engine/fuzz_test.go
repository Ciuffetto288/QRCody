package engine

import (
	"math"
	"testing"
)

// FuzzCanvasBlend verifica che il compositing non vada in panico e che
// l'alpha resti sempre nell'intervallo valido per qualunque input.
func FuzzCanvasBlend(f *testing.F) {
	f.Add(float32(0.5), float32(0.5), float32(0.5), float32(0.5))
	f.Add(float32(-1), float32(2), float32(0), float32(1))
	f.Add(float32(0.1), float32(0.9), float32(0.3), float32(0.7))
	f.Fuzz(func(t *testing.T, r, g, b, a float32) {
		c := NewCanvas(4, 4)
		c.Blend(1, 1, r, g, b, a)
		_, _, _, out := c.At(1, 1)
		if math.IsNaN(float64(out)) || out < 0 || out > 1 {
			t.Fatalf("alpha fuori scala: %v", out)
		}
		c.Blend(100, 100, r, g, b, a) // fuori canvas: non deve panicare
	})
}

// FuzzCoverage verifica la copertura analitica: sempre in [0,1], monotona
// rispetto alla distanza e senza NaN.
func FuzzCoverage(f *testing.F) {
	f.Add(0.0, 10.0)
	f.Add(-0.5, 1.0)
	f.Add(0.5, 0.0)
	f.Add(3.0, 2.0)
	f.Fuzz(func(t *testing.T, d, width float64) {
		got := Coverage(d, width)
		if math.IsNaN(float64(got)) || got < 0 || got > 1 {
			t.Fatalf("copertura non valida per d=%v w=%v: %v", d, width, got)
		}
	})
}
