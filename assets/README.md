# Assets

| File | Uso |
| --- | --- |
| `logo.svg` | logo vettoriale, generato da `tools/icon`, ideale per documentazione e web |
| `logo.png` | logo 1024×1024, copia dell'icona applicativa, per README, social preview e presentazioni |
| `banner.svg` | banner vettoriale del progetto; usa `logo.svg` |
| `banner.png` | banner 1280×640 usato in cima al README |
| `appicon.png` | icona applicativa 1024×1024 |

`logo.svg`, `logo.png`, `appicon.png` e `build/appicon.png` condividono la stessa
geometria: l'icona è definita una sola volta in `tools/icon` e rigenerata con:

```bash
go run ./tools/icon
rsvg-convert -w 1280 -h 640 assets/banner.svg -o assets/banner.png
```

Il primo comando aggiorna anche `build/appicon.png`, `assets/appicon.png`,
`assets/logo.png` e `assets/logo.svg`.
