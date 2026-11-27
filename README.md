<p align="center">
  <img src="assets/banner-en.png" alt="QRcody — offline QR generator" width="100%">
</p>

<h1 align="center">QRcody</h1>

<p align="center">
  <strong>Offline QR codes with print-grade quality.</strong><br>
  Write, customize and export to SVG, PNG or print-ready PDF.<br>
  No data leaves your computer, no account, no server.
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="Wails" src="https://img.shields.io/badge/Wails-v2.17-DF0000">
  <img alt="Offline" src="https://img.shields.io/badge/offline-100%25-16A34A">
  <img alt="License" src="https://img.shields.io/badge/license-AGPL--3.0-blue">
</p>

<p align="center">
  <a href="#features">Features</a> ·
  <a href="#getting-started">Getting started</a> ·
  <a href="#cli">CLI</a> ·
  <a href="#tests">Tests</a> ·
  <a href="#project-layout">Project layout</a> ·
  <a href="CONTRIBUTING_EN.md">Contributing</a> ·
  <a href="CONTRIBUTORS.md">Contributors</a> ·
  <a href="README.it.md">Italiano</a>
</p>

> QRcody is a native desktop app for macOS, Windows and Linux. The graphics engine
> is written in Go, the interface is plain HTML/CSS/JS without a bundler, and all
> rendering happens locally. Preview and export share the same code: what you see
> is exactly what you get.

![Generated QR example](examples/esempio.png)

![Creative engine example](examples/creativo.png)

## Features

- **13 content types** with dedicated fields and correct encoding: link, text, Wi-Fi,
  vCard contact (with mobile and birthday), email, SMS, phone, location with label,
  calendar event (including all-day events and links), social profile (17 platforms),
  crypto address (Bitcoin, Ethereum, Litecoin, Dogecoin, Monero), WhatsApp chat with
  a pre-filled message, and SEPA/EPC payment with IBAN.
- **Full customization**: 18 module shapes (square, rounded, dots, classy, diamond,
  star, plus, triangle, hexagon, squircle, cross, leaf, shield, cut, extra, octagon,
  notch, burst) with rotation, size, spacing, deterministic artistic irregularity and
  connected modules; independent eyes (frame and pupil) with 8 safe shapes, thickness
  and rotation; linear, radial, conic and repeating gradients with up to 5 colors,
  background gradient, optional dithering, decorative patterns (dots, grid, lines,
  waves, hexagons, scanlines), separate eye colors, logo with shape, opacity, mask and
  colored border, frame with title and subtitle above or below (sans, monospace or
  italic font, alignment and letter spacing), 7 card shapes (rectangle, rounded,
  circle, squircle, arch, ticket, hexagon), solid or dashed border, outer shadow,
  quiet zone and transparent background.
- **Creative engine**: a real Go rasterizer with an RGBA float canvas, distance-field
  shapes with analytic anti-aliasing, layered compositing and Catmull-Rom resizing.
  Rendering is organized in the `engine` package as a declarative stage pipeline
  (background, pattern, modules, mask, eyes, logo, frame, finish) with per-stage
  timing reports; the QR renderer sits on top of this API. Textures (noise, dots,
  stripes, checker, grid, halftone, waves, bricks, scanlines, speckle, rings or
  image), effects (emboss, engrave, 3D bevel, gloss, inner/outer glow, neon, inner
  shadow, outline, shadow), grayscale PNG masks, pixelation, local contrast and
  brightness, deterministic variation of shape, color, scale and rotation, and
  per-module overrides (shape, color, scale, rotation, opacity, texture, effect).
  Finder, timing, alignment and format information are protected: masks and overrides
  cannot erase or distort them. **Readability protection** automatically limits
  textures, effects and variations to the safest values. The **creative gallery**
  provides ready-made presets for textures, effects and masks (center circle, diamond,
  plate, ring, speckle, diagonal band and grid) and lets you save your own
  combinations of textures, effects and masks for reuse. Preview and export use the
  same engine: with the creative engine on, the SVG also embeds the raster, so the
  result is identical byte for byte.
- **Camera check**: the QR is regenerated and read back while simulating 21 real-world
  conditions — sharp, smartphone, print, distance, tilt, perspective, low light,
  motion, dirty lens, reflections, JPEG compression, screen, warm light, vignetting,
  curved surface, print defect, wear and creases, screenshot, direct flash, rolling
  shutter and partial obstruction — with resizing, optical distortion, perspective,
  blur, motion trail, ink bleed, paper grain, scratches, screen banding, flash glare,
  noise, exposure, white balance, moiré and multiple binarization passes (hybrid,
  global, Otsu, Sauvola, Wolf and Niblack), adaptive contrast, sharpening and
  upscaling. A **second independent decoder** (goqr) kicks in when the primary
  binarizers fail, so verification does not depend on a single algorithm. Finder,
  timing, alignment and format modules are protected in the module editor too, where
  they are shown as locked. Each profile reports outcome, category, difficulty, time
  and decoded text; the report includes an A+–F grade, per-category scores and advice.
- **Safety margin**: a dedicated analysis measures the minimum readable width, minimum
  JPEG quality, pixels per module and the recommended print size at 300 DPI, with
  practical advice. The app's export runs the camera check before writing the file and
  stops if the code is not readable; you can force the export with an explicit
  confirmation.
- **Vector PDF**: when the style allows it (simple shapes, no creative textures,
  patterns, shadows or special cards) the print PDF draws modules and eyes as vectors,
  with colors and gradients sampled per module. Complex styles automatically fall back
  to a high-resolution image, so print output always stays correct.
- **Brand kit**: save primary/secondary/accent colors, background, logo and brand
  shapes once and reapply them to any code in one click, with full management
  (create, apply, delete).
- **Industry templates**: twelve templates for food and drink, services, sport, home,
  health, tourism, retail, events and education, with consistent content and style.
- **Variant comparison**: compare up to four styles of the same content side by side
  with preview, score and camera check, then apply the best one.
- **Portable packages**: export and import a `.qrcodypack` archive with project,
  presets and brand kits; assets are embedded, so the package stays self-contained and
  offline.
- **Calibration on real photos**: the CLI analyzes a photo or a folder of photos,
  measures readability, minimum width and minimum JPEG quality, and suggests the most
  suitable verification severity.
- **Diagnostics and automatic fixes**: the *What the camera sees* gallery shows the
  real degraded images for each profile, so it is immediately clear why a code fails.
  *Fix and re-check* applies progressive corrections (ECC, quiet zone, modules, logo,
  creative engine) and repeats the check. The full report — style, print, camera,
  margins and advice — can be saved as JSON.
- **Everyday workflow**: autosave with recovery after an abnormal close, copy the PNG
  to the clipboard, fit/1:1/200%/actual-print zoom, and automatic warnings when the
  physical size produces modules that are too small.
- **Palette from logo**: QRcody extracts the dominant colors from the uploaded image
  and applies them to modules, eyes and gradient in one click.
- **Quick styles and themes**: nine ready-made combinations (Classic, Minimal, Soft,
  Ocean, Violet, Gold, Mint, Neon, Rings), the *Surprise me* button that generates a
  random readable style, user-saved presets, and themes that can be exported/imported
  as `.qrcodytheme` files.
- **Verified quality**: 0–100 readability score, WCAG contrast check, *self-check* and
  margin analysis — the binary decodes the QR it just generated with the camera
  profiles and warns you if it is not readable. Risky configurations (for example
  modules that are too small or too distorted) are flagged and can be blocked before
  export.
- **Export**: vector SVG, PNG up to 4096 px, JPEG and TIFF, PDF with 1/2/4/6/9/12/16/24
  QR codes per page (A4, A3, A5, Letter, Legal), captions and crop marks. You can set
  the width in millimeters and the DPI: the PNG is calculated accordingly.
- **Batch**: CSV → ZIP (PNG, SVG or JPEG) or multipage PDF, parallel workers, progress
  bar, upfront validation, optional camera check that skips unreadable rows, resume an
  interrupted batch, `{{column}}` variables in content and file name, and a
  `report.csv` with the outcome.
- **CLI**: `qrcody-cli` to generate a single QR or a batch from the terminal, with the
  same styles as the app.
- **Templates and command palette**: eight templates (business card, guest Wi-Fi,
  menu, invitation, payment, social, WhatsApp, flyer) apply content and style in one
  click; with ⌘K you can search and run any command without the mouse.
- **Projects**: versioned `.qrcody` files, style presets, recent history, and drag and
  drop of projects, images and CSV files directly into the window.
- **Italian and English interface** with an in-app language selector, light/dark theme,
  undo/redo (⌘Z / ⇧⌘Z) and ⌘S / ⌘E / ⌘N / ⌘K shortcuts.

## Requirements

- Go 1.26+
- [Wails v2](https://wails.io) (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`)
- macOS: Xcode Command Line Tools
- Windows: WebView2 (preinstalled on Windows 11)
- Linux: `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`

## Getting started

```bash
make build     # generate icon + app
open build/bin/QRcody.app        # macOS
# build/bin/QRcody.exe           # Windows
# build/bin/QRcody               # Linux
```

For development with hot reload:

```bash
make dev
```

## CLI

```bash
make cli
./build/bin/qrcody-cli -o qr.png "https://example.com"
./build/bin/qrcody-cli -format svg -shape rounded -frame "SCAN ME" "Hello!"
./build/bin/qrcody-cli -mm 40 -dpi 300 -o label.png "Table 7"
./build/bin/qrcody-cli -creative -texture dots -texture-opacity 0.22 \
  -effect bevel -shape-mix 0.2 -creative-seed 7 -o artistic.png "https://example.com"
./build/bin/qrcody-cli -creative -texture waves -effect neon -creative-safe -verify \
  -o safe.png "https://example.com"
./build/bin/qrcody-cli -creative -mask examples/maschera.png -verify -o safe.png "https://example.com"
./build/bin/qrcody-cli -shape star -gradient '#0F172A,#2563EB' -gradient-type conic \
  -frame "SCAN ME" -dither -o gradient.png "https://example.com"
./build/bin/qrcody-cli -engine-stats -creative -effect bevel -o qr.png "https://example.com"
./build/bin/qrcody-cli -margins -shape rounded -o margins.png "https://example.com"
./build/bin/qrcody-cli -verify -report report.json -o verified.png "https://example.com"
./build/bin/qrcody-cli -report - -o qr.png "https://example.com"   # JSON on stdout
./build/bin/qrcody-cli -verify -verify-level strict -o strict.png "https://example.com"
./build/bin/qrcody-cli -format pdf -pdf-vector -o vector.pdf "https://example.com"
./build/bin/qrcody-cli -calibrate ./photos -calibrate-report calibration.json
./build/bin/qrcody-cli -template ristorante -o menu.png   # industry content and style
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.zip -pattern 'qr-{{nome}}' -verify
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.pdf -format pdf
```

`qrcody-cli -h` lists every style, creative engine, PDF and batch option. With
`-verify` the command runs the same camera check as the app and blocks the export if
the code is not readable; in batch mode it skips rows that fail the profiles.
`-verify-level` chooses the severity (relaxed, normal, strict); `-pdf-vector` enables
vector PDF when the style allows it; `-template` starts from an industry template
(content and style); `-calibrate` analyzes real photos and `-calibrate-report` saves
the report. `-mask` accepts a grayscale PNG and enables the creative engine;
`-creative-safe` enables readability protection; the historical flags `-pixel`,
`-pixel-seed`, `-pixel-safe`, `-pixel-contrast` and `-pixel-brightness` remain
accepted as deprecated aliases. `-margins` prints minimum width, minimum JPEG quality,
pixels per module and recommended print size; `-report` writes a full JSON diagnostic
report (or prints it to stdout with `-`); `-engine-stats` prints cores, tiles, total
time, per-stage timings, allocations, cache and engine warnings. The same data is
available in the app through the **Graphics engine: stage timings** button on the
Quality tab. Use `--lang it|en` or `QRCODY_LANG` to choose the CLI language; messages
default to English.

## Tests

```bash
make test
```

The suite covers encoding, payloads (including social, crypto, WhatsApp and SEPA),
SVG/PNG/PDF rendering, decode round-trips for every shape and rotation, logo with
border, background patterns, top/bottom frames, card shapes, border and shadow,
JPEG/TIFF export, palettes, readability score, safety margins, export blocking, the
second decoder, protection of functional modules, diagnostic reports, automatic fixes,
camera samples, vector PDF, industry templates, brand kits, packages, calibration on
photos, variant comparison, batch and project persistence. Creative engine tests
verify determinism, new shapes, textures and effects, masks, overrides, safe mode, SVG
fallback and readability with the camera profiles; the `engine` package tests cover
canvas, blending, resizing, SDF, analytic coverage, color, stage order, error
propagation, supersampling, serializable pipelines and typed stages; rendering goldens
and preview/export parity prevent rendering regressions. Fuzz tests cover compositing,
coverage, image decoders and style normalization; `TestEngineBudget` and
`TestEngineNoLeakAcrossRenders` enforce time and allocation limits. Benchmarks measure
vector, raster and creative rendering.

```bash
go test ./engine -v
go test ./internal/qr -run 'TestEngine|TestCreative|TestCamera|TestPreviewExportParity' -v
go test -race ./engine ./internal/qr -run 'TestParallel|TestEnginePipeline' -v
go test ./internal/qr -bench 'BenchmarkRender' -benchtime 3x
```

## Batch CSV format

Default column: `content` (change it in the Batch window or with `-column`).
Optional columns:

| Column    | Values                                      |
|-----------|---------------------------------------------|
| `filename`| file name (without extension)               |
| `ecc`     | `L`, `M`, `Q`, `H`                          |
| `fg`      | module color `#RRGGBB`                      |
| `bg`      | background color `#RRGGBB`                  |
| `size`    | PNG side in pixels (64–6000)                |
| `shape`   | `square`, `rounded`, `dot`, `classy`, `diamond`, `star`, `plus`, `triangle`, `hexagon`, `squircle`, `cross`, `leaf`, `shield`, `cut`, `extra`, `octagon`, `notch`, `burst` |
| `radius`  | card corners (0–0.5)                        |
| `frame`   | frame text                                  |
| `subtitle`| frame subtitle                              |
| `pattern` | `dots`, `grid`, `diagonal`, `waves`, `hex`, `scanlines` |
| `border`  | card border color                           |
| `logo`    | image path, relative to the CSV             |

In the content and in `filename` you can use `{{columnname}}`, for example
`https://example.com/{{id}}` or `qr-{{name}}-{{city}}`. See
[`examples/batch.csv`](examples/batch.csv). Invalid rows do not interrupt the job:
they end up in `report.csv` inside the ZIP. The *Validate CSV* button reports issues
before generating.

## Project layout

```
main.go                 Wails bootstrap
app.go                  API between UI and engine
cmd/qrcody-cli          terminal generator
engine                  graphics engine: RGBA float canvas, SDF, color,
                        stage pipeline, serializable spec and renderer with reports
internal/qr             encoding, styles, QR renderer on top of the engine, SVG/PNG/PDF,
                        camera check, palette
internal/batch          CSV → ZIP/PDF
internal/project        projects, presets, recents (atomic JSON files)
frontend/dist           HTML/CSS/JS interface, no bundler
assets                  logo, banner and app icon
.github                 CI, issue and pull request templates
tools/icon              app icon generator
tools/sample            sample image generator
```

There is a single renderer and it lives in Go: preview and export use the same code,
so what you see is exactly what you get. The graphics engine is described in
[`docs/MOTORE_EN.md`](docs/MOTORE_EN.md): API, stages, invariants and extension points.

## Privacy

Everything is computed locally. QRcody makes no network requests and stores no
personal data; projects stay in the system configuration folder
(`~/Library/Application Support/QRcody` on macOS).

## Notes

- **Dynamic** QR codes and scan statistics are not included: they require an
  always-reachable host. The content model is ready to add them in the future without
  rewriting the engine.
- Eye shapes are limited to those that remain readable: square, rounded, circle, leaf,
  shield, squircle, cut and extra. Frame thickness also stays within a safe range
  (0.9–1.1 modules). The built-in check still flags every critical combination before
  export.
- Module rotation applies to **plus**, **hexagon**, **cross** and **diamond**: these
  are the shapes that remain decodable in every orientation. Other shapes keep their
  original orientation.
- The camera check uses twenty-one deterministic profiles. To pass, the four essential
  profiles must succeed (sharp, smartphone, print, distance) and the overall score
  must be at least 65/100; the other profiles affect the score and produce warnings.
- The creative engine is intentionally deterministic: the same style and the same seed
  always generate the same PNG. With the engine on, the SVG embeds the raster to
  guarantee parity between preview and export.
- Metal GPU acceleration is explicitly out of scope: it would require native bindings
  that cannot be tested in CI and would make preview/export parity more fragile. The
  engine uses CPU rendering on adaptive tiles across all cores; any future GPU backend
  must honor the same contract and tests.
- The macOS app is not signed with an Apple certificate: on first launch, right-click
  → *Open*, or run `xattr -dr com.apple.quarantine QRcody.app`.

## Contributing

Contributions are welcome. Before opening a pull request:

1. read [`CONTRIBUTING_EN.md`](CONTRIBUTING_EN.md);
2. run `gofmt -w .`, `go vet ./...` and `go test ./...`;
3. keep rendering deterministic and preserve preview/export parity;
4. add or update tests when you touch the engine, styles or formats.

To report a problem, use the templates in `.github/ISSUE_TEMPLATE/`. For security
issues, read [`SECURITY_EN.md`](SECURITY_EN.md). Contributors are listed in
[`CONTRIBUTORS.md`](CONTRIBUTORS.md).

## Roadmap

The main features are complete. The roadmap, architecture decisions and items that are
explicitly out of scope (such as Metal GPU acceleration) are described in
[`ROADMAP_EN.md`](ROADMAP_EN.md).

## License

QRcody's original code is distributed under the **GNU Affero General Public License
v3.0 (AGPL-3.0)**: see [`LICENSE.txt`](LICENSE.txt). If you modify QRcody and make it
available over a network, you must offer the corresponding source code under the
AGPL-3.0. Dependencies keep their own licenses; in particular `goqr` is distributed
under the LGPL-3.0. Before distributing compiled binaries, make sure you comply with
the terms of all dependencies listed in
[`THIRD_PARTY_NOTICES_EN.md`](THIRD_PARTY_NOTICES_EN.md) and in the [`NOTICE`](NOTICE) file.

## Acknowledgements

QRcody uses [Wails](https://wails.io/), [gozxing](https://github.com/makiuchi-d/gozxing),
[goqr](https://github.com/liyue201/goqr), [go-pdf/fpdf](https://github.com/go-pdf/fpdf),
[golang.org/x/image](https://pkg.go.dev/golang.org/x/image) and
[rsc.io/qr](https://pkg.go.dev/rsc.io/qr). Thanks to the authors and maintainers of
these projects.
