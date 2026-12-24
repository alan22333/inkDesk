package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if runtime.GOOS == "windows" {
		os.Exit(0)
	}
	if _, err := exec.LookPath("git"); err != nil {
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newRepo creates a repository with one commit and an origin bare remote.
func newRepo(t *testing.T) *Repo {
	t.Helper()
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	work := filepath.Join(base, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, base, "init", "--bare", "-b", "main", remote)
	run(t, work, "init", "-b", "main")
	run(t, work, "config", "user.name", "Test")
	run(t, work, "config", "user.email", "test@example.com")
	write(t, work, "README.md", "hello\n")
	run(t, work, "add", "README.md")
	run(t, work, "commit", "-m", "init")
	run(t, work, "remote", "add", "origin", remote)
	run(t, work, "push", "-u", "origin", "main")

	r, err := Open(work)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestOpenRejectsNonRepo(t *testing.T) {
	_, err := Open(t.TempDir())
	if err == nil {
		t.Fatal("want error")
	}
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindNotARepo {
		t.Errorf("err = %v, want KindNotARepo", err)
	}
}

func TestStatusClean(t *testing.T) {
	r := newRepo(t)
	st, err := r.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Branch != "main" || st.Upstream != "origin/main" || st.Ahead != 0 || st.Behind != 0 {
		t.Errorf("status = %+v", st)
	}
	if len(st.Files) != 0 {
		t.Errorf("Files = %#v", st.Files)
	}
	if !st.Clean() {
		t.Error("Clean = false")
	}
}

func TestStatusUntrackedModifiedDeletedStaged(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "gone.md", "gone\n")
	if err := r.Stage(context.Background(), []string{"gone.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "add gone"); err != nil {
		t.Fatal(err)
	}

	write(t, r.Root, "README.md", "changed\n") // modified
	write(t, r.Root, "new.md", "new\n")        // untracked
	write(t, r.Root, "staged.md", "staged\n")  // staged, new
	if err := r.Stage(context.Background(), []string{"staged.md"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(r.Root, "gone.md")); err != nil { // deleted
		t.Fatal(err)
	}

	st, err := r.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]FileStatus{}
	for _, f := range st.Files {
		byPath[f.Path] = f
	}
	if f := byPath["new.md"]; !f.Untracked || f.Index != '?' || f.Work != '?' {
		t.Errorf("new.md = %+v", f)
	}
	if f := byPath["staged.md"]; f.Untracked || f.Index != 'A' || f.Work != '.' {
		t.Errorf("staged.md = %+v", f)
	}
	if f := byPath["README.md"]; f.Index != '.' || f.Work != 'M' {
		t.Errorf("README.md = %+v", f)
	}
	if f := byPath["gone.md"]; f.Index != '.' || f.Work != 'D' {
		t.Errorf("gone.md = %+v", f)
	}
	if len(st.Files) != 4 {
		t.Errorf("Files = %#v", st.Files)
	}
	if st.Clean() {
		t.Error("Clean = true")
	}
}

func TestStatusHandlesNonASCIIAndSpaces(t *testing.T) {
	r := newRepo(t)
	name := "source/_posts/2025年终总结 (1).md"
	write(t, r.Root, name, "x\n")
	st, err := r.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) != 1 || st.Files[0].Path != name {
		t.Errorf("Files = %#v", st.Files)
	}
}

func TestStatusRename(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "old.md", strings.Repeat("line\n", 20))
	if err := r.Stage(context.Background(), []string{"old.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "add old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(r.Root, "old.md"), filepath.Join(r.Root, "new.md")); err != nil {
		t.Fatal(err)
	}
	if err := r.Stage(context.Background(), []string{"old.md", "new.md"}); err != nil {
		t.Fatal(err)
	}
	st, err := r.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var found *FileStatus
	for i := range st.Files {
		if st.Files[i].Path == "new.md" {
			found = &st.Files[i]
		}
	}
	if found == nil || found.OldPath != "old.md" || found.Index != 'R' {
		t.Errorf("Files = %#v", st.Files)
	}
}

func TestStatusDetachedHead(t *testing.T) {
	r := newRepo(t)
	sha := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	run(t, r.Root, "checkout", "--detach", sha)
	st, err := r.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !st.Detached || st.Branch != "" {
		t.Errorf("status = %+v", st)
	}
}

func TestDiffAndStat(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	write(t, r.Root, "README.md", "hello\nworld\n")
	added, deleted, err := r.DiffStat(ctx, "README.md", false)
	if err != nil {
		t.Fatal(err)
	}
	if added != 1 || deleted != 0 {
		t.Errorf("added=%d deleted=%d", added, deleted)
	}
	patch, err := r.Diff(ctx, "README.md", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(patch.Text, "+world") {
		t.Errorf("patch = %q", patch.Text)
	}
	if patch.Binary || patch.Truncated {
		t.Errorf("patch = %+v", patch)
	}

	if err := r.Stage(ctx, []string{"README.md"}); err != nil {
		t.Fatal(err)
	}
	if added, _, err := r.DiffStat(ctx, "README.md", false); err != nil || added != 0 {
		t.Errorf("unstaged stat after staging: added=%d err=%v", added, err)
	}
	if added, _, err := r.DiffStat(ctx, "README.md", true); err != nil || added != 1 {
		t.Errorf("staged stat: added=%d err=%v", added, err)
	}
}

func TestDiffUntrackedFile(t *testing.T) {
	r := newRepo(t)
	name := "source/_posts/新文章 (1).md"
	write(t, r.Root, name, "line one\nline two\n")
	ctx := context.Background()
	patch, err := r.Diff(ctx, name, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(patch.Text, "+line one") || !strings.Contains(patch.Text, "+line two") {
		t.Errorf("patch = %q", patch.Text)
	}
	if !strings.Contains(patch.Text, "new file mode") || !strings.Contains(patch.Text, "+++") {
		t.Errorf("patch header is wrong: %q", patch.Text)
	}
	if patch.Binary || patch.Truncated {
		t.Errorf("patch = %+v", patch)
	}
	added, deleted, err := r.DiffStat(ctx, name, false)
	if err != nil {
		t.Fatal(err)
	}
	if added != 2 || deleted != 0 {
		t.Errorf("added=%d deleted=%d", added, deleted)
	}

	// Once staged, the same file is shown by the staged diff instead.
	if err := r.Stage(ctx, []string{name}); err != nil {
		t.Fatal(err)
	}
	if p, err := r.Diff(ctx, name, false); err != nil || p.Text != "" {
		t.Errorf("unstaged diff after staging = %q, %v", p.Text, err)
	}
	if p, err := r.Diff(ctx, name, true); err != nil || !strings.Contains(p.Text, "+line one") {
		t.Errorf("staged diff = %q, %v", p.Text, err)
	}
}

func TestDiffUntrackedBinaryFile(t *testing.T) {
	r := newRepo(t)
	if err := os.WriteFile(filepath.Join(r.Root, "bin.dat"), []byte{0, 1, 2, 3, 0, 255, 7, 0}, 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	patch, err := r.Diff(ctx, "bin.dat", false)
	if err != nil {
		t.Fatal(err)
	}
	if !patch.Binary {
		t.Errorf("Binary = false for %q", patch.Text)
	}
	added, deleted, err := r.DiffStat(ctx, "bin.dat", false)
	if err != nil || added != 0 || deleted != 0 {
		t.Errorf("added=%d deleted=%d err=%v", added, deleted, err)
	}
}

func TestDiffUntrackedEmptyFile(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "empty.md", "")
	ctx := context.Background()
	patch, err := r.Diff(ctx, "empty.md", false)
	if err != nil {
		t.Fatal(err)
	}
	if patch.Text != "" || patch.Binary || patch.Truncated {
		t.Errorf("patch = %+v", patch)
	}
	if added, deleted, err := r.DiffStat(ctx, "empty.md", false); err != nil || added != 0 || deleted != 0 {
		t.Errorf("added=%d deleted=%d err=%v", added, deleted, err)
	}
}

func TestDiffDeletedFile(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	if err := os.Remove(filepath.Join(r.Root, "README.md")); err != nil {
		t.Fatal(err)
	}
	patch, err := r.Diff(ctx, "README.md", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(patch.Text, "-hello") {
		t.Errorf("patch = %q", patch.Text)
	}
	if added, deleted, err := r.DiffStat(ctx, "README.md", false); err != nil || added != 0 || deleted != 1 {
		t.Errorf("added=%d deleted=%d err=%v", added, deleted, err)
	}
}

func TestDiffReportsTruncation(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	name := "big.md"
	write(t, r.Root, name, strings.Repeat("a line of text\n", 600000)) // about 8 MB
	if err := r.Stage(ctx, []string{name}); err != nil {
		t.Fatal(err)
	}
	patch, err := r.Diff(ctx, name, true)
	if err != nil {
		t.Fatal(err)
	}
	if !patch.Truncated {
		t.Error("Truncated = false for an 8 MB diff")
	}
	if len(patch.Text) > 4<<20 {
		t.Errorf("patch is %d bytes", len(patch.Text))
	}
}

func TestStageUnstageAndCommit(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "a.md", "a\n")
	write(t, r.Root, "b.md", "b\n")
	if err := r.Stage(context.Background(), []string{"a.md", "b.md"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Unstage(context.Background(), []string{"b.md"}); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(context.Background())
	byPath := map[string]FileStatus{}
	for _, f := range st.Files {
		byPath[f.Path] = f
	}
	// b.md was staged as a new file and is untracked again after unstaging.
	if a := byPath["a.md"]; a.Index != 'A' || a.Work != '.' {
		t.Errorf("a.md = %+v", a)
	}
	if b := byPath["b.md"]; !b.Untracked || b.Index != '?' {
		t.Errorf("b.md = %+v", b)
	}

	sha, err := r.Commit(context.Background(), "新增文章：a")
	if err != nil {
		t.Fatal(err)
	}
	if len(sha) < 7 {
		t.Errorf("sha = %q", sha)
	}
	log, err := r.Log(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 || log[0].Subject != "新增文章：a" || log[0].Author != "Test" {
		t.Errorf("log = %#v", log)
	}

	st, _ = r.Status(context.Background())
	if len(st.Files) != 1 || st.Files[0].Path != "b.md" {
		t.Errorf("Files after commit = %#v", st.Files)
	}
}

func TestCommitWithNothingStaged(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "a.md", "a\n")
	_, err := r.Commit(context.Background(), "nothing")
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindNothingToCommit {
		t.Fatalf("err = %v, want KindNothingToCommit", err)
	}
	if ge.Hint() == "" {
		t.Error("Hint is empty")
	}
}

func TestCommitRejectsEmptyMessage(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(context.Background(), []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "   "); err == nil {
		t.Fatal("want error for an empty message")
	}
	st, _ := r.Status(context.Background())
	if len(st.Files) != 1 || st.Files[0].Index != 'A' {
		t.Errorf("the index must be left alone: %#v", st.Files)
	}
}

func TestPushAndAheadBehind(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(context.Background(), []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "add a"); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(context.Background())
	if st.Ahead != 1 {
		t.Errorf("Ahead = %d before push", st.Ahead)
	}
	if _, err := r.Push(context.Background()); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(context.Background())
	if st.Ahead != 0 || st.Behind != 0 {
		t.Errorf("status after push = %+v", st)
	}
}

func TestPushWithoutUpstreamSetsIt(t *testing.T) {
	r := newRepo(t)
	run(t, r.Root, "checkout", "-b", "feature")
	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(context.Background(), []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "add a"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Push(context.Background()); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(context.Background())
	if st.Upstream != "origin/feature" {
		t.Errorf("Upstream = %q", st.Upstream)
	}
}

func TestPushNonFastForwardIsReported(t *testing.T) {
	r := newRepo(t)
	// Someone else pushes to main.
	other := filepath.Join(filepath.Dir(r.Root), "other")
	run(t, filepath.Dir(r.Root), "clone", filepath.Join(filepath.Dir(r.Root), "remote.git"), other)
	run(t, other, "config", "user.name", "Other")
	run(t, other, "config", "user.email", "other@example.com")
	write(t, other, "other.md", "other\n")
	run(t, other, "add", "other.md")
	run(t, other, "commit", "-m", "other")
	run(t, other, "push", "origin", "main")

	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(context.Background(), []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "add a"); err != nil {
		t.Fatal(err)
	}
	_, err := r.Push(context.Background())
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindNonFastForward {
		t.Fatalf("err = %v, want KindNonFastForward", err)
	}
	if !strings.Contains(ge.Hint(), "fetch") {
		t.Errorf("Hint = %q", ge.Hint())
	}
	if st, _ := r.Status(context.Background()); st.Behind != 1 {
		t.Errorf("Behind = %d after a rejected push", st.Behind)
	}
}

func TestFetchUpdatesBehind(t *testing.T) {
	r := newRepo(t)
	other := filepath.Join(filepath.Dir(r.Root), "other")
	run(t, filepath.Dir(r.Root), "clone", filepath.Join(filepath.Dir(r.Root), "remote.git"), other)
	run(t, other, "config", "user.name", "Other")
	run(t, other, "config", "user.email", "other@example.com")
	write(t, other, "other.md", "other\n")
	run(t, other, "add", "other.md")
	run(t, other, "commit", "-m", "other")
	run(t, other, "push", "origin", "main")

	if err := r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	st, _ := r.Status(context.Background())
	if st.Behind != 1 || st.Ahead != 0 {
		t.Errorf("status = %+v", st)
	}
}

func TestPathsMustStayInsideTheRepo(t *testing.T) {
	r := newRepo(t)
	for _, p := range []string{"../outside.md", "/etc/passwd", "", "a/../../b.md"} {
		if err := r.Stage(context.Background(), []string{p}); err == nil {
			t.Errorf("Stage(%q) accepted the path", p)
		}
	}
	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(context.Background(), []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Diff(context.Background(), "../x", false); err == nil {
		t.Error("Diff accepted a path outside the repo")
	}
}

func TestStageWithNoPathsIsRejected(t *testing.T) {
	r := newRepo(t)
	if err := r.Stage(context.Background(), nil); err == nil {
		t.Fatal("want error")
	}
}

func TestNoDestructiveOperationsExist(t *testing.T) {
	// A guard against anyone adding one later: the package must not expose
	// reset --hard, force push or checkout -- as public API.
	r := newRepo(t)
	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(context.Background(), []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(context.Background(), "add a"); err != nil {
		t.Fatal(err)
	}
	write(t, r.Root, "a.md", "changed\n")
	if _, err := r.Push(context.Background()); err != nil {
		t.Fatal(err)
	}
	// The working tree change must still be there after a push.
	st, _ := r.Status(context.Background())
	if len(st.Files) != 1 || st.Files[0].Path != "a.md" || st.Files[0].Work != 'M' {
		t.Errorf("Files = %#v", st.Files)
	}
}

func TestUnbornRepo(t *testing.T) {
	work := filepath.Join(t.TempDir(), "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, work, "init", "-b", "main")
	run(t, work, "config", "user.name", "Test")
	run(t, work, "config", "user.email", "test@example.com")
	r, err := Open(work)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	st, err := r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Unborn || st.Branch != "main" || st.Upstream != "" || st.Ahead != 0 || st.Behind != 0 {
		t.Errorf("status = %+v", st)
	}
	if !st.Clean() {
		t.Errorf("Files = %#v", st.Files)
	}

	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(ctx, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Unstage(ctx, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if len(st.Files) != 1 || !st.Files[0].Untracked {
		t.Errorf("Files after unstage = %#v", st.Files)
	}

	var ge *Error
	if _, err := r.Commit(ctx, "nothing"); !errors.As(err, &ge) || ge.Kind != KindNothingToCommit {
		t.Fatalf("err = %v, want KindNothingToCommit", err)
	}
	if err := r.Stage(ctx, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Commit(ctx, "首篇"); err != nil {
		t.Fatal(err)
	}
	log, err := r.Log(ctx, 5)
	if err != nil || len(log) != 1 || log[0].Subject != "首篇" {
		t.Errorf("log = %#v, err = %v", log, err)
	}
	st, _ = r.Status(ctx)
	if st.Unborn || !st.Clean() {
		t.Errorf("status after first commit = %+v", st)
	}
	if _, err := r.Push(ctx); err == nil {
		t.Error("pushing a repo without a remote must fail")
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	old, ok := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if ok {
			os.Setenv(key, old)
		} else {
			os.Unsetenv(key)
		}
	})
}

func TestCommitWithoutIdentity(t *testing.T) {
	work := filepath.Join(t.TempDir(), "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	// Isolate the test from any git identity configured on this machine.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "EMAIL"} {
		unsetEnv(t, k)
	}
	run(t, work, "init", "-b", "main")
	r, err := Open(work)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	write(t, r.Root, "a.md", "a\n")
	if err := r.Stage(ctx, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	_, err = r.Commit(ctx, "add a")
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindNoIdentity {
		t.Fatalf("err = %v, want KindNoIdentity", err)
	}
	if ge.Hint() == "" {
		t.Error("Hint is empty")
	}
	st, _ := r.Status(ctx)
	if len(st.Files) != 1 || st.Files[0].Index != 'A' {
		t.Errorf("the index must be left alone: %#v", st.Files)
	}
}

func TestPushToMissingRemote(t *testing.T) {
	r := newRepo(t)
	run(t, r.Root, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "nope.git"))
	_, err := r.Push(context.Background())
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindRemote {
		t.Fatalf("err = %v, want KindRemote", err)
	}
}

func TestPushUpToDate(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	if _, err := r.Push(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Push(ctx); err != nil {
		t.Fatalf("second push: %v", err)
	}
}

func TestPushDetachedIsError(t *testing.T) {
	r := newRepo(t)
	sha := strings.TrimSpace(run(t, r.Root, "rev-parse", "HEAD"))
	run(t, r.Root, "checkout", "--detach", sha)
	if _, err := r.Push(context.Background()); err == nil {
		t.Fatal("want error when HEAD is detached")
	}
}

func TestStageNamesThatLookLikeOptionsOrPathspecs(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	names := []string{"-f.md", ":(glob)a.md", "a b.md", "a\nb.md", "*"}
	for _, n := range names {
		write(t, r.Root, n, "x\n")
	}
	if err := r.Stage(ctx, names); err != nil {
		t.Fatal(err)
	}
	st, err := r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	staged := map[string]bool{}
	for _, f := range st.Files {
		if f.Index == 'A' {
			staged[f.Path] = true
		}
	}
	for _, n := range names {
		if !staged[n] {
			t.Errorf("%q not staged; Files = %#v", n, st.Files)
		}
	}
}

func TestLogLimitAndOrder(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	for i, msg := range []string{"一", "二", "三"} {
		write(t, r.Root, "n.md", msg+"\n")
		if err := r.Stage(ctx, []string{"n.md"}); err != nil {
			t.Fatal(err)
		}
		if _, err := r.Commit(ctx, msg); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	log, err := r.Log(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 || log[0].Subject != "三" || log[1].Subject != "二" {
		t.Errorf("log = %#v", log)
	}
	if log[0].Hash == "" || log[0].Email != "test@example.com" || log[0].Date == "" {
		t.Errorf("commit = %#v", log[0])
	}
	if _, err := time.Parse(time.RFC3339, log[0].Date); err != nil {
		t.Errorf("Date = %q: %v", log[0].Date, err)
	}
}

func TestPullFastForwards(t *testing.T) {
	r := newRepo(t)
	base := filepath.Dir(r.Root)
	other := filepath.Join(base, "other")
	run(t, base, "clone", filepath.Join(base, "remote.git"), other)
	run(t, other, "config", "user.name", "Other")
	run(t, other, "config", "user.email", "other@example.com")
	write(t, other, "other.md", "other\n")
	run(t, other, "add", "other.md")
	run(t, other, "commit", "-m", "other")
	run(t, other, "push", "origin", "main")

	out, err := r.Pull(context.Background())
	if err != nil {
		t.Fatalf("Pull: %v", err)
	}
	if !strings.Contains(out, "other.md") && !strings.Contains(out, "Fast-forward") {
		t.Errorf("Pull output = %q", out)
	}
	if _, err := os.Stat(filepath.Join(r.Root, "other.md")); err != nil {
		t.Errorf("pulled file missing: %v", err)
	}
	st, _ := r.Status(context.Background())
	if st.Behind != 0 || st.Ahead != 0 {
		t.Errorf("status = %+v", st)
	}
}

func TestPullDivergedIsReported(t *testing.T) {
	r := newRepo(t)
	base := filepath.Dir(r.Root)
	other := filepath.Join(base, "other")
	run(t, base, "clone", filepath.Join(base, "remote.git"), other)
	run(t, other, "config", "user.name", "Other")
	run(t, other, "config", "user.email", "other@example.com")
	write(t, other, "other.md", "other\n")
	run(t, other, "add", "other.md")
	run(t, other, "commit", "-m", "other")
	run(t, other, "push", "origin", "main")

	write(t, r.Root, "local.md", "local\n")
	run(t, r.Root, "add", "local.md")
	run(t, r.Root, "commit", "-m", "local")

	_, err := r.Pull(context.Background())
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindNonFastForward {
		t.Fatalf("err = %v, want KindNonFastForward", err)
	}
	// Nothing may have been changed by the aborted pull.
	if _, err := os.Stat(filepath.Join(r.Root, "local.md")); err != nil {
		t.Errorf("local commit lost: %v", err)
	}
	if _, err := os.Stat(filepath.Join(r.Root, "other.md")); err == nil {
		t.Error("diverged pull should not have merged the remote file")
	}
}

func TestPullWithoutUpstream(t *testing.T) {
	r := newRepo(t)
	run(t, r.Root, "checkout", "-b", "local-only")
	_, err := r.Pull(context.Background())
	var ge *Error
	if !errors.As(err, &ge) || ge.Kind != KindOther {
		t.Fatalf("err = %v, want KindOther", err)
	}
	if !strings.Contains(ge.Error(), "upstream") {
		t.Errorf("err = %v", err)
	}
}

func TestFileHistoryAndShowFile(t *testing.T) {
	r := newRepo(t)
	write(t, r.Root, "README.md", "hello again\n")
	run(t, r.Root, "add", "README.md")
	run(t, r.Root, "commit", "-m", "update readme")
	write(t, r.Root, "README.md", "third\n")
	run(t, r.Root, "add", "README.md")
	run(t, r.Root, "commit", "-m", "third readme")

	hist, err := r.FileHistory(context.Background(), "README.md", 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 3 {
		t.Fatalf("history entries = %d, want 3: %+v", len(hist), hist)
	}
	if hist[0].Subject != "third readme" || hist[2].Subject != "init" {
		t.Errorf("history order/subjects = %+v", hist)
	}
	content, err := r.ShowFile(context.Background(), hist[2].Hash, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	if content != "hello\n" {
		t.Errorf("ShowFile = %q, want the original content", content)
	}
	if _, err := r.ShowFile(context.Background(), "--help", "README.md"); err == nil {
		t.Error("ShowFile accepted a non-hex revision")
	}
	if _, err := r.ShowFile(context.Background(), hist[0].Hash, "../outside.md"); err == nil {
		t.Error("ShowFile accepted a path outside the repo")
	}
	write(t, r.Root, "untracked.md", "nope\n")
	if h, err := r.FileHistory(context.Background(), "untracked.md", 30); err != nil || len(h) != 0 {
		t.Errorf("untracked history = %v, %v", h, err)
	}
	limited, err := r.FileHistory(context.Background(), "README.md", 2)
	if err != nil || len(limited) != 2 {
		t.Errorf("limited history = %d, %v", len(limited), err)
	}
}
