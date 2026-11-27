# Assets

| File | Uso |
| --- | --- |
| `logo.svg` | logo vettoriale, ideale per documentazione e web |
| `logo.png` | logo 1024×1024, per README, social preview e presentazioni |
| `banner.svg` | banner vettoriale del progetto |
| `banner.png` | banner 1280×640 usato in cima al README |
| `appicon.png` | icona applicativa 1024×1024 |

I file SVG sono la fonte; i PNG sono rendering pronti all'uso. Per rigenerarli:

```bash
rsvg-convert -w 1024 -h 1024 assets/logo.svg -o assets/logo.png
rsvg-convert -w 1280 -h 640 assets/banner.svg -o assets/banner.png
```

L'icona applicativa definitiva è generata da `tools/icon` e copiata in
`build/appicon.png`.
