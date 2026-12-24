package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOpenDefaults(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cfg")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := st.Get()
	if got.Image.Provider != "local" || got.Image.LocalDir != "images" || got.Image.HTTP.Field != "file" || got.Image.HTTP.URLPath != "url" {
		t.Errorf("defaults = %+v", got.Image)
	}
	if got.Language != "zh" || got.Appearance != "system" {
		t.Errorf("defaults = language %q, appearance %q", got.Language, got.Appearance)
	}
	if st.Dir() != dir {
		t.Errorf("Dir = %q", st.Dir())
	}
	if st.BackupDir() != filepath.Join(dir, "backups") {
		t.Errorf("BackupDir = %q", st.BackupDir())
	}
}

func TestUpdatePersists(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cfg")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Update(func(s *Settings) {
		AddRecent(s, "/blog/one")
		s.Language = "en"
		s.Appearance = "dark"
		s.Image.Provider = "http"
		s.Image.HTTP.Endpoint = "https://img.example/upload"
		s.Image.HTTP.Headers = map[string]string{"Authorization": "Bearer x"}
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "settings.json")); err != nil {
		t.Fatal(err)
	}

	again, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := again.Get()
	if got.Language != "en" || got.Appearance != "dark" || got.Image.Provider != "http" || got.Image.HTTP.Endpoint != "https://img.example/upload" {
		t.Errorf("reloaded = %+v", got)
	}
	if !reflect.DeepEqual(got.RecentSites, []string{"/blog/one"}) {
		t.Errorf("RecentSites = %v", got.RecentSites)
	}
	if got.Image.HTTP.Headers["Authorization"] != "Bearer x" {
		t.Errorf("Headers = %v", got.Image.HTTP.Headers)
	}
}

func TestGetReturnsACopy(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "cfg"))
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Update(func(s *Settings) {
		s.RecentSites = []string{"/a"}
		s.Image.HTTP.Headers = map[string]string{"X": "1"}
	})
	got := st.Get()
	got.RecentSites[0] = "/mutated"
	got.Image.HTTP.Headers["X"] = "mutated"
	again := st.Get()
	if again.RecentSites[0] != "/a" || again.Image.HTTP.Headers["X"] != "1" {
		t.Errorf("store data was mutated through the returned copy: %+v", again)
	}
}

func TestUpdateFailureLeavesDataUntouched(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cfg")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(dir, "settings.json")
	_ = os.MkdirAll(blocker, 0o755) // a directory where the file should be
	err = st.Update(func(s *Settings) { s.Language = "en" })
	if err == nil {
		t.Fatal("want error when settings.json cannot be written")
	}
	if st.Get().Language != "zh" {
		t.Errorf("in-memory settings changed after a failed save")
	}
}

func TestCorruptFileIsAnError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err == nil {
		t.Fatal("want error for a corrupt settings file")
	}
}

func TestAddRecentMovesToFrontAndCaps(t *testing.T) {
	var s Settings
	for i := 0; i < maxRecent+3; i++ {
		AddRecent(&s, fmt.Sprintf("/site/%d", i))
	}
	if len(s.RecentSites) != maxRecent {
		t.Fatalf("len = %d", len(s.RecentSites))
	}
	if s.RecentSites[0] != fmt.Sprintf("/site/%d", maxRecent+2) {
		t.Errorf("first = %q", s.RecentSites[0])
	}
	// Re-adding an existing site moves it to the front without duplicating.
	AddRecent(&s, "/site/5")
	if len(s.RecentSites) != maxRecent {
		t.Errorf("len after re-add = %d", len(s.RecentSites))
	}
	if s.RecentSites[0] != "/site/5" {
		t.Errorf("first = %q", s.RecentSites[0])
	}
	seen := map[string]bool{}
	for _, p := range s.RecentSites {
		if seen[p] {
			t.Errorf("duplicate %q in %v", p, s.RecentSites)
		}
		seen[p] = true
	}
}

func TestRemoveRecent(t *testing.T) {
	s := Settings{RecentSites: []string{"/a", "/b", "/c"}}
	RemoveRecent(&s, "/b")
	if !reflect.DeepEqual(s.RecentSites, []string{"/a", "/c"}) {
		t.Errorf("RecentSites = %v", s.RecentSites)
	}
	RemoveRecent(&s, "/missing")
	if len(s.RecentSites) != 2 {
		t.Errorf("RecentSites = %v", s.RecentSites)
	}
}
