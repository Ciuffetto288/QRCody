package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ciuffetto288/QRCody/internal/batch"
	"github.com/Ciuffetto288/QRCody/internal/project"
	"github.com/Ciuffetto288/QRCody/internal/qr"
)

func testApp(t *testing.T) *App {
	t.Helper()
	a := NewApp()
	a.ctx = context.Background()
	a.store = &project.Store{Dir: t.TempDir()}
	return a
}

func sampleRequest() RenderRequest {
	return RenderRequest{
		Content: qr.Content{Type: "url", URL: "https://example.com/prova"},
		Style:   qr.DefaultStyle(),
		Size:    512,
	}
}

func TestAppRender(t *testing.T) {
	a := testApp(t)
	res := a.Render(sampleRequest())
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	if !strings.HasPrefix(res.SVG, "<svg") {
		t.Fatal("SVG mancante")
	}
	if res.Payload != "https://example.com/prova" {
		t.Fatalf("payload inatteso: %q", res.Payload)
	}
	if res.Version < 1 || res.ECC != "M" || res.Modules < 21 {
		t.Fatalf("metadati inattesi: %+v", res)
	}
	if res.Score < 50 || res.Score > 100 {
		t.Fatalf("punteggio inatteso: %d", res.Score)
	}
}

func TestAppRenderInvalid(t *testing.T) {
	a := testApp(t)
	req := sampleRequest()
	req.Content.URL = ""
	res := a.Render(req)
	if res.Error == "" {
		t.Fatal("atteso errore per URL vuoto")
	}
}

func TestAppExport(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	for _, format := range []string{"png", "svg", "pdf", "jpg", "tiff"} {
		path := filepath.Join(dir, "qr."+format)
		res := a.Export(ExportRequest{
			Content: sampleRequest().Content,
			Style:   qr.DefaultStyle(),
			Format:  format,
			Path:    path,
			Size:    512,
			PDF:     qr.DefaultPDFOptions(),
			Name:    "prova",
		})
		if res.Error != "" {
			t.Fatalf("%s: %s", format, res.Error)
		}
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatalf("%s non scritto: %v", format, err)
		}
	}
}

func TestAppRenderSocial(t *testing.T) {
	a := testApp(t)
	res := a.Render(RenderRequest{
		Content: qr.Content{Type: "social", Social: qr.Social{Network: "github", Handle: "qrcody"}},
		Style:   qr.DefaultStyle(),
		Size:    512,
	})
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	if res.Payload != "https://github.com/qrcody" {
		t.Fatalf("payload social inatteso: %q", res.Payload)
	}
}

func TestAppRenderCrypto(t *testing.T) {
	a := testApp(t)
	res := a.Render(RenderRequest{
		Content: qr.Content{Type: "crypto", Crypto: qr.Crypto{Coin: "bitcoin", Address: "bc1abc", Amount: "0.001"}},
		Style:   qr.DefaultStyle(),
		Size:    512,
	})
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	if res.Payload != "bitcoin:bc1abc?amount=0.001" {
		t.Fatalf("payload cripto inatteso: %q", res.Payload)
	}
}

func TestAppLoadLogo(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "logo.png")
	if err := os.WriteFile(path, []byte("finto-png"), 0o644); err != nil {
		t.Fatal(err)
	}
	data := a.LoadLogo(path)
	if !strings.HasPrefix(data, "data:image/png;base64,") {
		t.Fatalf("data URL inatteso: %q", data)
	}
	if a.LoadLogo(filepath.Join(t.TempDir(), "manca.png")) != "" {
		t.Fatal("atteso stringa vuota per file inesistente")
	}
	if a.LoadLogo(filepath.Join(t.TempDir(), "file.txt")) != "" {
		t.Fatal("atteso rifiuto per estensione non immagine")
	}
}

func TestAppSelfCheck(t *testing.T) {
	a := testApp(t)
	res := a.SelfCheck(sampleRequest())
	if !res.OK {
		t.Fatalf("verifica fallita: %s", res.Message)
	}
}

func TestAppProjectRoundTrip(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "progetto.qrcody")
	saved := a.SaveProject(ProjectRequest{
		Name:    "Demo",
		Content: qr.Content{Type: "wifi", Wifi: qr.Wifi{SSID: "Casa", Password: "segreta"}},
		Style:   qr.DefaultStyle(),
		Path:    path,
	})
	if saved.Error != "" || saved.Path != path {
		t.Fatalf("salvataggio: %+v", saved)
	}
	opened := a.OpenProject(path)
	if opened.Error != "" || opened.Project == nil {
		t.Fatalf("apertura: %+v", opened)
	}
	if opened.Project.Content.Wifi.SSID != "Casa" || opened.Project.Name != "Demo" {
		t.Fatalf("contenuto errato: %+v", opened.Project)
	}
	recents, _ := a.ListRecents()
	if len(recents) != 1 {
		t.Fatalf("cronologia: %+v", recents)
	}
}

func TestAppPresets(t *testing.T) {
	a := testApp(t)
	st := qr.DefaultStyle()
	st.ModuleShape = "dot"
	if err := a.SavePreset("Punti", st); err != nil {
		t.Fatal(err)
	}
	list, err := a.ListPresets()
	if err != nil || len(list) != 1 || list[0].Name != "Punti" {
		t.Fatalf("preset: %+v %v", list, err)
	}
	if err := a.DeletePreset("Punti"); err != nil {
		t.Fatal(err)
	}
}

func TestAppRenderNewTypes(t *testing.T) {
	a := testApp(t)
	cases := []qr.Content{
		{Type: "whatsapp", WhatsApp: qr.WhatsApp{Number: "+39 333 123 4567", Message: "Ciao"}},
		{Type: "payment", Payment: qr.Payment{Name: "Mario Rossi", IBAN: "IT60X0542811101000000123456", Amount: "10"}},
		{Type: "geo", Geo: qr.Geo{Latitude: 45.46, Longitude: 9.19, Query: "Duomo"}},
		{Type: "event", Event: qr.Event{Title: "Festa", Start: "2026-07-01", AllDay: true}},
	}
	for _, c := range cases {
		res := a.Render(RenderRequest{Content: c, Style: qr.DefaultStyle(), Size: 512})
		if res.Error != "" {
			t.Fatalf("%s: %s", c.Type, res.Error)
		}
	}
}

func TestAppExportMillimeters(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "mm.png")
	res := a.Export(ExportRequest{
		Content:     sampleRequest().Content,
		Style:       qr.DefaultStyle(),
		Format:      "png",
		Path:        path,
		Millimeters: 25,
		DPI:         300,
	})
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	// 25 mm a 300 DPI ≈ 295 px.
	if res.Bytes == 0 {
		t.Fatal("file vuoto")
	}
}

func TestAppValidateBatch(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "input.csv")
	long := strings.Repeat("x", 5000)
	if err := os.WriteFile(csvPath, []byte("content,filename\n"+long+",lungo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := a.ValidateBatch(BatchRequest{CSVPath: csvPath, Options: batch.Options{Format: "png", Style: qr.DefaultStyle()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) == 0 {
		t.Fatal("atteso un avviso per contenuto troppo lungo")
	}
}

func TestAppBatchPDFAndVariables(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "input.csv")
	if err := os.WriteFile(csvPath, []byte("content,nome\nhttps://a.it,uno\nhttps://b.it,due\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pdfPath := filepath.Join(dir, "out.pdf")
	st := a.StartBatch(BatchRequest{
		CSVPath: csvPath,
		OutPath: pdfPath,
		Options: batch.Options{Format: "pdf", Size: 256, Style: qr.DefaultStyle(), FilenamePattern: "qr-{{nome}}", PDF: qr.DefaultPDFOptions()},
	})
	if st.Error != "" {
		t.Fatal(st.Error)
	}
	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		st = a.BatchStatus()
		if !st.Running {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if st.Error != "" {
		t.Fatal(st.Error)
	}
	if st.Report == nil || st.Report.Succeeded != 2 {
		t.Fatalf("report: %+v", st.Report)
	}
	data, err := os.ReadFile(pdfPath)
	if err != nil || !strings.HasPrefix(string(data), "%PDF") {
		t.Fatalf("PDF non creato: %v", err)
	}
}

func TestAppPaletteFromLogo(t *testing.T) {
	a := testApp(t)
	if got := a.PaletteFromLogo("non-un-dato"); len(got) != 0 {
		t.Fatalf("atteso nessun colore: %v", got)
	}
}

func TestAppBatch(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "input.csv")
	if err := os.WriteFile(csvPath, []byte("content,filename\nhttps://a.it,uno\nhttps://b.it,due\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(dir, "out.zip")
	st := a.StartBatch(BatchRequest{
		CSVPath: csvPath,
		OutPath: zipPath,
		Options: batch.Options{Format: "svg", Size: 256, Style: qr.DefaultStyle()},
	})
	if st.Error != "" {
		t.Fatal(st.Error)
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		st = a.BatchStatus()
		if !st.Running {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if st.Error != "" {
		t.Fatal(st.Error)
	}
	if st.Report == nil || st.Report.Succeeded != 2 {
		t.Fatalf("report: %+v", st.Report)
	}
	if info, err := os.Stat(zipPath); err != nil || info.Size() == 0 {
		t.Fatal("zip non creato")
	}
}

func TestAppModuleGrid(t *testing.T) {
	a := testApp(t)
	grid := a.ModuleGrid(sampleRequest())
	if grid.Error != "" {
		t.Fatal(grid.Error)
	}
	if grid.Size < 21 || len(grid.Rows) != grid.Size {
		t.Fatalf("griglia incoerente: size=%d righe=%d", grid.Size, len(grid.Rows))
	}
	for i, row := range grid.Rows {
		if len(row) != grid.Size {
			t.Fatalf("riga %d lunga %d, attesa %d", i, len(row), grid.Size)
		}
	}
	if grid.Rows[0][0] != '1' || grid.Rows[0][grid.Size-1] != '1' {
		t.Fatal("i finder in alto devono essere moduli scuri")
	}
	if len(grid.Locked) != grid.Size {
		t.Fatalf("mappa dei moduli protetti mancante: %d righe", len(grid.Locked))
	}
	if grid.Locked[0][0] != '1' || grid.Locked[0][grid.Size-1] != '1' {
		t.Fatal("i finder devono essere segnalati come protetti")
	}
	if grid.Locked[10][10] != '0' {
		t.Fatal("un modulo dati non deve essere protetto")
	}
}

func TestAppExportBlocksUnreadable(t *testing.T) {
	a := testApp(t)
	st := qr.DefaultStyle()
	st.FG = "#FFFFFF"
	st.BG = "#FFFFFF"
	path := filepath.Join(t.TempDir(), "illeggibile.png")
	req := ExportRequest{
		Content: sampleRequest().Content,
		Style:   st,
		Format:  "png",
		Path:    path,
		Size:    512,
		Verify:  true,
	}
	res := a.Export(req)
	if !res.Blocked {
		t.Fatalf("export non bloccato per un QR illeggibile: %+v", res)
	}
	if res.Grade == "" || res.Summary == "" || len(res.Warnings) == 0 {
		t.Fatalf("report di blocco incompleto: %+v", res)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("il file non deve essere scritto quando l'export è bloccato: %v", err)
	}
	req.Force = true
	res = a.Export(req)
	if res.Error != "" || res.Bytes == 0 {
		t.Fatalf("l'export forzato deve riuscire: %+v", res)
	}
}

func TestAppExportVerifiesReadable(t *testing.T) {
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "verificato.png")
	res := a.Export(ExportRequest{
		Content: sampleRequest().Content,
		Style:   qr.DefaultStyle(),
		Format:  "png",
		Path:    path,
		Size:    512,
		Verify:  true,
	})
	if res.Error != "" || res.Bytes == 0 || res.Blocked {
		t.Fatalf("un QR pulito deve passare la verifica di export: %+v", res)
	}
}

func TestAppMargins(t *testing.T) {
	a := testApp(t)
	st := qr.DefaultStyle()
	st.ECC = "H"
	report, err := a.Margins(sampleRequest().Content, st)
	if err != nil {
		t.Fatalf("Margins: %v", err)
	}
	if !report.OK || report.MinWidth <= 0 || report.ComfortPrintMM <= 0 {
		t.Fatalf("margini non calcolati: %+v", report)
	}
}

func TestAppDiagnosticsAndSamples(t *testing.T) {
	a := testApp(t)
	req := sampleRequest()
	samples := a.CameraSamples(req)
	if samples.Error != "" {
		t.Fatalf("CameraSamples: %s", samples.Error)
	}
	if len(samples.Samples) == 0 {
		t.Fatal("nessun campione fotocamera")
	}
	for _, s := range samples.Samples {
		if s.DataURL == "" {
			t.Fatalf("campione senza immagine: %s", s.Profile)
		}
	}

	path := filepath.Join(t.TempDir(), "report.json")
	res := a.SaveDiagnostics(ExportRequest{Content: req.Content, Style: req.Style, Path: path, Size: 512, Millimeters: 40, DPI: 300})
	if res.Error != "" {
		t.Fatalf("SaveDiagnostics: %s", res.Error)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, key := range []string{`"camera"`, `"margins"`, `"print"`, `"summary"`} {
		if !strings.Contains(text, key) {
			t.Fatalf("report JSON senza %s", key)
		}
	}
}

func TestAppAutoFixCleanStyle(t *testing.T) {
	a := testApp(t)
	req := sampleRequest()
	req.Style.ECC = "H"
	res, err := a.AutoFix(req)
	if err != nil {
		t.Fatalf("AutoFix: %v", err)
	}
	if res == nil || !res.OK {
		t.Fatalf("lo stile pulito deve restare leggibile: %+v", res)
	}
}

func TestAppCompare(t *testing.T) {
	a := testApp(t)
	req := sampleRequest()
	alt := req.Style
	alt.ModuleShape = "dot"
	alt.FG = "#1E3A8A"
	res := a.Compare(CompareRequest{
		Content: req.Content,
		Items: []CompareItem{
			{Name: "Attuale", Style: req.Style},
			{Name: "Punti", Style: alt},
		},
		Size: 320,
	})
	if len(res.Results) != 2 {
		t.Fatalf("risultati: %d", len(res.Results))
	}
	for _, r := range res.Results {
		if r.Error != "" {
			t.Fatalf("errore variante %s: %s", r.Name, r.Error)
		}
		if !strings.HasPrefix(r.SVG, "<svg") {
			t.Fatalf("SVG mancante per %s", r.Name)
		}
		if r.Grade == "" {
			t.Fatalf("grado mancante per %s", r.Name)
		}
	}
}

func TestAppBrandKitAndIndustry(t *testing.T) {
	a := testApp(t)
	kit := project.DefaultBrandKit()
	kit.Name = "Test"
	kit.Primary = "#123456"
	if err := a.SaveBrandKit(kit); err != nil {
		t.Fatal(err)
	}
	list, err := a.ListBrandKits()
	if err != nil || len(list) != 1 {
		t.Fatalf("brand kit: %v %+v", err, list)
	}
	st, err := a.ApplyBrandKit("Test", qr.DefaultStyle())
	if err != nil {
		t.Fatal(err)
	}
	if st.FG != "#123456" {
		t.Fatalf("fg = %s", st.FG)
	}
	if err := a.DeleteBrandKit("Test"); err != nil {
		t.Fatal(err)
	}
	if list, _ := a.ListBrandKits(); len(list) != 0 {
		t.Fatalf("brand kit non eliminato: %+v", list)
	}
	industry := a.IndustryTemplates()
	if len(industry) < 10 {
		t.Fatalf("modelli di settore: %d", len(industry))
	}
}
