package qr

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"strings"
	"testing"
)

func TestEncodeLevels(t *testing.T) {
	for _, lvl := range []string{"L", "M", "Q", "H"} {
		m, err := Encode("https://example.com/hello", lvl)
		if err != nil {
			t.Fatalf("%s: %v", lvl, err)
		}
		if m.Size < 21 || m.Size > 177 {
			t.Fatalf("%s: dimensione inattesa %d", lvl, m.Size)
		}
		if m.Level != lvl {
			t.Fatalf("%s: livello %s", lvl, m.Level)
		}
		if m.Mask < 0 || m.Mask > 7 {
			t.Fatalf("maschera non valida: %d", m.Mask)
		}
	}
}

func TestEncodeTooLong(t *testing.T) {
	if _, err := Encode(strings.Repeat("x", 5000), "H"); err == nil {
		t.Fatal("atteso errore per contenuto troppo lungo")
	}
}

func TestRenderRoundTrip(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/prova?x=1&y=due"
	shapes := []string{"square", "rounded", "dot", "classy", "diamond", "star", "plus", "triangle", "hexagon", "squircle", "cross", "leaf", "shield", "cut", "extra", "octagon", "notch", "burst"}
	for _, shape := range shapes {
		st := DefaultStyle()
		st.ModuleShape = shape
		st.ModuleGap = 0.06
		_, data, err := RenderPNG(payload, st, 512)
		if err != nil {
			t.Fatalf("%s: %v", shape, err)
		}
		got, err := Verify(data, payload)
		if err != nil {
			t.Fatalf("%s: decodifica fallita: %v", shape, err)
		}
		if got != payload {
			t.Fatalf("%s: contenuto %q", shape, got)
		}
	}
}

func TestRenderWithLogoAndFrame(t *testing.T) {
	st := DefaultStyle()
	st.ECC = "H"
	st.Logo.Enabled = true
	st.Logo.Data = "data:image/png;base64," + testLogoBase64
	st.Logo.UseBackground = true
	st.Frame.Enabled = true
	st.Frame.Text = "SCANSIONAMI"
	st.Gradient.Enabled = true
	st.Gradient.Stops = []GradientStop{{0, "#0F172A"}, {1, "#2563EB"}}
	st.UseEyeColors = true
	st.EyeOuter = "#0F172A"
	st.EyeInner = "#2563EB"

	_, data, err := RenderPNG("https://qrcody.ciuffetto.dev", st, 600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(data, "https://qrcody.ciuffetto.dev"); err != nil {
		t.Fatalf("con logo e cornice: %v", err)
	}
}

func TestSVGWellFormed(t *testing.T) {
	st := DefaultStyle()
	st.Gradient.Enabled = true
	st.Frame.Enabled = true
	st.Frame.Text = `Titolo <speciale> & "virgolette"`
	st.Logo.Enabled = true
	st.Logo.Data = "data:image/png;base64," + testLogoBase64
	res, err := RenderSVG("https://example.com/?a=1&b=2", st, 400)
	if err != nil {
		t.Fatal(err)
	}
	dec := xml.NewDecoder(strings.NewReader(res.SVG))
	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("SVG non valido: %v", err)
		}
	}
	if !strings.Contains(res.SVG, "&amp;") {
		t.Fatal("atteso escaping XML nel testo della cornice")
	}
}

func TestAdvancedStyleRoundTrip(t *testing.T) {
	st := DefaultStyle()
	st.ModuleShape = "hexagon"
	st.ModuleGap = 0.04
	st.EyeFrame = "squircle"
	st.EyeBall = "squircle"
	st.Gradient.Enabled = true
	st.Gradient.Stops = []GradientStop{{0, "#0B1220"}, {0.55, "#1D4ED8"}, {1, "#7C3AED"}}
	st.BGradient.Enabled = true
	st.BGradient.Angle = 120
	st.BGradient.Stops = []GradientStop{{0, "#FFFFFF"}, {1, "#E0E7FF"}}
	st.Logo.Enabled = true
	st.Logo.Data = "data:image/png;base64," + testLogoBase64
	st.Logo.Shape = "circle"
	st.Logo.Opacity = 0.9
	st.Logo.UseBackground = true
	st.Frame.Enabled = true
	st.Frame.Text = "scansionami"
	st.Frame.Uppercase = true
	st.Frame.LetterSpacing = 0.12
	st.Frame.FontScale = 1.1
	st.Frame.Radius = 0.4
	st.ECC = "H"

	_, data, err := RenderPNG("https://qrcody.ciuffetto.dev/avanzato", st, 800)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(data, "https://qrcody.ciuffetto.dev/avanzato"); err != nil {
		t.Fatalf("stile avanzato non leggibile: %v", err)
	}

	res, err := RenderSVG("https://qrcody.ciuffetto.dev/avanzato", st, 800)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"qrBGradient", "logoClip", "letter-spacing", "SCANSIONAMI"} {
		if !strings.Contains(res.SVG, want) {
			t.Fatalf("SVG senza %q", want)
		}
	}
}

func TestSocialPayloads(t *testing.T) {
	cases := []struct {
		network, handle, want string
	}{
		{"instagram", "@qrcody", "https://instagram.com/qrcody"},
		{"tiktok", "qrcody", "https://tiktok.com/@qrcody"},
		{"whatsapp", "+39 333 123 4567", "https://wa.me/393331234567"},
		{"github", "https://github.com/qrcody", "https://github.com/qrcody"},
		{"x", "qrcody", "https://x.com/qrcody"},
	}
	for _, c := range cases {
		got, err := Content{Type: "social", Social: Social{Network: c.network, Handle: c.handle}}.Payload()
		if err != nil {
			t.Fatalf("%s: %v", c.network, err)
		}
		if got != c.want {
			t.Fatalf("%s: atteso %q, ottenuto %q", c.network, c.want, got)
		}
	}
	if _, err := (Content{Type: "social", Social: Social{Network: "instagram"}}).Payload(); err == nil {
		t.Fatal("atteso errore per account vuoto")
	}
}

func TestCryptoPayloads(t *testing.T) {
	cases := []struct {
		name string
		c    Crypto
		want string
	}{
		{"bitcoin", Crypto{Coin: "bitcoin", Address: "bc1abc", Amount: "0.001", Label: "Caffè"}, "bitcoin:bc1abc?amount=0.001&label=Caff%C3%A8"},
		{"ethereum", Crypto{Coin: "ethereum", Address: "0x123"}, "ethereum:0x123"},
		{"monero", Crypto{Coin: "monero", Address: "4abc", Amount: "1.5"}, "monero:4abc?tx_amount=1.5"},
	}
	for _, tc := range cases {
		got, err := tc.c.payload()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: atteso %q, ottenuto %q", tc.name, tc.want, got)
		}
	}
	if _, err := (Crypto{Coin: "bitcoin"}).payload(); err == nil {
		t.Fatal("atteso errore per indirizzo vuoto")
	}
}

func TestRotatedModulesRoundTrip(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/rotazione"
	for _, shape := range []string{"plus", "hexagon", "diamond"} {
		for _, rot := range []int{15, 45, 90, 180} {
			st := DefaultStyle()
			st.ModuleShape = shape
			st.ModuleRotation = rot
			st.ECC = "H"
			_, data, err := RenderPNG(payload, st, 640)
			if err != nil {
				t.Fatalf("%s/%d: %v", shape, rot, err)
			}
			if _, err := Verify(data, payload); err != nil {
				t.Fatalf("%s/%d non leggibile: %v", shape, rot, err)
			}
		}
	}
}

func TestPatternLogoRingFrameTop(t *testing.T) {
	st := DefaultStyle()
	st.Pattern = Pattern{Type: "dots", Color: "#CBD5E1", Opacity: 0.25, Scale: 1}
	st.Logo.Enabled = true
	st.Logo.Data = "data:image/png;base64," + testLogoBase64
	st.Logo.Shape = "circle"
	st.Logo.UseBackground = true
	st.Logo.RingWidth = 0.08
	st.Logo.RingColor = "#2563EB"
	st.Frame.Enabled = true
	st.Frame.Text = "scansionami"
	st.Frame.Position = "top"
	st.Frame.Background = "#F1F5FF"
	st.EyeRotation = 90
	st.CanvasRadius = 0.18
	st.ECC = "H"

	_, data, err := RenderPNG("https://qrcody.ciuffetto.dev/pattern", st, 800)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(data, "https://qrcody.ciuffetto.dev/pattern"); err != nil {
		t.Fatalf("pattern + anello + cornice alta non leggibile: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatalf("angolo della scheda non trasparente: alpha=%d", a)
	}
	if _, _, _, a := img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2).RGBA(); a == 0 {
		t.Fatal("centro della scheda trasparente")
	}

	res, err := RenderSVG("https://qrcody.ciuffetto.dev/pattern", st, 800)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"qrPattern", "stroke-width", `transform="translate(0`, `rotate(90`, "canvasClip"} {
		if !strings.Contains(res.SVG, want) {
			t.Fatalf("SVG senza %q", want)
		}
	}
}

func TestPDF(t *testing.T) {
	st := DefaultStyle()
	data, err := RenderPDF("https://example.com", st, DefaultPDFOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatal("output non è un PDF")
	}
	if len(data) < 1000 {
		t.Fatalf("PDF troppo piccolo: %d byte", len(data))
	}
}

func TestSampleStyleRoundTrip(t *testing.T) {
	st := DefaultStyle()
	st.ModuleShape = "dot"
	st.EyeFrame = "rounded"
	st.EyeBall = "rounded"
	st.ModuleGap = 0.1
	st.Gradient.Enabled = true
	st.Gradient.Angle = 55
	st.Gradient.Stops = []GradientStop{{0, "#0F172A"}, {1, "#2563EB"}}
	st.Frame.Enabled = true
	st.Frame.Text = "SCANSIONAMI"
	st.Frame.Background = "#F1F5FF"
	st.ECC = "H"

	_, data, err := RenderPNG("https://qrcody.ciuffetto.dev", st, 900)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(data, "https://qrcody.ciuffetto.dev"); err != nil {
		t.Fatalf("lo stile di esempio non è leggibile: %v", err)
	}
}

func TestContrast(t *testing.T) {
	if r := ContrastRatio("#000000", "#FFFFFF"); r < 20 {
		t.Fatalf("contrasto bianco/nero inatteso: %.1f", r)
	}
	if r := ContrastRatio("#FFFFFF", "#FFFFFE"); r > 1.2 {
		t.Fatalf("contrasto quasi identico inatteso: %.1f", r)
	}
}

func TestInvertedWarning(t *testing.T) {
	st := DefaultStyle()
	st.FG = "#FFFFFF"
	st.BG = "#000000"
	m, err := Encode("https://example.com", "M")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range st.CheckQuality(m) {
		if w.Code == "inverted" {
			found = true
		}
	}
	if !found {
		t.Fatal("atteso avviso per colori invertiti")
	}
}

func TestPayloads(t *testing.T) {
	cases := []struct {
		name    string
		content Content
		want    string
	}{
		{"url", Content{Type: "url", URL: "example.com"}, "https://example.com"},
		{"url-scheme", Content{Type: "url", URL: "http://a.it/x"}, "http://a.it/x"},
		{"wifi", Content{Type: "wifi", Wifi: Wifi{SSID: "Casa;1", Password: "p:a", Security: "WPA"}}, `WIFI:T:WPA;S:Casa\;1;P:p\:a;;`},
		{"tel", Content{Type: "tel", Tel: "+39 (333) 123-4567"}, "tel:+393331234567"},
		{"sms", Content{Type: "sms", SMS: SMS{Number: "333", Message: "ciao"}}, "SMSTO:333:ciao"},
		{"geo", Content{Type: "geo", Geo: Geo{Latitude: 45.4642, Longitude: 9.19}}, "geo:45.464200,9.190000"},
	}
	for _, tc := range cases {
		got, err := tc.content.Payload()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestVCard(t *testing.T) {
	v := VCard{FirstName: "Mario", LastName: "Rossi", Org: "QRcody; Srl", Email: "m@rossi.it"}
	got, err := v.payload()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"BEGIN:VCARD", "VERSION:3.0", "N:Rossi;Mario;;;", "FN:Mario Rossi", `ORG:QRcody\; Srl`, "END:VCARD"} {
		if !strings.Contains(got, want) {
			t.Fatalf("manca %q in:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "\r\n") {
		t.Fatal("vCard deve usare CRLF")
	}
}

func TestEvent(t *testing.T) {
	e := Event{Title: "Riunione", Start: "2026-12-01T18:00", End: "2026-12-01T19:30"}
	got, err := e.payload()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"BEGIN:VEVENT", "DTSTART:20261201T180000", "DTEND:20261201T193000", "SUMMARY:Riunione"} {
		if !strings.Contains(got, want) {
			t.Fatalf("manca %q in:\n%s", want, got)
		}
	}
}

func TestStyleNormalize(t *testing.T) {
	st := Style{ModuleShape: "boh", ECC: "Z", QuietZone: 0, Logo: Logo{Enabled: true, Scale: 0.3}}
	st.Normalize()
	if st.ModuleShape != "square" || st.ECC != "H" || st.QuietZone != 4 {
		t.Fatalf("normalizzazione errata: %+v", st)
	}
	if st.Logo.Scale > 0.35 {
		t.Fatal("scala logo non limitata")
	}
}

// PNG 1x1 trasparente, sufficiente per testare il percorso del logo.
const testLogoBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func TestNewModuleAndEyeShapes(t *testing.T) {
	payload := "https://qrcody.ciuffetto.dev/forme"
	cases := []struct {
		name string
		st   Style
	}{
		{"squircle", func() Style { s := DefaultStyle(); s.ModuleShape = "squircle"; s.ModuleGap = 0.05; return s }()},
		{"cross", func() Style { s := DefaultStyle(); s.ModuleShape = "cross"; s.ModuleGap = 0.05; return s }()},
		{"connected", func() Style { s := DefaultStyle(); s.Connected = true; return s }()},
		{"jitter", func() Style { s := DefaultStyle(); s.ModuleJitter = 0.04; s.ModuleGap = 0.05; return s }()},
		{"occhi-stella", func() Style {
			s := DefaultStyle()
			s.EyeFrame = "squircle"
			s.EyeBall = "cut"
			s.EyeThickness = 1.1
			return s
		}()},
		{"occhi-taglio", func() Style { s := DefaultStyle(); s.EyeFrame = "cut"; s.EyeBall = "extra"; return s }()},
		{"scheda-cerchio", func() Style {
			s := DefaultStyle()
			s.CanvasShape = "circle"
			s.Border.Enabled = true
			s.Shadow.Enabled = true
			return s
		}()},
		{"scheda-biglietto", func() Style { s := DefaultStyle(); s.CanvasShape = "ticket"; s.Border.Enabled = true; return s }()},
	}
	for _, tc := range cases {
		_, data, err := RenderPNG(payload, tc.st, 512)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if _, err := Verify(data, payload); err != nil {
			t.Fatalf("%s: decodifica fallita: %v", tc.name, err)
		}
	}
}

func TestNewPayloads(t *testing.T) {
	wa, err := (WhatsApp{Number: "+39 333 123 4567", Message: "Ciao a tutti"}).payload()
	if err != nil {
		t.Fatal(err)
	}
	if wa != "https://wa.me/393331234567?text=Ciao+a+tutti" {
		t.Fatalf("whatsapp: %q", wa)
	}

	pay, err := (Payment{Name: "Mario Rossi", IBAN: "IT60 X054 2811 1010 0000 0123 456", Amount: "25,50", Reference: "Cena"}).payload()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(pay, "BCD\n002\n1\nSCT\n") || !strings.Contains(pay, "EUR25,50") {
		t.Fatalf("payment: %q", pay)
	}
	if _, err := (Payment{Name: "X", IBAN: "123"}).payload(); err == nil {
		t.Fatal("atteso errore per IBAN non valido")
	}

	geo, err := (Geo{Latitude: 45.4642, Longitude: 9.19, Query: "Duomo di Milano"}).payload()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(geo, "?q=Duomo+di+Milano") {
		t.Fatalf("geo: %q", geo)
	}

	ev, err := (Event{Title: "Festa", Start: "2026-07-01", End: "2026-07-03", AllDay: true, URL: "https://esempio.it"}).payload()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ev, "DTSTART;VALUE=DATE:20260701") || !strings.Contains(ev, "DTEND;VALUE=DATE:20260703") {
		t.Fatalf("evento tutto il giorno: %q", ev)
	}
	if !strings.Contains(ev, "URL:https://esempio.it") {
		t.Fatalf("url evento mancante: %q", ev)
	}
}

func TestExtractPalette(t *testing.T) {
	colors := ExtractPalette("data:image/png;base64,"+testLogoBase64, 4)
	if len(colors) == 0 {
		t.Fatal("nessun colore estratto")
	}
	if colors[0] == "" || !strings.HasPrefix(string(colors[0]), "#") {
		t.Fatalf("colore non valido: %q", colors[0])
	}
}

func TestEncodeRasterFormats(t *testing.T) {
	st := DefaultStyle()
	_, pngData, err := RenderPNG("https://qrcody.ciuffetto.dev/raster", st, 256)
	if err != nil {
		t.Fatal(err)
	}
	jpg, err := EncodeRaster(pngData, "jpg", st.BG)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(jpg, []byte{0xFF, 0xD8}) {
		t.Fatal("JPEG non valido")
	}
	tif, err := EncodeRaster(pngData, "tiff", st.BG)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(tif, []byte{'I', 'I'}) && !bytes.HasPrefix(tif, []byte{'M', 'M'}) {
		t.Fatal("TIFF non valido")
	}
}

func TestPDFItemsAndOptions(t *testing.T) {
	st := DefaultStyle()
	items := []PDFItem{
		{Payload: "https://qrcody.ciuffetto.dev/uno", Style: st, Label: "uno"},
		{Payload: "https://qrcody.ciuffetto.dev/due", Style: st, Label: "due"},
	}
	for _, perPage := range []int{1, 4, 9, 24} {
		opt := DefaultPDFOptions()
		opt.PerPage = perPage
		data, err := RenderPDFItems(items, opt, false)
		if err != nil {
			t.Fatalf("perPage %d: %v", perPage, err)
		}
		if !bytes.HasPrefix(data, []byte("%PDF")) {
			t.Fatalf("perPage %d: PDF non valido", perPage)
		}
	}
}

func TestScore(t *testing.T) {
	good := DefaultStyle()
	if s := good.Score(nil); s < 80 {
		t.Fatalf("punteggio troppo basso per lo stile predefinito: %d", s)
	}
	bad := DefaultStyle()
	bad.FG = "#EEEEEE"
	bad.BG = "#FFFFFF"
	if s := bad.Score(nil); s >= good.Score(nil) {
		t.Fatalf("il contrasto scarso non riduce il punteggio: %d", s)
	}
}
