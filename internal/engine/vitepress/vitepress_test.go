package vitepress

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
	writeFile(t, root, "package.json", `{"name":"docs","devDependencies":{"vitepress":"^1.0.0"}}`, 0o644)
	writeFile(t, root, "docs/.vitepress/config.ts", "export default { title: 'Docs' }\n", 0o644)
	writeFile(t, root, "docs/posts/hello.md", "---\ntitle: Hello\n---\n\nbody\n", 0o644)
	writeFile(t, root, "docs/index.md", "---\ntitle: Home\n---\n\nhome\n", 0o644)
	writeFile(t, root, "docs/guide/index.md", "---\ntitle: Guide\n---\n\nguide\n", 0o644)
	writeFile(t, root, "node_modules/vitepress/bin/vitepress.js", "// cli\n", 0o644)
	return root
}

func TestDetectPathsAndConfig(t *testing.T) {
	root := newSite(t)
	v := &VitePress{}
	if !v.Detect(root) {
		t.Fatal("Detect = false")
	}
	if v.Detect(t.TempDir()) {
		t.Error("Detect accepted empty dir")
	}
	p := v.Paths(root)
	if p.SourceDir != "docs" || p.Posts != "docs/posts" || p.PublicDir != "docs/.vitepress/dist" || p.Images != "docs/public/images" {
		t.Errorf("Paths = %+v", p)
	}
	schemas := v.ConfigSchemas(root)
	if len(schemas) != 1 || !schemas[0].ReadOnly || schemas[0].File != "docs/.vitepress/config.ts" {
		t.Fatalf("schemas = %+v", schemas)
	}
	if got := v.HiddenRule(); got.Key != "draft" || !got.HiddenValue {
		t.Errorf("HiddenRule = %+v", got)
	}
	if l := v.ImageLayout(root, "images"); l.Dir != "docs/public/images" || l.URLPrefix != "/images" {
		t.Errorf("ImageLayout = %+v", l)
	}
}

func TestPostURLNewPostAndCommands(t *testing.T) {
	root := newSite(t)
	v := &VitePress{}
	for rel, want := range map[string]string{
		"docs/posts/hello.md": "/posts/hello",
		"docs/index.md":       "/",
		"docs/guide/index.md": "/guide/",
	} {
		if got, _ := v.PostURL(root, rel, engine.PostRef{Title: "x", Date: "2024-01-02 03:04:05"}); got != want {
			t.Errorf("PostURL(%s) = %q, want %q", rel, got, want)
		}
	}
	date := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	res, err := v.NewPost(root, engine.NewPostRequest{Title: "Hello World", Layout: "post", Date: date})
	if err != nil || res.Path != "docs/posts/hello-world.md" {
		t.Fatalf("NewPost = %+v, %v", res, err)
	}
	if !strings.Contains(string(res.Content), "draft: false") {
		t.Errorf("content = %q", res.Content)
	}
	res, _ = v.NewPost(root, engine.NewPostRequest{Title: "Draft", Layout: "draft", Date: date})
	if res.Path != "docs/posts/draft.md" || !strings.Contains(string(res.Content), "draft: true") {
		t.Errorf("draft = %+v", res)
	}
	res, _ = v.NewPost(root, engine.NewPostRequest{Title: "About", Slug: "about me", Layout: "page", Date: date})
	if res.Path != "docs/about-me.md" {
		t.Errorf("page = %+v", res)
	}

	bin := t.TempDir()
	writeFile(t, bin, "node", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin)
	if issues := v.Health(root); len(issues) != 0 {
		t.Errorf("Health = %v", issues)
	}
	cmd, err := v.PreviewCommand(root, 4001, false)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, w := range []string{"dev docs", "--host 127.0.0.1", "--port 4001"} {
		if !strings.Contains(joined, w) {
			t.Errorf("preview args %q missing %q", joined, w)
		}
	}
	build, _ := v.BuildCommand(root)
	if got := strings.Join(build.Args, " "); !strings.HasSuffix(got, "build docs") {
		t.Errorf("build args = %q", got)
	}
	writeFile(t, root, "docs/.vitepress/dist/index.html", "x", 0o644)
	writeFile(t, root, "docs/.vitepress/cache/x", "x", 0o644)
	if err := v.Clean(root); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"docs/.vitepress/dist", "docs/.vitepress/cache"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s not removed", gone)
		}
	}
	if _, err := v.DeployCommand(root); err == nil {
		t.Error("DeployCommand should fail")
	}
}
