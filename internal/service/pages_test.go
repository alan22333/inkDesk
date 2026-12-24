package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPageLifecycle(t *testing.T) {
	t.Setenv("INKDESK_NO_TRASH", "1")
	a, root := newTestApp(t)

	// Existing pages under source/ are listed with Page=true and page URLs.
	writeFile(t, root, "source/about/index.md", "---\ntitle: 关于\n---\n\nabout body\n")
	writeFile(t, root, "source/guestbook.md", "---\ntitle: 留言板\n---\n\nhi\n")

	list, err := a.posts.List()
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]PostSummary{}
	for _, p := range list {
		byPath[p.Path] = p
	}
	about, ok := byPath["source/about/index.md"]
	if !ok {
		t.Fatalf("about page missing from list: %+v", list)
	}
	if !about.Page || about.Draft || about.Title != "关于" || about.URL != "/about/" {
		t.Errorf("about page = %+v", about)
	}
	guest, ok := byPath["source/guestbook.md"]
	if !ok || !guest.Page || guest.URL != "/guestbook.html" {
		t.Errorf("file page = %+v (found %v)", guest, ok)
	}
	if post, ok := byPath["source/_posts/2025年终总结.md"]; !ok || post.Page || post.Draft {
		t.Errorf("regular post = %+v (found %v)", post, ok)
	}

	// Creating a page uses the page scaffold inside its own folder.
	created, err := a.posts.Create(CreatePostRequest{Title: "新的页面", Layout: "page"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Path != "source/新的页面/index.md" || !created.Page || created.Draft || created.URL != "/新的页面/" {
		t.Fatalf("created = %+v", created)
	}
	raw := readFile(t, root, created.Path)
	if !strings.Contains(raw, "title: 新的页面") || strings.Contains(raw, "toc:") {
		t.Errorf("page scaffold raw = %q", raw)
	}

	// The editor can open and save it.
	det, err := a.posts.Get(created.Path)
	if err != nil {
		t.Fatalf("Get page: %v", err)
	}
	if !det.Page || det.Title != "新的页面" {
		t.Errorf("detail = %+v", det)
	}
	saved, err := a.posts.Save(SavePostRequest{
		Path: det.Path, ContentHash: det.ContentHash, Title: "新的页面", Date: det.Date, TOC: det.TOC,
		Body: "# 标题\n\n页面正文\n",
	})
	if err != nil {
		t.Fatalf("Save page: %v", err)
	}
	if saved.Body != "# 标题\n\n页面正文\n" || saved.ContentHash == det.ContentHash {
		t.Errorf("saved = %+v", saved)
	}

	// A folder page is renamed by renaming its folder and warns about the URL.
	pv, err := a.posts.PreviewRename(RenameRequest{Path: created.Path, NewName: "about-new"})
	if err != nil {
		t.Fatal(err)
	}
	if pv.NewPath != "source/about-new/index.md" || pv.Exists || pv.Problem != "" {
		t.Errorf("preview = %+v", pv)
	}
	if !pv.URLKnown || !pv.URLChanged || pv.OldURL != "/新的页面/" || pv.NewURL != "/about-new/" {
		t.Errorf("urls = %+v", pv)
	}
	pvDup, _ := a.posts.PreviewRename(RenameRequest{Path: created.Path, NewName: "about"})
	if !pvDup.Exists {
		t.Errorf("existing folder not detected: %+v", pvDup)
	}

	moved, err := a.posts.Rename(RenameRequest{Path: created.Path, NewName: "about-new"})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Path != "source/about-new/index.md" || !moved.Page {
		t.Errorf("moved = %+v", moved)
	}
	if _, err := os.Stat(filepath.Join(root, "source", "新的页面")); !os.IsNotExist(err) {
		t.Errorf("old page folder still exists: %v", err)
	}

	// A plain file page is renamed as a file.
	pvFile, err := a.posts.PreviewRename(RenameRequest{Path: "source/guestbook.md", NewName: "book"})
	if err != nil {
		t.Fatal(err)
	}
	if pvFile.NewPath != "source/book.md" || !pvFile.URLChanged || pvFile.OldURL != "/guestbook.html" || pvFile.NewURL != "/book.html" {
		t.Errorf("file page preview = %+v", pvFile)
	}

	// Deleting a folder page removes the file and the now-empty folder.
	trash, err := a.posts.Delete(moved.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(trash, "about-new.md") {
		t.Errorf("trash path = %q", trash)
	}
	if _, err := os.Stat(filepath.Join(root, "source", "about-new")); !os.IsNotExist(err) {
		t.Errorf("page folder still exists: %v", err)
	}

	// Pages cannot be published from _drafts, and paths outside stay rejected.
	if _, err := a.posts.Publish("source/about/index.md"); errCode(err) != "post.publish" {
		t.Errorf("publish page: %v", err)
	}
	for _, bad := range []string{"source/_data/x.md", "source/about/logo.png", "source/.hidden/x.md", "source/_posts", "themes/next/_config.yml"} {
		if _, err := a.posts.Get(bad); errCode(err) != "post.outside" {
			t.Errorf("Get(%q) err = %v", bad, err)
		}
	}
}
