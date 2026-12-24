package service

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewCreateAndSlugDate(t *testing.T) {
	a, _ := newTestApp(t)
	req := CreatePostRequest{Title: "Hello World", Slug: "custom-slug", Layout: "post", Date: "2024-01-02 03:04:05"}
	preview, err := a.posts.PreviewCreate(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(preview, "source/_posts/") || !strings.Contains(preview, "custom-slug") {
		t.Fatalf("PreviewCreate = %q", preview)
	}
	created, err := a.posts.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	if created.Path != preview {
		t.Errorf("Create path %q != preview %q", created.Path, preview)
	}
	if !strings.Contains(created.Date, "2024-01-02 03:04:05") {
		t.Errorf("date = %q", created.Date)
	}
}

func TestTaxonomyUpdates(t *testing.T) {
	a, _ := newTestApp(t)
	// Rename a tag across posts.
	n, err := a.posts.UpdateTaxonomy("tags", "芜杂心绪", "随笔")
	if err != nil || n != 1 {
		t.Fatalf("rename tag = %d, %v", n, err)
	}
	d, _ := a.posts.Get("source/_posts/2025年终总结.md")
	if len(d.Tags) != 1 || d.Tags[0] != "随笔" {
		t.Errorf("tags after rename = %v", d.Tags)
	}
	// Delete a tag.
	if n, err := a.posts.UpdateTaxonomy("tags", "随笔", ""); err != nil || n != 1 {
		t.Fatalf("delete tag = %d, %v", n, err)
	}
	// Category prefix rename.
	if n, err := a.posts.UpdateTaxonomy("categories", "其他", "生活"); err != nil || n != 1 {
		t.Fatalf("rename category = %d, %v", n, err)
	}
	d, _ = a.posts.Get("source/_posts/2025年终总结.md")
	if len(d.Categories) != 2 || d.Categories[0] != "生活" || d.Categories[1] != "随笔" {
		t.Errorf("categories = %v", d.Categories)
	}
	if _, err := a.posts.UpdateTaxonomy("bogus", "a", "b"); err == nil {
		t.Error("unknown taxonomy kind accepted")
	}
	// Bulk tag add/remove.
	n, err = a.posts.AddTagToPosts([]string{"source/_posts/hello.md", "source/_drafts/my-draft.md"}, "Go")
	if err != nil || n < 1 {
		t.Fatalf("AddTagToPosts = %d, %v", n, err)
	}
	d, _ = a.posts.Get("source/_drafts/my-draft.md")
	if len(d.Tags) != 1 || d.Tags[0] != "Go" {
		t.Errorf("draft tags = %v", d.Tags)
	}
	if n, _ := a.posts.RemoveTagFromPosts([]string{"source/_drafts/my-draft.md"}, "Go"); n != 1 {
		t.Errorf("RemoveTagFromPosts = %d", n)
	}
}

func TestBackupEntriesAndRestore(t *testing.T) {
	a, _ := newTestApp(t)
	d, err := a.posts.Get("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	orig := d.Body
	if _, err := a.posts.Save(SavePostRequest{Path: d.Path, ContentHash: d.ContentHash, Title: "Changed", Body: "\nchanged body\n"}); err != nil {
		t.Fatal(err)
	}
	entries, err := a.app.BackupEntries()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no backups listed")
	}
	found := false
	for _, e := range entries {
		if e.RelPath == "source/_posts/hello.md" {
			found = true
			if err := a.app.RestoreBackup(e.Path); err != nil {
				t.Fatalf("RestoreBackup: %v", err)
			}
			break
		}
	}
	if !found {
		t.Fatalf("backup entry for hello.md not found: %+v", entries)
	}
	restored, _ := a.posts.Get("source/_posts/hello.md")
	if restored.Body != orig || restored.Title != "Hello" {
		t.Errorf("restored = title %q body %q", restored.Title, restored.Body)
	}
	if err := a.app.RestoreBackup("/etc/passwd"); err == nil {
		t.Error("RestoreBackup accepted outside path")
	}
}

func TestLatestRelease(t *testing.T) {
	a, _ := newTestApp(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v9.9.9","html_url":"https://example/release","body":"notes","published_at":"2026-01-01T00:00:00Z"}`))
	}))
	defer srv.Close()
	t.Setenv("INKDESK_RELEASE_API", srv.URL)
	info, err := a.app.LatestRelease()
	if err != nil {
		t.Fatal(err)
	}
	if info.Version != "9.9.9" || !info.Newer || info.URL != "https://example/release" || info.Notes != "notes" {
		t.Errorf("release = %+v", info)
	}
	if compareVersions("0.1.1", "0.1.1") != 0 || compareVersions("0.2", "0.1.9") != 1 || compareVersions("0.1.0", "0.1.1") != -1 {
		t.Error("compareVersions wrong")
	}
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.0.1","html_url":"x"}`))
	}))
	defer srv2.Close()
	t.Setenv("INKDESK_RELEASE_API", srv2.URL)
	if info, err := a.app.LatestRelease(); err != nil || info.Newer {
		t.Errorf("older release = %+v, %v", info, err)
	}
}

func TestReadOnlyConfigAndManualEngine(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "docs/.vitepress/config.ts", "export default {}\n")
	mustWrite(t, root, "docs/index.md", "---\ntitle: Home\n---\n\nhome\n")
	a := newAppForRoot(t, root)
	site, _ := a.app.CurrentSite()
	if site == nil || site.Engine != "vitepress" {
		t.Fatalf("site = %+v", site)
	}
	files, err := a.config.List()
	if err != nil || len(files) != 1 {
		t.Fatalf("config list = %+v, %v", files, err)
	}
	if !files[0].Schema.ReadOnly || files[0].Raw == "" {
		t.Errorf("readonly config = %+v", files[0])
	}
	if _, err := a.config.SetValue("site", []string{"title"}, "x"); errCode(err) != "config.readonly" {
		t.Errorf("SetValue readonly err = %v", err)
	}
	if _, err := a.config.SaveRaw("site", "x"); errCode(err) != "config.readonly" {
		t.Errorf("SaveRaw readonly err = %v", err)
	}

	// Manual engine override opens a directory detection would not accept.
	other := t.TempDir()
	mustWrite(t, other, "content/hello.md", "---\ntitle: Hi\n---\n\nbody\n")
	if _, err := a.app.OpenSiteAs(other, "hugo"); err != nil {
		t.Fatalf("OpenSiteAs hugo: %v", err)
	}
	info, _ := a.app.CurrentSite()
	if info == nil || info.Engine != "hugo" {
		t.Errorf("manual site = %+v", info)
	}
	if _, err := a.app.OpenSiteAs(other, "nope"); errCode(err) != "site.engine" {
		t.Errorf("unknown engine err = %v", err)
	}
}

func TestLocalImagesAndCleanup(t *testing.T) {
	a, root := newTestApp(t)
	stored, err := a.images.SaveImage("data:image/png;base64,"+b64PNG, "used.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.images.SaveImage("data:image/png;base64,"+b64PNG, "orphan.png"); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, root, "source/_posts/ref.md", "---\ntitle: Ref\n---\n\n![]("+stored.URL+")\n")
	imgs, err := a.images.LocalImages()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]LocalImage{}
	for _, im := range imgs {
		byName[im.Name] = im
	}
	if used, ok := byName["used.png"]; !ok || used.Unused {
		t.Errorf("used image = %+v (ok=%v)", used, ok)
	}
	orphan, ok := byName["orphan.png"]
	if !ok || !orphan.Unused {
		t.Errorf("orphan image = %+v (ok=%v)", orphan, ok)
	}
	n, err := a.images.DeleteLocalImages([]string{orphan.Path})
	if err != nil || n != 1 {
		t.Fatalf("DeleteLocalImages = %d, %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(orphan.Path))); err == nil {
		t.Error("orphan image still exists after cleanup")
	}
}

func TestSaveImageForPostAssetFolder(t *testing.T) {
	a, root := newTestApp(t)
	// Enable post_asset_folder in _config.yml.
	cfgPath := filepath.Join(root, "_config.yml")
	cfg, _ := os.ReadFile(cfgPath)
	updated := strings.Replace(string(cfg), "post_asset_folder: false", "post_asset_folder: true", 1)
	if err := os.WriteFile(cfgPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	stored, err := a.images.SaveImageForPost("data:image/png;base64,"+b64PNG, "图片.png", "source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if stored.URL != "图片.png" || stored.Path != "source/_posts/hello/图片.png" {
		t.Errorf("stored = %+v", stored)
	}
	if _, err := os.Stat(filepath.Join(root, "source", "_posts", "hello", "图片.png")); err != nil {
		t.Errorf("asset file missing: %v", err)
	}
	if _, err := a.images.ReadImageFrom("source/_posts/hello.md", stored.URL); err != nil {
		t.Errorf("ReadImageFrom asset = %v", err)
	}
}
