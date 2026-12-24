package image

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var pngBytes = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0}

func fixedNow() time.Time { return time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC) }

func TestSaveLocal(t *testing.T) {
	root := t.TempDir()
	got, err := Save(pngBytes, "screenshot 2026.png", Target{
		SiteRoot: root, SourceDir: "source", LocalDir: "images",
	}, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "/images/2026/12/screenshot-2026.png" {
		t.Errorf("URL = %q", got.URL)
	}
	if got.Path != "source/images/2026/12/screenshot-2026.png" {
		t.Errorf("Path = %q", got.Path)
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(got.Path)))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(pngBytes) {
		t.Error("file content differs")
	}
}

func TestSaveLocalUniqueNames(t *testing.T) {
	root := t.TempDir()
	tgt := Target{SiteRoot: root}
	a, err := Save(pngBytes, "shot.png", tgt, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Save(pngBytes, "shot.png", tgt, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	c, _ := Save(pngBytes, "shot.png", tgt, fixedNow())
	if a.URL == b.URL || b.URL == c.URL || a.URL == c.URL {
		t.Errorf("URLs collide: %s %s %s", a.URL, b.URL, c.URL)
	}
	if !strings.HasSuffix(b.URL, "/shot-1.png") || !strings.HasSuffix(c.URL, "/shot-2.png") {
		t.Errorf("b=%s c=%s", b.URL, c.URL)
	}
}

func TestSaveLocalSniffsExtension(t *testing.T) {
	root := t.TempDir()
	got, err := Save(pngBytes, "clipboard", Target{SiteRoot: root}, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got.URL, ".png") {
		t.Errorf("URL = %q, want .png from sniffing", got.URL)
	}
}

func TestSaveLocalKeepsChineseNames(t *testing.T) {
	root := t.TempDir()
	got, err := Save(pngBytes, "屏幕截图 2026-12-24.png", Target{SiteRoot: root}, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.URL, "屏幕截图-2026-12-24.png") {
		t.Errorf("URL = %q", got.URL)
	}
}

func TestSaveLocalStripsDirectoryFromName(t *testing.T) {
	root := t.TempDir()
	got, err := Save(pngBytes, "../../etc/evil.png", Target{SiteRoot: root}, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got.Path, "..") || !strings.HasPrefix(got.Path, "source/images/") {
		t.Errorf("Path = %q", got.Path)
	}
}

func TestSaveLocalCustomFolder(t *testing.T) {
	root := t.TempDir()
	got, err := Save(pngBytes, "a.png", Target{SiteRoot: root, SourceDir: "blog", LocalDir: "uploads/pics"}, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "/uploads/pics/2026/12/a.png" || got.Path != "blog/uploads/pics/2026/12/a.png" {
		t.Errorf("got %+v", got)
	}
}

func TestSaveEmptyDataIsError(t *testing.T) {
	if _, err := Save(nil, "a.png", Target{SiteRoot: t.TempDir()}, fixedNow()); err == nil {
		t.Fatal("want error for empty data")
	}
}

func TestHTTPUpload(t *testing.T) {
	var gotField, gotName string
	var gotAuth string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("not multipart: %v", err)
			return
		}
		f, hdr, err := r.FormFile("file")
		if err != nil {
			t.Errorf("missing file field: %v", err)
			return
		}
		gotField, gotName = "file", hdr.Filename
		gotBody, _ = io.ReadAll(f)
		gotAuth = r.Header.Get("Authorization")
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"url": "https://img.example/i/abc.png"}})
	}))
	defer srv.Close()

	got, err := Save(pngBytes, "shot.png", Target{
		HTTP: true,
		Endpoint: Endpoint{
			URL:     srv.URL,
			Field:   "file",
			Headers: map[string]string{"Authorization": "Bearer t0k"},
			URLPath: "data.url",
		},
	}, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "https://img.example/i/abc.png" || got.Path != "" {
		t.Errorf("got %+v", got)
	}
	if gotField != "file" || gotName != "shot.png" || gotAuth != "Bearer t0k" || string(gotBody) != string(pngBytes) {
		t.Errorf("field=%q name=%q auth=%q body=%v", gotField, gotName, gotAuth, gotBody)
	}
}

func TestHTTPUploadErrors(t *testing.T) {
	if _, err := Save(pngBytes, "a.png", Target{HTTP: true}, fixedNow()); err == nil || !strings.Contains(err.Error(), "上传地址") {
		t.Errorf("err = %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"error":"bad token"}`)
	}))
	defer srv.Close()
	_, err := Save(pngBytes, "a.png", Target{HTTP: true, Endpoint: Endpoint{URL: srv.URL}}, fixedNow())
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("err = %v", err)
	}
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"data":{"url":"https://x/y.png"}}`)
	}))
	defer srv2.Close()
	_, err = Save(pngBytes, "a.png", Target{HTTP: true, Endpoint: Endpoint{URL: srv2.URL, URLPath: "url"}}, fixedNow())
	if err == nil || !strings.Contains(err.Error(), "url") {
		t.Errorf("err = %v", err)
	}
}

func TestLookupPath(t *testing.T) {
	var doc any
	_ = json.Unmarshal([]byte(`{"url":"a","data":{"url":"b","items":[1]}}`), &doc)
	if v, ok := lookupPath(doc, "url"); !ok || v != "a" {
		t.Errorf("url = %q, %v", v, ok)
	}
	if v, ok := lookupPath(doc, "data.url"); !ok || v != "b" {
		t.Errorf("data.url = %q, %v", v, ok)
	}
	if _, ok := lookupPath(doc, "data.missing"); ok {
		t.Error("missing path reported as found")
	}
	if _, ok := lookupPath(doc, "data.items.0"); ok {
		t.Error("array index should not resolve")
	}
}
