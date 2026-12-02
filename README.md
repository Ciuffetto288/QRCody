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
  <a href="#install-with-go">
    <img alt="go install" src="https://img.shields.io/github/v/tag/Ciuffetto288/QRCody?label=go%20install&logo=go&color=00ADD8">
  </a>
</p>

<p align="center">
  <a href="#features">Features</a> ·
  <a href="#getting-started">Getting started</a> ·
  <a href="#cli">CLI</a> ·
  <a href="#mcp-server">MCP</a> ·
  <a href="#tests">Tests</a> ·
  <a href="#project-layout">Project layout</a> ·
  <a href="CONTRIBUTING.md">Contributing</a> ·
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

- **Thirteen content types**: links, text, Wi-Fi, vCard, email, SMS, phone, location,
  events, social profiles, crypto addresses, WhatsApp and SEPA payments, each with
  dedicated fields and correct encoding.
- **Full customization**: module and eye shapes, gradients, decorative patterns, logos,
  frames, cards, borders and shadows, with deterministic variation and readability
  protection.
- **Creative engine**: a native Go rasterizer with a declarative stage pipeline,
  textures, effects, masks, per-module overrides and byte-identical preview/export.
- **Camera check**: 21 real-world profiles with resizing, distortion, blur, noise and
  compression, backed by multiple binarizers and a second independent decoder.
- **Verified quality**: 0–100 readability score, WCAG contrast, safety margins and
  export blocking, with A+–F reports and automatic fixes.
- **Export**: SVG, PNG up to 4096 px, JPEG, TIFF and PDF, including vector PDF when the
  style allows it, with configurable millimeters and DPI.
- **Batch**: CSV → ZIP or multipage PDF with parallel workers, validation, resume,
  `{{column}}` variables and a `report.csv`.
- **CLI and MCP**: one `qrcody` binary for generation, batch, verification,
  calibration and the MCP server, fully offline.
- **Templates and presets**: industry templates, quick styles, brand kits, portable
  packages, themes and variant comparison.
- **Projects and workflow**: versioned `.qrcody` files, presets, recents, drag and
  drop, autosave and a command palette.
- **Italian and English interface** with light/dark theme, undo/redo and keyboard
  shortcuts.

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

### Install with Go

With Go 1.26+ installed, the CLI and MCP server can be installed directly:

```bash
go install github.com/Ciuffetto288/QRCody/cmd/qrcody@latest
```

Go downloads the module and its dependencies automatically. The binary is placed in
`$(go env GOPATH)/bin` (usually `~/go/bin`, or `%USERPROFILE%\go\bin` on Windows),
which must be in `PATH`. This installs the CLI and MCP server only; the desktop app
still requires `make build`.

To build only the CLI and MCP server, without the GUI dependencies:

```bash
make qrcody
./build/bin/qrcody help
```

For development with hot reload:

```bash
make dev
```

## CLI

QRcody ships two terminal entry points that share the same engine, styles and camera
check as the desktop app.

### qrcody

`qrcody` is the unified binary for generation, batch processing, image verification,
calibration and the MCP server.

```bash
make qrcody
./build/bin/qrcody help
./build/bin/qrcody gen "https://example.com" -o qr.png
./build/bin/qrcody gen -format svg -shape rounded -frame "SCAN ME" "Hello!"
./build/bin/qrcody gen -preset ocean -verify "https://example.com"
./build/bin/qrcody gen -mm 40 -dpi 300 -o label.png "Table 7"
./build/bin/qrcody gen -template ristorante -o menu.png
./build/bin/qrcody gen -creative -texture dots -effect bevel -o artistic.png "https://example.com"
./build/bin/qrcody batch -csv examples/batch.csv -o qr.zip -pattern 'qr-{{filename}}' -verify
./build/bin/qrcody batch -csv examples/batch.csv -o qr.pdf -format pdf
./build/bin/qrcody verify qr.png
./build/bin/qrcody verify -json qr.png
./build/bin/qrcody calibrate ./photos -report calibration.json
./build/bin/qrcody mcp
```

`qrcody gen -h` and the other subcommand help pages list every option. `-verify` runs
the camera check before writing and fails when the code is unreadable;
`-verify-level` chooses the severity (relaxed, normal, strict). `-preset` applies one
of the nine ready styles; `-template` starts from an industry template (content and
style); `-margins` and `-report` print safety-margin and full diagnostic data;
`-engine-stats` prints the graphics engine stage timings. Use `-lang it|en` or
`QRCODY_LANG` to choose the message language.

### qrcody-cli

`qrcody-cli` is the original command and remains available for existing scripts. It is
built by `make cli` and keeps the complete flag set of the previous releases.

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
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.zip -pattern 'qr-{{filename}}' -verify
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

## MCP server

`qrcody mcp` runs a Model Context Protocol server over stdio, so AI agents and editors
can generate and validate QR codes with the same engine. The server is local-only: no
sockets, no remote calls and no credentials.

### Build and install

```bash
make qrcody
install -m 0755 build/bin/qrcody ~/.local/bin/qrcody   # macOS / Linux
```

On Windows, copy `build\bin\qrcody.exe` to a folder in `PATH`.

OpenCode, global configuration (`~/.config/opencode/opencode.jsonc`):

```jsonc
{
  "mcp": {
    "servers": {
      "qrcody": {
        "type": "local",
        "command": ["/absolute/path/to/qrcody", "mcp"]
      }
    }
  }
}
```

Claude Desktop (`~/Library/Application Support/Claude/claude_desktop_config.json` on
macOS, `%APPDATA%\Claude\claude_desktop_config.json` on Windows):

```json
{
  "mcpServers": {
    "qrcody": {
      "command": "/absolute/path/to/qrcody",
      "args": ["mcp"]
    }
  }
}
```

Any other MCP client uses command `qrcody`, argument `mcp` and the stdio transport.

### Tools

| Tool | What it does |
|---|---|
| `generate_qr` | Generates one QR (PNG, SVG, PDF, JPG or TIFF) and verifies it. Accepts plain content or typed data, a preset, a template or a partial style, plus logo, mask, size, millimeters and PDF layout. `verify` defaults to `warn`; `strict` fails without writing. |
| `check_qr` | Runs the full diagnostic without writing files: camera profiles, margins, minimum print size, JPEG quality and print assessment. |
| `fix_qr` | Repairs a risky style step by step and returns the corrected style. Set `generate=true` to render it immediately. |
| `scan_qr` | Decodes and scores a local image, optionally checking the expected content. |
| `generate_batch` | Generates many QR codes from CSV and packs them into a ZIP or PDF, with per-row results. |

### Resources

| Resource | Content |
|---|---|
| `qrcody://options` | Content types, presets, valid shapes, textures, effects, formats and verification modes. |
| `qrcody://templates` | Industry templates with `id`, `name`, `category`, `hint`, `swatch` and example content. |

Typical workflow:

```text
generate_qr -> check_qr -> fix_qr -> generate_qr
```

### Implementation

The MCP layer is a thin adapter over the shared generation core:

- `cmd/qrcody/main.go` dispatches subcommands and starts the stdio server.
- `internal/generate` contains generation, presets, batch and scanning, shared by both
  CLIs.
- `internal/mcpserver` defines typed tool schemas, handlers and resources. `New`
  registers them with the official Go SDK and `Run` serves them over
  `mcp.StdioTransport`.
- `internal/mcpserver/server_test.go` covers handshake, tool discovery, calls and
  resources in memory.

To add a tool, put reusable logic in `internal/generate`, define typed input/output
structs with `json` and `jsonschema` tags, register the handler with `mcp.AddTool`, and
add a test in `internal/mcpserver`.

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
photos, variant comparison, batch, project persistence and the MCP server (handshake,
`tools/list`, every `tools/call` family and resource reads). Creative engine tests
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
go test ./internal/mcpserver -v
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
cmd/qrcody              unified CLI + MCP server (gen, batch, verify, calibrate, mcp)
cmd/qrcody-cli          legacy terminal generator with the full flag set
internal/cliflags       style flags shared by the CLIs
internal/generate       shared generation, presets, batch and scan core
internal/mcpserver      MCP server, tool schemas, handlers, resources and tests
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

1. read [`CONTRIBUTING.md`](CONTRIBUTING.md);
2. run `gofmt -w .`, `go vet ./...` and `go test ./...`;
3. keep rendering deterministic and preserve preview/export parity;
4. add or update tests when you touch the engine, styles or formats.

To report a problem, use the templates in `.github/ISSUE_TEMPLATE/`. For security
issues, read [`SECURITY.md`](SECURITY.md). Contributors are listed in
[`CONTRIBUTORS.md`](CONTRIBUTORS.md).

## Roadmap

The main features are complete. Architecture decisions and items that are
explicitly out of scope (such as Metal GPU acceleration) are tracked in the
project issues.

## License

QRcody's original code is distributed under the **GNU Affero General Public License
v3.0 (AGPL-3.0)**: see [`LICENSE.txt`](LICENSE.txt). If you modify QRcody and make it
available over a network, you must offer the corresponding source code under the
AGPL-3.0. Dependencies keep their own licenses; in particular `goqr` is distributed
under the LGPL-3.0. Before distributing compiled binaries, make sure you comply with
the terms of all dependencies listed in
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## Acknowledgements

QRcody uses [Wails](https://wails.io/), [gozxing](https://github.com/makiuchi-d/gozxing),
[goqr](https://github.com/liyue201/goqr), [go-pdf/fpdf](https://github.com/go-pdf/fpdf),
[golang.org/x/image](https://pkg.go.dev/golang.org/x/image),
[rsc.io/qr](https://pkg.go.dev/rsc.io/qr) and the
[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk). Thanks to the authors and
maintainers of these projects.
