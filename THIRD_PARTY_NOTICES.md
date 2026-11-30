# Third-party notices

QRcody
Copyright (C) 2026 Ciuffetto288 and QRcody contributors

QRcody is free software: you can redistribute it and/or modify it under the
terms of the GNU Affero General Public License as published by the Free
Software Foundation, either version 3 of the License, or (at your option) any
later version.

QRcody is distributed in the hope that it will be useful, but WITHOUT ANY
WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A
PARTICULAR PURPOSE. See the GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License along
with QRcody. If not, see <https://www.gnu.org/licenses/>.

Source code: https://github.com/Ciuffetto288/QrCody
License text: [`LICENSE.txt`](LICENSE.txt)

QRcody uses open-source modules. Each module keeps its own license and copyright;
this file is a summary and does not replace the full license text distributed with
each module.

| Module | Use | License |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | native desktop window and Go/JS bridge | MIT |
| [go-pdf/fpdf](https://github.com/go-pdf/fpdf) | PDF generation | MIT |
| [gozxing](https://github.com/makiuchi-d/gozxing) | QR decoding in the camera check | MIT |
| [goqr](https://github.com/liyue201/goqr) | second independent decoder | LGPL-3.0 |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) | fonts, images and graphics support | BSD-3-Clause |
| [rsc.io/qr](https://pkg.go.dev/rsc.io/qr) | QR encoding | BSD-3-Clause |

Indirect dependencies are listed in [`go.mod`](go.mod) and [`go.sum`](go.sum).
Before distributing compiled binaries, make sure you comply with all conditions, in
particular the LGPL-3.0 terms of `goqr`.
