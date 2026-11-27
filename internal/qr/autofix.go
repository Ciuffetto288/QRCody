package qr

import (
	"math"
	"sort"
)

// FixResult contiene lo stile corretto e il report della nuova verifica.
type FixResult struct {
	Style   Style       `json:"style"`
	Changes []string    `json:"changes"`
	OK      bool        `json:"ok"`
	Score   int         `json:"score"`
	Grade   string      `json:"grade"`
	Message string      `json:"message"`
	Report  *ScanReport `json:"report,omitempty"`
}

// SuggestFix applica correzioni progressive e riverifica il codice. Prima
// interviene sui parametri a rischio, poi semplifica il Motore creativo e
// infine ripiega su uno stile sicuro mantenendo l'identità cromatica.
func SuggestFix(payload string, style Style, px int) (*FixResult, error) {
	st := style
	st.Normalize()
	changes := make([]string, 0, 8)

	if st.ECC != "H" {
		st.ECC = "H"
		changes = append(changes, "Correzione errori portata a H (30%)")
	}
	if st.QuietZone < 4 {
		st.QuietZone = 4
		changes = append(changes, "Zona di silenzio portata a 4 moduli")
	}
	if st.ModuleScale < 0.9 {
		st.ModuleScale = 0.9
		changes = append(changes, "Moduli ingranditi al 90%")
	}
	if st.ModuleGap > 0.12 {
		st.ModuleGap = 0.12
		changes = append(changes, "Spazio tra i moduli ridotto a 0,12")
	}
	if st.ModuleJitter > 0 {
		st.ModuleJitter = 0
		changes = append(changes, "Irregolarità dei moduli rimossa")
	}
	if st.ModuleRotation != 0 {
		st.ModuleRotation = 0
		changes = append(changes, "Rotazione dei moduli rimossa")
	}
	if st.Logo.Enabled && st.Logo.Scale > 0.18 {
		st.Logo.Scale = 0.18
		changes = append(changes, "Logo ridotto al 18%")
	}
	if st.Pattern.Type != "none" && st.Pattern.Opacity > 0.3 {
		st.Pattern.Opacity = 0.3
		changes = append(changes, "Motivo di sfondo reso più leggero")
	}
	if st.Creative.Enabled {
		if !st.Creative.SafeMode {
			st.Creative.SafeMode = true
			changes = append(changes, "Protezione leggibilità attivata")
		}
		if st.Creative.Texture.Type == "image" {
			st.Creative.Texture.Type = "none"
			changes = append(changes, "Texture fotografica rimossa")
		}
		if len(st.Creative.Overrides) > 20 {
			st.Creative.Overrides = nil
			changes = append(changes, "Override dei singoli moduli rimossi")
		}
	}
	st.Normalize()
	report, err := CameraCheck(payload, st, px)
	if err != nil {
		return nil, err
	}

	if !report.OK && st.Creative.Enabled {
		st.Creative.Texture.Type = "none"
		st.Creative.Effect.Type = "none"
		st.Creative.ShapeMix = 0
		st.Creative.ColorJitter = 0
		st.Creative.ScaleJitter = 0
		st.Creative.RotationJitter = 0
		st.Creative.Pixelate = 0
		st.Creative.Mask = ""
		st.Creative.Overrides = nil
		st.Connected = false
		changes = append(changes, "Motore creativo semplificato (texture, effetti e maschere disattivati)")
		st.Normalize()
		report, err = CameraCheck(payload, st, px)
		if err != nil {
			return nil, err
		}
	}

	if !report.OK {
		st = safeFallback(st)
		changes = append(changes, "Stile ridotto a una configurazione sicura, colori conservati")
		report, err = CameraCheck(payload, st, px)
		if err != nil {
			return nil, err
		}
	}

	changes = dedupeStrings(changes)
	sort.Strings(changes)
	return &FixResult{
		Style:   st,
		Changes: changes,
		OK:      report.OK,
		Score:   report.Score,
		Grade:   report.Grade,
		Message: report.Summary(),
		Report:  report,
	}, nil
}

func safeFallback(st Style) Style {
	fb := DefaultStyle()
	fb.FG = st.FG
	fb.BG = st.BG
	fb.Transparent = st.Transparent
	fb.Gradient = st.Gradient
	fb.BGradient = st.BGradient
	fb.UseEyeColors = st.UseEyeColors
	fb.EyeOuter = st.EyeOuter
	fb.EyeInner = st.EyeInner
	fb.EyeFrame = "squircle"
	fb.EyeBall = "squircle"
	fb.EyeThickness = st.EyeThickness
	fb.Frame = st.Frame
	fb.CanvasShape = st.CanvasShape
	fb.CanvasRadius = st.CanvasRadius
	fb.Border = st.Border
	fb.Shadow = st.Shadow
	fb.ModuleShape = "rounded"
	fb.ModuleGap = 0.08
	fb.ModuleScale = 1
	fb.ModuleRadius = st.ModuleRadius
	fb.ECC = "H"
	fb.QuietZone = 4
	fb.Pattern = Pattern{Type: "none", Color: st.Pattern.Color, Opacity: 0.35, Scale: 1}
	fb.Logo = st.Logo
	if fb.Logo.Enabled {
		fb.Logo.Scale = math.Min(fb.Logo.Scale, 0.18)
		fb.Logo.Padding = math.Max(fb.Logo.Padding, 0.12)
	}
	fb.Normalize()
	return fb
}
