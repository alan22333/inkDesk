package service

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// sampleFiles holds the bundled Hexo sample site shown from the welcome page.
// The all: prefix is required because source/_posts and source/_drafts start
// with an underscore, which plain embed patterns skip.
//
//go:embed all:sample
var sampleFiles embed.FS

const sampleSiteDir = "sample-site"

// CreateSampleSite writes the bundled Hexo sample site into InkDesk's
// settings folder and opens it. An existing sample site is reused so edits
// and installed dependencies survive; only missing template files are filled
// in. language picks the Chinese (default) or English sample content.
func (s *AppService) CreateSampleSite(language string) (SiteInfo, error) {
	s.sampleMu.Lock()
	defer s.sampleMu.Unlock()

	lang := "zh"
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(language)), "en") {
		lang = "en"
	}
	dir := filepath.Join(s.core.st.Dir(), sampleSiteDir)
	if fi, err := os.Stat(dir); err == nil && !fi.IsDir() {
		return SiteInfo{}, errf("sample.dir", "", "示例站点路径被同名文件占用：%s", dir)
	}
	if err := materializeSample(dir, lang); err != nil {
		return SiteInfo{}, wrap(err)
	}
	return s.OpenSite(dir)
}

func materializeSample(dir, lang string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	root := "sample/" + lang
	err := fs.WalkDir(sampleFiles, root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == root {
			return nil
		}
		rel := strings.TrimPrefix(p, root+"/")
		dst := filepath.Join(dir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := sampleFiles.ReadFile(p)
		if err != nil {
			return err
		}
		return writeSampleFile(dst, data)
	})
	if err != nil {
		return err
	}
	img, err := sampleFiles.ReadFile("sample/shared/inkdesk-demo.png")
	if err != nil {
		return err
	}
	return writeSampleFile(filepath.Join(dir, "source", "images", "inkdesk-demo.png"), img)
}

// writeSampleFile creates a file without clobbering one the user already
// edited, using the same temp-file-then-rename pattern as other writes.
func writeSampleFile(dst string, data []byte) error {
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".inkdesk-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, 0o644); err != nil {
		return err
	}
	return os.Rename(name, dst)
}
