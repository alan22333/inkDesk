// Package image stores pasted images according to the configured provider:
// a folder under the site's source directory, or a PicGo-compatible HTTP
// upload endpoint.
package image

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Endpoint describes a PicGo-compatible upload endpoint.
type Endpoint struct {
	URL     string
	Field   string            // multipart field name, default "file"
	Headers map[string]string // extra request headers
	URLPath string            // dot path of the URL in the JSON reply, default "url"
}

// Target configures where an image goes.
type Target struct {
	HTTP      bool // false: local folder under the source dir
	SiteRoot  string
	SourceDir string // relative, e.g. "source"
	LocalDir  string // relative to the source dir, e.g. "images"
	// Dir and URLPrefix, when set, override SourceDir/LocalDir: Dir is the
	// site-relative folder that holds images (e.g. "static/images") and
	// URLPrefix the URL that maps to it (e.g. "/images").
	Dir       string
	URLPrefix string
	// Flat skips the YYYY/MM subfolders (used for Hexo post asset folders).
	Flat     bool
	Endpoint Endpoint
	Client   *http.Client
}

// Stored is the outcome of saving one image.
type Stored struct {
	URL  string `json:"url"`
	Path string `json:"path"` // relative to the site root; empty for HTTP uploads
}

var extByMime = map[string]string{
	"image/png":     ".png",
	"image/jpeg":    ".jpg",
	"image/gif":     ".gif",
	"image/webp":    ".webp",
	"image/svg+xml": ".svg",
	"image/avif":    ".avif",
	"image/bmp":     ".bmp",
}

var allowedExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".svg": true, ".avif": true, ".bmp": true,
}

// Save stores data and returns the URL to reference it with.
func Save(data []byte, filename string, t Target, now time.Time) (Stored, error) {
	if len(data) == 0 {
		return Stored{}, errors.New("图片内容为空")
	}
	if t.HTTP {
		u, err := upload(data, filename, t.Endpoint, t.Client)
		if err != nil {
			return Stored{}, err
		}
		return Stored{URL: u}, nil
	}
	return saveLocal(data, filename, t, now)
}

func saveLocal(data []byte, filename string, t Target, now time.Time) (Stored, error) {
	if t.SiteRoot == "" {
		return Stored{}, errors.New("没有打开的站点")
	}
	localDir := strings.Trim(t.LocalDir, "/")
	if localDir == "" {
		localDir = "images"
	}
	baseDir := t.Dir
	urlPrefix := strings.TrimRight(t.URLPrefix, "/")
	if baseDir == "" {
		sourceDir := t.SourceDir
		if sourceDir == "" {
			sourceDir = "source"
		}
		baseDir = path.Join(sourceDir, localDir)
		urlPrefix = "/" + localDir
	}
	if urlPrefix != "" && !strings.HasPrefix(urlPrefix, "/") {
		urlPrefix = "/" + urlPrefix
	}
	year, month := now.Format("2006"), now.Format("01")
	subdir := path.Join(year, month)
	if t.Flat {
		subdir = ""
	}
	dir := filepath.Join(t.SiteRoot, filepath.FromSlash(baseDir), filepath.FromSlash(subdir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Stored{}, fmt.Errorf("无法创建图片目录: %w", err)
	}
	name := pickName(dir, filename, data)
	abs := filepath.Join(dir, name)
	if err := os.WriteFile(abs, data, 0o644); err != nil {
		return Stored{}, fmt.Errorf("写入图片失败: %w", err)
	}
	urlPath := "/" + path.Join(strings.TrimPrefix(urlPrefix, "/"), subdir, name)
	relPath := path.Join(baseDir, subdir, name)
	return Stored{URL: urlPath, Path: relPath}, nil
}

// pickName turns filename into a safe, unused file name in dir.
func pickName(dir, filename string, data []byte) string {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	ext := strings.ToLower(path.Ext(base))
	if !allowedExt[ext] {
		sniffed := http.DetectContentType(data)
		if e, ok := extByMime[sniffed]; ok {
			ext = e
		} else {
			ext = ".png"
		}
	}
	stem := strings.TrimSuffix(base, path.Ext(base))
	stem = sanitize(stem)
	if stem == "" {
		stem = "image"
	}
	if len(stem) > 60 {
		stem = stem[:60]
	}
	name := stem + ext
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s-%d%s", stem, i, ext)
	}
}

func sanitize(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// upload posts the image to a PicGo-compatible endpoint and returns the URL
// found in the JSON reply.
func upload(data []byte, filename string, ep Endpoint, client *http.Client) (string, error) {
	if strings.TrimSpace(ep.URL) == "" {
		return "", errors.New("还没有配置图床上传地址（设置 → 图片）")
	}
	if _, err := url.ParseRequestURI(ep.URL); err != nil {
		return "", fmt.Errorf("图床地址无效: %w", err)
	}
	field := ep.Field
	if field == "" {
		field = "file"
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile(field, filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, ep.URL, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for k, v := range ep.Headers {
		if strings.EqualFold(k, "Content-Type") {
			continue
		}
		req.Header.Set(k, v)
	}
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("上传图片失败: %w", err)
	}
	defer resp.Body.Close()
	reply, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("图床返回错误 %d: %s", resp.StatusCode, snippet(reply))
	}
	var doc any
	if err := json.Unmarshal(reply, &doc); err != nil {
		return "", fmt.Errorf("图床返回的不是 JSON（%s）", snippet(reply))
	}
	urlPath := ep.URLPath
	if urlPath == "" {
		urlPath = "url"
	}
	if u, ok := lookupPath(doc, urlPath); ok && u != "" {
		return u, nil
	}
	return "", fmt.Errorf("图床返回中没有找到 %s: %s", urlPath, snippet(reply))
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	if s == "" {
		return "(空)"
	}
	return s
}

// lookupPath reads a dot path ("data.url") from decoded JSON.
func lookupPath(doc any, path string) (string, bool) {
	cur := doc
	for _, key := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return "", false
		}
		cur, ok = m[key]
		if !ok {
			return "", false
		}
	}
	s, ok := cur.(string)
	return s, ok
}
