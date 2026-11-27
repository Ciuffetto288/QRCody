package qr

import (
	"fmt"
	"math"

	"github.com/makiuchi-d/gozxing"
)

// localBinarizer implementa le soglie adattive Sauvola, Wolf e Niblack.
// A differenza del binarizzatore globale, la soglia viene calcolata su una
// finestra locale: è utile con illuminazione non uniforme, ombre e superfici
// curve.
type localBinarizer struct {
	source gozxing.LuminanceSource
	mode   string
	radius int
	matrix *gozxing.BitMatrix
}

func newSauvolaBinarizer(source gozxing.LuminanceSource) gozxing.Binarizer {
	return &localBinarizer{source: source, mode: "sauvola"}
}

func newWolfBinarizer(source gozxing.LuminanceSource) gozxing.Binarizer {
	return &localBinarizer{source: source, mode: "wolf"}
}

func newNiblackBinarizer(source gozxing.LuminanceSource) gozxing.Binarizer {
	return &localBinarizer{source: source, mode: "niblack"}
}

func (b *localBinarizer) GetLuminanceSource() gozxing.LuminanceSource { return b.source }
func (b *localBinarizer) GetWidth() int                               { return b.source.GetWidth() }
func (b *localBinarizer) GetHeight() int                              { return b.source.GetHeight() }

func (b *localBinarizer) CreateBinarizer(source gozxing.LuminanceSource) gozxing.Binarizer {
	return &localBinarizer{source: source, mode: b.mode, radius: b.radius}
}

func (b *localBinarizer) GetBlackRow(y int, row *gozxing.BitArray) (*gozxing.BitArray, error) {
	matrix, err := b.GetBlackMatrix()
	if err != nil {
		return nil, err
	}
	if y < 0 || y >= matrix.GetHeight() {
		return nil, fmt.Errorf("riga %d fuori intervallo", y)
	}
	return matrix.GetRow(y, row), nil
}

func (b *localBinarizer) GetBlackMatrix() (*gozxing.BitMatrix, error) {
	if b.matrix != nil {
		return b.matrix, nil
	}
	w, h := b.source.GetWidth(), b.source.GetHeight()
	lum := b.source.GetMatrix()
	if w <= 0 || h <= 0 || len(lum) < w*h {
		return nil, fmt.Errorf("sorgente non valida")
	}
	radius := b.radius
	if radius <= 0 {
		radius = (w + h) / 48
		if radius < 8 {
			radius = 8
		}
		if radius > 44 {
			radius = 44
		}
	}
	// Immagini integrali per media e varianza locali.
	stride := w + 1
	sum := make([]float64, stride*(h+1))
	sq := make([]float64, stride*(h+1))
	globalMin, globalMax := 255.0, 0.0
	for y := 0; y < h; y++ {
		var rowSum, rowSq float64
		for x := 0; x < w; x++ {
			v := float64(lum[y*w+x])
			if v < globalMin {
				globalMin = v
			}
			if v > globalMax {
				globalMax = v
			}
			rowSum += v
			rowSq += v * v
			sum[(y+1)*stride+(x+1)] = sum[y*stride+(x+1)] + rowSum
			sq[(y+1)*stride+(x+1)] = sq[y*stride+(x+1)] + rowSq
		}
	}
	matrix, err := gozxing.NewBitMatrix(w, h)
	if err != nil {
		return nil, err
	}
	k := 0.2
	if b.mode == "wolf" {
		k = 0.32
	} else if b.mode == "niblack" {
		k = -0.18
	}
	for y := 0; y < h; y++ {
		y0 := y - radius
		if y0 < 0 {
			y0 = 0
		}
		y1 := y + radius + 1
		if y1 > h {
			y1 = h
		}
		for x := 0; x < w; x++ {
			x0 := x - radius
			if x0 < 0 {
				x0 = 0
			}
			x1 := x + radius + 1
			if x1 > w {
				x1 = w
			}
			count := float64((x1 - x0) * (y1 - y0))
			s := sum[y1*stride+x1] - sum[y0*stride+x1] - sum[y1*stride+x0] + sum[y0*stride+x0]
			q := sq[y1*stride+x1] - sq[y0*stride+x1] - sq[y1*stride+x0] + sq[y0*stride+x0]
			mean := s / count
			variance := q/count - mean*mean
			if variance < 0 {
				variance = 0
			}
			std := math.Sqrt(variance)
			var threshold float64
			switch b.mode {
			case "wolf":
				den := globalMax - globalMin
				if den < 1 {
					den = 1
				}
				threshold = mean - k*(mean-globalMin)*(std/128+(mean-globalMin)/den*0.25)
			case "niblack":
				threshold = mean + k*std
			default: // sauvola
				threshold = mean * (1 + k*(std/128-1))
			}
			if float64(lum[y*w+x]) < threshold {
				matrix.Set(x, y)
			}
		}
	}
	b.matrix = matrix
	return matrix, nil
}
