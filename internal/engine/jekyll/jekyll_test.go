package jekyll

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
)

func writeFile(t *testing.T, root, rel, content string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func newSite(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "_config.yml", "title: My Jekyll\nurl: https://example.com/\nbaseurl: /blog\npermalink: pretty\n", 0o644)
	writeFile(t, root, "Gemfile", "source 'https://rubygems.org'\ngem 'jekyll'\n", 0o644)
	writeFile(t, root, "_posts/2024-01-02-hello.md", "---\ntitle: Hello\ndate: 2024-01-02 10:00:00\ncategories: [Tech, Go]\n---\nbody\n", 0o644)
	writeFile(t, root, "_drafts/idea.md", "---\ntitle: Idea\ndate: 2024-03-04 10:00:00\n---\ndraft\n", 0o644)
	writeFile(t, root, "about.md", "---\ntitle: About\n---\nabout\n", 0o644)
	writeFile(t, root, "_layouts/default.html", "<html></html>", 0o644)
	return root
}

func TestDetectAndPaths(t *testing.T) {
	root := newSite(t)
	j := &Jekyll{}
	if !j.Detect(root) {
		t.Fatal("Detect = false")
	}
	if j.Detect(t.TempDir()) {
		t.Error("Detect accepted an empty directory")
	}
	p := j.Paths(root)
	if p.SiteConfig != "_config.yml" || p.Posts != "_posts" || p.Drafts != "_drafts" ||
		p.SourceDir != "." || p.PublicDir != "_site" || p.Images != "images" {
		t.Errorf("Paths = %+v", p)
	}
	if got := j.SiteURL(root); got != "https://example.com/blog" {
		t.Errorf("SiteURL = %q", got)
	}
	if l := j.ImageLayout(root, "images"); l.Dir != "images" || l.URLPrefix != "/images" {
		t.Errorf("ImageLayout = %+v", l)
	}
	schemas := j.ConfigSchemas(root)
	if len(schemas) != 1 || schemas[0].File != "_config.yml" || schemas[0].ID != "site" {
		t.Fatalf("schemas = %+v", schemas)
	}
}

func TestDetectRejectsHexo(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "_config.yml", "title: Hexo\n", 0o644)
	writeFile(t, root, "package.json", `{"dependencies":{"hexo":"^7.0.0"}}`, 0o644)
	writeFile(t, root, "source/_posts/a.md", "---\ntitle: A\n---\n", 0o644)
	if (&Jekyll{}).Detect(root) {
		t.Error("Jekyll Detect claimed a Hexo site")
	}
}

func TestPostURL(t *testing.T) {
	root := newSite(t)
	j := &Jekyll{}
	ref := engine.PostRef{Title: "Hello", Date: "2024-01-02 10:00:00", Categories: []string{"Tech", "Go"}}
	got, err := j.PostURL(root, "_posts/2024-01-02-hello.md", ref)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/tech/go/2024/01/02/hello/" {
		t.Errorf("pretty URL = %q", got)
	}
	if got, _ := j.PostURL(root, "about.md", ref); got != "/about.html" {
		t.Errorf("page URL = %q", got)
	}
	if got, _ := j.PostURL(root, "index.md", ref); got != "/" {
		t.Errorf("index URL = %q", got)
	}
	if got, _ := j.PostURL(root, "docs/index.md", ref); got != "/docs/" {
		t.Errorf("dir index URL = %q", got)
	}

	// Default (date) permalink.
	def := t.TempDir()
	writeFile(t, def, "_config.yml", "title: D\n", 0o644)
	writeFile(t, def, "_posts/2024-05-06-slug.md", "---\n---\n", 0o644)
	if got, _ := j.PostURL(def, "_posts/2024-05-06-slug.md", engine.PostRef{Date: "2024-05-06 00:00:00"}); got != "/2024/05/06/slug.html" {
		t.Errorf("default URL = %q", got)
	}
	// Custom pattern with no categories.
	custom := t.TempDir()
	writeFile(t, custom, "_config.yml", "permalink: /:year/:month/:title/\n", 0o644)
	writeFile(t, custom, "_posts/2024-05-06-slug.md", "---\n---\n", 0o644)
	if got, _ := j.PostURL(custom, "_posts/2024-05-06-slug.md", engine.PostRef{Date: "2024-05-06 00:00:00"}); got != "/2024/05/slug/" {
		t.Errorf("custom URL = %q", got)
	}
}

func TestNewPostAndDraftResolver(t *testing.T) {
	root := newSite(t)
	j := &Jekyll{}
	date := time.Date(2026, 12, 24, 17, 5, 6, 0, time.Local)
	res, err := j.NewPost(root, engine.NewPostRequest{Title: "Hello World", Layout: "post", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "_posts/2026-12-24-hello-world.md" {
		t.Errorf("post Path = %q", res.Path)
	}
	if !strings.Contains(string(res.Content), "title: Hello World") || !strings.Contains(string(res.Content), "layout: post") {
		t.Errorf("post content = %q", res.Content)
	}
	res, _ = j.NewPost(root, engine.NewPostRequest{Title: "Idea", Layout: "draft", Date: date})
	if res.Path != "_drafts/idea.md" {
		t.Errorf("draft Path = %q", res.Path)
	}
	res, _ = j.NewPost(root, engine.NewPostRequest{Title: "About", Layout: "page", Date: date})
	if res.Path != "about.md" || !strings.Contains(string(res.Content), "layout: page") {
		t.Errorf("page = %q %q", res.Path, res.Content)
	}
	pub, err := j.PublishedDraftPath(root, "_drafts/idea.md")
	if err != nil || pub != "_posts/2024-03-04-idea.md" {
		t.Errorf("PublishedDraftPath = %q, %v", pub, err)
	}
	// A draft that already has a date prefix keeps it.
	pub, _ = j.PublishedDraftPath(root, "_drafts/2025-01-02-x.md")
	if pub != "_posts/2025-01-02-x.md" {
		t.Errorf("dated draft publish path = %q", pub)
	}
	unpub, err := j.UnpublishedPostPath(root, "_posts/2024-01-02-hello.md")
	if err != nil || unpub != "_drafts/hello.md" {
		t.Errorf("UnpublishedPostPath = %q, %v", unpub, err)
	}
}

func TestCommandsAndClean(t *testing.T) {
	root := newSite(t)
	j := &Jekyll{}
	bin := t.TempDir()
	writeFile(t, bin, "bundle", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin)
	if issues := j.Health(root); len(issues) != 0 {
		t.Errorf("Health with bundle = %v", issues)
	}
	cmd, err := j.PreviewCommand(root, 4001, false)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != filepath.Join(bin, "bundle") {
		t.Errorf("Path = %q", cmd.Path)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, want := range []string{"exec jekyll serve", "--host 127.0.0.1", "--port 4001"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args %q missing %q", joined, want)
		}
	}
	if strings.Contains(joined, "--drafts") {
		t.Errorf("default preview includes drafts: %q", joined)
	}
	cmd, _ = j.PreviewCommand(root, 4001, true)
	if !strings.Contains(strings.Join(cmd.Args, " "), "--drafts") {
		t.Errorf("draft preview args = %v", cmd.Args)
	}
	build, err := j.BuildCommand(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(build.Args, " "); !strings.Contains(got, "exec jekyll build") {
		t.Errorf("build args = %q", got)
	}

	// Without a Gemfile, jekyll itself is used.
	plain := t.TempDir()
	writeFile(t, plain, "_config.yml", "title: P\n", 0o644)
	writeFile(t, bin, "jekyll", "#!/bin/sh\nexit 0\n", 0o755)
	cmd, err = j.BuildCommand(plain)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(cmd.Path) != "jekyll" || strings.Join(cmd.Args, " ") != "build" {
		t.Errorf("plain build = %q %v", cmd.Path, cmd.Args)
	}

	// Clean removes the destination and caches.
	writeFile(t, root, "_site/index.html", "<html>", 0o644)
	writeFile(t, root, ".jekyll-cache/Cache/x", "x", 0o644)
	writeFile(t, root, ".jekyll-metadata", "x", 0o644)
	if err := j.Clean(root); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"_site", ".jekyll-cache", ".jekyll-metadata"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s should be removed", gone)
		}
	}
	if _, err := j.DeployCommand(root); err == nil {
		t.Error("DeployCommand should explain it is unsupported")
	}
}
