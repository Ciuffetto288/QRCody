# Il motore grafico

`engine` è il motore di rendering di QRcody. Non conosce QR, payload,
progetti o interfaccia: sa disegnare su un canvas RGBA e comporre una pipeline di
stage. `internal/qr` è il renderer di dominio che usa il motore per trasformare
matrice, stile e contenuto in un'immagine.

Questa separazione è deliberata: il motore può essere testato senza QR e il
renderer QR può cambiare senza riscrivere canvas, SDF o compositing. Il package
`engine` è pubblico e importabile come `github.com/Ciuffetto288/QRCody/engine`; `internal/qr` resta
interno all'app.

## Struttura

```
engine/canvas.go        Canvas RGBA float, blend, resize, conversione 8 bit, dithering
engine/sdf.go           SDF, copertura analitica, box/cerchio/poligoni
engine/color.go         hash deterministico, tono, HSL, blend, jitter
engine/pipeline.go      Stage, Pipeline, Renderer, Context, Report, servizi
engine/pipeline_spec.go PipelineSpec serializzabile e StageResolver
engine/typed_stage.go   Stage tipizzati sopra i valori del Context
engine/parallel.go      ParallelFor deterministico per tile multi-core
engine/limits.go        limiti di sicurezza per canvas e immagini
internal/qr/engine.go   pipeline QR e disegno di moduli, occhi, logo, cornice
internal/qr/registry.go registry per forme, texture ed effetti personalizzati
internal/qr/sdf.go      mappa i nomi delle forme QR sulle primitive del motore
internal/qr/texture.go  texture QR costruite sulle utility del motore
internal/qr/textsdf.go  testo rasterizzato dai contorni dei glifi (SDF)
```

## Flusso di rendering

```
payload
  → Encode                       matrice QR + correzione d'errore
  → computeLayout                quiet zone, cornice, scheda
  → Renderer                     alloca il canvas supersampled
      → background               tinta o gradiente
      → pattern                  motivo decorativo
      → modules                  forme, override, texture, effetti
      → mask                     ritaglio o pittura da maschera
      → eyes                    finder con foro e pallino
      → logo                     immagine, sfondo, anello
      → frame                    cornice e testo
      → finish                   ritaglio scheda, ombra, bordo
  → downsample Catmull-Rom
  → PNG / SVG / PDF
```

L'ordine degli stage è l'ordine di compositing. Non è un dettaglio
implementativo nascosto: `RenderCanvasReport` restituisce i nomi e i tempi degli
stage eseguiti, e un test verifica l'ordine.

Lo stage `modules` è ulteriormente suddiviso in tile adattivi (512, 384 o 256
px). Ogni tile viene disegnato in un canvas locale con un margine calcolato
dagli effetti dello stile, poi le regioni centrali vengono composte in ordine.
Il risultato non dipende dal numero di worker: cambia solo chi esegue il lavoro.

## API

```go
pipeline := engine.NewPipeline(
    engine.StageFunc{
        StageName: "sfondo",
        Fn: func(c *engine.Canvas, ctx *engine.Context) error {
            c.Fill(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
            return nil
        },
    },
    engine.StageFunc{
        StageName: "forma",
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

Punti dell'API:

- `Canvas` usa RGBA non premoltiplicato in `float32` (0..1). `Blend` è
  "source over"; `Resize` usa Catmull-Rom in spazio premoltiplicato;
  `ToNRGBA` è l'unica conversione a 8 bit, con `ToNRGBADither` opzionale.
- `SDF` è `func(u, v float64) float64`, negativa dentro la forma. `Coverage`
  trasforma la distanza in copertura con una transizione di un pixel.
- `Pipeline` è riutilizzabile e non possiede il canvas: può girare a risoluzioni
  diverse. `Renderer` gestisce supersampling e downsample.
- `Report` contiene dimensioni, supersampling, numero di tile, durata totale,
  durata di ogni stage e warning non fatali.
- `Context` permette agli stage di scambiarsi dati (`Set`/`Value`), di
  condividere servizi (`Provide`/`Service`) e di annullare il rendering
  (`Ctx`, `Canceled`). `Warn` raccoglie problemi non fatali senza interrompere.
- `ParallelFor` esegue indici indipendenti su più core e ripropaga i panic.
- `PipelineSpec` esporta la pipeline come JSON stabile; `BuildPipeline` la
  ricostruisce con uno `StageResolver`. `TypedStage[T]` evita type assertion
  sparse quando due stage condividono un valore tipizzato.
- `qr.AnalyzeEngine` restituisce un `EngineProfile` serializzabile: dimensioni,
  supersampling, worker, tile, moduli, tempi per stage, allocazioni reali,
  hit/miss della cache e warning. È lo stesso report usato dalla CLI
  (`-engine-stats`) e dal pulsante **Motore grafico** nella scheda Qualità.

## Stage del renderer QR

| Stage | Responsabilità | File |
|---|---|---|
| `background` | tinta unita o gradiente di sfondo | `internal/qr/engine.go` |
| `pattern` | punti, griglia, onde, esagoni, scanline | `internal/qr/engine.go` |
| `modules` | forme SDF, override, jitter, texture, effetti | `internal/qr/engine.go` |
| `mask` | modalità `cut` e `paint` | `internal/qr/engine.go` |
| `eyes` | cornice e pallino dei finder | `internal/qr/engine.go` |
| `logo` | immagine, sfondo, maschera, anello | `internal/qr/engine.go` |
| `frame` | cornice, titolo, sottotitolo | `internal/qr/engine.go`, `internal/qr/png.go` |
| `finish` | ritaglio scheda, ombra, bordo | `internal/qr/engine.go` |

Il renderer artistico che applica texture, effetti, maschere e override si chiama
**Motore creativo** (nome storico: motore per-pixel). Il nome è di presentazione:
nei progetti JSON il campo resta `pixel` per non rompere i file esistenti.

## Invarianti

1. **Un solo canvas**: anteprima ed export usano lo stesso rendering. Con il
   Motore creativo attivo (o con gradienti non rappresentabili in SVG) `RenderSVG`
   incorpora il PNG prodotto da `RenderPNG`; non esiste un secondo percorso
   grafico che possa divergere.
2. **Anti-aliasing analitico**: la copertura è `clamp(0.5 - d*unit, 0, 1)`.
   Il supersampling migliora il dettaglio, ma i bordi restano corretti anche a 1×.
   Anche il testo della cornice è rasterizzato dai contorni dei glifi (SDF),
   quindi non dipende dall'hinting del pacchetto font.
3. **Determinismo**: forme, texture, jitter, dithering e rumore usano
   `Hash2`/`HashUnit` con seed esplicito. Stesso input e stesso seed producono lo
   stesso canvas. Anche il tiling è deterministico: la griglia e l'ordine di
   compositing non dipendono dal numero di worker.
4. **Stage isolati**: uno stage riceve canvas e contesto, non chiama gli altri.
   Un errore interrompe la pipeline e finisce nel report; un panic viene
   recuperato e trasformato in errore.
5. **Dominio separato**: il motore non conosce finder, timing o moduli protetti.
   Queste regole restano nel renderer QR.

## Test

```bash
go test ./engine -v                   # canvas, SDF, colore, pipeline, spec, determinismo
go test ./internal/qr -run 'TestEngine|TestPreviewExportParity' -v
go test -race ./engine ./internal/qr -run 'TestParallel|TestEnginePipeline' -v
go test ./internal/qr -fuzz FuzzStyleJSON -fuzztime 30s
```

`TestEngineGoldenPixels` confronta due stili campione con PNG di riferimento in
`internal/qr/testdata`. La tolleranza copre solo le differenze di arrotondamento
tra architetture; se una modifica voluta cambia l'output, rigenera i riferimenti
con `UPDATE_GOLDEN=1 go test ./internal/qr -run TestEngineGoldenPixels` e
verifica il diff. `TestPreviewExportParity` verifica che
l'SVG del Motore creativo contenga esattamente il PNG dell'export.
`TestParallelTilesMatchSequential` confronta rendering sequenziale e a tile: il
numero di worker non deve cambiare l'immagine. `TestEngineBudget` e
`TestEngineNoLeakAcrossRenders` impongono tetti larghi a tempo e allocazioni.
I fuzz test coprono compositing, copertura, decoder immagini e normalizzazione
degli stili; con `-race` si verifica che tile e stage paralleli non condividano
stato mutabile.

## Come estendere

- **Nuova forma QR**: registrarla con `qr.RegisterShape` oppure aggiungere il
  caso in `qr.shapeSDF` usando le primitive `engine.SDBox`, `SDCircle`,
  `SDRoundBox4`, `SDPolygon` o un nuovo poligono. Il motore non va modificato.
- **Nuova texture**: `qr.RegisterTexture` per una texture esterna, oppure un caso
  in `qr.textureSample`; usare `engine.HashUnit` per il rumore e
  `engine.BlendChannel` per la fusione.
- **Nuovo effetto**: `qr.RegisterEffect` per uno shader personalizzato, oppure un
  caso in `qr.drawModule`; se serve una normale dal bordo, usare il gradiente
  dello SDF come in `shade`.
- **Nuovo blend**: `qr.RegisterBlend` (o `engine.RegisterBlend`) aggiunge una
  modalità di fusione usabile da texture e layer senza toccare lo switch.
- **Nuovo stage**: inserirlo in `renderEngineReport` nella posizione di
  compositing corretta, poi aggiungerlo al test dell'ordine e a
  `EngineStageNames`. Per pipeline salvate usare `PipelineSpec`.
- **Nuovo output**: consumare `RenderCanvas`/`RenderCanvasReport`; non
  reimplementare il disegno in un altro formato.

## Prestazioni e limiti

- Il supersampling è 3× fino a 512 px, 2× fino a 900 px, 1× sopra; il canvas
  supersampled è limitato a 40 milioni di pixel e le immagini decodificate a
  40 milioni.
- I moduli sono renderizzati a tile adattivi (512, 384 o 256 px) con margine
  calcolato dagli effetti dello stile. Su un Apple M1 il benchmark a 1024 px
  passa da ~167 ms (1 worker) a ~83 ms (8 worker); il report per stage mostra
  dove va il tempo.
- Colore piatto, tono e jitter sono precalcolati una volta per modulo; con il
  gradiente si usa una LUT da 1024 campioni. `background`, `modules`, `mask`,
  `eyes`, `finish`, ombra e bordo lavorano per righe o tile indipendenti.
- La cornice disegna solo la banda di testo, non un buffer grande quanto tutto
  il canvas; il logo usa una catena di mipmap e il compositing float, senza
  quantizzazione a 8 bit prima dell'antialias.
- La sezione **Motore grafico: tempi degli stage** nella scheda Qualità mostra
  dimensioni, supersampling, core, tile, tempi, allocazioni, cache e warning
  senza rallentare l'anteprima. L'anteprima annulla il rendering precedente
  quando lo stile cambia.
- La pipeline è compilata nel codice e descrivibile con `PipelineSpec`: non è un
  editor di layer arbitrari e non espone un linguaggio di scripting.
- L'API `engine` è pubblica per l'app, ma non è ancora un SDK con garanzie
  semantiche stabili.

### Accelerazione GPU: fuori scope

Il motore non include un backend Metal. La voce era opzionale nella roadmap e
resta esplicitamente fuori scope: un backend GPU richiederebbe binding nativi
Objective-C/Metal, non sarebbe eseguibile nella CI Linux/Windows e renderebbe
più difficile garantire la parità bit-per-bit tra anteprima ed export. La via
supportata è il rendering CPU su tile adattivi, che usa già tutti i core e
mantiene il risultato indipendente dal numero di worker.

Se in futuro verrà aggiunto un backend GPU, dovrà rispettare lo stesso contratto
`Stage` e superare gli stessi test di golden di rendering, parità anteprima/export e
determinismo; non sarà un percorso di rendering separato.
