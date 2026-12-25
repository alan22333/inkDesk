package service

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/git"
	"github.com/alan22333/inkdesk/internal/settings"
)

// AppService handles the site lifecycle and application settings.
type AppService struct {
	core     *Core
	snipMu   sync.Mutex
	sampleMu sync.Mutex
}

func NewAppService(core *Core) *AppService { return &AppService{core: core} }

// SiteInfo describes an open site for the UI.
type SiteInfo struct {
	Root        string                    `json:"root"`
	Name        string                    `json:"name"`
	Engine      string                    `json:"engine"` // engine ID, e.g. "hexo"
	Paths       engine.Paths              `json:"paths"`
	SiteURL     string                    `json:"siteUrl"`
	Issues      []string                  `json:"issues"` // codes: node-missing, hexo-deps-missing, git-not-repo
	FrontMatter []engine.FrontMatterField `json:"frontMatter"`
}

// RecentSite is one entry of the recent sites list.
type RecentSite struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Exists bool   `json:"exists"`
}

// Version returns the application version.
func (s *AppService) Version() string { return "0.2.0" }

// PickFolder opens the native folder picker and returns the chosen path, or
// "" when the user cancels.
func (s *AppService) PickFolder() (string, error) {
	s.core.mu.Lock()
	fn := s.core.pickFolderFn
	s.core.mu.Unlock()
	if fn == nil {
		return "", errf("dialog.unavailable", "", "无法打开文件夹选择窗口")
	}
	dir, err := fn("选择博客目录")
	if err != nil {
		return "", wrap(err)
	}
	return dir, nil
}

// OpenSite opens the site rooted at path: it detects the engine and returns
// site information. The path is remembered in the recent sites list.
func (s *AppService) OpenSite(path string) (SiteInfo, error) {
	if path == "" {
		return SiteInfo{}, errf("site.path", "", "目录为空")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return SiteInfo{}, errf("site.path", "", "无效的目录：%v", err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return SiteInfo{}, errf("site.path", "请选择一个存在的博客根目录", "目录不存在：%s", path)
	}
	eng, ok := engine.Detect(abs)
	if !ok {
		return SiteInfo{}, errf("site.unknown", "支持 Hexo、Hugo、Jekyll、Docusaurus、VitePress、Astro、Eleventy 站点，或点击「手动选择引擎」打开", "这个目录看起来不是受支持的博客")
	}
	s.core.stopPreview()
	s.core.mu.Lock()
	s.core.site = &openSite{root: abs, eng: eng}
	s.core.mu.Unlock()
	_ = s.core.st.Update(func(st *settings.Settings) { settings.AddRecent(st, abs) })
	return s.info()
}

func (s *AppService) openSiteWith(path string, eng engine.Engine) (SiteInfo, error) {
	if path == "" {
		return SiteInfo{}, errf("site.path", "", "目录为空")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return SiteInfo{}, errf("site.path", "", "无效的目录：%v", err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return SiteInfo{}, errf("site.path", "请选择一个存在的博客根目录", "目录不存在：%s", path)
	}
	s.core.stopPreview()
	s.core.mu.Lock()
	s.core.site = &openSite{root: abs, eng: eng}
	s.core.mu.Unlock()
	_ = s.core.st.Update(func(st *settings.Settings) { settings.AddRecent(st, abs) })
	return s.info()
}

// CloseSite closes the current site.
func (s *AppService) CloseSite() error {
	s.core.stopPreview()
	s.core.mu.Lock()
	s.core.site = nil
	s.core.mu.Unlock()
	return nil
}

// CurrentSite returns the open site, or nil when no site is open.
func (s *AppService) CurrentSite() (*SiteInfo, error) {
	if _, err := s.core.open(); err != nil {
		return nil, nil
	}
	info, err := s.info()
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (s *AppService) info() (SiteInfo, error) {
	site, err := s.core.open()
	if err != nil {
		return SiteInfo{}, err
	}
	paths := site.paths()
	info := SiteInfo{
		Root:        site.root,
		Name:        filepath.Base(site.root),
		Engine:      site.eng.ID(),
		Paths:       paths,
		SiteURL:     site.eng.SiteURL(site.root),
		FrontMatter: site.eng.FrontMatter(),
	}
	info.Issues = append(info.Issues, site.eng.Health(site.root)...)
	if _, err := git.Open(site.root); err != nil {
		info.Issues = append(info.Issues, "git-not-repo")
	}
	if info.Issues == nil {
		info.Issues = []string{}
	}
	return info, nil
}

// RecentSites lists recently opened sites, newest first.
func (s *AppService) RecentSites() []RecentSite {
	got := s.core.st.Get().RecentSites
	out := make([]RecentSite, 0, len(got))
	for _, p := range got {
		_, err := os.Stat(p)
		out = append(out, RecentSite{Path: p, Name: filepath.Base(p), Exists: err == nil})
	}
	return out
}

// RemoveRecent drops a site from the recent list.
func (s *AppService) RemoveRecent(path string) error {
	if err := s.core.st.Update(func(st *settings.Settings) { settings.RemoveRecent(st, path) }); err != nil {
		return wrap(err)
	}
	return nil
}

// GetSettings returns the current application settings.
func (s *AppService) GetSettings() settings.Settings {
	return s.core.st.Get()
}

// UpdateSettings stores the image provider settings, the UI language and the
// appearance mode. Empty language/appearance keep the current value.
func (s *AppService) UpdateSettings(img settings.ImageSettings, language string, appearance string) error {
	if img.Provider != "local" && img.Provider != "http" {
		return errf("settings.provider", "", "未知的图片方案：%q", img.Provider)
	}
	if language != "zh" && language != "en" && language != "" {
		return errf("settings.language", "", "未知的语言：%q", language)
	}
	if appearance != "system" && appearance != "light" && appearance != "dark" && appearance != "" {
		return errf("settings.appearance", "", "未知的外观模式：%q", appearance)
	}
	err := s.core.st.Update(func(st *settings.Settings) {
		st.Image = img
		if language != "" {
			st.Language = language
		}
		if appearance != "" {
			st.Appearance = appearance
		}
	})
	if err != nil {
		return wrap(err)
	}
	return nil
}

// FinishClose is called by the frontend after it has flushed pending edits.
// It lets the pending window or application close go ahead.
func (s *AppService) FinishClose() { s.core.finishClose() }

// AbortClose cancels a pending close when the frontend could not save.
func (s *AppService) AbortClose() { s.core.abortClose() }

// ImageProviders lists the image storage options.
func (s *AppService) ImageProviders() []string { return []string{"local", "http"} }
