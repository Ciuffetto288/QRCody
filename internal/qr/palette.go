package qr

import (
	"math"
	"sort"
)

// ExtractPalette estrae fino a n colori dominanti da un'immagine
// (data URL o base64). Serve per proporre una palette coerente col logo.
func ExtractPalette(data string, n int) []Color {
	src, err := decodeImageData(data)
	if err != nil {
		return nil
	}
	if n <= 0 {
		n = 4
	}
	if n > 8 {
		n = 8
	}
	b := src.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return nil
	}
	stepX := b.Dx()/120 + 1
	stepY := b.Dy()/120 + 1

	type bucket struct {
		r, g, b, count int
	}
	buckets := map[uint32]*bucket{}
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r16, g16, b16, a16 := src.At(x, y).RGBA()
			if a16 < 0x4000 {
				continue
			}
			r := int(r16 >> 8)
			g := int(g16 >> 8)
			bl := int(b16 >> 8)
			// Scarta il quasi-bianco: non è un colore di marca.
			if r > 246 && g > 246 && bl > 246 {
				continue
			}
			key := uint32(r>>4)<<8 | uint32(g>>4)<<4 | uint32(bl>>4)
			bk := buckets[key]
			if bk == nil {
				bk = &bucket{r: 0, g: 0, b: 0}
				buckets[key] = bk
			}
			bk.r += r
			bk.g += g
			bk.b += bl
			bk.count++
		}
	}
	if len(buckets) == 0 {
		return nil
	}
	list := make([]*bucket, 0, len(buckets))
	for _, bk := range buckets {
		list = append(list, bk)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].count > list[j].count })

	out := make([]Color, 0, n)
	for _, bk := range list {
		if bk.count == 0 {
			continue
		}
		c := Color(hexOf(bk.r/bk.count, bk.g/bk.count, bk.b/bk.count))
		distinct := true
		for _, prev := range out {
			if colorDistance(prev, c) < 36 {
				distinct = false
				break
			}
		}
		if distinct {
			out = append(out, c)
		}
		if len(out) >= n {
			break
		}
	}
	return out
}

func hexOf(r, g, b int) string {
	const digits = "0123456789ABCDEF"
	clamp8 := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return v
	}
	r, g, b = clamp8(r), clamp8(g), clamp8(b)
	return "#" + string([]byte{
		digits[r>>4], digits[r&15],
		digits[g>>4], digits[g&15],
		digits[b>>4], digits[b&15],
	})
}

func colorDistance(a, b Color) float64 {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	dr := float64(int(ar) - int(br))
	dg := float64(int(ag) - int(bg))
	db := float64(int(ab) - int(bb))
	return math.Sqrt(dr*dr + dg*dg + db*db)
}
