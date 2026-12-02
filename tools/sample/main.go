// Comando sample genera le immagini di esempio usate nella documentazione.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

func main() {
	write("examples/esempio.png", "https://qrcody.ciuffetto.dev", classicStyle())
	write("examples/creativo.png", "https://qrcody.ciuffetto.dev/creativo", creativeStyle())
	writeMask("examples/maschera.png")
}

// writeMask genera una maschera in scala di grigi con sottili linee diagonali.
func writeMask(path string) {
	const n = 256
	img := image.NewGray(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			v := uint8(255)
			if (x+y)%64 == 0 {
				v = 0
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	if err := os.MkdirAll("examples", 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f.Close()
	fmt.Printf("%s scritto\n", path)
}

func classicStyle() qr.Style {
	st := qr.DefaultStyle()
	st.ModuleShape = "dot"
	st.EyeFrame = "rounded"
	st.EyeBall = "rounded"
	st.ModuleGap = 0.1
	st.Gradient.Enabled = true
	st.Gradient.Angle = 55
	st.Gradient.Stops = []qr.GradientStop{
		{Offset: 0, Color: "#0F172A"},
		{Offset: 0.6, Color: "#1D4ED8"},
		{Offset: 1, Color: "#7C3AED"},
	}
	st.BGradient.Enabled = true
	st.BGradient.Angle = 120
	st.BGradient.Stops = []qr.GradientStop{
		{Offset: 0, Color: "#FFFFFF"},
		{Offset: 1, Color: "#E0E7FF"},
	}
	st.Pattern = qr.Pattern{Type: "dots", Color: "#C7D2FE", Opacity: 0.25, Scale: 1}
	st.CanvasShape = "rounded"
	st.CanvasRadius = 0.06
	st.Border.Enabled = true
	st.Border.Width = 0.35
	st.Border.Color = "#C7D2FE"
	st.Shadow.Enabled = true
	st.Shadow.Opacity = 0.16
	st.Shadow.Blur = 1.6
	st.Shadow.OffsetY = 1.0
	st.Frame.Enabled = true
	st.Frame.Text = "scansionami"
	st.Frame.Subtitle = "qrcody.ciuffetto.dev"
	st.Frame.Uppercase = true
	st.Frame.TextColor = "#0F172A"
	st.Frame.Background = "#F1F5FF"
	st.Frame.LetterSpacing = 0.08
	st.Frame.Radius = 0.35
	st.ECC = "H"
	return st
}

func creativeStyle() qr.Style {
	st := classicStyle()
	st.Creative.Enabled = true
	st.Creative.Seed = 23
	st.Creative.Texture = qr.Texture{Type: "dots", Color: "#FFFFFF", Opacity: 0.18, Scale: 1.4, Blend: "over"}
	st.Creative.Effect = qr.Effect{Type: "emboss", Color: "#FFFFFF", Strength: 0.22, Radius: 0.12, Angle: 135}
	st.Creative.ShapeMix = 0.18
	st.Creative.AltShapes = []string{"dot", "squircle", "rounded"}
	st.Creative.ColorJitter = 0.08
	st.Creative.ScaleJitter = 0.05
	st.Creative.RotationJitter = 6
	st.Creative.Pixelate = 2
	st.Creative.Contrast = 1.04
	st.Frame.Text = "creativo"
	st.Frame.Subtitle = "ogni modulo è una scelta"

	// Qualche modulo personalizzato a mano: colore e forma diversi.
	m, err := qr.Encode("https://qrcody.ciuffetto.dev/creativo", st.ECC)
	if err != nil {
		return st
	}
	accent := []qr.Color{"#F59E0B", "#DB2777", "#0EA5E9", "#10B981", "#8B5CF6"}
	placed := 0
	for y := 9; y < m.Size-9 && placed < len(accent); y++ {
		for x := 9; x < m.Size-9 && placed < len(accent); x++ {
			if !m.At(x, y) || (x+y)%7 != 0 {
				continue
			}
			st.Creative.Overrides = append(st.Creative.Overrides, qr.ModuleOverride{
				X: x, Y: y, Color: accent[placed], Shape: "diamond", Scale: 0.92, Opacity: 1,
			})
			placed++
		}
	}
	return st
}

func write(path, payload string, st qr.Style) {
	_, data, err := qr.RenderPNG(payload, st, 900)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
		os.Exit(1)
	}
	if err := os.MkdirAll("examples", 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	report, err := qr.CameraCheck(payload, st, 720)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: verifica: %v\n", path, err)
		os.Exit(1)
	}
	fmt.Printf("%s scritto · %s\n", path, report.Summary())
}
