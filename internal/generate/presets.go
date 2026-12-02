package generate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// Preset è uno stile pronto, pensato per restare leggibile.
type Preset struct {
	Name  string   `json:"name"`
	Label string   `json:"label"`
	Style qr.Style `json:"style"`
}

var presetOrder = []string{
	"classic", "minimal", "soft", "ocean", "violet", "gold", "mint", "neon", "rings",
}

var builtinPresets = map[string]Preset{
	"classic": {Name: "classic", Label: "Classic", Style: qr.DefaultStyle()},
	"minimal": {Name: "minimal", Label: "Minimal", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "square"
		st.ModuleGap = 0
		st.ModuleRadius = 0
		st.FG = "#000000"
		st.BG = "#FFFFFF"
		st.ECC = "M"
		return st
	}()},
	"soft": {Name: "soft", Label: "Soft", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "rounded"
		st.ModuleGap = 0.05
		st.ModuleRadius = 0.5
		st.FG = "#1F2937"
		st.BG = "#F9FAFB"
		st.ECC = "Q"
		st.CanvasShape = "rounded"
		st.CanvasRadius = 0.12
		st.Border.Enabled = true
		st.Border.Width = 0.3
		st.Border.Color = "#E5E7EB"
		return st
	}()},
	"ocean": {Name: "ocean", Label: "Ocean", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "dot"
		st.ModuleGap = 0.1
		st.ModuleRadius = 0.5
		st.FG = "#0369A1"
		st.BG = "#F0F9FF"
		st.ECC = "Q"
		st.Gradient.Enabled = true
		st.Gradient.Type = "linear"
		st.Gradient.Angle = 45
		st.Gradient.Stops = []qr.GradientStop{{Offset: 0, Color: "#0EA5E9"}, {Offset: 1, Color: "#1D4ED8"}}
		st.EyeFrame = "rounded"
		st.EyeBall = "circle"
		st.UseEyeColors = true
		st.EyeOuter = "#0C4A6E"
		st.EyeInner = "#0C4A6E"
		return st
	}()},
	"violet": {Name: "violet", Label: "Violet", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "squircle"
		st.ModuleGap = 0.06
		st.ModuleRadius = 0.4
		st.FG = "#6D28D9"
		st.BG = "#FAF5FF"
		st.ECC = "Q"
		st.CanvasShape = "rounded"
		st.CanvasRadius = 0.1
		return st
	}()},
	"gold": {Name: "gold", Label: "Gold", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "classy"
		st.ModuleGap = 0.06
		st.ModuleRadius = 0.4
		st.FG = "#92400E"
		st.BG = "#FFFBEB"
		st.ECC = "Q"
		st.EyeFrame = "leaf"
		st.EyeBall = "rounded"
		st.CanvasShape = "rounded"
		st.CanvasRadius = 0.1
		return st
	}()},
	"mint": {Name: "mint", Label: "Mint", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "rounded"
		st.ModuleGap = 0.05
		st.ModuleRadius = 0.45
		st.FG = "#047857"
		st.BG = "#ECFDF5"
		st.ECC = "Q"
		return st
	}()},
	"neon": {Name: "neon", Label: "Neon", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "dot"
		st.ModuleGap = 0.08
		st.ModuleRadius = 0.5
		st.FG = "#0891B2"
		st.BG = "#FFFFFF"
		st.ECC = "H"
		st.Gradient.Enabled = true
		st.Gradient.Type = "linear"
		st.Gradient.Angle = 135
		st.Gradient.Stops = []qr.GradientStop{{Offset: 0, Color: "#06B6D4"}, {Offset: 1, Color: "#2563EB"}}
		return st
	}()},
	"rings": {Name: "rings", Label: "Rings", Style: func() qr.Style {
		st := qr.DefaultStyle()
		st.ModuleShape = "dot"
		st.ModuleGap = 0.12
		st.ModuleRadius = 0.5
		st.FG = "#111111"
		st.BG = "#FFFFFF"
		st.ECC = "Q"
		st.EyeFrame = "circle"
		st.EyeBall = "circle"
		return st
	}()},
}

// Presets restituisce i preset in ordine stabile.
func Presets() []Preset {
	out := make([]Preset, 0, len(presetOrder))
	for _, name := range presetOrder {
		if p, ok := builtinPresets[name]; ok {
			out = append(out, Preset{Name: p.Name, Label: p.Label, Style: cloneStyle(p.Style)})
		}
	}
	return out
}

// PresetNames restituisce solo i nomi, in ordine stabile.
func PresetNames() []string {
	out := make([]string, len(presetOrder))
	copy(out, presetOrder)
	return out
}

// FindPreset cerca un preset per nome (case-insensitive).
func FindPreset(name string) (qr.Style, bool) {
	p, ok := builtinPresets[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return qr.Style{}, false
	}
	return cloneStyle(p.Style), true
}

// ResolveStyle costruisce lo stile finale: template, poi preset, poi patch
// JSON parziale. La patch vince sui valori precedenti.
func ResolveStyle(preset string, patch map[string]any, templateID string) (qr.Style, error) {
	st := qr.DefaultStyle()

	if templateID != "" {
		tpl, ok := qr.IndustryTemplateByID(templateID)
		if !ok {
			return st, fmt.Errorf("unknown template %q", templateID)
		}
		st = cloneStyle(tpl.Style)
	}

	if strings.TrimSpace(preset) != "" {
		p, ok := FindPreset(preset)
		if !ok {
			return st, fmt.Errorf("unknown preset %q (available: %s)", preset, strings.Join(PresetNames(), ", "))
		}
		st = p
	}

	if len(patch) > 0 {
		clean := make(map[string]any, len(patch))
		for k, v := range patch {
			clean[k] = v
		}
		// "creative" è il nome che un agente sceglierebbe; il campo JSON
		// storico dello stile è "pixel".
		if creative, ok := clean["creative"]; ok {
			if _, has := clean["pixel"]; !has {
				clean["pixel"] = creative
			}
			delete(clean, "creative")
		}
		raw, err := json.Marshal(clean)
		if err != nil {
			return st, fmt.Errorf("style: %w", err)
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&st); err != nil {
			return st, fmt.Errorf("style: %w", err)
		}
	}

	st.Normalize()
	return st, nil
}

// StyleNames elenca le forme, le texture e gli effetti accettati. Serve al
// server MCP per documentare i valori validi senza duplicare i registri.
func StyleNames() map[string][]string {
	return map[string][]string{
		"moduleShapes": {
			"square", "rounded", "dot", "classy", "diamond", "star", "plus", "triangle",
			"hexagon", "squircle", "cross", "leaf", "shield", "cut", "extra", "octagon",
			"notch", "burst",
		},
		"eyeShapes":     {"square", "rounded", "circle", "leaf", "shield", "cut", "extra", "squircle"},
		"canvasShapes":  {"square", "rounded", "circle", "squircle", "arch", "ticket", "hexagon"},
		"gradientTypes": {"linear", "radial", "conic", "repeating-linear", "repeating-radial"},
		"textures": {
			"none", "noise", "dots", "stripes", "checker", "grid", "halftone",
			"waves", "bricks", "scanlines", "speckle", "rings", "image",
		},
		"effects": {
			"none", "emboss", "engrave", "bevel", "gloss", "innerGlow", "outerGlow",
			"neon", "innerShadow", "outline", "shadow",
		},
		"ecc": {"L", "M", "Q", "H"},
	}
}

// SortedKeys è un piccolo aiuto per output deterministici.
func SortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func cloneStyle(s qr.Style) qr.Style {
	c := s
	c.Gradient.Stops = append([]qr.GradientStop(nil), s.Gradient.Stops...)
	c.BGradient.Stops = append([]qr.GradientStop(nil), s.BGradient.Stops...)
	c.Creative.AltShapes = append([]string(nil), s.Creative.AltShapes...)
	c.Creative.Overrides = append([]qr.ModuleOverride(nil), s.Creative.Overrides...)
	return c
}
