package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/engine/astro"
	"github.com/alan22333/inkdesk/internal/engine/docusaurus"
	"github.com/alan22333/inkdesk/internal/engine/eleventy"
	"github.com/alan22333/inkdesk/internal/engine/hexo"
	"github.com/alan22333/inkdesk/internal/engine/hugo"
	"github.com/alan22333/inkdesk/internal/engine/jekyll"
	"github.com/alan22333/inkdesk/internal/engine/vitepress"
	"github.com/alan22333/inkdesk/internal/post"
	"github.com/alan22333/inkdesk/internal/settings"
)

func TestMain(m *testing.M) {
	engine.Register(&hexo.Hexo{})
	engine.Register(&hugo.Hugo{})
	engine.Register(&jekyll.Jekyll{})
	engine.Register(&docusaurus.Docusaurus{})
	engine.Register(&vitepress.VitePress{})
	engine.Register(&astro.Astro{})
	engine.Register(&eleventy.Eleventy{})
	os.Exit(m.Run())
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "engine", "hexo", "testdata", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// newTestSite builds a Hexo site from the real fixtures plus two posts and a
// draft. It returns the settings dir as well.
func newTestSite(t *testing.T) (root string, cfg string) {
	t.Helper()
	root = t.TempDir()
	cfg = filepath.Join(t.TempDir(), "cfg")
	writeFile(t, root, "_config.yml", fixture(t, "site_config.yml"))
	writeFile(t, root, "package.json", `{"name":"hexo-site","hexo":{"version":"7.3.0"},"dependencies":{"hexo":"^7.0.0"}}`)
	writeFile(t, root, "themes/next/_config.yml", fixture(t, "next_config.yml"))
	for _, n := range []string{"post.md", "draft.md", "page.md"} {
		writeFile(t, root, "scaffolds/"+n, fixture(t, "scaffolds/"+n))
	}
	writeFile(t, root, "source/_posts/2025年终总结.md", `---
title: 2025年终总结
description: '自己主观的总结一下就要结束的2025'
tags: ['芜杂心绪']
toc: true
date: 2025-12-28 14:16:39
categories:
    - 其他
    - 随笔
---

正文第一段。
`)
	writeFile(t, root, "source/_posts/hello.md", `---
title: Hello
date: 2025-01-02 03:04:05
---

Hello body.
`)
	writeFile(t, root, "source/_drafts/my-draft.md", `---
title: My Draft
tags:
---

draft body
`)
	return root, cfg
}

type testApp struct {
	core   *Core
	app    *AppService
	posts  *PostService
	config *ConfigService
	deploy *DeployService
	images *ImageService
	st     *settings.Store
}

func newTestApp(t *testing.T) (*testApp, string) {
	t.Helper()
	// Keep tests away from the developer's real trash; deletion then uses the
	// backup trash folder, which exercises the same Restore path.
	t.Setenv("INKDESK_NO_TRASH", "1")
	root, cfgDir := newTestSite(t)
	st, err := settings.Open(cfgDir)
	if err != nil {
		t.Fatal(err)
	}
	core := NewCore(st)
	a := &testApp{
		core:   core,
		app:    NewAppService(core),
		posts:  NewPostService(core),
		config: NewConfigService(core),
		deploy: NewDeployService(core),
		images: NewImageService(core),
		st:     st,
	}
	if _, err := a.app.OpenSite(root); err != nil {
		t.Fatal(err)
	}
	return a, root
}

func errCode(err error) string {
	var se *Error
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

func TestCleanRelRejectsEscapes(t *testing.T) {
	for _, bad := range []string{"", "/etc/passwd", "../outside", "a/../../b", "a\\..\\..\\b", "a\x00b", "C:/x"} {
		if _, err := cleanRel(bad); err == nil {
			t.Errorf("cleanRel(%q) accepted the path", bad)
		}
	}
	got, err := cleanRel("source/_posts/../_posts/a.md")
	if err != nil || got != "source/_posts/a.md" {
		t.Errorf("cleanRel normal path = %q, %v", got, err)
	}
}

func TestWriteFileAtomicAndBackup(t *testing.T) {
	dir := t.TempDir()
	abs := filepath.Join(dir, "sub", "file.md")
	if err := writeFileAtomic(abs, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(abs, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(abs)
	if err != nil || string(b) != "two" {
		t.Errorf("content = %q, %v", b, err)
	}
	entries, _ := os.ReadDir(filepath.Dir(abs))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}

	a, _ := newTestApp(t)
	site, _ := a.core.open()
	if err := a.core.backup(site, "source/_posts/hello.md", []byte("old content")); err != nil {
		t.Fatal(err)
	}
	sum := sha256hex([]byte(site.root))
	backups, _ := os.ReadDir(filepath.Join(a.st.BackupDir(), sum[:8], "source", "_posts"))
	if len(backups) != 1 {
		t.Fatalf("backups = %v", backups)
	}
	b, _ = os.ReadFile(filepath.Join(a.st.BackupDir(), sum[:8], "source", "_posts", backups[0].Name()))
	if string(b) != "old content" {
		t.Errorf("backup content = %q", b)
	}
}

func TestOpenSiteDetectsAndRemembers(t *testing.T) {
	a, root := newTestApp(t)
	info, err := a.app.CurrentSite()
	if err != nil || info == nil {
		t.Fatalf("CurrentSite = %v, %v", info, err)
	}
	resolved, _ := filepath.EvalSymlinks(root)
	if info.Engine != "hexo" || info.Root != resolved || info.Name != filepath.Base(root) {
		t.Errorf("info.Root = %q (want %q), Name = %q", info.Root, resolved, info.Name)
	}
	if info.Paths.Posts != "source/_posts" {
		t.Errorf("Paths = %+v", info.Paths)
	}
	if info.SiteURL != "https://alan-blog.netlify.app" {
		t.Errorf("SiteURL = %q", info.SiteURL)
	}
	found := false
	for _, i := range info.Issues {
		if i == "hexo-deps-missing" {
			found = true
		}
	}
	if !found {
		t.Errorf("Issues = %v, want hexo-deps-missing", info.Issues)
	}
	recent := a.app.RecentSites()
	if len(recent) != 1 || recent[0].Path != resolved || !recent[0].Exists {
		t.Errorf("RecentSites = %+v", recent)
	}
}

func TestOpenSiteRejectsNonSite(t *testing.T) {
	a, _ := newTestApp(t)
	_, err := a.app.OpenSite(t.TempDir())
	if errCode(err) != "site.unknown" {
		t.Errorf("err = %v", err)
	}
	if _, err := a.app.OpenSite(filepath.Join(t.TempDir(), "missing")); errCode(err) != "site.path" {
		t.Errorf("err = %v", err)
	}
}

func TestListPostsAndDrafts(t *testing.T) {
	a, _ := newTestApp(t)
	list, err := a.posts.List()
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]PostSummary{}
	for _, p := range list {
		byPath[p.Path] = p
	}
	p, ok := byPath["source/_posts/2025年终总结.md"]
	if !ok {
		t.Fatalf("post missing from list: %+v", list)
	}
	if p.Title != "2025年终总结" || p.Date != "2025-12-28 14:16:39" || p.Draft {
		t.Errorf("summary = %+v", p)
	}
	if len(p.Tags) != 1 || p.Tags[0] != "芜杂心绪" {
		t.Errorf("Tags = %v", p.Tags)
	}
	if p.URL != "/2025/12/28/2025年终总结/" {
		t.Errorf("URL = %q", p.URL)
	}
	if p.Words == 0 || p.Excerpt == "" {
		t.Errorf("Words = %d Excerpt = %q", p.Words, p.Excerpt)
	}
	d, ok := byPath["source/_drafts/my-draft.md"]
	if !ok || !d.Draft || d.URL != "" {
		t.Errorf("draft = %+v (found %v)", d, ok)
	}
}

func TestGetAndSaveRoundTrip(t *testing.T) {
	a, root := newTestApp(t)
	const rel = "source/_posts/2025年终总结.md"
	orig := readFile(t, root, rel)
	d, err := a.posts.Get(rel)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "2025年终总结" || !strings.Contains(d.Body, "正文第一段。") {
		t.Errorf("detail = %+v", d)
	}
	if d.ContentHash == "" {
		t.Error("ContentHash is empty")
	}

	// Saving the unchanged state is a no-op.
	noop, err := a.posts.Save(SavePostRequest{
		Path: rel, ContentHash: d.ContentHash, Title: d.Title, Description: d.Description, Date: d.Date,
		Tags: d.Tags, Categories: d.Categories, TOC: d.TOC, Published: d.Published, Extra: d.Extra, Body: d.Body,
	})
	if err != nil {
		t.Fatal(err)
	}
	if readFile(t, root, rel) != orig {
		t.Error("no-op save changed the file")
	}

	// Editing the body keeps the front matter byte-for-byte.
	edited, err := a.posts.Save(SavePostRequest{
		Path: rel, ContentHash: noop.ContentHash, Title: d.Title, Description: d.Description, Date: d.Date,
		Tags: d.Tags, Categories: d.Categories, TOC: d.TOC, Published: d.Published, Extra: d.Extra,
		Body: "\n新正文。\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if edited.Body != "\n新正文。\n" || edited.Title != "2025年终总结" {
		t.Errorf("edited = %+v", edited)
	}
	raw := readFile(t, root, rel)
	wantHead := orig[:strings.Index(orig, "正文第一段")]
	if !strings.HasPrefix(raw, wantHead) {
		t.Errorf("front matter changed:\n%q", raw)
	}

	// Changing the title updates only that line.
	edited2, err := a.posts.Save(SavePostRequest{
		Path: rel, ContentHash: edited.ContentHash, Title: "新的标题", Description: edited.Description, Date: edited.Date,
		Tags: edited.Tags, Categories: edited.Categories, TOC: edited.TOC, Published: edited.Published, Extra: edited.Extra, Body: edited.Body,
	})
	if err != nil {
		t.Fatal(err)
	}
	if edited2.Title != "新的标题" {
		t.Errorf("Title = %q", edited2.Title)
	}
	raw = readFile(t, root, rel)
	if !strings.Contains(raw, "title: 新的标题\n") || !strings.Contains(raw, "description: '自己主观的总结一下就要结束的2025'\n") {
		t.Errorf("raw = %q", raw)
	}
}

func TestSaveDetectsExternalChange(t *testing.T) {
	a, root := newTestApp(t)
	const rel = "source/_posts/hello.md"
	d, err := a.posts.Get(rel)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, rel, readFile(t, root, rel)+"\nexternal edit\n")
	_, err = a.posts.Save(SavePostRequest{Path: rel, ContentHash: d.ContentHash, Title: d.Title, Body: "x"})
	if errCode(err) != "post.conflict" {
		t.Fatalf("err = %v, want post.conflict", err)
	}
}

func TestSaveExtrasAndFields(t *testing.T) {
	a, root := newTestApp(t)
	const rel = "source/_posts/hello.md"
	d, err := a.posts.Get(rel)
	if err != nil {
		t.Fatal(err)
	}
	toc := true
	got, err := a.posts.Save(SavePostRequest{
		Path: rel, ContentHash: d.ContentHash, Title: "Hello", Date: d.Date, TOC: &toc, Body: d.Body,
		Extra: []post.Extra{{Key: "cover", Raw: "/images/a.png"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := readFile(t, root, rel)
	if !strings.Contains(raw, "toc: true\n") || !strings.Contains(raw, "cover: /images/a.png\n") {
		t.Errorf("raw = %q", raw)
	}
	if len(got.Extra) != 1 || got.Extra[0].Key != "cover" {
		t.Errorf("Extra = %+v", got.Extra)
	}

	// Invalid raw YAML is rejected without touching the file.
	_, err = a.posts.Save(SavePostRequest{
		Path: rel, ContentHash: got.ContentHash, Title: "Hello", Date: d.Date, TOC: &toc, Body: d.Body,
		Extra: []post.Extra{{Key: "bad", Raw: "[unclosed"}},
	})
	if errCode(err) != "post.extra" {
		t.Errorf("err = %v, want post.extra", err)
	}
	if readFile(t, root, rel) != raw {
		t.Error("file changed by a failed save")
	}

	// Removing the extra deletes it.
	got2, err := a.posts.Save(SavePostRequest{Path: rel, ContentHash: got.ContentHash, Title: "Hello", Date: d.Date, TOC: &toc, Body: d.Body})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readFile(t, root, rel), "cover:") {
		t.Error("cover was not removed")
	}
	if len(got2.Extra) != 0 {
		t.Errorf("Extra = %+v", got2.Extra)
	}
}

func TestSaveIntoFileWithoutFrontMatter(t *testing.T) {
	a, root := newTestApp(t)
	const rel = "source/_posts/plain.md"
	writeFile(t, root, rel, "# Plain\n\njust text\n")
	d, err := a.posts.Get(rel)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "" || d.Body != "# Plain\n\njust text\n" {
		t.Errorf("detail = %+v", d)
	}
	got, err := a.posts.Save(SavePostRequest{Path: rel, ContentHash: d.ContentHash, Title: "Plain", Body: d.Body})
	if err != nil {
		t.Fatal(err)
	}
	raw := readFile(t, root, rel)
	want := "---\ntitle: Plain\n---\n# Plain\n\njust text\n"
	if raw != want {
		t.Errorf("raw = %q, want %q", raw, want)
	}
	if got.Title != "Plain" {
		t.Errorf("Title = %q", got.Title)
	}
}

func TestCreatePost(t *testing.T) {
	a, root := newTestApp(t)
	got, err := a.posts.Create(CreatePostRequest{Title: "新文章"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "source/_posts/新文章.md" || got.Draft {
		t.Errorf("created = %+v", got.PostSummary)
	}
	raw := readFile(t, root, got.Path)
	if !strings.Contains(raw, "title: 新文章") || !strings.Contains(raw, "toc: true") {
		t.Errorf("raw = %q", raw)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "新文章"}); errCode(err) != "post.exists" {
		t.Errorf("duplicate create: %v", err)
	}
	draft, err := a.posts.Create(CreatePostRequest{Title: "草稿文章", Layout: "draft"})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Path != "source/_drafts/草稿文章.md" || !draft.Draft {
		t.Errorf("draft = %+v", draft.PostSummary)
	}
}

func TestPreviewRenameAndRename(t *testing.T) {
	a, root := newTestApp(t)
	const rel = "source/_posts/2025年终总结.md"
	pv, err := a.posts.PreviewRename(RenameRequest{Path: rel, NewName: "2025年度总结.md"})
	if err != nil {
		t.Fatal(err)
	}
	if pv.NewPath != "source/_posts/2025年度总结.md" || !pv.URLKnown || !pv.URLChanged {
		t.Errorf("preview = %+v", pv)
	}
	if pv.OldURL != "/2025/12/28/2025年终总结/" || pv.NewURL != "/2025/12/28/2025年度总结/" {
		t.Errorf("URLs = %q -> %q", pv.OldURL, pv.NewURL)
	}
	if pv.Exists {
		t.Error("Exists = true for a free name")
	}

	// Renaming onto an existing file is refused.
	pv2, _ := a.posts.PreviewRename(RenameRequest{Path: rel, NewName: "hello.md"})
	if !pv2.Exists {
		t.Error("Exists = false for an existing file")
	}
	if _, err := a.posts.Rename(RenameRequest{Path: rel, NewName: "hello.md"}); errCode(err) != "post.exists" {
		t.Errorf("err = %v", err)
	}

	// Bad names are rejected with a problem message.
	for _, bad := range []string{"../evil.md", "", "a/b.md", "_hidden.md"} {
		pv3, _ := a.posts.PreviewRename(RenameRequest{Path: rel, NewName: bad})
		if pv3.Problem == "" {
			t.Errorf("name %q was accepted", bad)
		}
	}

	got, err := a.posts.Rename(RenameRequest{Path: rel, NewName: "2025年度总结"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "source/_posts/2025年度总结.md" {
		t.Errorf("renamed to %q", got.Path)
	}
	if _, err := os.Stat(filepath.Join(root, "source/_posts/2025年终总结.md")); !os.IsNotExist(err) {
		t.Error("old file still exists")
	}
}

func TestRenameWithFixedPermalinkDoesNotChangeURL(t *testing.T) {
	a, root := newTestApp(t)
	cfg := readFile(t, root, "_config.yml")
	writeFile(t, root, "_config.yml", strings.Replace(cfg, "permalink: :year/:month/:day/:title/", "permalink: :year/:month/:day/", 1))
	pv, err := a.posts.PreviewRename(RenameRequest{Path: "source/_posts/hello.md", NewName: "hello2.md"})
	if err != nil {
		t.Fatal(err)
	}
	if pv.URLChanged || pv.OldURL != "/2025/01/02/" {
		t.Errorf("preview = %+v", pv)
	}
}

func TestDeleteMovesToTrash(t *testing.T) {
	t.Setenv("INKDESK_NO_TRASH", "1")
	a, root := newTestApp(t)
	const rel = "source/_posts/hello.md"
	where, err := a.posts.Delete(rel)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
		t.Error("file still exists after delete")
	}
	b, err := os.ReadFile(where)
	if err != nil || !strings.Contains(string(b), "Hello body.") {
		t.Errorf("trashed file = %q, %v", b, err)
	}
	if _, err := a.posts.Delete("../outside.md"); errCode(err) != "path.invalid" {
		t.Errorf("err = %v", err)
	}
}

func TestPublishDraft(t *testing.T) {
	a, root := newTestApp(t)
	got, err := a.posts.Publish("source/_drafts/my-draft.md")
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "source/_posts/my-draft.md" || got.Draft {
		t.Errorf("published = %+v", got.PostSummary)
	}
	if _, err := os.Stat(filepath.Join(root, "source/_drafts/my-draft.md")); !os.IsNotExist(err) {
		t.Error("draft still in _drafts")
	}
	// Publishing a non-draft is refused.
	if _, err := a.posts.Publish(got.Path); errCode(err) != "post.publish" {
		t.Errorf("err = %v", err)
	}
}

func TestPostPathsAreConfined(t *testing.T) {
	a, _ := newTestApp(t)
	for _, bad := range []string{"../_config.yml", "_config.yml", "source/_posts/../_config.yml", "/etc/passwd"} {
		if _, err := a.posts.Get(bad); err == nil {
			t.Errorf("Get(%q) succeeded", bad)
		}
		if _, err := a.posts.Delete(bad); err == nil {
			t.Errorf("Delete(%q) succeeded", bad)
		}
	}
}
