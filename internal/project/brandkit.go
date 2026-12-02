package project

import (
	"errors"
	"sort"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// BrandKit raccoglie l'identità visiva di un marchio da riapplicare in un
// clic a qualsiasi codice: colori, carattere, logo e forme.
type BrandKit struct {
	Name        string   `json:"name"`
	Primary     qr.Color `json:"primary"`
	Secondary   qr.Color `json:"secondary"`
	Accent      qr.Color `json:"accent"`
	Background  qr.Color `json:"background"`
	Foreground  qr.Color `json:"foreground"`
	Font        string   `json:"font"`
	Logo        string   `json:"logo"` // data URL o base64
	ModuleShape string   `json:"moduleShape"`
	EyeFrame    string   `json:"eyeFrame"`
	EyeBall     string   `json:"eyeBall"`
	CanvasShape string   `json:"canvasShape"`
}

// DefaultBrandKit restituisce un kit neutro pronto da personalizzare.
func DefaultBrandKit() BrandKit {
	return BrandKit{
		Name:        "Nuovo marchio",
		Primary:     "#111827",
		Secondary:   "#2563EB",
		Accent:      "#2563EB",
		Background:  "#FFFFFF",
		Foreground:  "#111827",
		Font:        "sans",
		ModuleShape: "rounded",
		EyeFrame:    "rounded",
		EyeBall:     "circle",
		CanvasShape: "square",
	}
}

// Apply applica il kit a uno stile esistente senza toccare contenuto e
// impostazioni di sicurezza (ECC, quiet zone, verifica).
func (b BrandKit) Apply(style qr.Style) qr.Style {
	style.Normalize()
	if b.Primary != "" {
		style.FG = b.Primary
	}
	if b.Background != "" {
		style.BG = b.Background
	}
	if b.Foreground != "" {
		style.Frame.TextColor = b.Foreground
	}
	if b.Font != "" {
		style.Frame.Font = b.Font
	}
	if b.ModuleShape != "" {
		style.ModuleShape = b.ModuleShape
	}
	if b.EyeFrame != "" {
		style.EyeFrame = b.EyeFrame
	}
	if b.EyeBall != "" {
		style.EyeBall = b.EyeBall
	}
	if b.CanvasShape != "" {
		style.CanvasShape = b.CanvasShape
	}
	if b.Logo != "" {
		style.Logo.Data = b.Logo
		style.Logo.Enabled = true
	}
	// Gradiente coerente quando sono definiti entrambi i colori.
	if b.Primary != "" && b.Secondary != "" && b.Primary != b.Secondary {
		style.Gradient.Enabled = true
		style.Gradient.Type = "linear"
		style.Gradient.Angle = 45
		style.Gradient.Stops = []qr.GradientStop{
			{Offset: 0, Color: b.Primary},
			{Offset: 1, Color: b.Secondary},
		}
	}
	if b.Accent != "" {
		style.UseEyeColors = true
		style.EyeOuter = b.Primary
		style.EyeInner = b.Accent
	}
	style.Normalize()
	return style
}

// BrandKits restituisce i kit salvati, ordinati per nome.
func (s *Store) BrandKits() ([]BrandKit, error) {
	var out []BrandKit
	if err := readJSON(s.path("brandkits.json"), &out); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// SaveBrandKit crea o sostituisce un kit.
func (s *Store) SaveBrandKit(kit BrandKit) error {
	if kit.Name == "" {
		return errors.New("il nome del brand kit è obbligatorio")
	}
	list, err := s.BrandKits()
	if err != nil {
		return err
	}
	found := false
	for i := range list {
		if list[i].Name == kit.Name {
			list[i] = kit
			found = true
		}
	}
	if !found {
		list = append(list, kit)
	}
	return s.writeJSON("brandkits.json", list)
}

// DeleteBrandKit rimuove un kit.
func (s *Store) DeleteBrandKit(name string) error {
	list, err := s.BrandKits()
	if err != nil {
		return err
	}
	out := list[:0]
	for _, k := range list {
		if k.Name != name {
			out = append(out, k)
		}
	}
	return s.writeJSON("brandkits.json", out)
}
