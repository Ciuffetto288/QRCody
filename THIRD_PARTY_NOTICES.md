# Third-party notices

QRcody è distribuito con GNU Affero General Public License v3.0 (AGPL-3.0):
vedi [`LICENSE.txt`](LICENSE.txt) e [`NOTICE`](NOTICE).

QRcody usa moduli open source. Ogni modulo conserva la propria licenza e i propri
copyright; questo file è un riepilogo, non sostituisce il testo completo della
licenza distribuito con ciascun modulo.

| Modulo | Uso | Licenza |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | finestra desktop nativa e bridge Go/JS | MIT |
| [go-pdf/fpdf](https://github.com/go-pdf/fpdf) | generazione PDF | MIT |
| [gozxing](https://github.com/makiuchi-d/gozxing) | decodifica QR nella verifica fotocamera | MIT |
| [goqr](https://github.com/liyue201/goqr) | secondo decoder indipendente | LGPL-3.0 |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) | font, immagini e supporto grafico | BSD-3-Clause |
| [rsc.io/qr](https://pkg.go.dev/rsc.io/qr) | codifica QR | BSD-3-Clause |

Le dipendenze indirette sono elencate in [`go.mod`](go.mod) e [`go.sum`](go.sum).
Prima di distribuire binari compilati, verifica di rispettare tutte le condizioni,
in particolare quelle della LGPL-3.0 di `goqr`.
