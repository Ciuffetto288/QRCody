# Contributing to QRcody

Grazie per l'interesse. QRcody è un progetto desktop offline: ogni modifica deve
restare locale, deterministica e verificabile.

## Prima di iniziare

- Apri una issue per cambiamenti grandi o discussi, così evitiamo lavoro doppio.
- Per bug di sicurezza non aprire una issue pubblica: leggi [`SECURITY.md`](SECURITY.md).
- Mantieni il tono rispettoso descritto nel [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).

## Requisiti

- Go **1.26+**
- Wails CLI **v2.17.1**
- macOS: Xcode Command Line Tools
- Linux: `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`, `pkg-config`
- Windows: WebView2 e gli strumenti Go/Wails

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

## Avvio

```bash
make dev          # app desktop in modalità sviluppo
make cli          # CLI in build/bin/qrcody-cli
make test         # suite completa
make vet          # go vet
make build        # app macOS/Windows/Linux con Wails
```

La prima build può richiedere qualche minuto. `make icon` rigenera l'icona
applicativa; `make sample` rigenera le immagini di esempio.

## Struttura

```text
main.go             bootstrap Wails
app.go              API tra interfaccia e motore
cmd/qrcody-cli      generatore da terminale
engine              canvas RGBA float, SDF, colore, pipeline, spec e report
internal/qr         codifica, stili, renderer QR, SVG/PNG/PDF, verifica fotocamera
internal/batch      CSV → ZIP/PDF
internal/project    progetti, preset e recenti su file JSON
frontend/dist       interfaccia HTML/CSS/JS senza bundler
tools/icon          generatore dell'icona
tools/sample        generatore delle immagini di esempio
```

Il modulo Go si chiama `qrcody` per mantenere gli import brevi. Se pubblichi un
fork sotto un'altra organizzazione, aggiorna `go.mod` e gli import in modo
coerente.

## Stile del codice

- Go formattato con `gofmt`; nessun file deve comparire in `gofmt -l .`.
- `go vet ./...` deve passare.
- Preferisci funzioni piccole e nomi espliciti; commenta le scelte non ovvie.
- Non introdurre dipendenze di rete, telemetria o servizi esterni.
- Non cambiare l'output grafico senza aggiornare i test di parità e i golden di rendering.
- Mantieni il rendering indipendente dal numero di worker: il risultato deve essere
  identico con 1 o con N core.

## Test

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./engine
go test -race ./internal/qr -run 'TestParallel|TestEngine|TestCreative'
```

I test coprono codifica, payload, rendering SVG/PNG/PDF, decodifica robusta,
Motore creativo, pipeline, cache, limiti, batch, progetti e persistenza. I fuzz
test coprono compositing, copertura, decoder immagini e normalizzazione degli
stili. Se aggiungi una funzione, aggiungi il test corrispondente.

Per iterazioni rapide:

```bash
go test ./internal/qr -run 'TestNomeDelTest' -count=1
go test ./engine -run 'TestNomeDelTest' -count=1
```

## Pull request

1. Crea un branch descrittivo, ad esempio `fix/mask-cache` o `feat/gradient-conic`.
2. Fai commit piccoli e con messaggi chiari, preferibilmente in italiano o inglese
   ma coerenti tra loro.
3. Aggiorna README, docs o CHANGELOG se cambia il comportamento visibile.
4. Verifica che `gofmt`, `go vet` e `go test ./...` passino.
5. Descrivi nella PR cosa cambia, perché e come lo hai verificato.

Grazie per rendere QRcody migliore.
