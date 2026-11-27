package engine

import "math"

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func Clamp32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Hash2 è un hash deterministico per coordinate e seed.
func Hash2(x, y int64, seed int64) uint64 {
	h := uint64(x+1)*0x9E3779B97F4A7C15 ^ uint64(y+1)*0xC2B2AE3D27D4EB4F ^ uint64(seed)*0x165667B19E3779F9
	h ^= h >> 30
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 27
	h *= 0x94D049BB133111EB
	h ^= h >> 31
	return h
}

func HashUnit(x, y int64, seed int64) float64 {
	return float64(Hash2(x, y, seed)&0xFFFFFF) / float64(0xFFFFFF)
}

// BlendChannel applica una modalità di fusione a un singolo canale.
func BlendChannel(mode string, base, top float32) float32 {
	if fn := lookupBlend(mode); fn != nil {
		return fn(base, top)
	}
	switch mode {
	case "multiply":
		return base * top
	case "screen":
		return 1 - (1-base)*(1-top)
	case "overlay":
		if base < 0.5 {
			return 2 * base * top
		}
		return 1 - 2*(1-base)*(1-top)
	case "softlight":
		if top < 0.5 {
			return base - (1-2*top)*base*(1-base)
		}
		return base + (2*top-1)*(mathf(base)-base)
	case "hardlight":
		if top < 0.5 {
			return 2 * base * top
		}
		return 1 - 2*(1-base)*(1-top)
	case "difference":
		return float32(math.Abs(float64(base - top)))
	case "darken":
		if base < top {
			return base
		}
		return top
	case "lighten":
		if base > top {
			return base
		}
		return top
	case "colordodge":
		if top >= 1 {
			return 1
		}
		return float32(Clamp(float64(base/(1-top)), 0, 1))
	case "colorburn":
		if top <= 0 {
			return 0
		}
		return 1 - float32(Clamp(float64((1-base)/top), 0, 1))
	default:
		return top
	}
}

func mathf(x float32) float32 {
	// Curva morbida usata dal blend soft-light.
	if x <= 0.25 {
		return ((16*x-12)*x + 4) * x
	}
	return sqrtf(x)
}

func sqrtf(x float32) float32 { return float32(math.Sqrt(float64(x))) }

// ApplyTone applica contrasto e luminosità a un colore.
func ApplyTone(c [3]float32, contrast, brightness float64) [3]float32 {
	if contrast == 1 && brightness == 0 {
		return c
	}
	for i := range c {
		v := (float64(c[i])-0.5)*contrast + 0.5 + brightness
		c[i] = float32(Clamp(v, 0, 1))
	}
	return c
}

func MixColor(a, b [3]float32, t float32) [3]float32 {
	return [3]float32{
		a[0] + (b[0]-a[0])*t,
		a[1] + (b[1]-a[1])*t,
		a[2] + (b[2]-a[2])*t,
	}
}

// JitterColor sposta leggermente tonalità e luminosità di un colore.
func JitterColor(c [3]float32, amount float64, hx, hy int64, seed int64) [3]float32 {
	if amount <= 0 {
		return c
	}
	h := Hash2(hx, hy, seed)
	hueShift := (float64(h&0x3FF)/1023 - 0.5) * amount * 80
	lightShift := (float64((h>>10)&0x3FF)/1023 - 0.5) * amount * 0.28
	satShift := (float64((h>>20)&0x3FF)/1023 - 0.5) * amount * 0.35
	hh, ss, ll := RGBToHSL(float64(c[0]), float64(c[1]), float64(c[2]))
	hh = math.Mod(hh+hueShift+360, 360)
	ss = Clamp(ss+satShift, 0, 1)
	ll = Clamp(ll+lightShift, 0.02, 0.98)
	r, g, b := HSLToRGB(hh, ss, ll)
	return [3]float32{float32(r), float32(g), float32(b)}
}

func RGBToHSL(r, g, b float64) (h, s, l float64) {
	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	return
}

func HSLToRGB(h, s, l float64) (r, g, b float64) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}
