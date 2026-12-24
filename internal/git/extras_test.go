package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBranchesAndSwitch(t *testing.T) {
	r := newRepo(t)
	run(t, r.Root, "branch", "feature")
	branches, err := r.Branches(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(branches) != 2 || branches[0].Name != "main" || !branches[0].Current || branches[1].Name != "feature" {
		t.Fatalf("branches = %+v", branches)
	}
	if _, err := r.SwitchBranch(context.Background(), "feature"); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(context.Background())
	if st.Branch != "feature" {
		t.Errorf("Branch = %q", st.Branch)
	}
	for _, bad := range []string{"", "-x", "a b", "../evil", "a..b"} {
		if _, err := r.SwitchBranch(context.Background(), bad); err == nil {
			t.Errorf("SwitchBranch(%q) succeeded", bad)
		}
	}
	if _, err := r.SwitchBranch(context.Background(), "does-not-exist"); err == nil {
		t.Error("switching to a missing branch succeeded")
	}
}

func TestCommitDetailAndPatch(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "note.md", "hello detail\n")
	run(t, r.Root, "add", "note.md")
	run(t, r.Root, "commit", "-m", "add note")
	head := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	detail, err := r.CommitDetail(context.Background(), head)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Commit.Subject != "add note" || len(detail.Files) != 1 || detail.Files[0] != "note.md" {
		t.Errorf("detail = %+v", detail)
	}
	if !strings.Contains(detail.Patch, "hello detail") || detail.Truncated {
		t.Errorf("patch = %q truncated=%v", detail.Patch, detail.Truncated)
	}
	var ge *Error
	if _, err := r.CommitDetail(context.Background(), "--help"); !errors.As(err, &ge) {
		t.Errorf("invalid rev err = %v", err)
	}
	if content, err := r.ShowFile(context.Background(), head, "note.md"); err != nil || content != "hello detail\n" {
		t.Errorf("ShowFile = %q, %v", content, err)
	}
	if _, err := r.ShowFile(context.Background(), head, "../outside"); err == nil {
		t.Error("ShowFile accepted outside path")
	}
	_ = filepath.Join
	_ = os.Stat
}
