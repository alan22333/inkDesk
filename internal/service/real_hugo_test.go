package service

import (
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRealHugoBuildAndPreview(t *testing.T) {
	if _, err := exec.LookPath("hugo"); err != nil {
		t.Skip("hugo is not installed")
	}
	root := t.TempDir()
	mustWrite(t, root, "hugo.toml", "baseURL = \"https://example.test/\"\ntitle = \"Real Hugo\"\n")
	mustWrite(t, root, "layouts/index.html", "<html><body><h1>{{ .Site.Title }}</h1>{{ range .Site.RegularPages }}<a href=\"{{ .RelPermalink }}\">{{ .Title }}</a>{{ end }}</body></html>\n")
	mustWrite(t, root, "layouts/_default/single.html", "<html><body><h1>{{ .Title }}</h1>{{ .Content }}</body></html>\n")
	mustWrite(t, root, "content/posts/existing.md", "---\ntitle: Existing Post\ndate: 2024-01-02 10:00:00\n---\n\nExisting body.\n")

	a := newAppForRoot(t, root)
	site, err := a.app.CurrentSite()
	if err != nil || site == nil || site.Engine != "hugo" {
		t.Fatalf("site = %+v, %v", site, err)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "Fresh Hugo Post", Slug: "fresh-slug", Layout: "post", Date: "2024-02-03 04:05:06"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "Preview Draft", Slug: "preview-draft", Layout: "draft"}); err != nil {
		t.Fatal(err)
	}
	pvSvc := NewPreviewService(a.core)
	res, err := pvSvc.Build(true)
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK {
		t.Fatalf("build failed (exit %d):\n%s", res.ExitCode, res.Output)
	}
	index, err := os.ReadFile(filepath.Join(root, "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "Fresh Hugo Post") || !strings.Contains(string(index), "Existing Post") {
		t.Errorf("built index = %s", index)
	}
	if strings.Contains(string(index), "Preview Draft") {
		t.Errorf("draft leaked into production build: %s", index)
	}

	info, err := pvSvc.StartPreview(0, true)
	if err != nil {
		t.Fatal(err)
	}
	defer pvSvc.StopPreview()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(info.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "Preview Draft") {
		t.Errorf("preview status=%d body=%s", resp.StatusCode, body)
	}
}
