package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigCacheCachesUntilFileChanges(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(file, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	var c ConfigCache[int]
	calls := 0
	load := func() int {
		calls++
		b, _ := os.ReadFile(file)
		return len(b)
	}
	if got := c.Get([]string{file}, load); got != 1 || calls != 1 {
		t.Fatalf("first read = %d calls %d", got, calls)
	}
	if got := c.Get([]string{file}, load); got != 1 || calls != 1 {
		t.Fatalf("cached read = %d calls %d", got, calls)
	}
	if err := os.WriteFile(file, []byte("abcd"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := c.Get([]string{file}, load); got != 4 || calls != 2 {
		t.Fatalf("after change = %d calls %d", got, calls)
	}
}

func TestConfigCacheReloadsWhenFileAppears(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "missing.yml")
	var c ConfigCache[string]
	calls := 0
	load := func() string {
		calls++
		b, err := os.ReadFile(file)
		if err != nil {
			return ""
		}
		return string(b)
	}
	if got := c.Get([]string{file}, load); got != "" || calls != 1 {
		t.Fatalf("missing read = %q calls %d", got, calls)
	}
	if err := os.WriteFile(file, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := c.Get([]string{file}, load); got != "v1" || calls != 2 {
		t.Fatalf("appeared read = %q calls %d", got, calls)
	}
}
