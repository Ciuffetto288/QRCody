package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	p := New()
	p.Name = "Prova"
	p.Content = qr.Content{Type: "wifi", Wifi: qr.Wifi{SSID: "Casa", Password: "x"}}
	p.Style.ModuleShape = "dot"

	path := filepath.Join(dir, "test.qrcody")
	if err := Save(p, path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Prova" || got.Content.Wifi.SSID != "Casa" || got.Style.ModuleShape != "dot" {
		t.Fatalf("round-trip errato: %+v", got)
	}
}

func TestStorePresets(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	st := qr.DefaultStyle()
	st.FG = "#FF0000"
	if err := s.SavePreset("Rosso", st); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePreset("Rosso", st); err != nil {
		t.Fatal(err)
	}
	list, err := s.Presets()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("preset duplicato: %d", len(list))
	}
	if err := s.DeletePreset("Rosso"); err != nil {
		t.Fatal(err)
	}
	list, _ = s.Presets()
	if len(list) != 0 {
		t.Fatal("preset non eliminato")
	}
}

func TestStoreRecents(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	for _, n := range []string{"a", "b", "c"} {
		if err := s.AddRecent(n, "/tmp/"+n+".qrcody"); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.Recents()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].Name != "c" {
		t.Fatalf("cronologia errata: %+v", list)
	}
	if err := s.AddRecent("c", "/tmp/c.qrcody"); err != nil {
		t.Fatal(err)
	}
	list, _ = s.Recents()
	if len(list) != 3 {
		t.Fatalf("duplicato in cronologia: %d", len(list))
	}
}

func TestLoadCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.qrcody")
	os.WriteFile(path, []byte("{non json"), 0o644)
	if _, err := Load(path); err == nil {
		t.Fatal("atteso errore su file corrotto")
	}
}
