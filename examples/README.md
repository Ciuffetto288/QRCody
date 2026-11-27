# Examples

File di esempio usati dalla documentazione, dai test e dalla CLI.

| File | Descrizione |
| --- | --- |
| `esempio.png` | QR pulito generato con lo stile predefinito |
| `creativo.png` | QR con Motore creativo, texture ed effetti |
| `maschera.png` | maschera in scala di grigi per il Motore creativo |
| `batch.csv` | esempio di CSV per la generazione in batch |

## CLI

```bash
# QR pulito
./build/bin/qrcody-cli -o qr.png "https://esempio.it"

# Motore creativo con maschera
./build/bin/qrcody-cli -creative -mask examples/maschera.png \
  -verify -o sicuro.png "https://esempio.it"

# Batch
./build/bin/qrcody-cli batch -csv examples/batch.csv -o batch.zip
```

Le immagini sono segnaposto: non contengono dati reali.
