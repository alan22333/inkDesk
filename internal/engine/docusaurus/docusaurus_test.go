package docusaurus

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
	writeFile(t, root, "package.json", `{"name":"site","dependencies":{"@docusaurus/core":"^3.0.0","@docusaurus/preset-classic":"^3.0.0"}}`, 0o644)
	writeFile(t, root, "docusaurus.config.js", "module.exports = {\n  title: 'My Site',\n  url: 'https://example.com',\n  baseUrl: '/',\n};\n", 0o644)
	writeFile(t, root, "blog/2024-01-02-hello.md", "---\ntitle: Hello\n---\nbody\n", 0o644)
	writeFile(t, root, "node_modules/@docusaurus/core/bin/docusaurus.mjs", "// cli\n", 0o644)
	return root
}

func TestDetectAndPaths(t *testing.T) {
	root := newSite(t)
	d := &Docusaurus{}
	if !d.Detect(root) {
		t.Fatal("Detect = false")
	}
	if d.Detect(t.TempDir()) {
		t.Error("Detect accepted an empty directory")
	}
	p := d.Paths(root)
	if p.Posts != "blog" || p.PublicDir != "build" || p.Drafts != "" || p.SourceDir != "" || p.SiteConfig != "" {
		t.Errorf("Paths = %+v", p)
	}
	if got := d.HiddenRule(); got.Key != "draft" || !got.HiddenValue {
		t.Errorf("HiddenRule = %+v", got)
	}
	if l := d.ImageLayout(root, "images"); l.Dir != "static/images" || l.URLPrefix != "/images" {
		t.Errorf("ImageLayout = %+v", l)
	}
	if schemas := d.ConfigSchemas(root); len(schemas) != 1 || !schemas[0].ReadOnly || schemas[0].File != "docusaurus.config.js" {
		t.Errorf("schemas = %+v", schemas)
	}
	if got := d.SiteURL(root); got != "https://example.com" {
		t.Errorf("SiteURL = %q", got)
	}
}

func TestPostURL(t *testing.T) {
	root := newSite(t)
	d := &Docusaurus{}
	got, err := d.PostURL(root, "blog/2024-01-02-hello.md", engine.PostRef{Title: "Hello", Date: "2024-01-02 10:00:00"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "/blog/2024/01/02/hello/" {
		t.Errorf("PostURL = %q", got)
	}
	// Without a date prefix the front matter date is used.
	got, _ = d.PostURL(root, "blog/hello.md", engine.PostRef{Date: "2025-06-07 00:00:00"})
	if got != "/blog/2025/06/07/hello/" {
		t.Errorf("PostURL no prefix = %q", got)
	}
}

func TestNewPost(t *testing.T) {
	root := newSite(t)
	d := &Docusaurus{}
	date := time.Date(2026, 12, 24, 17, 5, 6, 0, time.Local)
	res, err := d.NewPost(root, engine.NewPostRequest{Title: "Hello World", Layout: "post", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "blog/2026-12-24-hello-world.md" {
		t.Errorf("Path = %q", res.Path)
	}
	text := string(res.Content)
	if !strings.Contains(text, "title: Hello World") || !strings.Contains(text, "draft: false") {
		t.Errorf("content = %q", text)
	}
	res, err = d.NewPost(root, engine.NewPostRequest{Title: "Draft", Layout: "draft", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Content), "draft: true") {
		t.Errorf("draft content = %q", res.Content)
	}
	if _, err := d.NewPost(root, engine.NewPostRequest{Title: "Page", Layout: "page", Date: date}); err == nil {
		t.Error("page layout should be rejected")
	}
}

func TestCommandsHealthAndClean(t *testing.T) {
	root := newSite(t)
	d := &Docusaurus{}
	bin := t.TempDir()
	writeFile(t, bin, "node", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin)
	if issues := d.Health(root); len(issues) != 0 {
		t.Errorf("Health = %v", issues)
	}
	cmd, err := d.PreviewCommand(root, 4002, false)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, want := range []string{"docusaurus.mjs", "start", "--host 127.0.0.1", "--port 4002", "--no-open"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args %q missing %q", joined, want)
		}
	}
	env := strings.Join(cmd.Env, " ")
	if !strings.Contains(env, "BROWSER=none") {
		t.Errorf("Env = %v", cmd.Env)
	}
	build, err := d.BuildCommand(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(build.Args, " "); !strings.HasSuffix(got, " build") {
		t.Errorf("build args = %q", got)
	}
	// Missing CLI reports a dependency issue.
	os.RemoveAll(filepath.Join(root, "node_modules"))
	if issues := d.Health(root); len(issues) != 1 || issues[0] != "docusaurus-deps-missing" {
		t.Errorf("Health without deps = %v", issues)
	}
	if _, err := d.PreviewCommand(root, 4002, false); err == nil {
		t.Error("PreviewCommand succeeded without CLI")
	}
	// Clean removes build/ and .docusaurus/.
	writeFile(t, root, "build/index.html", "<html>", 0o644)
	writeFile(t, root, ".docusaurus/x", "x", 0o644)
	if err := d.Clean(root); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"build", ".docusaurus"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s should be removed", gone)
		}
	}
	if _, err := d.DeployCommand(root); err == nil {
		t.Error("DeployCommand should explain it is unsupported")
	}
}
