package project

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const packageVersion = 1

// Package è un archivio portabile con progetti, preset e brand kit.
// Gli asset (logo, texture, maschere) sono già incorporati negli stili come
// data URL, quindi il pacchetto resta autosufficiente e offline.
type Package struct {
	Version   int        `json:"version"`
	Name      string     `json:"name"`
	Created   time.Time  `json:"created"`
	Projects  []Project  `json:"projects"`
	Presets   []Preset   `json:"presets"`
	BrandKits []BrandKit `json:"brandKits"`
}

// ExportPackage scrive un archivio .qrcodypack.
func ExportPackage(dest string, pkg Package) error {
	if dest == "" {
		return errors.New("percorso di destinazione mancante")
	}
	pkg.Version = packageVersion
	if pkg.Created.IsZero() {
		pkg.Created = time.Now()
	}
	if pkg.Name == "" {
		pkg.Name = "Pacchetto QRcody"
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(dest), ".qrcodypack-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)

	zw := zip.NewWriter(f)
	writeJSON := func(name string, v any) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	manifest := struct {
		Version int       `json:"version"`
		Name    string    `json:"name"`
		Created time.Time `json:"created"`
		Counts  struct {
			Projects  int `json:"projects"`
			Presets   int `json:"presets"`
			BrandKits int `json:"brandKits"`
		} `json:"counts"`
	}{Version: packageVersion, Name: pkg.Name, Created: pkg.Created}
	manifest.Counts.Projects = len(pkg.Projects)
	manifest.Counts.Presets = len(pkg.Presets)
	manifest.Counts.BrandKits = len(pkg.BrandKits)
	if err := writeJSON("manifest.json", manifest); err != nil {
		zw.Close()
		f.Close()
		return err
	}
	for i, p := range pkg.Projects {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			name = fmt.Sprintf("progetto-%d", i+1)
		}
		safe := sanitizeName(name)
		if err := writeJSON(path.Join("projects", fmt.Sprintf("%02d-%s.json", i+1, safe)), p); err != nil {
			zw.Close()
			f.Close()
			return err
		}
	}
	if len(pkg.Presets) > 0 {
		if err := writeJSON("presets.json", pkg.Presets); err != nil {
			zw.Close()
			f.Close()
			return err
		}
	}
	if len(pkg.BrandKits) > 0 {
		if err := writeJSON("brandkits.json", pkg.BrandKits); err != nil {
			zw.Close()
			f.Close()
			return err
		}
	}
	if err := zw.Close(); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// ImportPackage legge un archivio .qrcodypack.
func ImportPackage(src string) (Package, error) {
	var pkg Package
	zr, err := zip.OpenReader(src)
	if err != nil {
		return pkg, fmt.Errorf("pacchetto non valido: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return pkg, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, 64<<20))
		rc.Close()
		if err != nil {
			return pkg, err
		}
		switch {
		case f.Name == "manifest.json":
			var manifest struct {
				Version int       `json:"version"`
				Name    string    `json:"name"`
				Created time.Time `json:"created"`
			}
			if err := json.Unmarshal(data, &manifest); err == nil {
				pkg.Version = manifest.Version
				pkg.Name = manifest.Name
				pkg.Created = manifest.Created
			}
		case strings.HasPrefix(f.Name, "projects/") && strings.HasSuffix(f.Name, ".json"):
			var p Project
			if err := json.Unmarshal(data, &p); err != nil {
				return pkg, fmt.Errorf("progetto non valido in %s: %w", f.Name, err)
			}
			p.Style.Normalize()
			pkg.Projects = append(pkg.Projects, p)
		case f.Name == "presets.json":
			if err := json.Unmarshal(data, &pkg.Presets); err != nil {
				return pkg, fmt.Errorf("preset non validi: %w", err)
			}
			for i := range pkg.Presets {
				pkg.Presets[i].Style.Normalize()
			}
		case f.Name == "brandkits.json":
			if err := json.Unmarshal(data, &pkg.BrandKits); err != nil {
				return pkg, fmt.Errorf("brand kit non validi: %w", err)
			}
		}
	}
	if pkg.Version > packageVersion {
		return pkg, errors.New("pacchetto creato con una versione più recente di QRcody")
	}
	return pkg, nil
}

// Merge importa il contenuto del pacchetto nello store, restituendo i conteggi.
func (s *Store) Merge(pkg Package) (projects, presets, kits int, err error) {
	for _, p := range pkg.Projects {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			name = "Senza titolo"
		}
		dest := filepath.Join(s.Dir, "imported", sanitizeName(name)+".qrcody")
		if e := Save(&p, dest); e != nil {
			err = e
			return
		}
		_ = s.AddRecent(p.Name, dest)
		projects++
	}
	for _, p := range pkg.Presets {
		if e := s.SavePreset(p.Name, p.Style); e != nil {
			err = e
			return
		}
		presets++
	}
	for _, k := range pkg.BrandKits {
		if e := s.SaveBrandKit(k); e != nil {
			err = e
			return
		}
		kits++
	}
	return
}

func sanitizeName(name string) string {
	repl := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-", "<", "-", ">", "-", "|", "-")
	out := strings.TrimSpace(repl.Replace(name))
	if out == "" {
		out = "senza-titolo"
	}
	return out
}
