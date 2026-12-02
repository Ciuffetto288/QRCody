package qr

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Ciuffetto288/QRCody/engine"
)

// Color è un colore esadecimale #RRGGBB o #RRGGBBAA.
type Color string

// DefaultStyle restituisce uno stile pulito e leggibile.
func DefaultStyle() Style {
	return Style{
		ModuleShape:  "square",
		ModuleGap:    0.08,
		ModuleRadius: 0.35,
		EyeFrame:     "square",
		EyeBall:      "square",
		FG:           "#111111",
		BG:           "#FFFFFF",
		EyeOuter:     "#111111",
		EyeInner:     "#111111",
		QuietZone:    4,
		ECC:          "M",
		Gradient:     Gradient{Type: "linear", Angle: 45},
		BGradient:    Gradient{Type: "linear", Angle: 90},
		Logo:         Logo{Scale: 0.2, Padding: 0.12, Radius: 0.2, Shape: "rounded", Opacity: 1, Background: "#FFFFFF", RingColor: "#111111"},
		Frame:        Frame{TextColor: "#111111", Background: "#FFFFFF", Height: 2.4, FontScale: 1, Radius: 0.25, Position: "bottom", Font: "sans", Align: "center"},
		Pattern:      Pattern{Type: "none", Color: "#E5E7EB", Opacity: 0.35, Scale: 1},
		ModuleScale:  1,
		EyeThickness: 1,
		CanvasShape:  "square",
		Border:       Border{Width: 0.5, Color: "#111111"},
		Shadow:       Shadow{Color: "#000000", Opacity: 0.18, Blur: 1.2, OffsetY: 0.8},
		Creative: CreativeStyle{
			Seed:      1,
			MaskMode:  "cut",
			MaskScale: 1,
			Contrast:  1,
			Texture:   Texture{Type: "none", Color: "#FFFFFF", Opacity: 0.35, Scale: 1, Blend: "over"},
			Effect:    Effect{Type: "none", Color: "#FFFFFF", Strength: 0.5, Radius: 0.15, Angle: 135},
			AltShapes: []string{"rounded", "dot", "squircle"},
		},
	}
}

// Pattern è un motivo decorativo disegnato sotto il QR.
type Pattern struct {
	Type    string  `json:"type"` // none | dots | grid | diagonal
	Color   Color   `json:"color"`
	Opacity float64 `json:"opacity"`
	Scale   float64 `json:"scale"`
}

type GradientStop struct {
	Offset float64 `json:"offset"`
	Color  Color   `json:"color"`
}

type Gradient struct {
	Enabled bool           `json:"enabled"`
	Type    string         `json:"type"` // linear | radial | conic | repeating-linear | repeating-radial
	Angle   float64        `json:"angle"`
	Repeat  float64        `json:"repeat,omitempty"`
	Stops   []GradientStop `json:"stops"`
}

type Logo struct {
	Enabled       bool    `json:"enabled"`
	Data          string  `json:"data"` // data URL o base64
	Scale         float64 `json:"scale"`
	Padding       float64 `json:"padding"`
	Radius        float64 `json:"radius"`
	Shape         string  `json:"shape"` // square | rounded | circle
	Opacity       float64 `json:"opacity"`
	Background    Color   `json:"background"`
	UseBackground bool    `json:"useBackground"`
	RingWidth     float64 `json:"ringWidth"`
	RingColor     Color   `json:"ringColor"`
}

type Frame struct {
	Enabled       bool    `json:"enabled"`
	Text          string  `json:"text"`
	Subtitle      string  `json:"subtitle"`
	TextColor     Color   `json:"textColor"`
	Background    Color   `json:"background"`
	Height        float64 `json:"height"` // in moduli
	FontScale     float64 `json:"fontScale"`
	LetterSpacing float64 `json:"letterSpacing"`
	Radius        float64 `json:"radius"`
	Uppercase     bool    `json:"uppercase"`
	Position      string  `json:"position"` // bottom | top
	Font          string  `json:"font"`     // sans | mono | italic
	Align         string  `json:"align"`    // left | center | right
}

// Border è il bordo che segue il contorno della scheda.
type Border struct {
	Enabled bool    `json:"enabled"`
	Width   float64 `json:"width"` // in moduli
	Color   Color   `json:"color"`
	Dashed  bool    `json:"dashed"`
}

// Shadow è l'ombra esterna della scheda.
type Shadow struct {
	Enabled bool    `json:"enabled"`
	Color   Color   `json:"color"`
	Opacity float64 `json:"opacity"`
	Blur    float64 `json:"blur"` // in moduli
	OffsetY float64 `json:"offsetY"`
}

// Texture è una texture del Motore creativo applicata ai moduli.
type Texture struct {
	Type    string  `json:"type"` // none | noise | dots | stripes | checker | grid | halftone | image
	Color   Color   `json:"color"`
	Opacity float64 `json:"opacity"`
	Scale   float64 `json:"scale"`
	Blend   string  `json:"blend"` // over | multiply | screen | overlay | softlight
	Data    string  `json:"data"`  // immagine, per type=image
}

// Effect è un effetto del Motore creativo applicato ai moduli.
type Effect struct {
	Type     string  `json:"type"` // none | emboss | engrave | innerGlow | outerGlow | outline | shadow
	Color    Color   `json:"color"`
	Strength float64 `json:"strength"`
	Radius   float64 `json:"radius"` // in moduli
	Angle    float64 `json:"angle"`  // direzione della luce, in gradi
}

// ModuleOverride personalizza un singolo modulo della matrice.
type ModuleOverride struct {
	X        int     `json:"x"`
	Y        int     `json:"y"`
	Shape    string  `json:"shape"`
	Color    Color   `json:"color"`
	Scale    float64 `json:"scale"`
	Rotation int     `json:"rotation"`
	OffsetX  float64 `json:"offsetX"`
	OffsetY  float64 `json:"offsetY"`
	Opacity  float64 `json:"opacity"`
	Texture  string  `json:"texture"`
	Effect   string  `json:"effect"`
}

// CreativeStyle raccoglie il Motore creativo. Il campo JSON resta "pixel" per compatibilità con i progetti esistenti.
type CreativeStyle struct {
	Enabled        bool             `json:"enabled"`
	Seed           int64            `json:"seed"`
	Texture        Texture          `json:"texture"`
	Effect         Effect           `json:"effect"`
	Mask           string           `json:"mask"`     // PNG in scala di grigi, data URL
	MaskMode       string           `json:"maskMode"` // cut | paint
	MaskScale      float64          `json:"maskScale"`
	ShapeMix       float64          `json:"shapeMix"`
	AltShapes      []string         `json:"altShapes"`
	ColorJitter    float64          `json:"colorJitter"`
	ScaleJitter    float64          `json:"scaleJitter"`
	RotationJitter float64          `json:"rotationJitter"`
	Pixelate       int              `json:"pixelate"`
	Contrast       float64          `json:"contrast"`
	Brightness     float64          `json:"brightness"`
	SafeMode       bool             `json:"safeMode"`
	Overrides      []ModuleOverride `json:"overrides"`
}

// Style raccoglie tutta la personalizzazione di un QR.
type Style struct {
	ModuleShape    string        `json:"moduleShape"`
	ModuleGap      float64       `json:"moduleGap"`
	ModuleRadius   float64       `json:"moduleRadius"`
	ModuleScale    float64       `json:"moduleScale"`
	ModuleJitter   float64       `json:"moduleJitter"`
	Connected      bool          `json:"connected"`
	EyeFrame       string        `json:"eyeFrame"`
	EyeBall        string        `json:"eyeBall"`
	EyeThickness   float64       `json:"eyeThickness"`
	FG             Color         `json:"fg"`
	BG             Color         `json:"bg"`
	Gradient       Gradient      `json:"gradient"`
	BGradient      Gradient      `json:"bgGradient"`
	EyeOuter       Color         `json:"eyeOuter"`
	EyeInner       Color         `json:"eyeInner"`
	UseEyeColors   bool          `json:"useEyeColors"`
	QuietZone      int           `json:"quietZone"`
	ECC            string        `json:"ecc"`
	Logo           Logo          `json:"logo"`
	Frame          Frame         `json:"frame"`
	Pattern        Pattern       `json:"pattern"`
	ModuleRotation int           `json:"moduleRotation"`
	EyeRotation    int           `json:"eyeRotation"`
	CanvasRadius   float64       `json:"canvasRadius"`
	CanvasShape    string        `json:"canvasShape"`
	Border         Border        `json:"border"`
	Shadow         Shadow        `json:"shadow"`
	Transparent    bool          `json:"transparent"`
	Dither         bool          `json:"dither"`
	Creative       CreativeStyle `json:"pixel"`
}

func normalizeGradientType(t string) string {
	switch t {
	case "linear", "radial", "conic", "repeating-linear", "repeating-radial":
		return t
	default:
		return "linear"
	}
}

func normalizeGradientRepeat(r float64) float64 {
	if r <= 0 {
		return 1
	}
	return clamp(r, 1, 16)
}

var moduleShapes = map[string]bool{
	"square": true, "rounded": true, "dot": true, "classy": true,
	"diamond": true, "star": true, "plus": true, "triangle": true,
	"hexagon": true, "squircle": true, "cross": true,
	"leaf": true, "shield": true, "cut": true, "extra": true,
	"octagon": true, "notch": true, "burst": true,
}

var eyeShapes = map[string]bool{
	"square": true, "rounded": true, "circle": true, "leaf": true,
	"shield": true, "cut": true, "extra": true, "squircle": true,
}

var canvasShapes = map[string]bool{
	"square": true, "rounded": true, "circle": true, "squircle": true,
	"arch": true, "ticket": true, "hexagon": true,
}

var textureTypes = map[string]bool{
	"none": true, "noise": true, "dots": true, "stripes": true,
	"checker": true, "grid": true, "halftone": true, "image": true,
	"waves": true, "bricks": true, "scanlines": true, "speckle": true, "rings": true,
}

var textureBlends = map[string]bool{
	"over": true, "multiply": true, "screen": true, "overlay": true,
	"softlight": true, "hardlight": true, "difference": true,
	"darken": true, "lighten": true, "colordodge": true, "colorburn": true,
}

var effectTypes = map[string]bool{
	"none": true, "emboss": true, "engrave": true, "innerGlow": true,
	"outerGlow": true, "outline": true, "shadow": true,
	"bevel": true, "gloss": true, "innerShadow": true, "neon": true,
}

// Normalize applica i valori di default e limita quelli fuori scala.
func (s *Style) Normalize() {
	// La slice degli stop può essere condivisa tra chiamate concorrenti
	// (es. batch): va clonata prima di modificarla.
	if len(s.Gradient.Stops) > 0 {
		stops := make([]GradientStop, len(s.Gradient.Stops))
		copy(stops, s.Gradient.Stops)
		s.Gradient.Stops = stops
	}
	if len(s.BGradient.Stops) > 0 {
		stops := make([]GradientStop, len(s.BGradient.Stops))
		copy(stops, s.BGradient.Stops)
		s.BGradient.Stops = stops
	}
	if s.ModuleShape == "" || (!moduleShapes[s.ModuleShape] && lookupShape(s.ModuleShape) == nil) {
		s.ModuleShape = "square"
	}
	s.ModuleGap = clamp(s.ModuleGap, 0, 0.35)
	s.ModuleRadius = clamp(s.ModuleRadius, 0, 0.5)
	if s.ModuleScale == 0 {
		s.ModuleScale = 1
	}
	s.ModuleScale = clamp(s.ModuleScale, 0.55, 1)
	s.ModuleJitter = clamp(s.ModuleJitter, 0, 0.2)
	if s.Connected {
		// I moduli connessi non hanno senso con spazio o rotazione.
		s.ModuleGap = 0
		s.ModuleJitter = 0
		s.ModuleRotation = 0
	}
	if s.EyeFrame == "" || (!eyeShapes[s.EyeFrame] && lookupShape(s.EyeFrame) == nil) {
		s.EyeFrame = "square"
	}
	if s.EyeBall == "" || (!eyeShapes[s.EyeBall] && lookupShape(s.EyeBall) == nil) {
		s.EyeBall = "square"
	}
	if s.FG == "" {
		s.FG = "#111111"
	}
	if s.BG == "" {
		s.BG = "#FFFFFF"
	}
	if s.EyeOuter == "" {
		s.EyeOuter = s.FG
	}
	if s.EyeInner == "" {
		s.EyeInner = s.EyeOuter
	}
	s.QuietZone = int(clamp(float64(s.QuietZone), 0, 12))
	if s.QuietZone == 0 {
		s.QuietZone = 4
	}
	switch strings.ToUpper(s.ECC) {
	case "L", "M", "Q", "H":
		s.ECC = strings.ToUpper(s.ECC)
	default:
		s.ECC = "M"
	}
	s.Gradient.Type = normalizeGradientType(s.Gradient.Type)
	s.Gradient.Repeat = normalizeGradientRepeat(s.Gradient.Repeat)
	if len(s.Gradient.Stops) < 2 {
		s.Gradient.Stops = []GradientStop{
			{Offset: 0, Color: s.FG},
			{Offset: 1, Color: "#3B82F6"},
		}
	}
	for i := range s.Gradient.Stops {
		s.Gradient.Stops[i].Offset = clamp(s.Gradient.Stops[i].Offset, 0, 1)
		if s.Gradient.Stops[i].Color == "" {
			s.Gradient.Stops[i].Color = s.FG
		}
	}
	s.BGradient.Type = normalizeGradientType(s.BGradient.Type)
	s.BGradient.Repeat = normalizeGradientRepeat(s.BGradient.Repeat)
	if len(s.BGradient.Stops) < 2 {
		s.BGradient.Stops = []GradientStop{
			{Offset: 0, Color: s.BG},
			{Offset: 1, Color: "#E5E7EB"},
		}
	}
	for i := range s.BGradient.Stops {
		s.BGradient.Stops[i].Offset = clamp(s.BGradient.Stops[i].Offset, 0, 1)
		if s.BGradient.Stops[i].Color == "" {
			s.BGradient.Stops[i].Color = s.BG
		}
	}
	s.Logo.Scale = clamp(s.Logo.Scale, 0.05, 0.35)
	s.Logo.Padding = clamp(s.Logo.Padding, 0, 0.5)
	s.Logo.Radius = clamp(s.Logo.Radius, 0, 0.5)
	switch s.Logo.Shape {
	case "square", "rounded", "circle":
	default:
		s.Logo.Shape = "rounded"
	}
	s.Logo.Opacity = clamp(s.Logo.Opacity, 0.2, 1)
	if s.Logo.Opacity == 0 {
		s.Logo.Opacity = 1
	}
	if s.Logo.Background == "" {
		s.Logo.Background = "#FFFFFF"
	}
	s.Frame.Height = clamp(s.Frame.Height, 1.2, 6)
	s.Frame.FontScale = clamp(s.Frame.FontScale, 0.4, 1.6)
	if s.Frame.FontScale == 0 {
		s.Frame.FontScale = 1
	}
	s.Frame.LetterSpacing = clamp(s.Frame.LetterSpacing, 0, 0.3)
	s.Frame.Radius = clamp(s.Frame.Radius, 0, 0.5)
	if s.Frame.TextColor == "" {
		s.Frame.TextColor = "#111111"
	}
	if s.Frame.Background == "" {
		s.Frame.Background = "#FFFFFF"
	}
	switch s.Frame.Position {
	case "top", "bottom":
	default:
		s.Frame.Position = "bottom"
	}
	s.ModuleRotation = int(math.Round(clamp(float64(s.ModuleRotation), 0, 345)/15) * 15)
	switch {
	case s.EyeRotation >= 270:
		s.EyeRotation = 270
	case s.EyeRotation >= 180:
		s.EyeRotation = 180
	case s.EyeRotation >= 90:
		s.EyeRotation = 90
	default:
		s.EyeRotation = 0
	}
	switch s.Pattern.Type {
	case "dots", "grid", "diagonal", "waves", "hex", "scanlines":
	default:
		s.Pattern.Type = "none"
	}
	if s.Pattern.Color == "" {
		s.Pattern.Color = "#E5E7EB"
	}
	s.Pattern.Opacity = clamp(s.Pattern.Opacity, 0, 0.8)
	if s.Pattern.Opacity == 0 {
		s.Pattern.Opacity = 0.35
	}
	s.Pattern.Scale = clamp(s.Pattern.Scale, 0.5, 4)
	if s.Pattern.Scale == 0 {
		s.Pattern.Scale = 1
	}
	s.Logo.RingWidth = clamp(s.Logo.RingWidth, 0, 0.25)
	if s.Logo.RingColor == "" {
		s.Logo.RingColor = s.FG
	}
	s.CanvasRadius = clamp(s.CanvasRadius, 0, 0.5)
	if s.EyeThickness == 0 {
		s.EyeThickness = 1
	}
	s.EyeThickness = clamp(s.EyeThickness, 0.9, 1.1)
	switch s.Frame.Font {
	case "mono", "italic", "sans":
	default:
		s.Frame.Font = "sans"
	}
	switch s.Frame.Align {
	case "left", "center", "right":
	default:
		s.Frame.Align = "center"
	}
	if s.CanvasShape == "" || (s.CanvasShape == "square" && s.CanvasRadius > 0) {
		if s.CanvasRadius > 0 {
			s.CanvasShape = "rounded"
		} else {
			s.CanvasShape = "square"
		}
	}
	if !canvasShapes[s.CanvasShape] {
		s.CanvasShape = "rounded"
	}
	if s.CanvasShape == "square" {
		s.CanvasRadius = 0
	}
	s.Border.Width = clamp(s.Border.Width, 0.1, 3)
	if s.Border.Color == "" {
		s.Border.Color = s.FG
	}
	if s.Border.Enabled && s.CanvasShape == "square" {
		// Il bordo ha senso solo con una scheda ritagliata.
		s.Border.Enabled = false
	}
	if s.Shadow.Enabled && s.CanvasShape == "square" {
		s.Shadow.Enabled = false
	}
	s.Shadow.Opacity = clamp(s.Shadow.Opacity, 0, 0.7)
	if s.Shadow.Color == "" {
		s.Shadow.Color = "#000000"
	}
	s.Shadow.Blur = clamp(s.Shadow.Blur, 0, 6)
	if s.Shadow.Blur == 0 {
		s.Shadow.Blur = 1.2
	}
	s.Shadow.OffsetY = clamp(s.Shadow.OffsetY, -4, 4)

	// Motore creativo.
	p := &s.Creative
	if len(p.AltShapes) > 0 {
		alt := make([]string, 0, len(p.AltShapes))
		for _, sh := range p.AltShapes {
			if moduleShapes[sh] {
				alt = append(alt, sh)
			}
		}
		p.AltShapes = alt
	}
	if p.Seed == 0 {
		p.Seed = 1
	}
	if !textureTypes[p.Texture.Type] && lookupTexture(p.Texture.Type) == nil {
		p.Texture.Type = "none"
	}
	if p.Texture.Color == "" {
		p.Texture.Color = "#FFFFFF"
	}
	p.Texture.Opacity = clamp(p.Texture.Opacity, 0, 1)
	if p.Texture.Type != "none" && p.Texture.Opacity == 0 {
		p.Texture.Opacity = 0.35
	}
	p.Texture.Scale = clamp(p.Texture.Scale, 0.25, 8)
	if p.Texture.Scale == 0 {
		p.Texture.Scale = 1
	}
	if !textureBlends[p.Texture.Blend] && !engine.BlendRegistered(p.Texture.Blend) {
		p.Texture.Blend = "over"
	}
	if !effectTypes[p.Effect.Type] && lookupEffect(p.Effect.Type) == nil {
		p.Effect.Type = "none"
	}
	if p.Effect.Color == "" {
		p.Effect.Color = "#FFFFFF"
	}
	p.Effect.Strength = clamp(p.Effect.Strength, 0, 1)
	if p.Effect.Type != "none" && p.Effect.Strength == 0 {
		p.Effect.Strength = 0.5
	}
	p.Effect.Radius = clamp(p.Effect.Radius, 0.01, 1)
	if p.Effect.Radius == 0 {
		p.Effect.Radius = 0.15
	}
	p.Effect.Angle = clamp(p.Effect.Angle, 0, 360)
	switch p.MaskMode {
	case "cut", "paint":
	default:
		p.MaskMode = "cut"
	}
	p.MaskScale = clamp(p.MaskScale, 0.25, 2)
	if p.MaskScale == 0 {
		p.MaskScale = 1
	}
	p.ShapeMix = clamp(p.ShapeMix, 0, 1)
	p.ColorJitter = clamp(p.ColorJitter, 0, 1)
	p.ScaleJitter = clamp(p.ScaleJitter, 0, 0.6)
	p.RotationJitter = clamp(p.RotationJitter, 0, 180)
	p.Pixelate = int(clamp(float64(p.Pixelate), 0, 12))
	p.Contrast = clamp(p.Contrast, 0.5, 2)
	if p.Contrast == 0 {
		p.Contrast = 1
	}
	p.Brightness = clamp(p.Brightness, -0.5, 0.5)
	if p.SafeMode {
		// La modalità protetta mantiene la personalizzazione dentro limiti
		// che i decoder reali tollerano, senza cambiare forme e colori.
		p.Texture.Opacity = math.Min(p.Texture.Opacity, 0.32)
		switch p.Texture.Type {
		case "waves", "scanlines", "speckle", "rings", "bricks":
			// Le texture ad alta frequenza vanno tenute più leggere.
			p.Texture.Opacity = math.Min(p.Texture.Opacity, 0.22)
		}
		p.Effect.Strength = math.Min(p.Effect.Strength, 0.5)
		p.ShapeMix = math.Min(p.ShapeMix, 0.25)
		p.ColorJitter = math.Min(p.ColorJitter, 0.3)
		p.ScaleJitter = math.Min(p.ScaleJitter, 0.2)
		p.RotationJitter = math.Min(p.RotationJitter, 45)
		if p.Pixelate > 2 {
			p.Pixelate = 2
		}
		p.Contrast = clamp(p.Contrast, 0.85, 1.2)
		p.Brightness = clamp(p.Brightness, -0.08, 0.08)
	}
	if p.Enabled && len(p.AltShapes) == 0 {
		p.AltShapes = []string{"rounded", "dot", "squircle"}
	}
	if len(p.Overrides) > 0 {
		ov := make([]ModuleOverride, 0, len(p.Overrides))
		for _, o := range p.Overrides {
			if o.X < 0 || o.Y < 0 {
				continue
			}
			if o.Shape != "" && !moduleShapes[o.Shape] && lookupShape(o.Shape) == nil {
				o.Shape = ""
			}
			if o.Scale == 0 {
				o.Scale = 1
			}
			o.Scale = clamp(o.Scale, 0.3, 1.6)
			o.Rotation = int(math.Round(clamp(float64(o.Rotation), -180, 180)))
			o.OffsetX = clamp(o.OffsetX, -0.4, 0.4)
			o.OffsetY = clamp(o.OffsetY, -0.4, 0.4)
			if o.Opacity == 0 {
				o.Opacity = 1
			}
			o.Opacity = clamp(o.Opacity, 0, 1)
			if o.Texture != "" && !textureTypes[o.Texture] && lookupTexture(o.Texture) == nil {
				o.Texture = ""
			}
			if o.Effect != "" && !effectTypes[o.Effect] && lookupEffect(o.Effect) == nil {
				o.Effect = ""
			}
			ov = append(ov, o)
			if len(ov) >= 4000 {
				break
			}
		}
		p.Overrides = ov
	}
	if s.Logo.Enabled && s.Logo.Scale > 0.18 && s.ECC != "H" {
		// Un logo grande richiede la massima ridondanza.
		s.ECC = "H"
	}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// RGBA converte il colore in componenti 0..255.
func (c Color) RGBA() (r, g, b, a uint8) {
	s := strings.TrimPrefix(strings.TrimSpace(string(c)), "#")
	switch len(s) {
	case 3:
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
		fallthrough
	case 6:
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return 0, 0, 0, 255
		}
		return uint8(v >> 16), uint8(v >> 8), uint8(v), 255
	case 8:
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return 0, 0, 0, 255
		}
		return uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)
	}
	return 0, 0, 0, 255
}

func (c Color) Hex() string {
	r, g, b, a := c.RGBA()
	if a == 255 {
		return fmt.Sprintf("#%02X%02X%02X", r, g, b)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", r, g, b, a)
}

// ContrastRatio calcola il rapporto di contrasto WCAG tra due colori.
func ContrastRatio(a, b Color) float64 {
	la := relativeLuminance(a)
	lb := relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func relativeLuminance(c Color) float64 {
	r, g, b, _ := c.RGBA()
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// Warning è un avviso di qualità non bloccante.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Level   string `json:"level"` // info | warn | error
}

// CheckQuality analizza lo stile e restituisce avvisi di leggibilità.
func (s Style) CheckQuality(m *Matrix) []Warning {
	var out []Warning
	bgs := []Color{s.BG}
	if s.Transparent {
		bgs = []Color{"#FFFFFF"}
	} else if s.BGradient.Enabled && len(s.BGradient.Stops) > 0 {
		bgs = bgs[:0]
		for _, st := range s.BGradient.Stops {
			bgs = append(bgs, st.Color)
		}
	}
	colors := []Color{s.FG}
	if s.Gradient.Enabled {
		colors = colors[:0]
		for _, st := range s.Gradient.Stops {
			colors = append(colors, st.Color)
		}
	}
	worst := math.Inf(1)
	for _, fg := range colors {
		for _, bg := range bgs {
			if r := ContrastRatio(fg, bg); r < worst {
				worst = r
			}
		}
	}
	if worst < 3 {
		out = append(out, Warning{"contrast", fmt.Sprintf("Contrasto troppo basso (%.1f:1): il QR potrebbe non essere letto", worst), "error"})
	} else if worst < 4.5 {
		out = append(out, Warning{"contrast", fmt.Sprintf("Contrasto modesto (%.1f:1): preferibile almeno 4.5:1", worst), "warn"})
	}

	// Polarità: i moduli devono essere più scuri dello sfondo.
	darkest := 1.0
	for _, c := range colors {
		if l := relativeLuminance(c); l < darkest {
			darkest = l
		}
	}
	lightestBG := 0.0
	for _, c := range bgs {
		if l := relativeLuminance(c); l > lightestBG {
			lightestBG = l
		}
	}
	if darkest > lightestBG {
		out = append(out, Warning{"inverted", "Moduli chiari su sfondo scuro: molti lettori non li riconoscono", "warn"})
	}

	if s.QuietZone < 2 {
		out = append(out, Warning{"quiet", "Zona di silenzio ridotta: servono almeno 4 moduli per la stampa", "warn"})
	}
	if m != nil {
		if s.Logo.Enabled && s.ECC != "H" && s.Logo.Scale > 0.18 {
			out = append(out, Warning{"logo", "Logo grande: usa la correzione H per compensare", "warn"})
		}
		if m.Version >= 30 {
			out = append(out, Warning{"density", fmt.Sprintf("QR molto denso (versione %d): aumenta le dimensioni di stampa", m.Version), "info"})
		}
		if s.ModuleGap > 0.25 {
			out = append(out, Warning{"gap", "Spazio tra i moduli elevato: la scansione può fallire", "warn"})
		}
	}
	if s.Pattern.Type != "none" && s.Pattern.Opacity > 0.45 {
		out = append(out, Warning{"pattern", "Motivo di sfondo molto marcato: riduci l'opacità per non disturbare la scansione", "warn"})
	}
	if s.ModuleJitter > 0.1 {
		out = append(out, Warning{"jitter", "Moduli molto irregolari: la lettura può diventare difficile da vicino", "warn"})
	}
	if s.ModuleScale < 0.72 {
		out = append(out, Warning{"scale", "Moduli piccoli: aumenta la dimensione dei moduli o lo spazio tra loro", "warn"})
	}
	if s.Creative.Enabled {
		if s.Creative.Mask != "" && s.Creative.MaskMode == "cut" {
			out = append(out, Warning{"creative-mask", "Maschera creativa attiva: le aree cancellate riducono la ridondanza del codice", "info"})
		}
		if s.Creative.Mask != "" && s.Creative.MaskMode == "paint" {
			out = append(out, Warning{"creative-paint", "Maschera creativa in modalità pittura: verifica che non copra i pattern di allineamento", "warn"})
		}
		switch s.Creative.Texture.Type {
		case "image":
			out = append(out, Warning{"creative-texture", "Texture fotografica sui moduli: il contrasto locale può variare molto", "warn"})
		case "speckle", "noise":
			if s.Creative.Texture.Opacity > 0.35 {
				out = append(out, Warning{"creative-texture", "Rumore molto marcato: riduci l'opacità per mantenere i bordi netti", "warn"})
			}
		default:
			if s.Creative.Texture.Type != "none" && s.Creative.Texture.Opacity > 0.45 {
				out = append(out, Warning{"creative-texture", "Texture molto marcata: riduci l'opacità per mantenere i bordi netti", "warn"})
			}
		}
		switch s.Creative.Effect.Type {
		case "outerGlow", "shadow", "neon":
			if s.Creative.Effect.Strength > 0.55 {
				out = append(out, Warning{"creative-effect", "Bagliore/ombra intensi: possono confondere la soglia dei lettori", "warn"})
			}
		case "emboss", "engrave", "bevel":
			if s.Creative.Effect.Strength > 0.65 {
				out = append(out, Warning{"creative-effect", "Rilievo molto forte: riduci l'intensità per non perdere i bordi", "warn"})
			}
		case "gloss":
			if s.Creative.Effect.Strength > 0.75 {
				out = append(out, Warning{"creative-effect", "Riflesso molto forte: il contrasto locale può calare", "warn"})
			}
		case "innerShadow":
			if s.Creative.Effect.Strength > 0.7 {
				out = append(out, Warning{"creative-effect", "Ombra interna intensa: i moduli possono sembrare più piccoli", "warn"})
			}
		}
		if s.Creative.ShapeMix > 0.35 {
			out = append(out, Warning{"creative-shapes", "Molte forme diverse nella stessa matrice: la lettura può diventare instabile", "warn"})
		}
		if s.Creative.ScaleJitter > 0.3 {
			out = append(out, Warning{"creative-jitter", "Variazione di dimensione elevata: alcuni moduli diventano troppo piccoli", "warn"})
		}
		if s.Creative.Pixelate >= 5 {
			out = append(out, Warning{"creative-pixelate", "Pixelatura spinta: i moduli perdono definizione", "warn"})
		}
		if s.Creative.Contrast < 0.75 || s.Creative.Brightness > 0.2 || s.Creative.Brightness < -0.2 {
			out = append(out, Warning{"creative-tone", "Regolazione di tono marcata: il contrasto globale potrebbe calare", "warn"})
		}
		if s.Creative.SafeMode {
			out = append(out, Warning{"creative-safe", "Protezione leggibilità attiva: texture, effetti e variazioni restano entro limiti sicuri", "info"})
		}
		if len(s.Creative.Overrides) > 0 {
			out = append(out, Warning{"creative-overrides", fmt.Sprintf("%d moduli personalizzati: controlla il risultato con la verifica fotocamera", len(s.Creative.Overrides)), "info"})
		}
	}
	return out
}

// Score restituisce un punteggio di leggibilità 0..100.
func (s Style) Score(m *Matrix) int {
	score := 100
	for _, w := range s.CheckQuality(m) {
		switch w.Code {
		case "contrast":
			if w.Level == "error" {
				score -= 45
			} else {
				score -= 15
			}
		case "inverted":
			score -= 20
		case "quiet":
			score -= 12
		case "logo":
			score -= 10
		case "density":
			score -= 8
		case "gap":
			score -= 10
		case "pattern":
			score -= 8
		case "jitter":
			score -= 8
		case "scale":
			score -= 8
		case "creative-mask":
			score -= 4
		case "creative-paint":
			score -= 14
		case "creative-texture":
			score -= 10
		case "creative-effect":
			score -= 9
		case "creative-shapes":
			score -= 9
		case "creative-jitter":
			score -= 7
		case "creative-pixelate":
			score -= 8
		case "creative-tone":
			score -= 10
		case "creative-overrides":
			score -= 2
		case "creative-safe":
			// La protezione non penalizza: è un incentivo alla leggibilità.
		}
	}
	if s.ModuleGap > 0.18 && s.ModuleGap <= 0.25 {
		score -= 4
	}
	if s.QuietZone >= 4 {
		score += 2
	}
	if s.ECC == "H" {
		score += 3
	} else if s.ECC == "Q" {
		score += 1
	}
	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}
	return score
}
