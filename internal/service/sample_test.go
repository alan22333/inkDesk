package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alan22333/inkdesk/internal/settings"
)

func newSampleApp(t *testing.T) (*AppService, *PostService, string) {
	t.Helper()
	cfgDir := t.TempDir()
	st, err := settings.Open(cfgDir)
	if err != nil {
		t.Fatal(err)
	}
	core := NewCore(st)
	return NewAppService(core), NewPostService(core), cfgDir
}

func TestCreateSampleSiteChinese(t *testing.T) {
	app, posts, cfgDir := newSampleApp(t)
	site, err := app.CreateSampleSite("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	wantRoot := filepath.Join(cfgDir, "sample-site")
	if resolved, err := filepath.EvalSymlinks(wantRoot); err == nil {
		wantRoot = resolved
	}
	if site.Root != wantRoot || site.Engine != "hexo" {
		t.Fatalf("site = %q engine=%q, want %q hexo", site.Root, site.Engine, wantRoot)
	}
	if site.Name != "sample-site" {
		t.Errorf("name = %q", site.Name)
	}
	if _, err := os.Stat(filepath.Join(site.Root, "source", "images", "inkdesk-demo.png")); err != nil {
		t.Errorf("sample image missing: %v", err)
	}

	list, err := posts.List()
	if err != nil {
		t.Fatal(err)
	}
	var postTitles []string
	var drafts, pages int
	for _, p := range list {
		switch {
		case p.Draft:
			drafts++
		case p.Page:
			pages++
		default:
			postTitles = append(postTitles, p.Title)
		}
	}
	if len(postTitles) != 2 || drafts != 1 || pages != 1 {
		t.Fatalf("sample posts = %v, drafts=%d pages=%d", postTitles, drafts, pages)
	}
	if !hasString(postTitles, "欢迎使用 InkDesk 墨案") {
		t.Errorf("Chinese welcome post missing: %v", postTitles)
	}
}

func TestCreateSampleSiteEnglish(t *testing.T) {
	app, posts, _ := newSampleApp(t)
	site, err := app.CreateSampleSite("en")
	if err != nil {
		t.Fatal(err)
	}
	list, err := posts.List()
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, p := range list {
		titles = append(titles, p.Title)
	}
	if !hasString(titles, "Welcome to InkDesk") {
		t.Errorf("English welcome post missing: %v", titles)
	}
	cfg, err := os.ReadFile(filepath.Join(site.Root, "_config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), "title: InkDesk Sample Blog") {
		t.Errorf("unexpected English config: %s", cfg)
	}
}

func TestCreateSampleSiteKeepsEditsAndDefaultsToChinese(t *testing.T) {
	app, posts, _ := newSampleApp(t)
	site, err := app.CreateSampleSite("")
	if err != nil {
		t.Fatal(err)
	}
	post := filepath.Join(site.Root, "source", "_posts", "welcome-to-inkdesk.md")
	edited := "---\ntitle: 我的修改\ndate: 2026-12-20 09:00:00\n---\n\n改过的正文\n"
	if err := os.WriteFile(post, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	// Calling again with another language must not clobber the existing site.
	again, err := app.CreateSampleSite("en")
	if err != nil {
		t.Fatal(err)
	}
	if again.Root != site.Root {
		t.Fatalf("root changed: %q -> %q", site.Root, again.Root)
	}
	got, err := os.ReadFile(post)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != edited {
		t.Errorf("existing sample edit was overwritten: %s", got)
	}
	list, err := posts.List()
	if err != nil {
		t.Fatal(err)
	}
	if !hasString(postTitles(list, false), "我的修改") {
		t.Errorf("edited title not listed: %#v", list)
	}
}

func TestCreateSampleSiteRefusesFileAtPath(t *testing.T) {
	app, _, cfgDir := newSampleApp(t)
	occupant := filepath.Join(cfgDir, "sample-site")
	if err := os.WriteFile(occupant, []byte("not a folder"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := app.CreateSampleSite("zh")
	if err == nil || errCode(err) != "sample.dir" {
		t.Fatalf("error = %v", err)
	}
}

func postTitles(list []PostSummary, includeDrafts bool) []string {
	var out []string
	for _, p := range list {
		if p.Page || (p.Draft && !includeDrafts) {
			continue
		}
		out = append(out, p.Title)
	}
	return out
}

func hasString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
