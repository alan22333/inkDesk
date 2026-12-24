package hexo

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/post"
	"gopkg.in/yaml.v3"
)

// newSite builds a minimal Hexo site root from the fixtures: the real
// _config.yml, the real NexT theme config and the real scaffolds.
func newSite(t *testing.T, siteConfig string) string {
	t.Helper()
	root := t.TempDir()
	if siteConfig == "" {
		siteConfig = readFixture(t, "site_config.yml")
	}
	writeFile(t, root, "_config.yml", siteConfig)
	writeFile(t, root, "package.json", `{"name":"hexo-site","hexo":{"version":"7.3.0"},"dependencies":{"hexo":"^7.0.0"}}`)
	writeFile(t, root, "themes/next/_config.yml", readFixture(t, "next_config.yml"))
	for _, name := range []string{"post.md", "draft.md", "page.md"} {
		writeFile(t, root, "scaffolds/"+name, readFixture(t, "scaffolds/"+name))
	}
	return root
}

func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", filepath.FromSlash(name)))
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

var hexoEngine = &Hexo{}

func TestDetect(t *testing.T) {
	if !hexoEngine.Detect(newSite(t, "")) {
		t.Error("a Hexo site was not detected")
	}
	if hexoEngine.Detect(t.TempDir()) {
		t.Error("an empty directory was detected as a Hexo site")
	}
	// package.json without hexo
	noHexo := t.TempDir()
	writeFile(t, noHexo, "_config.yml", "title: x\n")
	writeFile(t, noHexo, "package.json", `{"name":"other","dependencies":{"express":"^4.0.0"}}`)
	if hexoEngine.Detect(noHexo) {
		t.Error("a folder without Hexo dependencies was detected as a Hexo site")
	}
	// hexo package.json, but no _config.yml
	noConfig := t.TempDir()
	writeFile(t, noConfig, "package.json", `{"dependencies":{"hexo":"^7.0.0"}}`)
	if hexoEngine.Detect(noConfig) {
		t.Error("a folder without _config.yml was detected as a Hexo site")
	}
}

func TestPaths(t *testing.T) {
	root := newSite(t, "")
	got := hexoEngine.Paths(root)
	want := engine.Paths{
		SiteConfig:  "_config.yml",
		SourceDir:   "source",
		Posts:       "source/_posts",
		Drafts:      "source/_drafts",
		PublicDir:   "public",
		ThemeDir:    "themes/next",
		ThemeConfig: "themes/next/_config.yml",
		Scaffolds:   "scaffolds",
		Images:      "source/images",
	}
	if got != want {
		t.Errorf("Paths = %+v\nwant    %+v", got, want)
	}
}

func TestPathsCustomSourceDir(t *testing.T) {
	root := newSite(t, "source_dir: blog\npublic_dir: dist\ntheme: other\n")
	got := hexoEngine.Paths(root)
	if got.SourceDir != "blog" || got.Posts != "blog/_posts" || got.Drafts != "blog/_drafts" || got.PublicDir != "dist" {
		t.Errorf("Paths = %+v", got)
	}
	if got.Images != "blog/images" {
		t.Errorf("Images = %q", got.Images)
	}
	// themes/other does not exist, so there is no theme directory or config.
	if got.ThemeDir != "" || got.ThemeConfig != "" {
		t.Errorf("ThemeDir = %q, ThemeConfig = %q", got.ThemeDir, got.ThemeConfig)
	}
}

func TestPathsThemeFromNodeModules(t *testing.T) {
	root := newSite(t, "theme: foo\n")
	writeFile(t, root, "node_modules/hexo-theme-foo/_config.yml", "a: 1\n")
	got := hexoEngine.Paths(root)
	if got.ThemeDir != "node_modules/hexo-theme-foo" || got.ThemeConfig != "node_modules/hexo-theme-foo/_config.yml" {
		t.Errorf("ThemeDir = %q, ThemeConfig = %q", got.ThemeDir, got.ThemeConfig)
	}
}

func TestSlugize(t *testing.T) {
	cases := []struct {
		in, want string
		depth    int // filename_case: 0 none, 1 lower, 2 upper
	}{
		{"测试标题: 副标题", "测试标题-副标题", 0},
		{"My Draft Post", "My-Draft-Post", 0},
		{"  Hello!! World  ", "Hello-World", 0},
		{"café crème", "cafe-creme", 0},
		{"a--b", "a-b", 0},
		{"2025年终总结", "2025年终总结", 0},
		{"C++ 入门 / 教程", "C-入门-教程", 0},
		{"---", "", 0},
		{"Hello World", "hello-world", 1},
		{"Hello World", "HELLO-WORLD", 2},
		{"__init__ method", "init-method", 0},
		{"a\tb\nc", "abc", 0}, // hexo removes control chars before replacing whitespace
	}
	for _, c := range cases {
		if got := slugize(c.in, c.depth); got != c.want {
			t.Errorf("slugize(%q, %d) = %q, want %q", c.in, c.depth, got, c.want)
		}
	}
}

var testDate = time.Date(2025, 1, 2, 3, 4, 5, 0, time.Local)

func TestNewPost(t *testing.T) {
	root := newSite(t, "")
	got, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "测试标题: 副标题", Date: testDate})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "source/_posts/测试标题-副标题.md" {
		t.Errorf("Path = %q", got.Path)
	}
	want := `---
title: '测试标题: 副标题'
description: ''
date: 2025-01-02 03:04:05
tags: []
categories:
toc: true
---
`
	if string(got.Content) != want {
		t.Errorf("Content =\n%s\nwant:\n%s", got.Content, want)
	}
	p, err := post.Parse(got.Content)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "测试标题: 副标题" || p.Date != "2025-01-02 03:04:05" || p.TOC == nil || !*p.TOC {
		t.Errorf("parsed = %+v", p)
	}
}

func TestNewPostDraft(t *testing.T) {
	root := newSite(t, "")
	got, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "My Draft Post", Layout: "draft", Date: testDate})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "source/_drafts/My-Draft-Post.md" {
		t.Errorf("Path = %q", got.Path)
	}
	want := "---\ntitle: My Draft Post\ntags:\n---\n"
	if string(got.Content) != want {
		t.Errorf("Content = %q, want %q", got.Content, want)
	}
}

func TestNewPostPage(t *testing.T) {
	root := newSite(t, "")
	got, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "about2", Layout: "page", Date: testDate})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "source/about2/index.md" {
		t.Errorf("Path = %q", got.Path)
	}
	want := "---\ntitle: about2\ndate: 2025-01-02 03:04:05\n---\n"
	if string(got.Content) != want {
		t.Errorf("Content = %q, want %q", got.Content, want)
	}
}

func TestNewPostUsesNewPostName(t *testing.T) {
	root := newSite(t, "new_post_name: :year-:month-:day-:title.md\nfilename_case: 1\nsource_dir: blog\n")
	got, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "Hello World", Date: testDate})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "blog/_posts/2025-01-02-hello-world.md" {
		t.Errorf("Path = %q", got.Path)
	}
}

func TestNewPostHashToken(t *testing.T) {
	root := newSite(t, "new_post_name: :hash-:title.md\n")
	got, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "Hello", Date: testDate})
	if err != nil {
		t.Fatal(err)
	}
	h := sha1.Sum([]byte("Hello" + strconv.FormatInt(testDate.Unix(), 10)))
	want := "source/_posts/" + hex.EncodeToString(h[:])[:12] + "-Hello.md"
	if got.Path != want {
		t.Errorf("Path = %q, want %q", got.Path, want)
	}
}

func TestNewPostWithoutScaffolds(t *testing.T) {
	root := newSite(t, "")
	if err := os.RemoveAll(filepath.Join(root, "scaffolds")); err != nil {
		t.Fatal(err)
	}
	got, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "Hello", Date: testDate})
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nlayout: post\ntitle: Hello\ndate: 2025-01-02 03:04:05\ntags:\n---\n"
	if string(got.Content) != want {
		t.Errorf("Content = %q, want %q", got.Content, want)
	}
}

func TestNewPostRejectsEmptyTitle(t *testing.T) {
	root := newSite(t, "")
	if _, err := hexoEngine.NewPost(root, engine.NewPostRequest{Title: "   ", Date: testDate}); err == nil {
		t.Fatal("want error for an empty title")
	}
}

func TestPostURL(t *testing.T) {
	root := newSite(t, "")
	ref := engine.PostRef{Title: "2025年终总结", Date: "2025-12-28 14:16:39"}
	got, err := hexoEngine.PostURL(root, "source/_posts/2025年终总结.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/2025/12/28/2025年终总结/" {
		t.Errorf("PostURL = %q", got)
	}
	// Renaming the file changes the URL because permalink uses :title.
	renamed, err := hexoEngine.PostURL(root, "source/_posts/新名字.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	if renamed != "/2025/12/28/新名字/" || renamed == got {
		t.Errorf("renamed URL = %q", renamed)
	}
}

func TestPostURLPages(t *testing.T) {
	root := newSite(t, "")
	cases := map[string]string{
		"source/about/index.md":       "/about/",
		"source/新的页面/index.md":        "/新的页面/",
		"source/about/index.markdown": "/about/",
		"source/foo.md":               "/foo.html",
		"source/foo.markdown":         "/foo.html",
		"source/index.md":             "/",
	}
	for rel, want := range cases {
		got, err := hexoEngine.PostURL(root, rel, engine.PostRef{})
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		if got != want {
			t.Errorf("PostURL(%q) = %q, want %q", rel, got, want)
		}
	}
	// Things that look like pages but live in reserved folders stay posts.
	if got, err := hexoEngine.PostURL(root, "source/_posts/x.md", engine.PostRef{Title: "x", Date: "2025-01-02 03:04:05"}); err != nil || got != "/2025/01/02/x/" {
		t.Errorf("post in _posts = %q, err %v", got, err)
	}
	if got, err := hexoEngine.PostURL(root, "source/images/pic.md", engine.PostRef{}); err != nil || got != "/images/pic.html" {
		t.Errorf("markdown under images = %q, err %v", got, err)
	}
}

func TestPostURLPagesWithRoot(t *testing.T) {
	root := newSite(t, "url: https://example.com/blog\n")
	got, err := hexoEngine.PostURL(root, "source/about/index.md", engine.PostRef{})
	if err != nil {
		t.Fatal(err)
	}
	if got != "/blog/about/" {
		t.Errorf("PostURL = %q", got)
	}
}

func TestPostURLUsesSiteTimezone(t *testing.T) {
	root := newSite(t, "")
	ref := engine.PostRef{Title: "x", Date: "2025-12-28T20:00:00Z"} // 04:00 on the 29th in Shanghai
	got, err := hexoEngine.PostURL(root, "source/_posts/x.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/2025/12/29/x/" {
		t.Errorf("PostURL = %q", got)
	}
}

func TestPostURLScaffoldCreatedPost(t *testing.T) {
	root := newSite(t, "")
	ref := engine.PostRef{Title: "My Post", Date: "2025-06-07 08:09:10"}
	got, err := hexoEngine.PostURL(root, "source/_posts/My-Post.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/2025/06/07/My-Post/" {
		t.Errorf("PostURL = %q", got)
	}
}

func TestPostURLPermalinkWithoutTitleDoesNotChange(t *testing.T) {
	root := newSite(t, "permalink: :year/:month/:day/\n")
	ref := engine.PostRef{Title: "x", Date: "2025-12-28 14:16:39"}
	a, err := hexoEngine.PostURL(root, "source/_posts/a.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := hexoEngine.PostURL(root, "source/_posts/b.md", ref)
	if a != "/2025/12/28/" || a != b {
		t.Errorf("a = %q, b = %q", a, b)
	}
}

func TestPostURLTokens(t *testing.T) {
	root := newSite(t, "permalink: :category/:post_title/:i_month/:i_day/:name/\n")
	ref := engine.PostRef{Title: "Hello World", Date: "2025-03-04 05:06:07", Categories: []string{"技术", "Go"}}
	got, err := hexoEngine.PostURL(root, "source/_posts/my-slug.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/技术/Go/hello-world/3/4/my-slug/" {
		t.Errorf("PostURL = %q", got)
	}
}

func TestPostURLNoCategoriesUsesDefault(t *testing.T) {
	root := newSite(t, "permalink: :category/:title/\n")
	got, err := hexoEngine.PostURL(root, "source/_posts/x.md", engine.PostRef{Title: "x", Date: "2025-03-04 05:06:07"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "/uncategorized/x/" {
		t.Errorf("PostURL = %q", got)
	}
}

func TestPostURLBadDate(t *testing.T) {
	root := newSite(t, "")
	if _, err := hexoEngine.PostURL(root, "source/_posts/x.md", engine.PostRef{Title: "x", Date: ""}); err == nil {
		t.Fatal("want error for a missing date")
	}
}

func TestPostURLUnknownToken(t *testing.T) {
	root := newSite(t, "permalink: :nonsense/:title/\n")
	if _, err := hexoEngine.PostURL(root, "source/_posts/x.md", engine.PostRef{Title: "x", Date: "2025-03-04 05:06:07"}); err == nil {
		t.Fatal("want error for an unknown permalink token")
	}
}

func TestFrontMatterSchema(t *testing.T) {
	fields := hexoEngine.FrontMatter()
	byKey := map[string]engine.FrontMatterField{}
	for _, f := range fields {
		byKey[f.Key] = f
	}
	for _, key := range []string{"title", "description", "date", "tags", "categories", "toc", "published"} {
		f, ok := byKey[key]
		if !ok {
			t.Errorf("missing front matter field %q", key)
			continue
		}
		if f.Label == "" || f.Type == "" {
			t.Errorf("%q = %+v", key, f)
		}
	}
	for _, key := range []string{"title", "description", "date", "tags", "categories", "toc"} {
		if !byKey[key].Quick {
			t.Errorf("%q should be a quick field", key)
		}
	}
	if byKey["published"].Quick {
		t.Error("published should not be a quick field")
	}
	if byKey["tags"].Type != engine.TypeList || byKey["toc"].Type != engine.TypeBool || byKey["date"].Type != engine.TypeString {
		t.Errorf("types: tags=%s toc=%s date=%s", byKey["tags"].Type, byKey["toc"].Type, byKey["date"].Type)
	}
}

func TestConfigSchemasMatchRealFiles(t *testing.T) {
	root := newSite(t, "")
	schemas := hexoEngine.ConfigSchemas(root)
	if len(schemas) != 2 {
		t.Fatalf("got %d schemas, want site + theme", len(schemas))
	}
	files := map[string]string{
		"site":  readFixture(t, "site_config.yml"),
		"theme": readFixture(t, "next_config.yml"),
	}
	for _, s := range schemas {
		src, ok := files[s.ID]
		if !ok {
			t.Errorf("unexpected schema %q", s.ID)
			continue
		}
		if s.Label == "" || s.File == "" {
			t.Errorf("schema %q: Label=%q File=%q", s.ID, s.Label, s.File)
		}
		if s.ID == "site" && s.File != "_config.yml" {
			t.Errorf("site schema File = %q", s.File)
		}
		if s.ID == "theme" && s.File != "themes/next/_config.yml" {
			t.Errorf("theme schema File = %q", s.File)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
			t.Fatal(err)
		}
		n := len(s.Groups)
		fcount := 0
		for _, g := range s.Groups {
			if g.Label == "" {
				t.Errorf("schema %q has a group without a label", s.ID)
			}
			for _, f := range g.Fields {
				fcount++
				node := lookupNode(&doc, f.Path)
				if f.Label == "" || f.Type == "" || len(f.Path) == 0 {
					t.Errorf("%s %v: incomplete field %+v", s.ID, f.Path, f)
					continue
				}
				if node == nil {
					t.Errorf("%s: field %v does not exist in the real config", s.ID, f.Path)
					continue
				}
				if err := checkFieldType(f, node); err != nil {
					t.Errorf("%s %v (%s): %v", s.ID, f.Path, f.Type, err)
				}
				if f.Type == engine.TypeSelect && len(f.Options) == 0 {
					t.Errorf("%s %v: select without options", s.ID, f.Path)
				}
			}
		}
		if n == 0 || fcount == 0 {
			t.Errorf("schema %q has no groups or fields", s.ID)
		}
	}
}

func TestConfigSchemasNoThemeConfig(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "_config.yml", "title: x\ntheme: none\n")
	schemas := hexoEngine.ConfigSchemas(root)
	if len(schemas) != 1 || schemas[0].ID != "site" {
		t.Errorf("schemas = %+v", schemas)
	}
}

func lookupNode(doc *yaml.Node, path []string) *yaml.Node {
	cur := doc
	if cur.Kind == yaml.DocumentNode {
		if len(cur.Content) == 0 {
			return nil
		}
		cur = cur.Content[0]
	}
	for _, key := range path {
		if cur.Kind != yaml.MappingNode {
			return nil
		}
		found := false
		for i := 0; i+1 < len(cur.Content); i += 2 {
			if cur.Content[i].Value == key {
				cur = cur.Content[i+1]
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return cur
}

func checkFieldType(f engine.Field, n *yaml.Node) error {
	isNull := n.Tag == "!!null"
	switch f.Type {
	case engine.TypeBool:
		if !isNull && n.Tag != "!!bool" {
			return fmt.Errorf("value is %s, not a bool", n.Tag)
		}
	case engine.TypeNumber:
		if !isNull && n.Tag != "!!int" && n.Tag != "!!float" {
			return fmt.Errorf("value is %s, not a number", n.Tag)
		}
	case engine.TypeString, engine.TypeText, engine.TypeSelect:
		if n.Kind != yaml.ScalarNode {
			return fmt.Errorf("value is not a scalar")
		}
		if n.Tag == "!!bool" || n.Tag == "!!int" || n.Tag == "!!float" {
			return fmt.Errorf("value is %s, not text", n.Tag)
		}
	case engine.TypeList:
		if n.Kind != yaml.SequenceNode {
			return fmt.Errorf("value is not a list")
		}
	case engine.TypeMap:
		if n.Kind != yaml.MappingNode {
			return fmt.Errorf("value is not a mapping")
		}
	}
	return nil
}

func TestPreviewCommand(t *testing.T) {
	if _, err := findNode(); err != nil {
		t.Skip("node is not installed on this machine")
	}
	root := newSite(t, "")
	writeFile(t, root, "node_modules/hexo/bin/hexo", "#!/usr/bin/env node\n")
	cmd, err := hexoEngine.PreviewCommand(root, 4001, false)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Dir != root {
		t.Errorf("Dir = %q", cmd.Dir)
	}
	wantBin := filepath.Join(root, "node_modules", "hexo", "bin", "hexo")
	if len(cmd.Args) < 2 || cmd.Args[0] != wantBin {
		t.Fatalf("Args = %#v", cmd.Args)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, want := range []string{"server", "-p 4001", "-i 127.0.0.1"} {
		if !strings.Contains(joined, want) {
			t.Errorf("Args %q missing %q", joined, want)
		}
	}
	if strings.Contains(joined, "--draft") {
		t.Errorf("Args %q should not include drafts by default", joined)
	}
	if !strings.Contains(cmd.Path, "node") {
		t.Errorf("Path = %q, want the node executable", cmd.Path)
	}
	envJoined := strings.Join(cmd.Env, "\n")
	if !strings.Contains(envJoined, "PATH=") {
		t.Errorf("Env %v does not pass PATH", cmd.Env)
	}
	drafts, err := hexoEngine.PreviewCommand(root, 4001, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(drafts.Args, " "); !strings.Contains(got, "--draft") {
		t.Errorf("Args %q missing --draft", got)
	}
}

func TestBuildAndCleanCommand(t *testing.T) {
	if _, err := findNode(); err != nil {
		t.Skip("node is not installed on this machine")
	}
	root := newSite(t, "")
	writeFile(t, root, "node_modules/hexo/bin/hexo", "#!/usr/bin/env node\n")
	build, err := hexoEngine.BuildCommand(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(strings.Join(build.Args, " "), " generate") {
		t.Errorf("build Args = %v", build.Args)
	}
	clean, err := hexoEngine.CleanCommand(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(strings.Join(clean.Args, " "), " clean") {
		t.Errorf("clean Args = %v", clean.Args)
	}
}

func TestCommandWithoutDependencies(t *testing.T) {
	root := newSite(t, "")
	_, err := hexoEngine.BuildCommand(root)
	if err == nil {
		t.Fatal("want an error when node_modules is missing")
	}
	if !strings.Contains(err.Error(), "npm install") {
		t.Errorf("error should tell the user to run npm install: %v", err)
	}
}

// TestCorpusPostURL checks the URL computation against the pages a real
// blog has already built. Set INKDESK_TEST_BLOG to the blog root to enable
// it; nothing is written.
func TestCorpusPostURL(t *testing.T) {
	root := os.Getenv("INKDESK_TEST_BLOG")
	if root == "" {
		t.Skip("set INKDESK_TEST_BLOG to a blog root to run this")
	}
	if _, err := os.Stat(filepath.Join(root, "public", "index.html")); err != nil {
		t.Skip("the blog has no built public/ folder")
	}
	paths := hexoEngine.Paths(root)
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(paths.Posts)))
	if err != nil {
		t.Fatal(err)
	}
	checked, skipped := 0, 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(paths.Posts), e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		p, err := post.Parse(raw)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		urlStr, err := hexoEngine.PostURL(root, paths.Posts+"/"+e.Name(), engine.PostRef{Title: p.Title, Date: p.Date, Categories: p.Categories})
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		page := filepath.Join(root, "public", filepath.FromSlash(strings.TrimPrefix(urlStr, "/")), "index.html")
		if _, err := os.Stat(page); err != nil {
			// The built output may predate some posts; report only when the
			// page for that post is clearly missing.
			t.Logf("%s: built page not found at %s", e.Name(), filepath.ToSlash(urlStr))
			skipped++
			continue
		}
		checked++
	}
	t.Logf("%d posts matched a built page, %d not found in public/", checked, skipped)
	if checked == 0 {
		t.Error("no post URL matched a built page")
	}
}

func TestCorpusPageURL(t *testing.T) {
	root := os.Getenv("INKDESK_TEST_BLOG")
	if root == "" {
		t.Skip("set INKDESK_TEST_BLOG to a blog root to run this")
	}
	if _, err := os.Stat(filepath.Join(root, "public", "index.html")); err != nil {
		t.Skip("the blog has no built public/ folder")
	}
	paths := hexoEngine.Paths(root)
	checked := 0
	err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(paths.SourceDir)), func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != filepath.Join(root, filepath.FromSlash(paths.SourceDir)) && (strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, "_") || !strings.HasSuffix(name, ".md") {
			return nil
		}
		relOS, err := filepath.Rel(root, p)
		if err != nil {
			return nil
		}
		rel := filepath.ToSlash(relOS)
		urlStr, err := hexoEngine.PostURL(root, rel, engine.PostRef{})
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			return nil
		}
		out := filepath.Join(root, "public", filepath.FromSlash(strings.TrimPrefix(urlStr, "/")), "index.html")
		if _, err := os.Stat(out); err != nil {
			t.Logf("%s: built page not found at %s", rel, urlStr)
			return nil
		}
		checked++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d pages matched a built page", checked)
	if checked == 0 {
		t.Error("no page URL matched a built page")
	}
}

func TestSiteURL(t *testing.T) {
	root := newSite(t, "")
	if got := hexoEngine.SiteURL(root); got != "https://alan-blog.netlify.app" {
		t.Errorf("SiteURL = %q", got)
	}
	root2 := newSite(t, "url: https://example.com/blog/\n")
	if got := hexoEngine.SiteURL(root2); got != "https://example.com/blog" {
		t.Errorf("SiteURL = %q", got)
	}
}

func TestHealth(t *testing.T) {
	root := newSite(t, "")
	writeFile(t, root, "node_modules/hexo/bin/hexo", "#!/usr/bin/env node\n")
	issues := hexoEngine.Health(root)
	if _, err := findNode(); err != nil {
		// node is not installed on this machine: node-missing is expected.
		found := false
		for _, i := range issues {
			if i == "node-missing" {
				found = true
			}
		}
		if !found {
			t.Errorf("issues = %v, want node-missing", issues)
		}
	} else if len(issues) != 0 {
		t.Errorf("issues = %v, want none", issues)
	}
	// Without node_modules the Hexo dependency is reported missing.
	empty := newSite(t, "")
	issues = hexoEngine.Health(empty)
	found := false
	for _, i := range issues {
		if i == "hexo-deps-missing" {
			found = true
		}
	}
	if !found {
		t.Errorf("issues = %v, want hexo-deps-missing", issues)
	}
}

func TestDeployCommand(t *testing.T) {
	if _, err := findNode(); err != nil {
		t.Skip("node is not installed on this machine")
	}
	root := newSite(t, "")
	writeFile(t, root, "node_modules/hexo/bin/hexo", "#!/usr/bin/env node\n")
	if _, err := hexoEngine.DeployCommand(root); err == nil {
		t.Fatal("want error when deploy.type is empty")
	}
	root2 := newSite(t, "deploy:\n  type: git\n")
	writeFile(t, root2, "node_modules/hexo/bin/hexo", "#!/usr/bin/env node\n")
	cmd, err := hexoEngine.DeployCommand(root2)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(strings.Join(cmd.Args, " "), " deploy") {
		t.Errorf("Args = %v", cmd.Args)
	}
}
