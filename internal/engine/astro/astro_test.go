package astro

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
	writeFile(t, root, "package.json", `{"dependencies":{"astro":"^4.0.0"}}`, 0o644)
	writeFile(t, root, "astro.config.mjs", "export default { site: 'https://astro.example', };\n", 0o644)
	writeFile(t, root, "src/content/blog/hello.md", "---\ntitle: Hello\n---\n\nbody\n", 0o644)
	writeFile(t, root, "src/pages/about.md", "---\ntitle: About\n---\n\nabout\n", 0o644)
	writeFile(t, root, "node_modules/astro/astro.js", "// cli\n", 0o644)
	return root
}

func TestDetectPathsAndConfig(t *testing.T) {
	root := newSite(t)
	a := &Astro{}
	if !a.Detect(root) {
		t.Fatal("Detect = false")
	}
	if a.Detect(t.TempDir()) {
		t.Error("Detect accepted empty dir")
	}
	p := a.Paths(root)
	if p.SourceDir != "src" || p.Posts != "src/content/blog" || p.PublicDir != "dist" || p.Images != "public/images" {
		t.Errorf("Paths = %+v", p)
	}
	if got := a.SiteURL(root); got != "https://astro.example" {
		t.Errorf("SiteURL = %q", got)
	}
	schemas := a.ConfigSchemas(root)
	if len(schemas) != 1 || !schemas[0].ReadOnly || schemas[0].File != "astro.config.mjs" {
		t.Errorf("schemas = %+v", schemas)
	}
	if l := a.ImageLayout(root, "uploads"); l.Dir != "public/uploads" || l.URLPrefix != "/uploads" {
		t.Errorf("ImageLayout = %+v", l)
	}
}

func TestPostURLNewPostAndCommands(t *testing.T) {
	root := newSite(t)
	a := &Astro{}
	if got, _ := a.PostURL(root, "src/content/blog/hello.md", engine.PostRef{Title: "Hello"}); got != "/blog/hello/" {
		t.Errorf("content URL = %q", got)
	}
	if got, _ := a.PostURL(root, "src/pages/about.md", engine.PostRef{Title: "About"}); got != "/about/" {
		t.Errorf("page URL = %q", got)
	}
	date := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	res, err := a.NewPost(root, engine.NewPostRequest{Title: "Post One", Layout: "post", Date: date})
	if err != nil || res.Path != "src/content/blog/post-one.md" {
		t.Fatalf("NewPost = %+v, %v", res, err)
	}
	res, _ = a.NewPost(root, engine.NewPostRequest{Title: "Draft", Layout: "draft", Date: date})
	if res.Path != "src/content/blog/draft.md" || !strings.Contains(string(res.Content), "draft: true") {
		t.Errorf("draft = %+v", res)
	}
	res, _ = a.NewPost(root, engine.NewPostRequest{Title: "Contact", Layout: "page", Date: date})
	if res.Path != "src/pages/contact.md" {
		t.Errorf("page = %+v", res)
	}

	bin := t.TempDir()
	writeFile(t, bin, "node", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin)
	cmd, err := a.PreviewCommand(root, 4002, false)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, w := range []string{"dev", "--host 127.0.0.1", "--port 4002"} {
		if !strings.Contains(joined, w) {
			t.Errorf("preview args %q missing %q", joined, w)
		}
	}
	build, _ := a.BuildCommand(root)
	if got := strings.Join(build.Args, " "); !strings.HasSuffix(got, " build") {
		t.Errorf("build args = %q", got)
	}
	writeFile(t, root, "dist/index.html", "x", 0o644)
	writeFile(t, root, ".astro/x", "x", 0o644)
	if err := a.Clean(root); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"dist", ".astro"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s not removed", gone)
		}
	}
	if _, err := a.DeployCommand(root); err == nil {
		t.Error("DeployCommand should fail")
	}
}
