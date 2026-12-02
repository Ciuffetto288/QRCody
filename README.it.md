<p align="center">
  <img src="assets/banner.png" alt="QRcody — generatore QR offline" width="100%">
</p>

<h1 align="center">QRcody</h1>

<p align="center">
  <strong>Codici QR offline, con qualità da stampa.</strong><br>
  Scrivi, personalizza ed esporta in SVG, PNG o PDF pronto per la stampa.<br>
  Nessun dato lascia il tuo computer, nessun account, nessun server.
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="Wails" src="https://img.shields.io/badge/Wails-v2.17-DF0000">
  <img alt="Offline" src="https://img.shields.io/badge/offline-100%25-16A34A">
  <img alt="License" src="https://img.shields.io/badge/license-AGPL--3.0-blue">
  <a href="#installazione-con-go">
    <img alt="go install" src="https://img.shields.io/github/v/tag/Ciuffetto288/QRCody?label=go%20install&logo=go&color=00ADD8">
  </a>
</p>

<p align="center">
  <a href="#funzioni">Funzioni</a> ·
  <a href="#avvio">Avvio</a> ·
  <a href="#cli">CLI</a> ·
  <a href="#server-mcp">MCP</a> ·
  <a href="#test">Test</a> ·
  <a href="#struttura">Struttura</a> ·
  <a href="CONTRIBUTING.md">Contribuire</a> ·
  <a href="CONTRIBUTORS.md">Contributors</a> ·
  <a href="README.md">English</a>
</p>

> QRcody è un'app desktop nativa per macOS, Windows e Linux. Il motore grafico è
> scritto in Go, l'interfaccia è HTML/CSS/JS senza bundler e tutto il rendering
> avviene in locale. Anteprima ed export usano lo stesso codice: quello che vedi è
> esattamente quello che ottieni.

![Esempio di QR generato](examples/esempio.png)

![Esempio con il Motore creativo](examples/creativo.png)

## Funzioni

- **Tredici tipi di contenuto**: link, testo, Wi-Fi, vCard, email, SMS, telefono,
  posizione, eventi, profili social, indirizzi cripto, WhatsApp e pagamenti SEPA, con
  campi dedicati e codifica corretta.
- **Personalizzazione completa**: forme di moduli e occhi, gradienti, motivi decorativi,
  logo, cornici, schede, bordi e ombre, con variazione deterministica e protezione
  leggibilità.
- **Motore creativo**: rasterizzatore nativo in Go con pipeline a stage dichiarativi,
  texture, effetti, maschere, override per modulo e anteprima/export identici byte per
  byte.
- **Verifica da fotocamera**: 21 profili reali con ridimensionamento, distorsione,
  sfocatura, rumore e compressione, con più binarizzatori e un secondo decoder
  indipendente.
- **Qualità verificata**: punteggio 0–100, contrasto WCAG, margini di sicurezza e blocco
  dell'export, con report A+–F e correzioni automatiche.
- **Export**: SVG, PNG fino a 4096 px, JPEG, TIFF e PDF, incluso PDF vettoriale quando
  lo stile lo consente, con millimetri e DPI configurabili.
- **Batch**: CSV → ZIP o PDF multipagina con worker paralleli, validazione, ripresa,
  variabili `{{colonna}}` e `report.csv`.
- **CLI e MCP**: un unico binario `qrcody` per generazione, batch, verifica,
  calibrazione e server MCP, interamente offline.
- **Modelli e preset**: modelli di settore, stili rapidi, brand kit, pacchetti
  portabili, temi e confronto varianti.
- **Progetti e flusso di lavoro**: file `.qrcody` versionati, preset, recenti,
  trascinamento, autosalvataggio e tavolozza comandi.
- **Interfaccia italiana e inglese** con tema chiaro/scuro, annulla/ripeti e scorciatoie
  da tastiera.

## Requisiti

- Go 1.26+
- [Wails v2](https://wails.io) (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`)
- macOS: Xcode Command Line Tools
- Windows: WebView2 (preinstallato su Windows 11)
- Linux: `libgtk-3-dev` e `libwebkit2gtk-4.1-dev`

## Avvio

```bash
make build     # genera icona + app
open build/bin/QRcody.app        # macOS
# build/bin/QRcody.exe           # Windows
# build/bin/QRcody               # Linux
```

### Installazione con Go

Con Go 1.26+ installato, CLI e server MCP si installano direttamente:

```bash
go install github.com/Ciuffetto288/QRCody/cmd/qrcody@latest
```

Go scarica automaticamente il modulo e le dipendenze. Il binario viene salvato in
`$(go env GOPATH)/bin` (di solito `~/go/bin`, oppure `%USERPROFILE%\go\bin` su
Windows), che deve essere nel `PATH`. Questo installa solo CLI e server MCP; l'app
desktop richiede comunque `make build`.

Per compilare solo CLI e server MCP, senza le dipendenze della GUI:

```bash
make qrcody
./build/bin/qrcody help
```

In sviluppo, con hot reload:

```bash
make dev
```

## CLI

QRcody offre due comandi da terminale che condividono lo stesso motore, gli stessi stili
e la stessa verifica fotocamera dell'app desktop.

### qrcody

`qrcody` è il binario unificato per generazione, batch, verifica delle immagini,
calibrazione e server MCP.

```bash
make qrcody
./build/bin/qrcody help
./build/bin/qrcody gen "https://esempio.it" -o qr.png
./build/bin/qrcody gen -format svg -shape rounded -frame "SCANSIONAMI" "Ciao!"
./build/bin/qrcody gen -preset ocean -verify "https://esempio.it"
./build/bin/qrcody gen -mm 40 -dpi 300 -o etichetta.png "Tavolo 7"
./build/bin/qrcody gen -template ristorante -o menu.png
./build/bin/qrcody gen -creative -texture dots -effect bevel -o artistico.png "https://esempio.it"
./build/bin/qrcody batch -csv examples/batch.csv -o qr.zip -pattern 'qr-{{filename}}' -verify
./build/bin/qrcody batch -csv examples/batch.csv -o qr.pdf -format pdf
./build/bin/qrcody verify qr.png
./build/bin/qrcody verify -json qr.png
./build/bin/qrcody calibrate ./foto -report calibrazione.json
./build/bin/qrcody mcp
```

`qrcody gen -h` e le pagine di aiuto degli altri sottocomandi elencano tutte le
opzioni. `-verify` esegue la verifica fotocamera prima di scrivere e fallisce se il
codice non è leggibile; `-verify-level` sceglie la severità (relaxed, normal, strict).
`-preset` applica uno dei nove stili pronti; `-template` parte da un modello di settore
(contenuto e stile); `-margins` e `-report` stampano i dati di margine e la diagnostica
completa; `-engine-stats` stampa i tempi degli stage del motore grafico. Usa
`-lang it|en` o `QRCODY_LANG` per scegliere la lingua dei messaggi.

### qrcody-cli

`qrcody-cli` è il comando originale e resta disponibile per gli script esistenti. È
compilato da `make cli` e mantiene il set completo di flag delle versioni precedenti.

```bash
make cli
./build/bin/qrcody-cli -o qr.png "https://esempio.it"
./build/bin/qrcody-cli -format svg -shape rounded -frame "SCANSIONAMI" "Ciao!"
./build/bin/qrcody-cli -mm 40 -dpi 300 -o etichetta.png "Tavolo 7"
./build/bin/qrcody-cli -creative -texture dots -texture-opacity 0.22 \
  -effect bevel -shape-mix 0.2 -creative-seed 7 -o artistico.png "https://esempio.it"
./build/bin/qrcody-cli -creative -texture waves -effect neon -creative-safe -verify \
  -o sicuro.png "https://esempio.it"
./build/bin/qrcody-cli -creative -mask examples/maschera.png -verify -o sicuro.png "https://esempio.it"
./build/bin/qrcody-cli -shape star -gradient '#0F172A,#2563EB' -gradient-type conic \
  -frame "SCANSIONAMI" -dither -o gradiente.png "https://esempio.it"
./build/bin/qrcody-cli -engine-stats -creative -effect bevel -o qr.png "https://esempio.it"
./build/bin/qrcody-cli -margins -shape rounded -o margini.png "https://esempio.it"
./build/bin/qrcody-cli -verify -report report.json -o verificato.png "https://esempio.it"
./build/bin/qrcody-cli -report - -o qr.png "https://esempio.it"   # JSON su stdout
./build/bin/qrcody-cli -verify -verify-level strict -o severo.png "https://esempio.it"
./build/bin/qrcody-cli -format pdf -pdf-vector -o vettoriale.pdf "https://esempio.it"
./build/bin/qrcody-cli -calibrate ./foto -calibrate-report calibrazione.json
./build/bin/qrcody-cli -template ristorante -o menu.png   # contenuto e stile del settore
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.zip -pattern 'qr-{{filename}}' -verify
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.pdf -format pdf
```

`qrcody-cli -h` elenca tutte le opzioni di stile, Motore creativo, PDF e batch. Con
`-verify` il comando esegue la stessa verifica fotocamera dell'app e blocca l'export
se il codice non è leggibile; nel batch scarta le righe che non superano i profili.
`-verify-level` sceglie la severità (relaxed, normal, strict); `-pdf-vector` attiva il
PDF vettoriale quando lo stile lo consente; `-template` parte da un modello di settore
(contenuto e stile); `-calibrate` analizza foto reali e `-calibrate-report` ne salva il
report. `-mask` accetta un PNG in scala di grigi e attiva il Motore creativo;
`-creative-safe` attiva la protezione leggibilità; i flag storici `-pixel`,
`-pixel-seed`, `-pixel-safe`, `-pixel-contrast` e `-pixel-brightness` restano accettati
come alias deprecati. `-margins` stampa larghezza minima, qualità JPEG minima, pixel per
modulo e dimensione di stampa consigliata; `-report` scrive un report diagnostico JSON
completo (o lo stampa su stdout con `-`); `-engine-stats` stampa core, tile, tempo
totale, tempi dei singoli stage, allocazioni, cache e warning del motore. Gli stessi
dati sono disponibili nell'app con il pulsante **Motore grafico: tempi degli stage**
nella scheda Qualità. Usa `--lang it|en` o `QRCODY_LANG` per scegliere la lingua della
CLI; i messaggi sono in inglese per impostazione predefinita.

## Server MCP

`qrcody mcp` avvia un server Model Context Protocol su stdio, così agenti AI ed editor
possono generare e validare QR con lo stesso motore. Il server è solo locale: nessun
socket, nessuna chiamata remota e nessuna credenziale.

### Compilazione e installazione

```bash
make qrcody
install -m 0755 build/bin/qrcody ~/.local/bin/qrcody   # macOS / Linux
```

Su Windows copia `build\bin\qrcody.exe` in una cartella presente nel `PATH`.

OpenCode, configurazione globale (`~/.config/opencode/opencode.jsonc`):

```jsonc
{
  "mcp": {
    "servers": {
      "qrcody": {
        "type": "local",
        "command": ["/percorso/assoluto/di/qrcody", "mcp"]
      }
    }
  }
}
```

Claude Desktop (`~/Library/Application Support/Claude/claude_desktop_config.json` su
macOS, `%APPDATA%\Claude\claude_desktop_config.json` su Windows):

```json
{
  "mcpServers": {
    "qrcody": {
      "command": "/percorso/assoluto/di/qrcody",
      "args": ["mcp"]
    }
  }
}
```

Qualsiasi altro client MCP usa il comando `qrcody`, l'argomento `mcp` e il trasporto
stdio.

### Tool

| Tool | Cosa fa |
|---|---|
| `generate_qr` | Genera un QR (PNG, SVG, PDF, JPG o TIFF) e lo verifica. Accetta contenuto semplice o dati tipizzati, preset, template o stile parziale, più logo, maschera, dimensione, millimetri e layout PDF. `verify` è `warn` per impostazione predefinita; `strict` fallisce senza scrivere. |
| `check_qr` | Esegue la diagnostica completa senza scrivere file: profili fotocamera, margini, dimensione minima di stampa, qualità JPEG e valutazione di stampa. |
| `fix_qr` | Corregge uno stile rischioso passo per passo e restituisce lo stile corretto. Con `generate=true` lo rende subito. |
| `scan_qr` | Decodifica e valuta un'immagine locale, con controllo opzionale del contenuto atteso. |
| `generate_batch` | Genera molti QR da CSV e li impacchetta in ZIP o PDF, con l'esito per ogni riga. |

### Risorse

| Risorsa | Contenuto |
|---|---|
| `qrcody://options` | Tipi di contenuto, preset, forme valide, texture, effetti, formati e modalità di verifica. |
| `qrcody://templates` | Modelli di settore con `id`, `name`, `category`, `hint`, `swatch` e contenuto di esempio. |

Flusso tipico:

```text
generate_qr -> check_qr -> fix_qr -> generate_qr
```

### Implementazione

Il livello MCP è un adattatore sottile sul core di generazione condiviso:

- `cmd/qrcody/main.go` smista i sottocomandi e avvia il server stdio.
- `internal/generate` contiene generazione, preset, batch e scansione, condivisi dalle
  due CLI.
- `internal/mcpserver` definisce schemi tipizzati dei tool, handler e risorse. `New` li
  registra con l'SDK ufficiale Go e `Run` li serve con `mcp.StdioTransport`.
- `internal/mcpserver/server_test.go` copre handshake, scoperta dei tool, chiamate e
  risorse in memoria.

Per aggiungere un tool, metti la logica riutilizzabile in `internal/generate`, definisci
struct di input/output tipizzate con tag `json` e `jsonschema`, registra l'handler con
`mcp.AddTool` e aggiungi un test in `internal/mcpserver`.

## Test

```bash
make test
```

La suite copre codifica, payload (inclusi social, cripto, WhatsApp e SEPA),
rendering SVG/PNG/PDF, round-trip di decodifica per ogni forma e rotazione, logo con
bordo, motivi di sfondo, cornice sopra/sotto, forme della scheda, bordo e ombra,
export JPEG/TIFF, palette, punteggio di leggibilità, margini di sicurezza, blocco
dell'export, secondo decoder, protezione dei moduli funzionali, report diagnostico,
correzione automatica, campioni fotocamera, PDF vettoriale, modelli di settore,
brand kit, pacchetti, calibrazione su foto, confronto varianti, batch, persistenza dei
progetti e server MCP (handshake, `tools/list`, ogni famiglia di `tools/call` e
lettura delle risorse).
I test del Motore creativo verificano determinismo, nuove forme, texture ed effetti,
maschere, override, modalità protetta, fallback SVG e leggibilità con i profili
fotocamera; i test del package `engine` coprono canvas, blend, resize, SDF,
copertura analitica, colore, ordine degli stage, propagazione errori, supersampling,
pipeline serializzabili e stage tipizzati; golden di rendering e parità anteprima/export
bloccano regressioni del rendering. I fuzz test coprono compositing, copertura,
decoder immagini e normalizzazione degli stili; `TestEngineBudget` e
`TestEngineNoLeakAcrossRenders` impongono tetti a tempo e allocazioni. I benchmark
misurano render vettoriale, raster e creativo.

```bash
go test ./engine -v
go test ./internal/qr -run 'TestEngine|TestCreative|TestCamera|TestPreviewExportParity' -v
go test ./internal/mcpserver -v
go test -race ./engine ./internal/qr -run 'TestParallel|TestEnginePipeline' -v
go test ./internal/qr -bench 'BenchmarkRender' -benchtime 3x
```

## Formato CSV per il batch

Colonna predefinita: `content` (modificabile dalla finestra Batch o con `-column`).
Colonne opzionali:

| Colonna   | Valori                                      |
|-----------|---------------------------------------------|
| `filename`| nome del file (senza estensione)            |
| `ecc`     | `L`, `M`, `Q`, `H`                          |
| `fg`      | colore moduli `#RRGGBB`                     |
| `bg`      | colore sfondo `#RRGGBB`                     |
| `size`    | lato PNG in pixel (64–6000)                 |
| `shape`   | `square`, `rounded`, `dot`, `classy`, `diamond`, `star`, `plus`, `triangle`, `hexagon`, `squircle`, `cross`, `leaf`, `shield`, `cut`, `extra`, `octagon`, `notch`, `burst` |
| `radius`  | angoli della scheda (0–0.5)                 |
| `frame`   | testo della cornice                         |
| `subtitle`| sottotitolo della cornice                   |
| `pattern` | `dots`, `grid`, `diagonal`, `waves`, `hex`, `scanlines` |
| `border`  | colore del bordo della scheda               |
| `logo`    | percorso immagine, relativo al CSV          |

Nel contenuto e in `filename` puoi usare `{{nomecolonna}}`, ad esempio
`https://esempio.it/{{id}}` oppure `qr-{{nome}}-{{citta}}`. Esempio in
[`examples/batch.csv`](examples/batch.csv). Le righe non valide non interrompono il
lavoro: finiscono in `report.csv` dentro lo ZIP. Il pulsante *Controlla CSV* segnala
i problemi prima di generare.

## Struttura

```
main.go                 bootstrap Wails
app.go                  API tra UI e motore
cmd/qrcody              CLI unificata + server MCP (gen, batch, verify, calibrate, mcp)
cmd/qrcody-cli          generatore legacy da terminale con il set completo di flag
internal/cliflags       flag di stile condivisi dalle CLI
internal/generate       core condiviso: generazione, preset, batch e scansione
internal/mcpserver      server MCP, schemi dei tool, handler, risorse e test
engine                  motore grafico: canvas RGBA float, SDF, colore,
                        pipeline a stage, spec serializzabile e renderer con report
internal/qr             codifica, stili, renderer QR sopra il motore, SVG/PNG/PDF,
                        verifica fotocamera, palette
internal/batch          CSV → ZIP/PDF
internal/project        progetti, preset, recenti (file JSON atomici)
frontend/dist           interfaccia HTML/CSS/JS, senza bundler
assets                  logo, banner e icona applicativa
.github                 CI, template issue e pull request
tools/icon              generatore dell'icona applicativa
tools/sample            generatore dell'immagine di esempio
```

Il renderer è unico e vive in Go: l'anteprima e l'export usano lo stesso codice,
quindi quello che vedi è esattamente quello che ottieni. Il motore grafico è
descritto in [`docs/MOTORE.md`](docs/MOTORE.md): API, stage, invarianti e punti di
estensione.

## Privacy

Tutto viene calcolato in locale. QRcody non effettua richieste di rete e non salva
alcun dato personale; i progetti restano nella cartella di configurazione del
sistema (`~/Library/Application Support/QRcody` su macOS).

## Note

- I QR **dinamici** e le statistiche di scansione non sono inclusi: richiedono un
  host sempre raggiungibile. Il modello dei contenuti è predisposto per aggiungerli
  in futuro senza riscrivere il motore.
- Le forme degli occhi sono limitate a quelle che restano leggibili: quadrato,
  arrotondato, cerchio, foglia, scudo, squircle, taglio ed extra. Anche lo spessore
  della cornice resta in un intervallo sicuro (0,9–1,1 moduli). La verifica integrata
  segnala comunque ogni combinazione critica prima dell'export.
- La rotazione dei moduli si applica a **più**, **esagono**, **croce** e **diamante**:
  sono le forme che restano decodificabili in ogni orientamento. Le altre forme
  mantengono l'orientamento originale.
- La verifica fotocamera usa ventuno profili deterministici. Per superarla devono
  riuscire i quattro profili essenziali (nitido, smartphone, stampa, distanza) e il
  punteggio complessivo deve essere almeno 65/100; gli altri profili pesano sul
  punteggio e producono avvisi.
- Il Motore creativo è volutamente deterministico: lo stesso stile e lo stesso seme
  generano sempre lo stesso PNG. Con il motore attivo l'SVG incorpora il raster per
  garantire la parità tra anteprima ed export.
- L'accelerazione GPU Metal è esplicitamente fuori scope: richiederebbe binding
  nativi non testabili nella CI e renderebbe più fragile la parità tra anteprima
  ed export. Il motore usa il rendering CPU su tile adattivi e tutti i core; un
  eventuale backend GPU dovrà rispettare lo stesso contratto e gli stessi test.
- L'app macOS non è firmata con un certificato Apple: al primo avvio usa
  tasto destro → *Apri*, oppure `xattr -dr com.apple.quarantine QRcody.app`.

## Contribuire

I contributi sono benvenuti. Prima di aprire una pull request:

1. leggi [`CONTRIBUTING.md`](CONTRIBUTING.md) (in inglese);
2. esegui `gofmt -w .`, `go vet ./...` e `go test ./...`;
3. mantieni il rendering deterministico e la parità tra anteprima ed export;
4. aggiungi o aggiorna i test quando tocchi il motore, gli stili o i formati.

Per segnalare un problema usa i template in `.github/ISSUE_TEMPLATE/`. Per questioni
di sicurezza leggi [`SECURITY.md`](SECURITY.md) (in inglese). Le persone che hanno contribuito
sono elencate in [`CONTRIBUTORS.md`](CONTRIBUTORS.md).

## Roadmap

Le funzioni principali sono complete. Le scelte di architettura e le voci
esplicitamente fuori scope (come l'accelerazione GPU Metal) sono tracciate nelle
issue del progetto.

## Licenza

Il codice originale di QRcody è distribuito con licenza **GNU Affero General Public
License v3.0 (AGPL-3.0)**: vedi [`LICENSE.txt`](LICENSE.txt). Se modifichi QRcody
e lo rendi disponibile in rete, devi offrire il codice sorgente corrispondente
secondo la AGPL-3.0. Le dipendenze mantengono le proprie licenze; in particolare
`goqr` è distribuito con licenza LGPL-3.0. Prima di distribuire binari compilati,
verifica di rispettare le condizioni di tutte le dipendenze elencate in
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## Ringraziamenti

QRcody usa [Wails](https://wails.io/), [gozxing](https://github.com/makiuchi-d/gozxing),
[goqr](https://github.com/liyue201/goqr), [go-pdf/fpdf](https://github.com/go-pdf/fpdf),
[golang.org/x/image](https://pkg.go.dev/golang.org/x/image),
[rsc.io/qr](https://pkg.go.dev/rsc.io/qr) e il
[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk). Grazie agli autori e ai
maintainer di questi progetti.
