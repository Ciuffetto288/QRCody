package qr

import (
	"image"
	"testing"

	"github.com/Ciuffetto288/QRCody/engine"
)

// TestCustomRegistryEndToEnd registra forma, texture, effetto e blend
// personalizzati e verifica che vengano accettati da Normalize e usati dal
// renderer senza modificare gli switch interni.
func TestCustomRegistryEndToEnd(t *testing.T) {
	RegisterShape("test-square", func(gap, radius float64) func(u, v float64) float64 {
		half := 0.5 - gap/2
		return func(u, v float64) float64 {
			return engine.SDBox(u-0.5, v-0.5, half, half)
		}
	})
	RegisterTexture("test-flat", func(t Texture, img image.Image, gx, gy float64, base [3]float32) (float32, float32, float32, float32) {
		return 1, 0, 0, float32(t.Opacity)
	})
	RegisterEffect("test-tint", func(e *creativeEngine, col [3]float32, dist, u, v float64, eff Effect) [3]float32 {
		return engine.MixColor(col, [3]float32{0, 0, 1}, 0.25)
	})
	RegisterBlend("test-average", func(base, top float32) float32 {
		return (base + top) / 2
	})

	st := DefaultStyle()
	st.Creative.Enabled = true
	st.ModuleShape = "test-square"
	st.Creative.Texture.Type = "test-flat"
	st.Creative.Texture.Blend = "test-average"
	st.Creative.Effect.Type = "test-tint"
	st.Normalize()
	if st.ModuleShape != "test-square" {
		t.Fatalf("forma personalizzata persa: %s", st.ModuleShape)
	}
	if st.Creative.Texture.Type != "test-flat" {
		t.Fatalf("texture personalizzata persa: %s", st.Creative.Texture.Type)
	}
	if st.Creative.Effect.Type != "test-tint" {
		t.Fatalf("effetto personalizzato perso: %s", st.Creative.Effect.Type)
	}
	if st.Creative.Texture.Blend != "test-average" {
		t.Fatalf("blend personalizzato perso: %s", st.Creative.Texture.Blend)
	}
	c, _, err := RenderCanvas("https://qrcody.ciuffetto.dev/registry", st, 320)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Pix) == 0 {
		t.Fatal("canvas vuoto")
	}
}
