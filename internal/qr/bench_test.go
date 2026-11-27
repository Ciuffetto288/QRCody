package qr

import (
	"fmt"
	"runtime"
	"testing"
)

func BenchmarkRenderPNG(b *testing.B) {
	st := DefaultStyle()
	st.ECC = "H"
	st.ModuleShape = "dot"
	st.EyeFrame = "rounded"
	st.Gradient.Enabled = true
	st.Gradient.Stops = []GradientStop{{0, "#0F172A"}, {1, "#2563EB"}}
	payload := "https://qrcody.ciuffetto.dev/benchmark"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, _, err := RenderPNG(payload, st, 720); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderCreativeEngine(b *testing.B) {
	st := creativeTestStyle()
	payload := "https://qrcody.ciuffetto.dev/benchmark-pixel"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, _, err := RenderPNG(payload, st, 720); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderSVG(b *testing.B) {
	st := DefaultStyle()
	st.ECC = "H"
	payload := "https://qrcody.ciuffetto.dev/benchmark-svg"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := RenderSVG(payload, st, 1024); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderCreativeSVGPreview(b *testing.B) {
	st := creativeTestStyle()
	payload := "https://qrcody.ciuffetto.dev/benchmark-preview"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := RenderSVG(payload, st, 1024); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCreativeEngineScaling misura il percorso sequenziale contro il
// rendering a tile multi-core alla stessa risoluzione.
func BenchmarkCreativeEngineScaling(b *testing.B) {
	st := creativeTestStyle()
	st.Normalize()
	payload := "https://qrcody.ciuffetto.dev/benchmark-tiles"
	for _, workers := range []int{1, runtime.GOMAXPROCS(0)} {
		b.Run(fmt.Sprintf("workers-%d", workers), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, _, _, _, _, err := renderEngineReport(payload, st, 1024, workers); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
