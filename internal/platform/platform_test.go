package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFileAndUniquePath(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "sub", "b.txt")
	if err := CopyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "hello" {
		t.Errorf("copied file = %q, %v", got, err)
	}
	if again := UniquePath(dst); again == dst {
		t.Errorf("UniquePath(%q) = %q, want a new name", dst, again)
	}
	if first := UniquePath(filepath.Join(dir, "absent.txt")); first != filepath.Join(dir, "absent.txt") {
		t.Errorf("UniquePath(absent) = %q", first)
	}
}

func TestTrashDisabled(t *testing.T) {
	t.Setenv("INKDESK_NO_TRASH", "1")
	if _, err := Trash(filepath.Join(t.TempDir(), "x"), "x"); !errors.Is(err, ErrNoTrash) {
		t.Errorf("Trash err = %v, want ErrNoTrash", err)
	}
	if dirs := TrashDirs(); len(dirs) != 0 {
		t.Errorf("TrashDirs = %v, want none when disabled", dirs)
	}
}

func TestFindNode(t *testing.T) {
	p, err := FindNode()
	if err != nil {
		t.Skipf("node is not installed on this machine: %v", err)
	}
	if p == "" {
		t.Error("FindNode returned an empty path")
	}
}
