package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

func TestBrandKitApply(t *testing.T) {
	kit := DefaultBrandKit()
	kit.Primary = "#112233"
	kit.Secondary = "#445566"
	kit.Accent = "#778899"
	kit.Background = "#FAFAFA"
	kit.ModuleShape = "dot"
	kit.EyeFrame = "circle"
	kit.EyeBall = "circle"
	st := qr.DefaultStyle()
	got := kit.Apply(st)
	if got.FG != "#112233" {
		t.Fatalf("fg = %s", got.FG)
	}
	if got.BG != "#FAFAFA" {
		t.Fatalf("bg = %s", got.BG)
	}
	if got.ModuleShape != "dot" || got.EyeFrame != "circle" {
		t.Fatalf("forme non applicate: %s/%s", got.ModuleShape, got.EyeFrame)
	}
	if !got.Gradient.Enabled || len(got.Gradient.Stops) < 2 {
		t.Fatalf("gradiente non creato: %+v", got.Gradient)
	}
	if !got.UseEyeColors || got.EyeInner != "#778899" {
		t.Fatalf("colori occhi non applicati: %+v", got)
	}
}

func TestBrandKitStore(t *testing.T) {
	store := &Store{Dir: t.TempDir()}
	kit := DefaultBrandKit()
	kit.Name = "Azienda"
	if err := store.SaveBrandKit(kit); err != nil {
		t.Fatal(err)
	}
	list, err := store.BrandKits()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "Azienda" {
		t.Fatalf("lista inattesa: %+v", list)
	}
	if err := store.DeleteBrandKit("Azienda"); err != nil {
		t.Fatal(err)
	}
	list, _ = store.BrandKits()
	if len(list) != 0 {
		t.Fatalf("il kit non è stato eliminato: %+v", list)
	}
}

func TestPackageRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := New()
	p.Name = "Progetto pacchetto"
	p.Style = qr.DefaultStyle()
	preset := Preset{Name: "Preset uno", Style: qr.DefaultStyle()}
	kit := DefaultBrandKit()
	kit.Name = "Marchio uno"

	pkg := Package{
		Name:      "Pacchetto test",
		Projects:  []Project{*p},
		Presets:   []Preset{preset},
		BrandKits: []BrandKit{kit},
	}
	path := filepath.Join(dir, "test.qrcodypack")
	if err := ExportPackage(path, pkg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	got, err := ImportPackage(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Projects) != 1 || got.Projects[0].Name != "Progetto pacchetto" {
		t.Fatalf("progetti inattesi: %+v", got.Projects)
	}
	if len(got.Presets) != 1 || got.Presets[0].Name != "Preset uno" {
		t.Fatalf("preset inattesi: %+v", got.Presets)
	}
	if len(got.BrandKits) != 1 || got.BrandKits[0].Name != "Marchio uno" {
		t.Fatalf("brand kit inattesi: %+v", got.BrandKits)
	}

	store := &Store{Dir: filepath.Join(dir, "store")}
	projs, presets, kits, err := store.Merge(got)
	if err != nil {
		t.Fatal(err)
	}
	if projs != 1 || presets != 1 || kits != 1 {
		t.Fatalf("merge: %d/%d/%d", projs, presets, kits)
	}
	if _, err := os.Stat(filepath.Join(store.Dir, "imported", "Progetto pacchetto.qrcody")); err != nil {
		t.Fatalf("progetto importato non trovato: %v", err)
	}
}

func TestImportCorruptPackage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.qrcodypack")
	if err := os.WriteFile(path, []byte("non è uno zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportPackage(path); err == nil {
		t.Fatal("atteso errore su pacchetto corrotto")
	}
}
