package batch

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

func TestRun(t *testing.T) {
	csvData := "content,filename,ecc,fg,size\n" +
		"https://example.com,primo,M,#112233,256\n" +
		"WIFI:T:WPA;S:Casa;P:segreta;;,wifi,H,,256\n" +
		"https://secondo.it,,L,,256\n"

	var buf bytes.Buffer
	var lastDone, lastTotal int
	report, err := Run(strings.NewReader(csvData), &buf, Options{
		Format: "both",
		Size:   256,
		Style:  qr.DefaultStyle(),
	}, func(done, total int) { lastDone, lastTotal = done, total })
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 3 || report.Succeeded != 3 || report.Failed != 0 {
		t.Fatalf("report inatteso: %+v", report)
	}
	if lastDone != 3 || lastTotal != 3 {
		t.Fatalf("progresso inatteso: %d/%d", lastDone, lastTotal)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	for _, want := range []string{"primo.png", "primo.svg", "wifi.png", "qr-003.svg", "report.csv"} {
		if !names[want] {
			t.Fatalf("manca %s nello ZIP: %v", want, names)
		}
	}

	// Il QR generato deve essere decodificabile.
	for _, f := range zr.File {
		if f.Name != "primo.png" {
			continue
		}
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		if _, err := qr.Verify(data, "https://example.com"); err != nil {
			t.Fatalf("QR del batch non leggibile: %v", err)
		}
	}
}

func TestRunInvalidRow(t *testing.T) {
	csvData := "content,filename\n,vuoto\nhttps://ok.it,buono\n"
	var buf bytes.Buffer
	report, err := Run(strings.NewReader(csvData), &buf, Options{Format: "svg", Style: qr.DefaultStyle()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 1 || report.Succeeded != 1 {
		t.Fatalf("le righe vuote vanno saltate: %+v", report)
	}
}

func TestRunDuplicateNames(t *testing.T) {
	csvData := "content,filename\na,stesso\nb,stesso\n"
	var buf bytes.Buffer
	report, err := Run(strings.NewReader(csvData), &buf, Options{Format: "svg", Style: qr.DefaultStyle()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Succeeded != 2 {
		t.Fatalf("attesi 2 successi: %+v", report)
	}
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["stesso.svg"] || !names["stesso-2.svg"] {
		t.Fatalf("nomi duplicati non risolti: %v", names)
	}
}

func TestRunVerifySkipsUnreadable(t *testing.T) {
	csvData := "content,filename\nhttps://example.com/verifica,buono\n"
	st := qr.DefaultStyle()
	st.FG = "#F2F2F2"
	st.BG = "#FFFFFF"

	var buf bytes.Buffer
	report, err := Run(strings.NewReader(csvData), &buf, Options{
		Format: "png",
		Size:   256,
		Style:  st,
		Verify: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Failed != 1 || report.Succeeded != 0 {
		t.Fatalf("la riga illeggibile deve essere scartata: %+v", report)
	}
	if len(report.Rows) != 1 || !strings.Contains(report.Rows[0].Error, "verifica fotocamera") {
		t.Fatalf("errore di verifica mancante: %+v", report.Rows)
	}
	if !strings.Contains(buf.String(), "report.csv") {
		t.Fatal("lo ZIP deve contenere report.csv anche quando tutte le righe falliscono")
	}
}
