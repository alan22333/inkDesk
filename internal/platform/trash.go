package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// ErrNoTrash means the OS trash is unavailable (or disabled with
// INKDESK_NO_TRASH); callers fall back to the app's own backup trash.
var ErrNoTrash = errors.New("system trash is not available")

func trashDisabled() bool { return os.Getenv("INKDESK_NO_TRASH") != "" }

// uniquePath appends -1, -2, ... when path already exists.
func UniquePath(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(p)
	stem := p[:len(p)-len(ext)]
	for i := 1; ; i++ {
		candidate := stem + "-" + strconv.Itoa(i) + ext
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

// CopyFile copies src to dst (dst must not exist yet), creating parent
// directories. It is used by the trash fallback and by trash implementations
// that move across volumes.
func CopyFile(src, dst string) error {
	fi, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

// movePath renames src to dst, falling back to copy-and-remove across volumes.
func movePath(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := CopyFile(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}
