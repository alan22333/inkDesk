package hugo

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
	writeFile(t, root, "hugo.toml", "baseURL = \"https://example.com/\"\ntitle = \"My Hugo\"\ntheme = \"ananke\"\n[permalinks]\n  posts = \"/:year/:month/:slug/\"\n", 0o644)
	writeFile(t, root, "content/posts/hello.md", "---\ntitle: Hello\n---\nbody\n", 0o644)
	writeFile(t, root, "content/about.md", "---\ntitle: About\n---\nabout\n", 0o644)
	writeFile(t, root, "archetypes/default.md", "---\ntitle: \"{{ .Title }}\"\ndate: {{ .Date }}\n---\n\n", 0o644)
	writeFile(t, root, "themes/ananke/hugo.toml", "name = \"ananke\"\n", 0o644)
	return root
}

func TestDetectAndPaths(t *testing.T) {
	root := newSite(t)
	h := &Hugo{}
	if !h.Detect(root) {
		t.Fatal("Detect = false")
	}
	if h.Detect(t.TempDir()) {
		t.Error("Detect accepted an empty directory")
	}
	p := h.Paths(root)
	if p.SiteConfig != "hugo.toml" || p.Posts != "content/posts" || p.SourceDir != "content" ||
		p.PublicDir != "public" || p.Drafts != "" || p.Scaffolds != "archetypes" {
		t.Errorf("Paths = %+v", p)
	}
	if p.ThemeDir != "themes/ananke" {
		t.Errorf("ThemeDir = %q", p.ThemeDir)
	}
	if h.SiteURL(root) != "https://example.com" {
		t.Errorf("SiteURL = %q", h.SiteURL(root))
	}
}

func TestDetectPrefersYAMLConfigAndPostsDirs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "hugo.yaml", "baseURL: https://blog.test/\ntitle: Y\n", 0o644)
	writeFile(t, root, "content/blog/one.md", "---\ntitle: One\n---\nx\n", 0o644)
	h := &Hugo{}
	if !h.Detect(root) {
		t.Fatal("Detect false for YAML config")
	}
	p := h.Paths(root)
	if p.SiteConfig != "hugo.yaml" || p.Posts != "content/blog" {
		t.Errorf("Paths = %+v", p)
	}
	schemas := h.ConfigSchemas(root)
	if len(schemas) < 1 || schemas[0].File != "hugo.yaml" || schemas[0].ID != "site" {
		t.Fatalf("schemas = %+v", schemas)
	}
	if got := h.HiddenRule(); got.Key != "draft" || !got.HiddenValue {
		t.Errorf("HiddenRule = %+v", got)
	}
	if l := h.ImageLayout(root, "images"); l.Dir != "static/images" || l.URLPrefix != "/images" {
		t.Errorf("ImageLayout = %+v", l)
	}
}

func TestPostURL(t *testing.T) {
	root := newSite(t)
	h := &Hugo{}
	// Permalink pattern for the posts section.
	got, err := h.PostURL(root, "content/posts/hello.md", engine.PostRef{Title: "Hello", Date: "2024-05-06 07:08:09"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "/2024/05/hello/" {
		t.Errorf("PostURL = %q", got)
	}
	// Pages outside the posts section use the content path.
	if got, _ := h.PostURL(root, "content/about.md", engine.PostRef{Title: "About"}); got != "/about/" {
		t.Errorf("page URL = %q", got)
	}
	// No pattern and uglyURLs.
	plain := t.TempDir()
	writeFile(t, plain, "hugo.yaml", "baseURL: https://x/\nuglyURLs: true\n", 0o644)
	writeFile(t, plain, "content/posts/a.md", "---\ntitle: A\n---\n", 0o644)
	if got, _ := h.PostURL(plain, "content/posts/a.md", engine.PostRef{}); got != "/posts/a.html" {
		t.Errorf("ugly URL = %q", got)
	}
}

func TestNewPost(t *testing.T) {
	root := newSite(t)
	h := &Hugo{}
	date := time.Date(2026, 12, 24, 17, 5, 6, 0, time.Local)
	res, err := h.NewPost(root, engine.NewPostRequest{Title: "Hello World", Layout: "post", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "content/posts/hello-world.md" {
		t.Errorf("Path = %q", res.Path)
	}
	text := string(res.Content)
	if !strings.Contains(text, "Hello World") || !strings.Contains(text, "2026-12-24T17:05:06") {
		t.Errorf("content = %q", text)
	}
	if strings.Contains(text, "{{") {
		t.Errorf("unrendered template: %q", text)
	}
	if strings.Contains(text, "draft: true") {
		t.Errorf("post marked as draft: %q", text)
	}
	res, err = h.NewPost(root, engine.NewPostRequest{Title: "Draft Idea", Layout: "draft", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "content/posts/draft-idea.md" || !strings.Contains(string(res.Content), "draft: true") {
		t.Errorf("draft = %q %q", res.Path, res.Content)
	}
	res, err = h.NewPost(root, engine.NewPostRequest{Title: "About Me", Layout: "page", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "content/about-me.md" {
		t.Errorf("page Path = %q", res.Path)
	}

	// A TOML archetype falls back to the built-in YAML template.
	tomlRoot := newSite(t)
	writeFile(t, tomlRoot, "archetypes/default.md", "+++\ntitle = \"{{ .Title }}\"\n+++\n", 0o644)
	res, err = h.NewPost(tomlRoot, engine.NewPostRequest{Title: "Fallback", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(res.Content), "---\n") || !strings.Contains(string(res.Content), "Fallback") {
		t.Errorf("fallback content = %q", res.Content)
	}
}

func TestCommandsAndHealth(t *testing.T) {
	root := newSite(t)
	h := &Hugo{}
	// Empty PATH: without a system-wide Hugo the health check reports it.
	t.Setenv("PATH", t.TempDir())
	systemHugo := false
	for _, p := range []string{"/opt/homebrew/bin/hugo", "/usr/local/bin/hugo", "/usr/bin/hugo"} {
		if _, err := os.Stat(p); err == nil {
			systemHugo = true
		}
	}
	if !systemHugo {
		if issues := h.Health(root); len(issues) != 1 || issues[0] != "hugo-missing" {
			t.Errorf("Health without hugo = %v", issues)
		}
		if _, err := h.PreviewCommand(root, 4001, false); err == nil {
			t.Error("PreviewCommand succeeded without hugo")
		}
	}
	bin := t.TempDir()
	writeFile(t, bin, "hugo", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin)
	if issues := h.Health(root); len(issues) != 0 {
		t.Errorf("Health with hugo = %v", issues)
	}
	cmd, err := h.PreviewCommand(root, 4001, false)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, want := range []string{"server", "--bind 127.0.0.1", "--port 4001"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args %q missing %q", joined, want)
		}
	}
	if strings.Contains(joined, "buildDrafts") {
		t.Errorf("default preview should not build drafts: %q", joined)
	}
	cmd, _ = h.PreviewCommand(root, 4001, true)
	if !strings.Contains(strings.Join(cmd.Args, " "), "--buildDrafts") {
		t.Errorf("draft preview args = %v", cmd.Args)
	}
	build, err := h.BuildCommand(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(build.Args, " "); !strings.Contains(got, "--destination public") {
		t.Errorf("build args = %q", got)
	}
	// Clean removes the publish directory.
	writeFile(t, root, "public/index.html", "<html>", 0o644)
	writeFile(t, root, "public/keep.txt", "x", 0o644)
	if err := h.Clean(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "public")); err == nil {
		t.Error("public not removed by Clean")
	}
	if _, err := h.DeployCommand(root); err == nil {
		t.Error("DeployCommand should explain it is unsupported")
	}
}

func TestContentRootPosts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "hugo.toml", "baseURL = \"https://x/\"\n", 0o644)
	writeFile(t, root, "content/hello.md", "---\ntitle: Hello\n---\n\nbody\n", 0o644)
	h := &Hugo{}
	if p := h.Paths(root); p.Posts != "content" {
		t.Errorf("Posts = %q, want content when content/ has Markdown and no posts dir", p.Posts)
	}
	res, err := h.NewPost(root, engine.NewPostRequest{Title: "Fresh"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "content/fresh.md" {
		t.Errorf("NewPost path = %q", res.Path)
	}
}
