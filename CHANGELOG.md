# Changelog

Tutte le modifiche importanti a QRcody sono documentate qui.

Il formato segue [Keep a Changelog](https://keepachangelog.com/it/1.1.0/) e il
progetto usa [Semantic Versioning](https://semver.org/lang/it/).

## [Unreleased]

### Aggiunto

- Binario unificato `qrcody` con i sottocomandi `gen`, `batch`, `verify`,
  `calibrate`, `mcp` e `version`; `qrcody-cli` resta disponibile con il set completo
  di flag delle versioni precedenti.
- Server MCP su stdio con l'SDK ufficiale `github.com/modelcontextprotocol/go-sdk`,
  cinque tool (`generate_qr`, `check_qr`, `fix_qr`, `scan_qr`, `generate_batch`) e due
  risorse (`qrcody://options`, `qrcody://templates`).
- Core condiviso `internal/generate` riusato da CLI e MCP, con preset, batch e
  scansione; nuova documentazione per compilazione, configurazione dei client e
  aggiunta di un tool.
- Test MCP in memoria per handshake, `tools/list`, `tools/call` e lettura delle
  risorse.

### In valutazione

- Accelerazione GPU Metal: esplicitamente fuori scope nella versione attuale,
  perché richiede binding nativi non testabili nella CI e rende più fragile la
  parità tra anteprima ed export.

## [1.0.0] - 2026-11-27

### Aggiunto

- App desktop Wails per macOS, Windows e Linux, completamente offline.
- Tredici tipi di contenuto: URL, testo, Wi-Fi, vCard, email, SMS, telefono,
  posizione, evento, social, cripto, WhatsApp e SEPA.
- Motore grafico Go con canvas RGBA float, SDF, anti-aliasing analitico,
  compositing, ridimensionamento Catmull-Rom e pipeline a stage.
- Diciotto forme dei moduli, occhi indipendenti, gradienti lineari, radiali,
  conici e ripetuti, dithering e motivi decorativi.
- Motore creativo con texture, effetti, maschere PNG, override per modulo,
  variazione deterministica e modalità protezione leggibilità.
- Verifica da fotocamera con ventuno profili, più binarizzatori e secondo decoder.
- Analisi dei margini, punteggio di leggibilità, blocco dell'export e autofix.
- Export SVG, PNG, JPEG, TIFF e PDF, incluso PDF vettoriale quando lo stile lo
  consente.
- CLI completa, batch CSV → ZIP/PDF, progetti `.qrcody`, preset, brand kit, temi,
  calibrazione su foto e confronto varianti.
- Report del motore con tempi per stage, allocazioni, cache e warning.
- Test di golden di rendering, parità anteprima/export, race, fuzz, budget e assenza di
  perdite tra rendering.
- Documentazione del motore in [`docs/MOTORE.md`](docs/MOTORE.md).

### Note

- Il motore artistico è chiamato **Motore creativo**. Nei progetti JSON il campo
  resta `pixel` per compatibilità; i flag CLI storici `-pixel`, `-pixel-seed`,
  `-pixel-safe`, `-pixel-contrast` e `-pixel-brightness` restano alias deprecati.
- Licenza **AGPL-3.0**: vedi [`LICENSE.txt`](LICENSE.txt) e [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
