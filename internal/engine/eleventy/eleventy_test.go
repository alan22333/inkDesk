package eleventy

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
	writeFile(t, root, "package.json", `{"devDependencies":{"@11ty/eleventy":"^2.0.0"}}`, 0o644)
	writeFile(t, root, ".eleventy.js", "module.exports = function (eleventyConfig) {};\n", 0o644)
	writeFile(t, root, "src/_data/site.json", `{"title":"Blog","url":"https://11ty.example"}`+"\n", 0o644)
	writeFile(t, root, "src/posts/hello.md", "---\ntitle: Hello\n---\n\nbody\n", 0o644)
	writeFile(t, root, "src/about.md", "---\ntitle: About\n---\n\nabout\n", 0o644)
	writeFile(t, root, "node_modules/@11ty/eleventy/cmd.cjs", "// cli\n", 0o644)
	return root
}

func TestDetectPathsAndConfig(t *testing.T) {
	root := newSite(t)
	e := &Eleventy{}
	if !e.Detect(root) {
		t.Fatal("Detect = false")
	}
	if e.Detect(t.TempDir()) {
		t.Error("Detect accepted empty dir")
	}
	p := e.Paths(root)
	if p.SourceDir != "src" || p.Posts != "src/posts" || p.PublicDir != "_site" || p.Images != "images" {
		t.Errorf("Paths = %+v", p)
	}
	if got := e.SiteURL(root); got != "https://11ty.example" {
		t.Errorf("SiteURL = %q", got)
	}
	schemas := e.ConfigSchemas(root)
	if len(schemas) != 1 || !schemas[0].ReadOnly || schemas[0].File != ".eleventy.js" {
		t.Errorf("schemas = %+v", schemas)
	}
	if l := e.ImageLayout(root, "images"); l.Dir != "images" || l.URLPrefix != "/images" {
		t.Errorf("ImageLayout = %+v", l)
	}
}

func TestPostURLNewPostAndCommands(t *testing.T) {
	root := newSite(t)
	e := &Eleventy{}
	if got, _ := e.PostURL(root, "src/posts/hello.md", engine.PostRef{Title: "Hello"}); got != "/posts/hello/" {
		t.Errorf("post URL = %q", got)
	}
	if got, _ := e.PostURL(root, "src/about.md", engine.PostRef{Title: "About"}); got != "/about/" {
		t.Errorf("page URL = %q", got)
	}
	date := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	res, err := e.NewPost(root, engine.NewPostRequest{Title: "New Post", Layout: "post", Date: date})
	if err != nil || res.Path != "src/posts/new-post.md" {
		t.Fatalf("NewPost = %+v, %v", res, err)
	}
	res, _ = e.NewPost(root, engine.NewPostRequest{Title: "Draft", Layout: "draft", Date: date})
	if res.Path != "src/posts/draft.md" || !strings.Contains(string(res.Content), "draft: true") {
		t.Errorf("draft = %+v", res)
	}
	res, _ = e.NewPost(root, engine.NewPostRequest{Title: "About Me", Layout: "page", Date: date})
	if res.Path != "src/about-me.md" {
		t.Errorf("page = %+v", res)
	}

	bin := t.TempDir()
	writeFile(t, bin, "node", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin)
	cmd, err := e.PreviewCommand(root, 4003, false)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	for _, w := range []string{"--serve", "--port=4003"} {
		if !strings.Contains(joined, w) {
			t.Errorf("preview args %q missing %q", joined, w)
		}
	}
	build, _ := e.BuildCommand(root)
	if got := strings.Join(build.Args, " "); strings.Contains(got, "--serve") {
		t.Errorf("build args = %q", got)
	}
	writeFile(t, root, "_site/index.html", "x", 0o644)
	writeFile(t, root, ".eleventy-cache/x", "x", 0o644)
	if err := e.Clean(root); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"_site", ".eleventy-cache"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s not removed", gone)
		}
	}
	if _, err := e.DeployCommand(root); err == nil {
		t.Error("DeployCommand should fail")
	}
}
