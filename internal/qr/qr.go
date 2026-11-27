// Package qr implementa la codifica e il rendering dei codici QR.
package qr

import (
	"errors"
	"fmt"

	"rsc.io/qr/coding"
)

// Matrix è la matrice di moduli di un codice QR.
type Matrix struct {
	Size    int
	Dark    []bool // row-major, true = modulo scuro
	Version int
	Level   string
	Mask    int
}

// At restituisce true se il modulo (x,y) è scuro.
func (m *Matrix) At(x, y int) bool {
	if x < 0 || y < 0 || x >= m.Size || y >= m.Size {
		return false
	}
	return m.Dark[y*m.Size+x]
}

// Encode codifica content al livello di correzione indicato (L, M, Q, H).
// Sceglie la versione minima e la maschera con la penalità più bassa,
// come prescrive lo standard ISO/IEC 18004.
func Encode(content, level string) (*Matrix, error) {
	if content == "" {
		return nil, errors.New("contenuto vuoto")
	}
	key := level + "\x00" + content
	if m, ok := matrices.get(key); ok {
		return m, nil
	}
	matrices.mu.Lock()
	matrices.misses++
	matrices.mu.Unlock()
	m, err := encodeMatrix(content, level)
	if err != nil {
		return nil, err
	}
	matrices.put(key, m)
	return m, nil
}

func encodeMatrix(content, level string) (*Matrix, error) {
	lvl, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	var enc coding.Encoding
	switch {
	case coding.Num(content).Check() == nil:
		enc = coding.Num(content)
	case coding.Alpha(content).Check() == nil:
		enc = coding.Alpha(content)
	default:
		enc = coding.String(content)
	}

	var version coding.Version
	for version = coding.MinVersion; version <= coding.MaxVersion; version++ {
		if enc.Bits(version) <= version.DataBytes(lvl)*8 {
			break
		}
	}
	if version > coding.MaxVersion {
		return nil, fmt.Errorf("contenuto troppo lungo per un QR (%d caratteri)", len(content))
	}

	bestPenalty := int(^uint(0) >> 1)
	var best *coding.Code
	bestMask := 0
	for mask := coding.Mask(0); mask < 8; mask++ {
		plan, err := coding.NewPlan(version, lvl, mask)
		if err != nil {
			return nil, err
		}
		code, err := plan.Encode(enc)
		if err != nil {
			return nil, err
		}
		if p := penalty(code); p < bestPenalty {
			bestPenalty = p
			best = code
			bestMask = int(mask)
		}
	}
	if best == nil {
		return nil, errors.New("codifica QR fallita")
	}

	m := &Matrix{
		Size:    best.Size,
		Dark:    make([]bool, best.Size*best.Size),
		Version: int(version),
		Level:   levelName(lvl),
		Mask:    bestMask,
	}
	for y := 0; y < best.Size; y++ {
		for x := 0; x < best.Size; x++ {
			m.Dark[y*best.Size+x] = best.Black(x, y)
		}
	}
	return m, nil
}

func parseLevel(level string) (coding.Level, error) {
	switch level {
	case "", "M", "m":
		return coding.M, nil
	case "L", "l":
		return coding.L, nil
	case "Q", "q":
		return coding.Q, nil
	case "H", "h":
		return coding.H, nil
	}
	return coding.M, fmt.Errorf("livello di correzione non valido: %q", level)
}

func levelName(l coding.Level) string {
	switch l {
	case coding.L:
		return "L"
	case coding.M:
		return "M"
	case coding.Q:
		return "Q"
	case coding.H:
		return "H"
	}
	return "M"
}

// penalty calcola il punteggio di penalità della matrice secondo le
// quattro regole dello standard.
func penalty(c *coding.Code) int {
	n := c.Size
	score := 0

	// Regola 1: serie di 5 o più moduli dello stesso colore.
	for y := 0; y < n; y++ {
		run, prev := 1, c.Black(0, y)
		for x := 1; x < n; x++ {
			cur := c.Black(x, y)
			if cur == prev {
				run++
				continue
			}
			if run >= 5 {
				score += 3 + run - 5
			}
			run, prev = 1, cur
		}
		if run >= 5 {
			score += 3 + run - 5
		}
	}
	for x := 0; x < n; x++ {
		run, prev := 1, c.Black(x, 0)
		for y := 1; y < n; y++ {
			cur := c.Black(x, y)
			if cur == prev {
				run++
				continue
			}
			if run >= 5 {
				score += 3 + run - 5
			}
			run, prev = 1, cur
		}
		if run >= 5 {
			score += 3 + run - 5
		}
	}

	// Regola 2: blocchi 2x2 dello stesso colore.
	for y := 0; y < n-1; y++ {
		for x := 0; x < n-1; x++ {
			a := c.Black(x, y)
			if a == c.Black(x+1, y) && a == c.Black(x, y+1) && a == c.Black(x+1, y+1) {
				score += 3
			}
		}
	}

	// Regola 3: sequenze simili ai finder pattern.
	p1 := [11]bool{true, false, true, true, true, false, true, false, false, false, false}
	p2 := [11]bool{false, false, false, false, true, false, true, true, true, false, true}
	matchRow := func(y, x0 int, p *[11]bool) bool {
		for i := 0; i < 11; i++ {
			if c.Black(x0+i, y) != p[i] {
				return false
			}
		}
		return true
	}
	matchCol := func(x, y0 int, p *[11]bool) bool {
		for i := 0; i < 11; i++ {
			if c.Black(x, y0+i) != p[i] {
				return false
			}
		}
		return true
	}
	for y := 0; y < n; y++ {
		for x := 0; x+11 <= n; x++ {
			if matchRow(y, x, &p1) || matchRow(y, x, &p2) {
				score += 40
			}
		}
	}
	for x := 0; x < n; x++ {
		for y := 0; y+11 <= n; y++ {
			if matchCol(x, y, &p1) || matchCol(x, y, &p2) {
				score += 40
			}
		}
	}

	// Regola 4: proporzione dei moduli scuri.
	dark := 0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if c.Black(x, y) {
				dark++
			}
		}
	}
	total := n * n
	pct := dark * 100 / total
	dev := pct - 50
	if dev < 0 {
		dev = -dev
	}
	score += 10 * (dev / 5)

	return score
}
