# Roadmap

The initial graphics engine roadmap (28 items, organized in P0–P4) is complete.
This page summarizes the state and the choices that remain out of scope.

## Completed

### P0 — Correctness

- Declarative QR pipeline: `background`, `pattern`, `modules`, `mask`, `eyes`,
  `logo`, `frame`, `finish`.
- Preview and export use the same renderer.
- Deterministic verification with 21 camera profiles, multiple binarizers and a
  second independent decoder.
- Export blocked on `error`-level warnings, with an explicit override.
- Safety limits for canvases and decoded images.
- Cancellation of the previous render when the preview changes.
- Panic recovery per stage and worker, with non-fatal warnings.

### P1 — Performance

- Adaptive tiles for the `modules` stage (512, 384 or 256 px).
- Deterministic compositing independent from the number of workers.
- Fast path for flat color, LUTs for gradients.
- Parallelization of background, masks, eyes, finishing, shadow and border.
- In-memory cache for QR matrices and decoded images.
- Report with per-stage timings, real allocations, cache and warnings.

### P2 — Architecture

- Public `engine` package, separate from the QR renderer.
- Serializable `PipelineSpec` and `BuildPipeline`.
- Typed stages with `TypedStage[T]`.
- Registry for custom shapes, textures, effects and blends.
- Rendering context with services, cancellation and warnings.

### P3 — Visual quality

- Full blend modes: `hardlight`, `difference`, `darken`, `lighten`, `colordodge`,
  `colorburn`.
- Conic gradients, repeated linear/radial gradients and 1024-sample LUTs.
- Logo with mipmap chain, float compositing and SDF mask.
- Optional dithering.
- SDF text for frame and title.
- PDF vector parity extended to polygonal shapes.

### P4 — Tests and benchmarks

- Golden hashes for clean and creative styles.
- Preview/export parity tests.
- Race, fuzz, budget and no-leak-between-renders tests.
- Vector, raster and creative render benchmarks.

## Out of scope

### Metal GPU acceleration

It is not implemented. A GPU backend would require native Objective-C/Metal
bindings, would not run in Linux/Windows CI and would make bit-for-bit parity
between preview and export harder to guarantee. The supported path is CPU rendering
on adaptive tiles, which already uses all cores.

If a GPU backend is added in the future, it must honor the same `Stage` contract and
pass the same golden-hash, parity and determinism tests. It will not be a separate
rendering path.

## Future ideas

- Dynamic QR codes and scan statistics: they require an always-reachable host, so
  they are not compatible with the current offline constraint.
- A public SDK with stable semantic guarantees for the `engine` package.
- More export formats and industry templates.
- Incremental improvements to the CPU engine and verification profiles.
