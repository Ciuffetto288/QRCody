package engine

import (
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

func TestCanvasBlendSourceOver(t *testing.T) {
	c := NewCanvas(2, 2)
	c.Fill(color.NRGBA{R: 255, A: 255})
	c.Blend(0, 0, 0, 0, 1, 0.5)
	r, g, b, a := c.At(0, 0)
	if math.Abs(float64(r)-0.5) > 0.01 || g > 0.01 || math.Abs(float64(b)-0.5) > 0.01 {
		t.Fatalf("blend inatteso: %v %v %v", r, g, b)
	}
	if math.Abs(float64(a)-1) > 0.001 {
		t.Fatalf("alpha inatteso: %v", a)
	}

	dst := NewCanvas(1, 1)
	dst.Blend(0, 0, 1, 0, 0, 0.5)
	_, _, _, da := dst.At(0, 0)
	if math.Abs(float64(da)-0.5) > 0.001 {
		t.Fatalf("alpha su trasparente: %v", da)
	}
}

func TestCanvasResizeAndConvert(t *testing.T) {
	c := NewCanvas(8, 4)
	c.Fill(color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	out := c.Resize(16, 8)
	if out.W != 16 || out.H != 8 {
		t.Fatalf("dimensioni resize: %dx%d", out.W, out.H)
	}
	img := out.ToNRGBA()
	if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 8 {
		t.Fatalf("dimensioni NRGBA: %v", img.Bounds())
	}
	if img.Pix[0] != 10 || img.Pix[1] != 20 || img.Pix[2] != 30 {
		t.Fatalf("colore perso nella conversione: %v", img.Pix[:3])
	}
}

func TestCoverageIsAnalytic(t *testing.T) {
	if got := Coverage(0, 10); math.Abs(float64(got)-0.5) > 0.001 {
		t.Fatalf("copertura sul bordo: %v", got)
	}
	if got := Coverage(-0.2, 10); got != 1 {
		t.Fatalf("copertura interna: %v", got)
	}
	if got := Coverage(0.2, 10); got != 0 {
		t.Fatalf("copertura esterna: %v", got)
	}
}

func TestFillSDFProducesFractionalEdges(t *testing.T) {
	c := NewCanvas(32, 32)
	c.FillSDF(5.3, 6.7, 20.7, func(u, v float64) float64 {
		return SDBox(u-0.5, v-0.5, 0.5, 0.5)
	}, func(px, py int, u, v, d float64) (float32, float32, float32, float32) {
		return 0, 0, 0, 1
	}, 0.1)

	if _, _, _, a := c.At(16, 16); a < 0.99 {
		t.Fatalf("centro non opaco: %v", a)
	}
	if _, _, _, a := c.At(0, 0); a != 0 {
		t.Fatalf("fuori forma non trasparente: %v", a)
	}
	fractional := 0
	for i := 3; i < len(c.Pix); i += 4 {
		if a := c.Pix[i]; a > 0.01 && a < 0.99 {
			fractional++
		}
	}
	if fractional == 0 {
		t.Fatal("nessun pixel di bordo con copertura frazionaria: manca l'anti-aliasing")
	}
}

func TestSDFPrimitives(t *testing.T) {
	if d := SDBox(0, 0, 0.5, 0.5); d >= 0 {
		t.Fatalf("centro del box deve essere interno: %v", d)
	}
	if d := SDBox(1, 0, 0.5, 0.5); d <= 0 {
		t.Fatalf("punto esterno al box: %v", d)
	}
	if d := SDCircle(0, 0, 0.5); d >= 0 {
		t.Fatalf("centro del cerchio deve essere interno: %v", d)
	}
	if d := SDRoundBox4(0.5, 0.5, 0.5, 0.2, 0.2, 0.2, 0.2); d <= 0 {
		t.Fatalf("angolo di un round box deve essere esterno: %v", d)
	}
	tri := [][2]float64{{0, 0}, {1, 0}, {0.5, 1}}
	if d := SDPolygon(0.5, 0.5, tri); d >= 0 {
		t.Fatalf("punto interno al poligono: %v", d)
	}
	if d := SDPolygon(2, 2, tri); d <= 0 {
		t.Fatalf("punto esterno al poligono: %v", d)
	}
}

func TestSampleImageBilinear(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	img.SetNRGBA(0, 1, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
	img.SetNRGBA(1, 1, color.NRGBA{R: 255, G: 255, B: 0, A: 255})
	r, g, _, a := SampleImage(img, img.Bounds(), 0.5, 0.5)
	if math.Abs(float64(r)-0.5) > 0.02 || math.Abs(float64(g)-0.5) > 0.02 {
		t.Fatalf("campionamento bilineare: %v %v", r, g)
	}
	if a < 0.99 {
		t.Fatalf("alpha immagine: %v", a)
	}
}

func TestColorUtilities(t *testing.T) {
	if Hash2(10, 20, 3) != Hash2(10, 20, 3) {
		t.Fatal("hash non deterministico")
	}
	if Hash2(10, 20, 3) == Hash2(10, 21, 3) {
		t.Fatal("hash non sensibile alle coordinate")
	}
	base := [3]float32{0.4, 0.6, 0.8}
	if got := JitterColor(base, 0, 1, 2, 3); got != base {
		t.Fatalf("jitter zero ha cambiato il colore: %v", got)
	}
	tone := ApplyTone([3]float32{0.5, 0.5, 0.5}, 1.5, 0.1)
	if math.Abs(float64(tone[0])-0.6) > 0.01 {
		t.Fatalf("tono inatteso: %v", tone)
	}
	h, s, l := RGBToHSL(0.2, 0.4, 0.8)
	r, g, b := HSLToRGB(h, s, l)
	if math.Abs(r-0.2) > 0.001 || math.Abs(g-0.4) > 0.001 || math.Abs(b-0.8) > 0.001 {
		t.Fatalf("round trip HSL: %v %v %v", r, g, b)
	}
	if got := BlendChannel("multiply", 0.5, 0.5); math.Abs(float64(got)-0.25) > 0.001 {
		t.Fatalf("multiply: %v", got)
	}
	if got := BlendChannel("screen", 0.5, 0.5); math.Abs(float64(got)-0.75) > 0.001 {
		t.Fatalf("screen: %v", got)
	}
}

func TestPipelineOrderAndReport(t *testing.T) {
	var order []string
	stage := func(name string) Stage {
		return StageFunc{StageName: name, Fn: func(c *Canvas, ctx *Context) error {
			order = append(order, name)
			ctx.Set(name, true)
			return nil
		}}
	}
	p := NewPipeline(stage("primo"), stage("secondo"), stage("terzo"))
	c := NewCanvas(4, 4)
	rep, err := p.Render(c, &Context{})
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 3 || order[0] != "primo" || order[1] != "secondo" || order[2] != "terzo" {
		t.Fatalf("ordine stage: %v", order)
	}
	if len(rep.Stages) != 3 {
		t.Fatalf("report incompleto: %v", rep.Stages)
	}
	for _, name := range order {
		if _, ok := rep.Stage(name); !ok {
			t.Fatalf("manca %s nel report", name)
		}
	}
}

func TestPipelineStopsOnError(t *testing.T) {
	ran := false
	p := NewPipeline(
		StageFunc{StageName: "ok", Fn: func(*Canvas, *Context) error { return nil }},
		StageFunc{StageName: "guasto", Fn: func(*Canvas, *Context) error { return errors.New("boom") }},
		StageFunc{StageName: "mai", Fn: func(*Canvas, *Context) error { ran = true; return nil }},
	)
	rep, err := p.Render(NewCanvas(2, 2), nil)
	if err == nil {
		t.Fatal("errore non propagato")
	}
	if ran {
		t.Fatal("la pipeline ha continuato dopo l'errore")
	}
	if len(rep.Stages) != 2 {
		t.Fatalf("il report deve fermarsi allo stage fallito: %v", rep.Stages)
	}
}

func TestRendererSupersampling(t *testing.T) {
	var gotW, gotH, gotSS int
	p := NewPipeline(StageFunc{StageName: "misura", Fn: func(c *Canvas, ctx *Context) error {
		gotW, gotH, gotSS = c.W, c.H, ctx.Supersample
		return nil
	}})
	r := &Renderer{Width: 20, Height: 10, Supersample: 2, Pipeline: p}
	c, rep, err := r.Render(nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotW != 40 || gotH != 20 || gotSS != 2 {
		t.Fatalf("canvas durante il render: %dx%d ss=%d", gotW, gotH, gotSS)
	}
	if c.W != 20 || c.H != 10 {
		t.Fatalf("canvas finale: %dx%d", c.W, c.H)
	}
	if rep.Width != 20 || rep.Height != 10 || rep.Supersample != 2 {
		t.Fatalf("report dimensioni: %+v", rep)
	}
}

func TestRendererDeterministic(t *testing.T) {
	paint := func(c *Canvas, ctx *Context) error {
		for y := 0; y < c.H; y++ {
			for x := 0; x < c.W; x++ {
				n := float32(HashUnit(int64(x), int64(y), 99))
				c.Blend(x, y, n, 1-n, 0.5, 0.8)
			}
		}
		return nil
	}
	p := NewPipeline(StageFunc{StageName: "paint", Fn: paint})
	r := &Renderer{Width: 24, Height: 24, Supersample: 1, Pipeline: p}
	a, _, err := r.Render(nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := r.Render(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(a.Pix, b.Pix) {
		t.Fatal("lo stesso input deve produrre lo stesso canvas")
	}
}

func TestRendererRequiresPipeline(t *testing.T) {
	r := &Renderer{Width: 10, Height: 10}
	if _, _, err := r.Render(nil); err == nil {
		t.Fatal("renderer senza pipeline deve fallire")
	}
}

func TestParallelForRunsEveryIndexOnce(t *testing.T) {
	const n = 200
	counts := make([]int, n)
	ParallelFor(8, n, func(i int) {
		counts[i]++
	})
	for i, c := range counts {
		if c != 1 {
			t.Fatalf("indice %d eseguito %d volte", i, c)
		}
	}

	order := make([]int, 0, 5)
	ParallelFor(1, 5, func(i int) { order = append(order, i) })
	if len(order) != 5 || order[0] != 0 || order[4] != 4 {
		t.Fatalf("workers=1 deve essere sequenziale: %v", order)
	}
}

func TestCompositeRect(t *testing.T) {
	dst := NewCanvas(4, 4)
	src := NewCanvas(2, 2)
	src.Fill(color.NRGBA{R: 255, A: 255})
	dst.CompositeRect(src, image.Rect(0, 0, 2, 2), 1, 1, 1)
	if _, _, _, a := dst.At(1, 1); a < 0.99 {
		t.Fatalf("compositing mancato: %v", a)
	}
	if _, _, _, a := dst.At(3, 3); a != 0 {
		t.Fatalf("compositing fuori regione: %v", a)
	}
}
