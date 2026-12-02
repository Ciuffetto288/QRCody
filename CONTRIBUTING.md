# Contributing to QRcody

Thank you for your interest. QRcody is an offline desktop project: every change must
stay local, deterministic and verifiable.

## Before you start

- Open an issue for large or discussed changes so we avoid duplicated work.
- For security bugs do not open a public issue: read [`SECURITY.md`](SECURITY.md).
- Keep the respectful tone described in [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).

## Requirements

- Go **1.26+**
- Wails CLI **v2.17.1**
- macOS: Xcode Command Line Tools
- Linux: `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`, `pkg-config`
- Windows: WebView2 and the Go/Wails toolchain

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

## Getting started

```bash
make dev          # desktop app in development mode
make qrcody       # unified CLI + MCP server in build/bin/qrcody
make cli          # legacy CLI in build/bin/qrcody-cli
make test         # full test suite
make vet          # go vet
make build        # macOS/Windows/Linux app with Wails
```

The first build can take a few minutes. `make icon` regenerates the application
icon; `make sample` regenerates the sample images.

## Layout

```text
main.go             Wails bootstrap
app.go              API between the interface and the engine
cmd/qrcody          unified CLI + MCP server (gen, batch, verify, calibrate, mcp)
cmd/qrcody-cli      legacy terminal generator with the full flag set
internal/cliflags   style flags shared by the CLIs
internal/generate   shared generation, presets, batch and scan core
internal/mcpserver  MCP server, tool schemas, handlers, resources and tests
engine              RGBA float canvas, SDF, color, pipeline, spec and report
internal/qr         encoding, styles, QR renderer, SVG/PNG/PDF, camera check
internal/batch      CSV → ZIP/PDF
internal/project    projects, presets and recents in JSON files
frontend/dist       HTML/CSS/JS interface without a bundler
tools/icon          icon generator
tools/sample        sample image generator
```

The Go module is called `qrcody` to keep imports short. If you publish a fork under
another organization, update `go.mod` and the imports consistently.

## Code style

- Go formatted with `gofmt`; no file may appear in `gofmt -l .`.
- `go vet ./...` must pass.
- Prefer small functions and explicit names; comment non-obvious choices.
- Do not introduce network dependencies, telemetry or external services.
- Do not change the graphical output without updating parity tests and rendering
  goldens.
- Keep rendering independent from the number of workers: the result must be
  identical with 1 or with N cores.

## Tests

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./engine
go test -race ./internal/qr -run 'TestParallel|TestEngine|TestCreative'
go test ./internal/mcpserver -v
```

The tests cover encoding, payloads, SVG/PNG/PDF rendering, robust decoding, the
creative engine, pipelines, caching, limits, batch, projects, persistence and the MCP
server (handshake, `tools/list`, `tools/call` and resources). Fuzz tests cover
compositing, coverage, image decoders and style normalization. If you add a feature,
add the corresponding test.

For quick iterations:

```bash
go test ./internal/qr -run 'TestNameOfTheTest' -count=1
go test ./engine -run 'TestNameOfTheTest' -count=1
```

## Pull request

1. Create a descriptive branch, for example `fix/mask-cache` or `feat/gradient-conic`.
2. Make small commits with clear messages, preferably in Italian or English but
   consistent with each other.
3. Update the README, docs or CHANGELOG if visible behavior changes.
4. Check that `gofmt`, `go vet` and `go test ./...` pass.
5. Describe in the PR what changes, why and how you verified it.

Thank you for making QRcody better.
