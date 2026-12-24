package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveConflictCopy(t *testing.T) {
	a, root := newTestApp(t)
	d, err := a.posts.Get("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	// Another program edits the file on disk.
	abs := filepath.Join(root, filepath.FromSlash(d.Path))
	if err := os.WriteFile(abs, []byte("---\ntitle: External\n---\n\nexternal\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	req := SavePostRequest{Path: d.Path, ContentHash: d.ContentHash, Title: "Mine", Body: "\nmy local edit\n"}
	if _, err := a.posts.Save(req); errCode(err) != "post.conflict" {
		t.Fatalf("Save err = %v, want post.conflict", err)
	}
	copyPath, err := a.posts.SaveConflictCopy(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(copyPath)
	if err != nil {
		t.Fatalf("conflict copy missing: %v", err)
	}
	if !strings.Contains(string(raw), "title: Mine") || !strings.Contains(string(raw), "my local edit") {
		t.Errorf("conflict copy content = %q", raw)
	}
	// The original file still holds the external version.
	disk, _ := os.ReadFile(abs)
	if !strings.Contains(string(disk), "external") {
		t.Errorf("original was overwritten: %q", disk)
	}
}

func TestRestoreDeletedPost(t *testing.T) {
	a, root := newTestApp(t)
	where, err := a.posts.Delete("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "source/_posts/hello.md")); err == nil {
		t.Fatal("file still exists after Delete")
	}
	d, err := a.posts.Restore(where, "source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "Hello" || d.Path != "source/_posts/hello.md" {
		t.Errorf("restored = %+v", d)
	}
	if _, err := os.Stat(filepath.Join(root, "source/_posts/hello.md")); err != nil {
		t.Errorf("file not restored: %v", err)
	}
	// Restoring again fails because the trash entry is gone.
	if _, err := a.posts.Restore(where, "source/_posts/hello.md"); err == nil {
		t.Error("second Restore succeeded")
	}
	// A path outside the known trash dirs is rejected.
	if _, err := a.posts.Restore(filepath.Join(root, "source/_posts/2025年终总结.md"), "source/_posts/hello.md"); err == nil {
		t.Error("Restore accepted a file outside the trash")
	}
	// Restoring over an existing file is refused.
	where2, err := a.posts.Delete("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "source/_posts/hello.md"), []byte("---\ntitle: New\n---\nnew\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.posts.Restore(where2, "source/_posts/hello.md"); errCode(err) != "post.exists" {
		t.Errorf("restore over existing err = %v", err)
	}
}

func TestUnpublishAndPublishRoundTrip(t *testing.T) {
	a, _ := newTestApp(t)
	d, err := a.posts.Unpublish("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if !d.Draft || d.Path != "source/_drafts/hello.md" {
		t.Errorf("unpublished = %+v", d)
	}
	if _, err := a.posts.Unpublish("source/_posts/hello.md"); err == nil {
		t.Error("Unpublish of a missing post succeeded")
	}
	back, err := a.posts.Publish("source/_drafts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if back.Draft || back.Path != "source/_posts/hello.md" {
		t.Errorf("published = %+v", back)
	}
	if _, err := a.posts.Unpublish("source/_drafts/my-draft.md"); err == nil {
		t.Error("Unpublish of a draft succeeded")
	}
}

func TestSearchBodies(t *testing.T) {
	a, _ := newTestApp(t)
	cases := []struct {
		q    string
		want []string
	}{
		{"正文第一段", []string{"source/_posts/2025年终总结.md"}},
		{"HELLO body", []string{"source/_posts/hello.md"}},
		{"hello  missing", nil},
		{"   ", nil},
		{"draft body", []string{"source/_drafts/my-draft.md"}},
	}
	for _, c := range cases {
		got, err := a.posts.SearchBodies(c.q)
		if err != nil {
			t.Fatalf("SearchBodies(%q): %v", c.q, err)
		}
		if len(got) != len(c.want) {
			t.Errorf("SearchBodies(%q) = %v, want %v", c.q, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("SearchBodies(%q) = %v, want %v", c.q, got, c.want)
			}
		}
	}
}

func TestPostHistoryAndRestoreVersion(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	a, root := newTestApp(t)
	// Before the folder is a repository the error is explained.
	if _, err := a.posts.History("source/_posts/hello.md"); errCode(err) != "git.not_a_repo" {
		t.Errorf("History without repo err = %v", err)
	}
	gitRun(t, root, "init", "-b", "main")
	gitRun(t, root, "config", "user.name", "Test")
	gitRun(t, root, "config", "user.email", "test@example.com")
	writeFile(t, root, ".gitignore", "node_modules/\npublic/\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-m", "init")

	d, err := a.posts.Get("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	orig := d.Body
	if _, err := a.posts.Save(SavePostRequest{Path: d.Path, ContentHash: d.ContentHash, Title: d.Title, Date: d.Date, TOC: d.TOC, Body: "\nsecond version\n"}); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-m", "rewrite hello")

	hist, err := a.posts.History("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 || hist[0].Subject != "rewrite hello" || hist[1].Subject != "init" {
		t.Fatalf("history = %+v", hist)
	}
	content, err := a.posts.VersionContent("source/_posts/hello.md", hist[1].Hash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, strings.TrimSpace(orig)) {
		t.Errorf("VersionContent = %q, want original body %q", content, orig)
	}
	restored, err := a.posts.RestoreVersion("source/_posts/hello.md", hist[1].Hash)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Body != orig {
		t.Errorf("restored body = %q, want %q", restored.Body, orig)
	}
	// The working tree now differs from HEAD, but git history is untouched.
	st, err := a.deploy.Status()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) != 1 || st.Files[0].Path != "source/_posts/hello.md" {
		t.Errorf("files after restore = %+v", st.Files)
	}
	if hist2, _ := a.posts.History("source/_posts/hello.md"); len(hist2) != 2 {
		t.Errorf("history changed after restore: %d entries", len(hist2))
	}
	// Untracked files have no history entries instead of an error.
	writeFile(t, root, "source/_posts/untracked.md", "---\ntitle: Untracked\n---\n\nx\n")
	if h, err := a.posts.History("source/_posts/untracked.md"); err != nil || len(h) != 0 {
		t.Errorf("untracked history = %v, %v", h, err)
	}
	if _, err := a.posts.RestoreVersion("source/_posts/hello.md", "not-a-rev"); err == nil {
		t.Error("RestoreVersion accepted an invalid revision")
	}
}
