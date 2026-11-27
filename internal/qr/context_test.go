package qr

import (
	"context"
	"errors"
	"testing"
)

// TestRenderContextCanceled verifica che un rendering annullato non venga
// restituito come valido né per il percorso raster né per quello SVG.
func TestRenderContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	st := creativeTestStyle()
	if _, _, err := RenderPNGContext(ctx, "https://qrcody.ciuffetto.dev/cancel", st, 512); err == nil {
		t.Fatal("il rendering raster annullato doveva fallire")
	} else if !errors.Is(err, context.Canceled) {
		t.Fatalf("errore inatteso: %v", err)
	}

	plain := DefaultStyle()
	if _, err := RenderSVGContext(ctx, "https://qrcody.ciuffetto.dev/cancel", plain, 512); err == nil {
		t.Fatal("il rendering SVG annullato doveva fallire")
	}
}

// TestRenderContextBackground resta identico al percorso classico.
func TestRenderContextBackground(t *testing.T) {
	st := creativeTestStyle()
	a, b, err := RenderPNGContext(context.Background(), "https://qrcody.ciuffetto.dev/same", st, 256)
	if err != nil {
		t.Fatal(err)
	}
	c, d, err := RenderPNG("https://qrcody.ciuffetto.dev/same", st, 256)
	if err != nil {
		t.Fatal(err)
	}
	if a.Width != c.Width || a.Height != c.Height || len(b) != len(d) {
		t.Fatalf("output diverso: %dx%d/%d vs %dx%d/%d", a.Width, a.Height, len(b), c.Width, c.Height, len(d))
	}
}
