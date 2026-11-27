# Security Policy

## Modello di sicurezza

QRcody è progettato per funzionare **completamente offline**:

- non effettua richieste di rete;
- non include telemetria, analytics o account;
- non invia contenuti, immagini o progetti a server esterni;
- salva progetti, preset e impostazioni in file locali nella cartella di
  configurazione del sistema.

Il perimetro di sicurezza include soprattutto il parsing di contenuti, immagini
(logo, texture, maschere), progetti `.qrcody`, temi `.qrcodytheme`, pacchetti e file
CSV di batch.

## Versioni supportate

| Versione | Supporto |
| --- | --- |
| 1.x | Sì |
| < 1.0 | No |

## Segnalare una vulnerabilità

Non aprire una issue pubblica per una vulnerabilità. Usa la funzione **Report a
vulnerability** nelle impostazioni di sicurezza del repository (GitHub Security
Advisories), se disponibile. In alternativa contatta privatamente i maintainer.

Includi, se possibile:

- versione di QRcody e sistema operativo;
- file o payload che riproduce il problema;
- passi di riproduzione;
- impatto stimato;
- eventuale proof of concept.

## Cosa aspettarsi

- Conferma di ricezione appena possibile.
- Valutazione dell'impatto e della gravità.
- Aggiornamento quando è disponibile una correzione o una mitigazione.
- Credito nella release, se desiderato.

## Buone pratiche per chi usa QRcody

- Apri solo progetti, temi, pacchetti e CSV che conosci.
- Non caricare immagini enormi o non fidate: il motore applica limiti di sicurezza,
  ma è comunque meglio usare file ragionevoli.
- Verifica sempre il QR prima di stamparlo o distribuirlo.
