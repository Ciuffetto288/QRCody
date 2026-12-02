# The graphics engine

`engine` is QRcody's rendering engine. It knows nothing about QR codes, payloads,
projects or the interface: it can draw on an RGBA canvas and compose a pipeline of
stages. `internal/qr` is the domain renderer that uses the engine to turn a matrix,
a style and content into an image.

This separation is deliberate: the engine can be tested without QR codes, and the QR
renderer can change without rewriting the canvas, SDF or compositing. The `engine`
package is public and importable as `github.com/Ciuffetto288/QRCody/engine`; `internal/qr` stays internal to
the app.

## Layout

```
engine/canvas.go        RGBA float canvas, blend, resize, 8-bit conversion, dithering
engine/sdf.go           SDF, analytic coverage, box/circle/polygons
engine/color.go         deterministic hash, hue, HSL, blend, jitter
engine/pipeline.go      Stage, Pipeline, Renderer, Context, Report, services
engine/pipeline_spec.go serializable PipelineSpec and StageResolver
engine/typed_stage.go   typed stages on top of Context values
engine/parallel.go      deterministic ParallelFor for multi-core tiles
engine/limits.go        safety limits for canvases and images
internal/qr/engine.go   QR pipeline and drawing of modules, eyes, logo, frame
internal/qr/registry.go registry for custom shapes, textures and effects
internal/qr/sdf.go      maps QR shape names to the engine primitives
internal/qr/texture.go  QR textures built on the engine utilities
internal/qr/textsdf.go  text rasterized from glyph outlines (SDF)
```

## Rendering flow

```
payload
  → Encode                       QR matrix + error correction
  → computeLayout                quiet zone, frame, card
  → Renderer                     allocates the supersampled canvas
      → background               tint or gradient
      → pattern                  decorative pattern
      → modules                  shapes, overrides, textures, effects
      → mask                     cut-out or paint from a mask
      → eyes                     finder with ring and pupil
      → logo                     image, background, ring
      → frame                    frame and text
      → finish                   card clipping, shadow, border
  → Catmull-Rom downsample
  → PNG / SVG / PDF
```

The stage order is the compositing order. It is not a hidden implementation detail:
`RenderCanvasReport` returns the names and timings of the executed stages, and a test
verifies the order.

The `modules` stage is further split into adaptive tiles (512, 384 or 256 px). Each
tile is drawn on a local canvas with a margin computed from the style's effects, then
the central regions are composited in order. The result does not depend on the number
of workers: only who performs the work changes.

## API

```go
pipeline := engine.NewPipeline(
    engine.StageFunc{
        StageName: "background",
        Fn: func(c *engine.Canvas, ctx *engine.Context) error {
            c.Fill(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
            return nil
        },
    },
    engine.StageFunc{
        StageName: "shape",
        Fn: func(c *engine.Canvas, ctx *engine.Context) error {
            c.FillSDF(64, 64, 256, func(u, v float64) float64 {
                return engine.SDCircle(u-0.5, v-0.5, 0.45)
            }, func(px, py int, u, v, d float64) (float32, float32, float32, float32) {
                return 0.1, 0.2, 0.9, 1
            }, 0.05)
            return nil
        },
    },
)

renderer := &engine.Renderer{
    Width: 512, Height: 512, Supersample: 2, Pipeline: pipeline,
}
canvas, report, err := renderer.Render(&engine.Context{})
```

API points:

- `Canvas` uses non-premultiplied RGBA in `float32` (0..1). `Blend` is "source over";
  `Resize` uses Catmull-Rom in premultiplied space; `ToNRGBA` is the only 8-bit
  conversion, with optional `ToNRGBADither`.
- `SDF` is `func(u, v float64) float64`, negative inside the shape. `Coverage` turns
  the distance into coverage with a one-pixel transition.
- `Pipeline` is reusable and does not own the canvas: it can run at different
  resolutions. `Renderer` handles supersampling and downsampling.
- `Report` contains dimensions, supersampling, tile count, total duration, per-stage
  duration and non-fatal warnings.
- `Context` lets stages exchange data (`Set`/`Value`), share services
  (`Provide`/`Service`) and cancel rendering (`Ctx`, `Canceled`). `Warn` collects
  non-fatal problems without interrupting.
- `ParallelFor` runs independent indices on multiple cores and re-propagates panics.
- `PipelineSpec` exports the pipeline as stable JSON; `BuildPipeline` rebuilds it
  with a `StageResolver`. `TypedStage[T]` avoids scattered type assertions when two
  stages share a typed value.
- `qr.AnalyzeEngine` returns a serializable `EngineProfile`: dimensions,
  supersampling, workers, tiles, modules, per-stage timings, real allocations, cache
  hits/misses and warnings. It is the same report used by the CLI (`-engine-stats`)
  and by the **Graphics engine** button on the Quality tab.

## QR renderer stages

| Stage | Responsibility | File |
|---|---|---|
| `background` | solid tint or background gradient | `internal/qr/engine.go` |
| `pattern` | dots, grid, waves, hexagons, scanlines | `internal/qr/engine.go` |
| `modules` | SDF shapes, overrides, jitter, textures, effects | `internal/qr/engine.go` |
| `mask` | `cut` and `paint` modes | `internal/qr/engine.go` |
| `eyes` | finder ring and pupil | `internal/qr/engine.go` |
| `logo` | image, background, mask, ring | `internal/qr/engine.go` |
| `frame` | frame, title, subtitle | `internal/qr/engine.go`, `internal/qr/png.go` |
| `finish` | card clipping, shadow, border | `internal/qr/engine.go` |

The artistic renderer that applies textures, effects, masks and overrides is called
the **Creative engine** (historical name: per-pixel engine). The name is for
presentation only: in JSON projects the field stays `pixel` so existing files keep
working.

## Invariants

1. **One canvas**: preview and export use the same rendering. With the Creative
   engine active (or with gradients that cannot be represented in SVG), `RenderSVG`
   embeds the PNG produced by `RenderPNG`; there is no second graphics path that can
   diverge.
2. **Analytic anti-aliasing**: coverage is `clamp(0.5 - d*unit, 0, 1)`.
   Supersampling improves detail, but edges stay correct even at 1×. Frame text is
   also rasterized from glyph outlines (SDF), so it does not depend on the font
   package's hinting.
3. **Determinism**: shapes, textures, jitter, dithering and noise use
   `Hash2`/`HashUnit` with an explicit seed. The same input and the same seed produce
   the same canvas. Tiling is deterministic too: the grid and the compositing order
   do not depend on the number of workers.
4. **Isolated stages**: a stage receives a canvas and a context, and does not call
   the others. An error stops the pipeline and ends up in the report; a panic is
   recovered and turned into an error.
5. **Separate domain**: the engine knows nothing about finders, timing or protected
   modules. Those rules stay in the QR renderer.

## Tests

```bash
go test ./engine -v                   # canvas, SDF, color, pipeline, spec, determinism
go test ./internal/qr -run 'TestEngine|TestPreviewExportParity' -v
go test -race ./engine ./internal/qr -run 'TestParallel|TestEnginePipeline' -v
go test ./internal/qr -fuzz FuzzStyleJSON -fuzztime 30s
```

`TestEngineGoldenPixels` compares two sample styles with reference PNGs in
`internal/qr/testdata`. The tolerance only covers rounding differences between
architectures; if an intended change alters the output, regenerate the references
with `UPDATE_GOLDEN=1 go test ./internal/qr -run TestEngineGoldenPixels` and review
the diff. `TestPreviewExportParity` checks that the Creative engine's SVG contains
exactly the export PNG. `TestParallelTilesMatchSequential` compares sequential and
tiled rendering: the number of workers must not change the image. `TestEngineBudget`
and `TestEngineNoLeakAcrossRenders` enforce generous time and allocation ceilings.
Fuzz tests cover compositing, coverage, image decoders and style normalization; with
`-race` they verify that parallel tiles and stages do not share mutable state.

## Extending

- **New QR shape**: register it with `qr.RegisterShape` or add the case in
  `qr.shapeSDF` using the `engine.SDBox`, `SDCircle`, `SDRoundBox4`, `SDPolygon`
  primitives or a new polygon. The engine does not need changes.
- **New texture**: `qr.RegisterTexture` for an external texture, or a case in
  `qr.textureSample`; use `engine.HashUnit` for noise and `engine.BlendChannel` for
  blending.
- **New effect**: `qr.RegisterEffect` for a custom shader, or a case in
  `qr.drawModule`; if you need an edge normal, use the SDF gradient as in `shade`.
- **New blend**: `qr.RegisterBlend` (or `engine.RegisterBlend`) adds a blend mode
  usable by textures and layers without touching the switch.
- **New stage**: insert it in `renderEngineReport` at the correct compositing
  position, then add it to the order test and to `EngineStageNames`. For saved
  pipelines use `PipelineSpec`.
- **New output**: consume `RenderCanvas`/`RenderCanvasReport`; do not reimplement
  drawing in another format.

## Performance and limits

- Supersampling is 3× up to 512 px, 2× up to 900 px, 1× above; the supersampled
  canvas is limited to 40 million pixels and decoded images to 40 million.
- Modules are rendered in adaptive tiles (512, 384 or 256 px) with a margin computed
  from the style's effects. On an Apple M1 the 1024 px benchmark goes from ~167 ms
  (1 worker) to ~83 ms (8 workers); the per-stage report shows where the time goes.
- Flat color, hue and jitter are precomputed once per module; with a gradient a
  1024-sample LUT is used. `background`, `modules`, `mask`, `eyes`, `finish`, shadow
  and border work on independent rows or tiles.
- The frame draws only the text band, not a buffer as large as the whole canvas; the
  logo uses a mipmap chain and float compositing, without 8-bit quantization before
  anti-aliasing.
- The **Graphics engine: stage timings** section on the Quality tab shows dimensions,
  supersampling, cores, tiles, timings, allocations, cache and warnings without
  slowing down the preview. The preview cancels the previous render when the style
  changes.
- The pipeline is compiled in code and describable with `PipelineSpec`: it is not an
  arbitrary layer editor and does not expose a scripting language.
- The `engine` API is public for the app, but it is not yet an SDK with stable
  semantic guarantees.

### GPU acceleration: out of scope

The engine does not include a Metal backend. The item was optional in the roadmap and
remains explicitly out of scope: a GPU backend would require native Objective-C/Metal
bindings, would not run in Linux/Windows CI and would make bit-for-bit parity between
preview and export harder to guarantee. The supported path is CPU rendering on
adaptive tiles, which already uses all cores and keeps the result independent from the
number of workers.

If a GPU backend is added in the future, it must honor the same `Stage` contract and
pass the same rendering golden, preview/export parity and determinism tests; it will
not be a separate rendering path.
