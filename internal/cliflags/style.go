// Package cliflags collega i flag di stile della CLI a qr.Style.
package cliflags

import (
	"errors"
	"flag"
	"strings"

	"github.com/Ciuffetto288/QRCody/internal/applang"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

// Bind registra su fs tutti i flag che descrivono uno stile.
func Bind(fs *flag.FlagSet, st *qr.Style) {
	*st = qr.DefaultStyle()

	fs.StringVar(&st.ModuleShape, "shape", st.ModuleShape, applang.T("forma moduli: square, rounded, dot, classy, diamond, star, plus, triangle, hexagon, squircle, cross, leaf, shield, cut, extra, octagon, notch, burst", "module shape: square, rounded, dot, classy, diamond, star, plus, triangle, hexagon, squircle, cross, leaf, shield, cut, extra, octagon, notch, burst"))
	fs.StringVar(&st.EyeFrame, "eye-frame", st.EyeFrame, applang.T("forma cornice occhi", "eye frame shape"))
	fs.StringVar(&st.EyeBall, "eye-ball", st.EyeBall, applang.T("forma pupilla", "pupil shape"))
	fs.Func("fg", applang.T("colore moduli (#RRGGBB)", "module color (#RRGGBB)"), func(v string) error { st.FG = qr.Color(v); return nil })
	fs.Func("bg", applang.T("colore sfondo (#RRGGBB)", "background color (#RRGGBB)"), func(v string) error { st.BG = qr.Color(v); return nil })
	fs.StringVar(&st.ECC, "ecc", st.ECC, applang.T("correzione errori: L, M, Q, H", "error correction: L, M, Q, H"))
	fs.Float64Var(&st.ModuleGap, "gap", st.ModuleGap, applang.T("spazio tra i moduli (0..0.3)", "module spacing (0..0.3)"))
	fs.Float64Var(&st.ModuleRadius, "radius", st.ModuleRadius, applang.T("arrotondamento moduli (0..0.5)", "module corner radius (0..0.5)"))
	fs.Float64Var(&st.ModuleScale, "scale", st.ModuleScale, applang.T("dimensione moduli (0.55..1)", "module size (0.55..1)"))
	fs.Float64Var(&st.ModuleJitter, "jitter", st.ModuleJitter, applang.T("irregolarità artistica (0..0.2)", "artistic irregularity (0..0.2)"))
	fs.BoolVar(&st.Connected, "connected", false, applang.T("unisci i moduli vicini", "merge adjacent modules"))
	fs.Float64Var(&st.EyeThickness, "eye-thickness", st.EyeThickness, applang.T("spessore cornice occhi (0.9..1.1)", "eye frame thickness (0.9..1.1)"))
	fs.IntVar(&st.QuietZone, "quiet", st.QuietZone, applang.T("zona di silenzio in moduli", "quiet zone in modules"))
	fs.BoolVar(&st.Transparent, "transparent", false, applang.T("sfondo trasparente (PNG/SVG)", "transparent background (PNG/SVG)"))
	fs.BoolVar(&st.Dither, "dither", false, applang.T("dithering deterministico nella conversione a 8 bit", "deterministic dithering in 8-bit conversion"))
	fs.StringVar(&st.Gradient.Type, "gradient-type", st.Gradient.Type, applang.T("gradiente moduli: linear, radial, conic, repeating-linear, repeating-radial", "module gradient: linear, radial, conic, repeating-linear, repeating-radial"))
	fs.Float64Var(&st.Gradient.Angle, "gradient-angle", st.Gradient.Angle, applang.T("angolo del gradiente (0..360)", "gradient angle (0..360)"))
	fs.Float64Var(&st.Gradient.Repeat, "gradient-repeat", st.Gradient.Repeat, applang.T("ripetizioni dei gradienti repeating (1..16)", "repeating gradient repeats (1..16)"))
	fs.Func("gradient", applang.T("colori del gradiente separati da virgola (#RRGGBB,#RRGGBB[,...])", "comma-separated gradient colors (#RRGGBB,#RRGGBB[,...])"), func(v string) error {
		parts := strings.Split(v, ",")
		stops := make([]qr.GradientStop, 0, len(parts))
		for i, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			off := 0.0
			if len(parts) > 1 {
				off = float64(i) / float64(len(parts)-1)
			}
			stops = append(stops, qr.GradientStop{Offset: off, Color: qr.Color(part)})
		}
		if len(stops) < 2 {
			return errors.New(applang.T("servono almeno due colori", "at least two colors are required"))
		}
		st.Gradient.Enabled = true
		st.Gradient.Stops = stops
		return nil
	})
	fs.StringVar(&st.Frame.Text, "frame", st.Frame.Text, applang.T("testo della cornice", "frame text"))
	fs.StringVar(&st.Frame.Subtitle, "subtitle", st.Frame.Subtitle, applang.T("sottotitolo della cornice", "frame subtitle"))
	fs.StringVar(&st.Frame.Position, "frame-position", st.Frame.Position, applang.T("posizione cornice: top, bottom", "frame position: top, bottom"))
	fs.StringVar(&st.Frame.Font, "frame-font", st.Frame.Font, applang.T("carattere cornice: sans, mono, italic", "frame font: sans, mono, italic"))
	fs.StringVar(&st.Frame.Align, "frame-align", st.Frame.Align, applang.T("allineamento cornice: left, center, right", "frame alignment: left, center, right"))
	fs.StringVar(&st.CanvasShape, "canvas", st.CanvasShape, applang.T("forma scheda: square, rounded, circle, squircle, arch, ticket, hexagon", "card shape: square, rounded, circle, squircle, arch, ticket, hexagon"))
	fs.Float64Var(&st.CanvasRadius, "canvas-radius", st.CanvasRadius, applang.T("angoli della scheda (0..0.5)", "card corners (0..0.5)"))
	fs.BoolVar(&st.Border.Enabled, "border", false, applang.T("bordo lungo il contorno della scheda", "border along the card outline"))
	fs.Float64Var(&st.Border.Width, "border-width", st.Border.Width, applang.T("spessore del bordo in moduli", "border width in modules"))
	fs.Func("border-color", applang.T("colore del bordo (#RRGGBB)", "border color (#RRGGBB)"), func(v string) error { st.Border.Color = qr.Color(v); return nil })
	fs.BoolVar(&st.Border.Dashed, "border-dashed", false, applang.T("bordo tratteggiato", "dashed border"))
	fs.BoolVar(&st.Shadow.Enabled, "shadow", false, applang.T("ombra esterna della scheda", "outer card shadow"))
	fs.Func("shadow-color", applang.T("colore dell'ombra (#RRGGBB)", "shadow color (#RRGGBB)"), func(v string) error { st.Shadow.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Shadow.Opacity, "shadow-opacity", st.Shadow.Opacity, applang.T("opacità dell'ombra (0..0.7)", "shadow opacity (0..0.7)"))
	fs.Float64Var(&st.Shadow.Blur, "shadow-blur", st.Shadow.Blur, applang.T("sfocatura dell'ombra", "shadow blur"))
	fs.Float64Var(&st.Shadow.OffsetY, "shadow-offset", st.Shadow.OffsetY, applang.T("scostamento verticale dell'ombra", "shadow vertical offset"))

	// Motore creativo.
	fs.BoolVar(&st.Creative.Enabled, "creative", false, applang.T("attiva il Motore creativo", "enable the creative engine"))
	fs.BoolVar(&st.Creative.Enabled, "pixel", false, applang.T("deprecato: usa -creative", "deprecated: use -creative"))
	fs.Int64Var(&st.Creative.Seed, "creative-seed", st.Creative.Seed, applang.T("seme deterministico del Motore creativo", "deterministic creative engine seed"))
	fs.Int64Var(&st.Creative.Seed, "pixel-seed", st.Creative.Seed, applang.T("deprecato: usa -creative-seed", "deprecated: use -creative-seed"))
	fs.StringVar(&st.Creative.Texture.Type, "texture", st.Creative.Texture.Type, applang.T("texture: none, noise, dots, stripes, checker, grid, halftone, waves, bricks, scanlines, speckle, rings, image", "texture: none, noise, dots, stripes, checker, grid, halftone, waves, bricks, scanlines, speckle, rings, image"))
	fs.Func("texture-color", applang.T("colore della texture (#RRGGBB)", "texture color (#RRGGBB)"), func(v string) error { st.Creative.Texture.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Creative.Texture.Opacity, "texture-opacity", st.Creative.Texture.Opacity, applang.T("opacità texture (0..1)", "texture opacity (0..1)"))
	fs.Float64Var(&st.Creative.Texture.Scale, "texture-scale", st.Creative.Texture.Scale, applang.T("scala texture (0.25..8)", "texture scale (0.25..8)"))
	fs.StringVar(&st.Creative.Texture.Blend, "texture-blend", st.Creative.Texture.Blend, applang.T("fusione: over, multiply, screen, overlay, softlight", "blend: over, multiply, screen, overlay, softlight"))
	fs.StringVar(&st.Creative.Effect.Type, "effect", st.Creative.Effect.Type, applang.T("effetto: none, emboss, engrave, bevel, gloss, innerGlow, outerGlow, neon, innerShadow, outline, shadow", "effect: none, emboss, engrave, bevel, gloss, innerGlow, outerGlow, neon, innerShadow, outline, shadow"))
	fs.Func("effect-color", applang.T("colore dell'effetto (#RRGGBB)", "effect color (#RRGGBB)"), func(v string) error { st.Creative.Effect.Color = qr.Color(v); return nil })
	fs.Float64Var(&st.Creative.Effect.Strength, "effect-strength", st.Creative.Effect.Strength, applang.T("intensità effetto (0..1)", "effect strength (0..1)"))
	fs.Float64Var(&st.Creative.Effect.Radius, "effect-radius", st.Creative.Effect.Radius, applang.T("raggio effetto (0.01..1)", "effect radius (0.01..1)"))
	fs.Float64Var(&st.Creative.Effect.Angle, "effect-angle", st.Creative.Effect.Angle, applang.T("direzione della luce (0..360)", "light direction (0..360)"))
	fs.Float64Var(&st.Creative.ShapeMix, "shape-mix", st.Creative.ShapeMix, applang.T("mix di forme alternative (0..1)", "alternative shape mix (0..1)"))
	fs.Func("alt-shapes", applang.T("forme alternative separate da virgola", "comma-separated alternative shapes"), func(v string) error {
		st.Creative.AltShapes = nil
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				st.Creative.AltShapes = append(st.Creative.AltShapes, s)
			}
		}
		return nil
	})
	fs.Float64Var(&st.Creative.ColorJitter, "color-jitter", st.Creative.ColorJitter, applang.T("variazione colore (0..1)", "color variation (0..1)"))
	fs.Float64Var(&st.Creative.ScaleJitter, "scale-jitter", st.Creative.ScaleJitter, applang.T("variazione dimensione (0..0.6)", "size variation (0..0.6)"))
	fs.Float64Var(&st.Creative.RotationJitter, "rotation-jitter", st.Creative.RotationJitter, applang.T("variazione rotazione in gradi (0..180)", "rotation variation in degrees (0..180)"))
	fs.IntVar(&st.Creative.Pixelate, "pixelate", st.Creative.Pixelate, applang.T("pixelatura dei moduli (0..12)", "module pixelation (0..12)"))
	fs.Float64Var(&st.Creative.Contrast, "creative-contrast", st.Creative.Contrast, applang.T("contrasto locale (0.5..2)", "local contrast (0.5..2)"))
	fs.Float64Var(&st.Creative.Contrast, "pixel-contrast", st.Creative.Contrast, applang.T("deprecato: usa -creative-contrast", "deprecated: use -creative-contrast"))
	fs.Float64Var(&st.Creative.Brightness, "creative-brightness", st.Creative.Brightness, applang.T("luminosità locale (-0.5..0.5)", "local brightness (-0.5..0.5)"))
	fs.Float64Var(&st.Creative.Brightness, "pixel-brightness", st.Creative.Brightness, applang.T("deprecato: usa -creative-brightness", "deprecated: use -creative-brightness"))
	fs.BoolVar(&st.Creative.SafeMode, "creative-safe", st.Creative.SafeMode, applang.T("limita texture, effetti e variazioni per proteggere la leggibilità", "limit textures, effects and variations to protect readability"))
	fs.BoolVar(&st.Creative.SafeMode, "pixel-safe", st.Creative.SafeMode, applang.T("deprecato: usa -creative-safe", "deprecated: use -creative-safe"))
}
