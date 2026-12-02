// Package project gestisce salvataggio, preset e cronologia su file.
package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

const fileVersion = 1

// Project è un documento .qrcody.
type Project struct {
	Version int        `json:"version"`
	Name    string     `json:"name"`
	Content qr.Content `json:"content"`
	Style   qr.Style   `json:"style"`
	Created time.Time  `json:"created"`
	Updated time.Time  `json:"updated"`
}

// New crea un progetto vuoto con stile predefinito.
func New() *Project {
	now := time.Now()
	return &Project{
		Version: fileVersion,
		Name:    "Senza titolo",
		Content: qr.Content{Type: "url", URL: "https://"},
		Style:   qr.DefaultStyle(),
		Created: now,
		Updated: now,
	}
}

// Load legge un progetto da disco.
func Load(path string) (*Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("file di progetto non valido: %w", err)
	}
	if p.Version > fileVersion {
		return nil, errors.New("progetto creato con una versione più recente di QRcody")
	}
	p.Style.Normalize()
	return &p, nil
}

// Save scrive il progetto in modo atomico.
func Save(p *Project, path string) error {
	if path == "" {
		return errors.New("percorso di salvataggio mancante")
	}
	p.Version = fileVersion
	p.Updated = time.Now()
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

// Preset è uno stile salvato con un nome.
type Preset struct {
	Name  string   `json:"name"`
	Style qr.Style `json:"style"`
}

// Recent è una voce della cronologia.
type Recent struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Updated time.Time `json:"updated"`
}

// Settings raccoglie le preferenze dell'interfaccia.
type Settings struct {
	Theme string `json:"theme"`
}

// Store gestisce i file di configurazione dell'utente.
type Store struct {
	Dir string
}

// NewStore apre (o crea) la cartella dati di QRcody.
func NewStore() (*Store, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "QRcody")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

func (s *Store) path(name string) string { return filepath.Join(s.Dir, name) }

// Presets restituisce i preset ordinati per nome.
func (s *Store) Presets() ([]Preset, error) {
	var out []Preset
	if err := readJSON(s.path("presets.json"), &out); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// SavePreset crea o sostituisce un preset.
func (s *Store) SavePreset(name string, style qr.Style) error {
	if name == "" {
		return errors.New("il nome del preset è obbligatorio")
	}
	list, err := s.Presets()
	if err != nil {
		return err
	}
	style.Normalize()
	found := false
	for i := range list {
		if list[i].Name == name {
			list[i].Style = style
			found = true
		}
	}
	if !found {
		list = append(list, Preset{Name: name, Style: style})
	}
	return s.writeJSON("presets.json", list)
}

// DeletePreset rimuove un preset.
func (s *Store) DeletePreset(name string) error {
	list, err := s.Presets()
	if err != nil {
		return err
	}
	out := list[:0]
	for _, p := range list {
		if p.Name != name {
			out = append(out, p)
		}
	}
	return s.writeJSON("presets.json", out)
}

// Recents restituisce la cronologia, dalla più recente.
func (s *Store) Recents() ([]Recent, error) {
	var out []Recent
	if err := readJSON(s.path("recents.json"), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddRecent inserisce o aggiorna una voce e limita la lista a 20 elementi.
func (s *Store) AddRecent(name, path string) error {
	list, err := s.Recents()
	if err != nil {
		return err
	}
	out := []Recent{{Name: name, Path: path, Updated: time.Now()}}
	for _, r := range list {
		if r.Path != path && len(out) < 20 {
			out = append(out, r)
		}
	}
	return s.writeJSON("recents.json", out)
}

// Settings legge le preferenze, con default sensati.
func (s *Store) Settings() (Settings, error) {
	st := Settings{Theme: "auto"}
	if err := readJSON(s.path("settings.json"), &st); err != nil {
		return st, err
	}
	return st, nil
}

// SaveSettings scrive le preferenze.
func (s *Store) SaveSettings(st Settings) error {
	return s.writeJSON("settings.json", st)
}

func (s *Store) writeJSON(name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(s.path(name), data)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("file corrotto %s: %w", filepath.Base(path), err)
	}
	return nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".qrcody-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := f.Write(data); err != nil {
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
	return os.Rename(tmp, path)
}
