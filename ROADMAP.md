# Roadmap

La roadmap iniziale del motore grafico (28 punti, organizzati in P0–P4) è
completata. Questa pagina riassume lo stato e le scelte rimaste fuori scope.

## Completato

### P0 — Correttezza

- Pipeline QR dichiarativa: `background`, `pattern`, `modules`, `mask`, `eyes`,
  `logo`, `frame`, `finish`.
- Anteprima ed export usano lo stesso renderer.
- Verifica deterministica con 21 profili fotocamera, più binarizzatori e secondo
  decoder indipendente.
- Blocco dell'export sui warning di livello `error`, con override esplicito.
- Limiti di sicurezza per canvas e immagini decodificate.
- Cancellazione del rendering precedente quando l'anteprima cambia.
- Recupero dei panic per stage e worker, con warning non fatali.

### P1 — Prestazioni

- Tile adattivi per lo stage `modules` (512, 384 o 256 px).
- Compositing deterministico e indipendente dal numero di worker.
- Fast path per colore piatto, LUT per i gradienti.
- Parallelizzazione di sfondo, maschere, occhi, finitura, ombra e bordo.
- Cache in memoria per matrici QR e immagini decodificate.
- Report con tempi per stage, allocazioni reali, cache e warning.

### P2 — Architettura

- Package pubblico `engine`, separato dal renderer QR.
- `PipelineSpec` serializzabile e `BuildPipeline`.
- Stage tipizzati con `TypedStage[T]`.
- Registry per forme, texture, effetti e blend personalizzati.
- Contesto di rendering con servizi, cancellazione e warning.

### P3 — Qualità grafica

- Blend mode completi: `hardlight`, `difference`, `darken`, `lighten`,
  `colordodge`, `colorburn`.
- Gradienti conici, lineari/radiali ripetuti e LUT da 1024 campioni.
- Logo con catena mipmap, compositing float e maschera SDF.
- Dithering opzionale.
- Testo SDF per cornice e titolo.
- Parità vettoriale PDF estesa alle forme poligonali.

### P4 — Test e benchmark

- Golden hash per stili puliti e creativi.
- Test di parità anteprima/export.
- Test race, fuzz, budget e assenza di perdite tra rendering.
- Benchmark di render vettoriale, raster e creativo.

## Fuori scope

### Accelerazione GPU Metal

Non è implementata. Un backend GPU richiederebbe binding nativi Objective-C/Metal,
non sarebbe eseguibile nella CI Linux/Windows e renderebbe più difficile garantire
la parità bit-per-bit tra anteprima ed export. La via supportata è il rendering CPU
su tile adattivi, che usa già tutti i core.

Se in futuro verrà aggiunto un backend GPU, dovrà rispettare lo stesso contratto
`Stage` e superare gli stessi test di golden hash, parità e determinismo. Non sarà
un percorso di rendering separato.

## Idee future

- QR dinamici e statistiche di scansione: richiedono un host sempre raggiungibile,
  quindi non sono compatibili con il vincolo offline attuale.
- SDK pubblico con garanzie semantiche stabili per il package `engine`.
- Altri formati di export e template di settore.
- Miglioramenti incrementali al motore CPU e ai profili di verifica.
