//go:build darwin

package platform

import (
	"os"
	"path/filepath"
)

func trashDir() string {
	if trashDisabled() {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	dir := filepath.Join(home, ".Trash")
	if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
		return dir
	}
	return ""
}

// Trash moves abs into ~/.Trash and returns its new path, which Restore uses.
func Trash(abs, name string) (string, error) {
	dir := trashDir()
	if dir == "" {
		return "", ErrNoTrash
	}
	target := UniquePath(filepath.Join(dir, name))
	if err := movePath(abs, target); err != nil {
		return "", err
	}
	return target, nil
}

// TrashDirs lists the system trash folders Restore may read from.
func TrashDirs() []string {
	if dir := trashDir(); dir != "" {
		return []string{dir}
	}
	return nil
}

// AfterRestore is a no-op on macOS.
func AfterRestore(string) {}
