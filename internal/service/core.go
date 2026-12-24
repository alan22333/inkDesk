// Package service is the layer the frontend talks to: it keeps the current
// site, performs file and git operations, and runs commands.
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/git"
	"github.com/alan22333/inkdesk/internal/settings"
)

// Error is a service failure with a stable code and an optional hint that
// tells the user what to do next. The frontend localises hints by code and
// falls back to Hint and Message.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

func (e *Error) Error() string { return e.Message }

func errf(code, hint, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...), Hint: hint}
}

// wrap turns any error into a *Error, keeping the code of git errors.
func wrap(err error) error {
	if err == nil {
		return nil
	}
	var se *Error
	if errors.As(err, &se) {
		return se
	}
	var ge *git.Error
	if errors.As(err, &ge) {
		return &Error{Code: "git." + string(ge.Kind), Message: ge.Error(), Hint: ge.Hint()}
	}
	return &Error{Code: "internal", Message: err.Error()}
}

// Core is the shared state behind all services.
type Core struct {
	mu   sync.Mutex
	st   *settings.Store
	site *openSite

	// Hooks set by main; nil in tests.
	emitFn       func(name string, data any)
	pickFolderFn func(title string) (string, error)
	openWindowFn func(title, url string) error
	closeReqFn   func()
	closeFinFn   func()
	closeAbortFn func()

	preview previewState
}

type openSite struct {
	root string
	eng  engine.Engine
}

func (s *openSite) paths() engine.Paths { return s.eng.Paths(s.root) }

// NewCore creates the shared state around a settings store.
func NewCore(st *settings.Store) *Core { return &Core{st: st} }

// SetEmitter registers the function that delivers events to the frontend.
func (c *Core) SetEmitter(fn func(name string, data any)) {
	c.mu.Lock()
	c.emitFn = fn
	c.mu.Unlock()
}

// SetDialogHooks registers native dialog and window helpers from main.
func (c *Core) SetDialogHooks(pickFolder func(title string) (string, error), openWindow func(title, url string) error) {
	c.mu.Lock()
	c.pickFolderFn, c.openWindowFn = pickFolder, openWindow
	c.mu.Unlock()
}

// SetCloseHooks registers the window-close handshake from main. request asks
// the frontend to flush pending edits; finish closes the app once it has;
// abort cancels a close that could not be saved.
func (c *Core) SetCloseHooks(request, finish, abort func()) {
	c.mu.Lock()
	c.closeReqFn, c.closeFinFn, c.closeAbortFn = request, finish, abort
	c.mu.Unlock()
}

func (c *Core) finishClose() {
	c.mu.Lock()
	fn := c.closeFinFn
	c.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (c *Core) abortClose() {
	c.mu.Lock()
	fn := c.closeAbortFn
	c.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (c *Core) emit(name string, data any) {
	c.mu.Lock()
	fn := c.emitFn
	c.mu.Unlock()
	if fn != nil {
		fn(name, data)
	}
}

func (c *Core) open() (*openSite, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.site == nil {
		return nil, errf("site.none", "先选择一个博客目录", "还没有打开站点")
	}
	return c.site, nil
}

// cleanRel validates a site-relative path and returns it cleaned with
// forward slashes. Anything that could leave the site is rejected.
func cleanRel(rel string) (string, error) {
	rel = strings.ReplaceAll(rel, "\\", "/")
	if rel == "" || strings.HasPrefix(rel, "/") || strings.ContainsRune(rel, 0) || strings.Contains(rel, ":") {
		return "", errf("path.invalid", "", "路径无效：%q", rel)
	}
	clean := path.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errf("path.invalid", "", "路径必须位于站点目录内：%q", rel)
	}
	return clean, nil
}

// abs turns a clean relative path into an absolute one under the site root.
func (s *openSite) abs(rel string) string {
	return filepath.Join(s.root, filepath.FromSlash(rel))
}

// writeFileAtomic writes data to a temp file next to abs and renames it into
// place, so readers never see a half-written file.
func writeFileAtomic(abs string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(abs)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".inkdesk-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	done := false
	defer func() {
		if !done {
			os.Remove(name)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, perm); err != nil {
		return err
	}
	if err := os.Rename(name, abs); err != nil {
		return err
	}
	done = true
	return nil
}

const backupsPerDir = 40

// backup saves the old content of rel under the settings backup directory
// before it is overwritten.
func (c *Core) backup(site *openSite, rel string, old []byte) error {
	sum := sha256.Sum256([]byte(site.root))
	siteID := hex.EncodeToString(sum[:4])
	dir := filepath.Join(c.st.BackupDir(), siteID, filepath.FromSlash(path.Dir(rel)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := time.Now().Format("20060102-150405.000") + "-" + path.Base(rel)
	if err := os.WriteFile(filepath.Join(dir, name), old, 0o644); err != nil {
		return err
	}
	// Keep the directory from growing without bound.
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > backupsPerDir {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		sort.Strings(names)
		for _, n := range names[:len(names)-backupsPerDir] {
			os.Remove(filepath.Join(dir, n))
		}
	}
	return nil
}

func sha256hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// trash moves abs into the user's trash (macOS ~/.Trash) and falls back to
// the backups folder when no trash is available or the move fails. It
// returns where the file ended up.
func (c *Core) trash(site *openSite, abs string, name string) (string, error) {
	if dir := userTrashDir(); dir != "" {
		target := uniquePath(filepath.Join(dir, name))
		if err := os.Rename(abs, target); err == nil {
			return target, nil
		}
	}
	sum := sha256.Sum256([]byte(site.root))
	siteID := hex.EncodeToString(sum[:4])
	dir := filepath.Join(c.st.BackupDir(), siteID, "trash")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	target := uniquePath(filepath.Join(dir, time.Now().Format("20060102-150405")+"-"+name))
	if err := os.Rename(abs, target); err == nil {
		return target, nil
	}
	// Different volume: copy then remove.
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", err
	}
	if err := os.Remove(abs); err != nil {
		return "", err
	}
	return target, nil
}

func userTrashDir() string {
	if os.Getenv("INKDESK_NO_TRASH") != "" {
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

// uniquePath appends -1, -2, ... when path already exists.
func uniquePath(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := path.Ext(p)
	stem := strings.TrimSuffix(p, ext)
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s-%d%s", stem, i, ext)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}
