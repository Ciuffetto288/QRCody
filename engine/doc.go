// Package engine è il motore grafico di QRcody.
//
// Il package non conosce QR, payload o stili: fornisce solo le primitive con
// cui un renderer costruisce un'immagine.
//
//   - Canvas: buffer RGBA in virgola mobile, compositing "source over",
//     ridimensionamento Catmull-Rom e conversione a 8 bit.
//   - SDF: forme descritte da funzioni di distanza con segno; la copertura
//     dei bordi è calcolata analiticamente, quindi l'anti-aliasing non
//     dipende dal numero di campioni.
//   - Pipeline: una sequenza ordinata di Stage. Ogni stage disegna sul canvas
//     e viene misurato; il Renderer gestisce supersampling e downsample.
//   - ParallelFor: esecuzione multi-core deterministica di indici indipendenti,
//     usata dal renderer QR per i tile dei moduli.
//   - Colore: tonalità, contrasto, jitter deterministico, blend e conversione
//     HSL usati da texture ed effetti.
//
// Le regole del motore sono intenzionalmente poche:
//
//  1. Ogni stage riceve lo stesso Canvas e disegna in ordine.
//  2. Nessuno stage legge pixel già scritti se non con Blend/At espliciti.
//  3. Lo stesso input e lo stesso seed devono produrre lo stesso canvas.
//  4. Il canvas finale è l'unica fonte per anteprima ed export.
package engine
