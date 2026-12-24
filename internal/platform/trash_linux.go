//go:build linux

package platform

import (
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// TrashRoot returns the FreeDesktop trash directory, following XDG_DATA_HOME.
func TrashRoot() string {
	if trashDisabled() {
		return ""
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "Trash")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "Trash")
}

// Trash moves abs into the FreeDesktop trash (files/ + info/*.trashinfo) so
// desktop file managers list it too. It returns the path in files/ for Restore.
func Trash(abs, name string) (string, error) {
	root := TrashRoot()
	if root == "" {
		return "", ErrNoTrash
	}
	filesDir := filepath.Join(root, "files")
	infoDir := filepath.Join(root, "info")
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return "", err
	}
	if err := os.MkdirAll(infoDir, 0o700); err != nil {
		return "", err
	}
	target := UniquePath(filepath.Join(filesDir, name))
	infoPath := filepath.Join(infoDir, filepath.Base(target)+".trashinfo")
	info := "[Trash Info]\n" +
		"Path=" + (&url.URL{Path: filepath.ToSlash(abs)}).EscapedPath() + "\n" +
		"DeletionDate=" + time.Now().Format("2006-01-02T15:04:05") + "\n"
	if err := os.WriteFile(infoPath, []byte(info), 0o600); err != nil {
		return "", err
	}
	if err := movePath(abs, target); err != nil {
		_ = os.Remove(infoPath)
		return "", err
	}
	return target, nil
}

// TrashDirs lists the system trash folders Restore may read from.
func TrashDirs() []string {
	if root := TrashRoot(); root != "" {
		return []string{filepath.Join(root, "files")}
	}
	return nil
}

// AfterRestore drops the matching .trashinfo entry after a file was restored.
func AfterRestore(trash string) {
	root := TrashRoot()
	if root == "" {
		return
	}
	_ = os.Remove(filepath.Join(root, "info", filepath.Base(trash)+".trashinfo"))
}
