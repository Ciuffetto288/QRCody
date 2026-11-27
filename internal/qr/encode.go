package qr

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/tiff"
)

// EncodeRaster converte il PNG del QR in JPEG o TIFF.
// Il JPEG non ha trasparenza: viene appoggiato su uno sfondo pieno.
func EncodeRaster(pngData []byte, format string, background Color) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, err
	}
	switch format {
	case "jpg", "jpeg":
		dst := image.NewNRGBA(src.Bounds())
		r, g, b, a := background.RGBA()
		if a == 0 {
			r, g, b, a = 255, 255, 255, 255
		}
		stddraw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.NRGBA{R: r, G: g, B: b, A: 255}}, image.Point{}, stddraw.Src)
		stddraw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, stddraw.Over)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 94}); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "tif", "tiff":
		var buf bytes.Buffer
		if err := tiff.Encode(&buf, src, &tiff.Options{Compression: tiff.Deflate, Predictor: true}); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	return nil, errors.New("formato immagine non supportato")
}
