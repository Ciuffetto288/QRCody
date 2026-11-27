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
</p>

<p align="center">
  <a href="#funzioni">Funzioni</a> ·
  <a href="#avvio">Avvio</a> ·
  <a href="#cli">CLI</a> ·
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

- **13 tipi di contenuto** con campi dedicati e codifica corretta: link, testo, Wi-Fi,
  contatto vCard (con cellulare e compleanno), email, SMS, telefono, posizione con
  etichetta, evento calendario (anche tutto il giorno, con link), profilo social
  (17 piattaforme), indirizzo cripto (Bitcoin, Ethereum, Litecoin, Dogecoin, Monero),
  chat WhatsApp con messaggio precompilato e pagamento SEPA/EPC con IBAN.
- **Personalizzazione completa**: 18 forme dei moduli (quadrato, arrotondato, punti,
  classy, diamante, stella, più, triangolo, esagono, squircle, croce, foglia, scudo,
  taglio, extra, ottagono, tacca, raggio) con rotazione, dimensione, spazio,
  irregolarità artistica deterministica e moduli connessi; occhi indipendenti (cornice
  e pupilla) con 8 forme sicure, spessore e rotazione; gradienti lineari, radiali,
  conici e ripetuti fino a 5 colori, gradiente di sfondo, dithering opzionale,
  motivi decorativi (punti, griglia, righe, onde,
  esagoni, linee), colori separati per gli occhi,
  logo con forma, opacità, maschera e bordo colorato, cornice con titolo e sottotitolo
  sopra o sotto (font lineare, monospazio o corsivo, allineamento e spaziatura),
  7 forme della scheda (rettangolo, arrotondato, cerchio, squircle, arco, biglietto,
  esagono), bordo continuo o tratteggiato, ombra esterna, zona di silenzio e sfondo
  trasparente.
- **Motore creativo**: un vero rasterizzatore in Go con canvas RGBA float,
  forme definite da campi di distanza con anti-aliasing analitico, compositing a
  livelli e ridimensionamento Catmull-Rom. Il rendering è organizzato nel package
  `engine` come pipeline di stage dichiarativi (sfondo, pattern, moduli,
  maschera, occhi, logo, cornice, finitura) con report dei tempi per stage; il
  renderer QR vive sopra questa API. Texture (rumore, punti, righe, scacchi,
  griglia, halftone, onde, mattoni, linee di scansione, puntinato, anelli o immagine),
  effetti (rilievo, incisione, smusso 3D, riflesso, bagliore interno/esterno, neon,
  ombra interna, contorno, ombra), maschere PNG in scala di grigi, pixelatura,
  contrasto e luminosità locali, variazione deterministica di forma, colore, scala e
  rotazione, e override modulo per modulo (forma, colore, scala, rotazione, opacità,
  texture, effetto). Finder, timing, allineamento e informazioni di formato sono
  protetti: maschere e override non possono cancellarli o deformarli. La modalità
  **Protezione leggibilità** limita automaticamente texture, effetti e variazioni ai
  valori più sicuri. La **galleria creativa**
  offre preset pronti per texture, effetti e maschere (cerchio centrale, rombo,
  piastrina, anello, puntinato, banda diagonale e griglia) e permette di salvare le
  proprie combinazioni di texture, effetti e maschere per riutilizzarle. Anteprima ed export usano
  lo stesso motore: con il Motore creativo attivo anche l'SVG incorpora il raster, così il
  risultato è identico byte per byte.
- **Verifica da fotocamera**: il QR viene ri-generato e ri-letto simulando 21
  condizioni reali — nitido, smartphone, stampa, distanza, inclinazione, prospettiva,
  poca luce, movimento, lente sporca, riflessi, compressione JPEG, schermo, luce
  calda, vignettatura, superficie curva, difetto di stampa, usura e pieghe,
  screenshot, flash diretto, rolling shutter e ostruzione parziale — con
  ridimensionamento, distorsione ottica, prospettiva, sfocatura, scia di movimento,
  sanguinamento inchiostro, grana della carta, graffi, bande da schermo, riflesso
  flash, rumore, esposizione, bilanciamento del bianco, moiré e più passate di
  binarizzazione (ibrida, globale, Otsu, Sauvola, Wolf e Niblack), contrasto adattivo,
  nitidezza e ingrandimento. Un **secondo decoder indipendente** (goqr) entra in gioco
  quando i binarizzatori principali falliscono, così la verifica non dipende da un
  solo algoritmo. Finder, timing, allineamento e formato sono protetti anche
  nell'editor dei moduli, che li mostra come bloccati. Ogni profilo riporta esito,
  categoria, difficoltà, tempo e testo letto; il report include grado A+–F,
  punteggi per categoria e consigli.
- **Margine di sicurezza**: un'analisi dedicata misura la larghezza minima leggibile,
  la qualità JPEG minima, i pixel per modulo e la dimensione di stampa consigliata a
  300 DPI, con consigli pratici. L'export dell'app esegue la verifica fotocamera prima
  di scrivere il file e si blocca se il codice non è leggibile; puoi forzare l'export
  con una conferma esplicita.
- **PDF vettoriale**: quando lo stile lo consente (forme semplici, senza texture
  creativo, pattern, ombre o schede speciali) il PDF di stampa disegna moduli e
  occhi come vettori, con colori e gradienti campionati per modulo. Gli stili
  complessi ricadono automaticamente sull'immagine ad alta risoluzione, così la
  stampa resta sempre corretta.
- **Brand kit**: salva colori primario/secondario/accento, sfondo, logo e forme del
  marchio una volta sola e riapplicali a qualsiasi codice in un clic, con gestione
  completa (crea, applica, elimina).
- **Modelli di settore**: dodici modelli per ristorazione, servizi, sport, casa,
  salute, turismo, retail, eventi e formazione, con contenuto e stile coerenti.
- **Confronto varianti**: metti a confronto fino a quattro stili dello stesso
  contenuto con anteprima, punteggio e verifica fotocamera affiancati, poi applica
  quello migliore.
- **Pacchetti portabili**: esporta e importa un archivio `.qrcodypack` con progetto,
  preset e brand kit; gli asset sono incorporati, quindi il pacchetto resta
  autosufficiente e offline.
- **Calibrazione su foto reali**: la CLI analizza una foto o una cartella di foto,
  misura leggibilità, larghezza minima e qualità JPEG minima e suggerisce la
  severità di verifica più adatta.
- **Diagnostica e correzione automatica**: la galleria *Cosa vede la fotocamera*
  mostra le immagini degradate reali di ogni profilo, così si capisce subito perché
  un codice fallisce. *Correggi e riverifica* applica correzioni progressive (ECC,
  zona di silenzio, moduli, logo, Motore creativo) e ripete la verifica. Il report
  completo — stile, stampa, fotocamera, margini e consigli — si salva in JSON.
- **Lavoro quotidiano**: autosalvataggio con ripristino dopo una chiusura anomala,
  copia del PNG negli appunti, zoom adatta/1:1/200%/stampa reale e avviso automatico
  quando la dimensione fisica produce moduli troppo piccoli.
- **Palette dal logo**: QRcody estrae i colori dominanti dall'immagine caricata e li
  applica a moduli, occhi e gradiente con un clic.
- **Stili rapidi e temi**: nove combinazioni pronte (Classico, Minimal, Morbido,
  Oceano, Viola, Oro, Menta, Neon, Anelli), il pulsante *Sorprendimi* che genera uno stile
  casuale leggibile, i preset salvati dall'utente e i temi esportabili/importabili
  in file `.qrcodytheme`.
- **Qualità verificata**: punteggio di leggibilità 0–100, controllo del contrasto
  WCAG, *auto-verifica* e analisi dei margini — il binario ri-decoda il QR appena
  generato con i profili fotocamera e ti avvisa se non è leggibile. Le configurazioni
  rischiose (per esempio moduli troppo piccoli o troppo distorti) vengono segnalate
  e possono essere bloccate prima dell'export.
- **Export**: SVG vettoriale, PNG fino a 4096 px, JPEG e TIFF, PDF con 1/2/4/6/9/12/16/24
  QR per pagina (A4, A3, A5, Letter, Legal), didascalie e segni di taglio. Puoi
  indicare la larghezza in millimetri e i DPI: il PNG viene calcolato di conseguenza.
- **Batch**: CSV → ZIP (PNG, SVG o JPEG) oppure PDF multipagina, worker paralleli,
  barra di progresso, validazione preventiva, verifica fotocamera opzionale che scarta
  le righe illeggibili, ripresa di un batch interrotto, variabili `{{colonna}}` nel
  contenuto e nel nome file, `report.csv` con l'esito.
- **CLI**: `qrcody-cli` per generare un singolo QR o un batch da terminale, con gli
  stessi stili dell'app.
- **Modelli pronti e tavolozza comandi**: otto modelli (biglietto da visita, Wi-Fi
  ospiti, menu, invito, pagamento, social, WhatsApp, volantino) applicano contenuto e
  stile in un clic; con ⌘K cerchi ed esegui qualsiasi comando senza mouse.
- **Progetti**: file `.qrcody` versionati, preset di stile, cronologia dei recenti,
  trascinamento di progetti, immagini e CSV direttamente nella finestra.
- **Interfaccia italiana e inglese** con selettore lingua integrato, tema chiaro/scuro,
  annulla/ripeti (⌘Z / ⇧⌘Z) e scorciatoie ⌘S / ⌘E / ⌘N / ⌘K.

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

In sviluppo, con hot reload:

```bash
make dev
```

## CLI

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
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.zip -pattern 'qr-{{nome}}' -verify
./build/bin/qrcody-cli batch -csv examples/batch.csv -o qr.pdf -format pdf
```

`qrcody-cli -h` elenca tutte le opzioni di stile, Motore creativo, PDF e batch. Con
`-verify` il comando esegue la stessa verifica fotocamera dell'app e blocca l'export
se il codice non è leggibile; nel batch scarta le righe che non superano i profili.
`-verify-level` sceglie la severità (relaxed, normal, strict); `-pdf-vector`
attiva il PDF vettoriale quando lo stile lo consente; `-template` parte da un
modello di settore (contenuto e stile); `-calibrate` analizza foto
reali e `-calibrate-report` ne salva il report. `-mask` accetta un PNG in scala di
grigi e attiva il Motore creativo;
`-creative-safe` attiva la protezione leggibilità; i flag storici `-pixel`,
`-pixel-seed`, `-pixel-safe`, `-pixel-contrast` e `-pixel-brightness` restano
accettati come alias deprecati. `-margins` stampa larghezza minima,
qualità JPEG minima, pixel per modulo e dimensione di stampa consigliata; `-report`
scrive un report diagnostico JSON completo (o lo stampa su stdout con `-`);
`-engine-stats` stampa core, tile, tempo totale, tempi dei singoli stage,
allocazioni, cache e warning del motore. Gli stessi dati sono disponibili
nell'app con il pulsante **Motore grafico: tempi degli stage** nella scheda
Qualità. Usa `--lang it|en` o `QRCODY_LANG` per scegliere la lingua della CLI; i
messaggi sono in inglese per impostazione predefinita.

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
brand kit, pacchetti, calibrazione su foto, confronto varianti, batch e persistenza
dei progetti.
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
cmd/qrcody-cli          generatore da terminale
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

1. leggi [`CONTRIBUTING.md`](CONTRIBUTING.md);
2. esegui `gofmt -w .`, `go vet ./...` e `go test ./...`;
3. mantieni il rendering deterministico e la parità tra anteprima ed export;
4. aggiungi o aggiorna i test quando tocchi il motore, gli stili o i formati.

Per segnalare un problema usa i template in `.github/ISSUE_TEMPLATE/`. Per questioni
di sicurezza leggi [`SECURITY.md`](SECURITY.md). Le persone che hanno contribuito
sono elencate in [`CONTRIBUTORS.md`](CONTRIBUTORS.md).

## Roadmap

Le funzioni principali sono complete. La roadmap, le scelte di architettura e le
voci esplicitamente fuori scope (come l'accelerazione GPU Metal) sono descritte in
[`ROADMAP.md`](ROADMAP.md).

## Licenza

Il codice originale di QRcody è distribuito con licenza **GNU Affero General Public
License v3.0 (AGPL-3.0)**: vedi [`LICENSE.txt`](LICENSE.txt). Se modifichi QRcody
e lo rendi disponibile in rete, devi offrire il codice sorgente corrispondente
secondo la AGPL-3.0. Le dipendenze mantengono le proprie licenze; in particolare
`goqr` è distribuito con licenza LGPL-3.0. Prima di distribuire binari compilati,
verifica di rispettare le condizioni di tutte le dipendenze elencate in
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) e nel file [`NOTICE`](NOTICE).

## Ringraziamenti

QRcody usa [Wails](https://wails.io/), [gozxing](https://github.com/makiuchi-d/gozxing),
[goqr](https://github.com/liyue201/goqr), [go-pdf/fpdf](https://github.com/go-pdf/fpdf),
[golang.org/x/image](https://pkg.go.dev/golang.org/x/image) e
[rsc.io/qr](https://pkg.go.dev/rsc.io/qr). Grazie agli autori e ai maintainer di
questi progetti.
