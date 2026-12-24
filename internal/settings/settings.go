// Package settings stores InkDesk's preferences in the OS config directory.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const appDir = "InkDesk"

// Settings is everything InkDesk remembers between runs.
type Settings struct {
	RecentSites []string      `json:"recentSites"`
	Image       ImageSettings `json:"image"`
	Language    string        `json:"language"`   // "zh" or "en"; empty means zh
	Appearance  string        `json:"appearance"` // "system" (default), "light" or "dark"
}

// ImageSettings selects how pasted images are stored.
type ImageSettings struct {
	Provider string       `json:"provider"` // "local" (default) or "http"
	LocalDir string       `json:"localDir"` // folder under the source dir, default "images"
	HTTP     HTTPSettings `json:"http"`
}

// HTTPSettings configures a PicGo-compatible upload endpoint.
type HTTPSettings struct {
	Endpoint string            `json:"endpoint"`
	Field    string            `json:"field"`   // multipart form field name, default "file"
	Headers  map[string]string `json:"headers"` // extra request headers
	URLPath  string            `json:"urlPath"` // dot path of the URL in the JSON reply, default "url"
}

func defaults() Settings {
	return Settings{
		Image: ImageSettings{
			Provider: "local",
			LocalDir: "images",
			HTTP:     HTTPSettings{Field: "file", URLPath: "url"},
		},
		Language:   "zh",
		Appearance: "system",
	}
}

func (s *Settings) normalize() {
	d := defaults()
	if s.Image.Provider == "" {
		s.Image.Provider = d.Image.Provider
	}
	if s.Image.LocalDir == "" {
		s.Image.LocalDir = d.Image.LocalDir
	}
	if s.Image.HTTP.Field == "" {
		s.Image.HTTP.Field = d.Image.HTTP.Field
	}
	if s.Image.HTTP.URLPath == "" {
		s.Image.HTTP.URLPath = d.Image.HTTP.URLPath
	}
	if s.Language == "" {
		s.Language = d.Language
	}
	if s.Appearance == "" {
		s.Appearance = d.Appearance
	}
}

// Store reads and writes settings.json.
type Store struct {
	mu   sync.Mutex
	dir  string
	path string
	data Settings
}

// DefaultDir is the per-user config directory for InkDesk.
func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cannot find the user config directory: %w", err)
	}
	return filepath.Join(base, appDir), nil
}

// Open loads settings from dir. An empty dir means the default user config
// directory. A missing file yields defaults.
func Open(dir string) (*Store, error) {
	if dir == "" {
		d, err := DefaultDir()
		if err != nil {
			return nil, err
		}
		dir = d
	}
	s := &Store{dir: dir, path: filepath.Join(dir, "settings.json"), data: defaults()}
	raw, err := os.ReadFile(s.path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &s.data); err != nil {
			return nil, fmt.Errorf("settings file %s is not valid JSON: %w", s.path, err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	s.data.normalize()
	return s, nil
}

// Dir returns the directory that holds settings and backups.
func (s *Store) Dir() string { return s.dir }

// BackupDir returns the directory where overwritten files are backed up.
func (s *Store) BackupDir() string { return filepath.Join(s.dir, "backups") }

// Get returns a copy of the current settings.
func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.data
	out.RecentSites = append([]string(nil), s.data.RecentSites...)
	if s.data.Image.HTTP.Headers != nil {
		out.Image.HTTP.Headers = make(map[string]string, len(s.data.Image.HTTP.Headers))
		for k, v := range s.data.Image.HTTP.Headers {
			out.Image.HTTP.Headers[k] = v
		}
	}
	return out
}

// Update applies fn to a copy of the settings and saves it if fn succeeds.
func (s *Store) Update(fn func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.data
	next.RecentSites = append([]string(nil), s.data.RecentSites...)
	if s.data.Image.HTTP.Headers != nil {
		next.Image.HTTP.Headers = make(map[string]string, len(s.data.Image.HTTP.Headers))
		for k, v := range s.data.Image.HTTP.Headers {
			next.Image.HTTP.Headers[k] = v
		}
	}
	fn(&next)
	next.normalize()
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, s.path); err != nil {
		return err
	}
	s.data = next
	return nil
}

const maxRecent = 10

// AddRecent moves site to the front of the recent list, capped at maxRecent.
func AddRecent(s *Settings, site string) {
	list := make([]string, 0, len(s.RecentSites)+1)
	list = append(list, site)
	for _, p := range s.RecentSites {
		if p != site {
			list = append(list, p)
		}
	}
	if len(list) > maxRecent {
		list = list[:maxRecent]
	}
	s.RecentSites = list
}

// RemoveRecent drops site from the recent list.
func RemoveRecent(s *Settings, site string) {
	list := s.RecentSites[:0]
	for _, p := range s.RecentSites {
		if p != site {
			list = append(list, p)
		}
	}
	s.RecentSites = list
}
