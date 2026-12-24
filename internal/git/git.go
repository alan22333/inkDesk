// Package git wraps the system git for the operations a blog needs: status,
// diff, stage, unstage, commit, push and fetch. It never runs a destructive
// command (reset, force push, checkout --).
//
// Commands run with LC_ALL=C so that output and error messages do not depend
// on the user's language, and with terminal prompts disabled so a desktop
// app never hangs waiting for a credential to be typed. Credentials still
// come from the user's own helpers (osxkeychain, SSH agent, and so on).
//
// Output is parsed from git's machine-readable formats (-z, --porcelain=v2),
// which keep paths raw even when they contain spaces or non-ASCII characters.
package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/alan22333/inkdesk/internal/runner"
)

// Kind classifies a failure so the UI can explain what to do next.
type Kind string

const (
	KindNotARepo        Kind = "not_a_repo"
	KindNoGit           Kind = "no_git"
	KindNothingToCommit Kind = "nothing_to_commit"
	KindNoIdentity      Kind = "no_identity"
	KindNonFastForward  Kind = "non_fast_forward"
	KindRejected        Kind = "rejected"
	KindAuth            Kind = "auth"
	KindRemote          Kind = "remote"
	KindPath            Kind = "path"
	KindOther           Kind = "other"
)

// Error is a git failure with a classification and a next step.
type Error struct {
	Kind   Kind
	Op     string
	Output string
	Err    error
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("git %s: %v", e.Op, e.Err)
	if out := lastLines(e.Output, 5); out != "" {
		msg += "\n" + out
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

// Hint suggests what to do about the failure. The UI should prefer its own
// localised text keyed on Kind.
func (e *Error) Hint() string {
	switch e.Kind {
	case KindNoGit:
		return "Install git and make sure it is in PATH."
	case KindNotARepo:
		return "This folder is not a git repository. Run `git init` there, or open a different folder."
	case KindNothingToCommit:
		return "There is nothing staged to commit. Stage the files you want to include first."
	case KindNoIdentity:
		return "git does not know who you are. Run `git config --global user.name \"Your Name\"` and `git config --global user.email you@example.com`."
	case KindNonFastForward:
		return "The remote has commits you do not have. Run `git fetch` and then `git pull --rebase` (or merge) in a terminal, then push again."
	case KindRejected:
		return "The remote rejected the push. Check branch protection rules and your permissions on the repository."
	case KindAuth:
		return "The remote rejected your credentials. Sign in again (GitHub: `gh auth login`, or check your SSH key / credential helper)."
	case KindRemote:
		return "The remote could not be reached. Check the remote URL with `git remote -v` and your network connection."
	case KindPath:
		return "The path must be a file inside the repository."
	}
	return ""
}

// exitError reports a command that ran and exited with a non-zero status.
type exitError struct{ code int }

func (e *exitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func isExit(err error, code int) bool {
	var ee *exitError
	return errors.As(err, &ee) && ee.code == code
}

// Status is the working tree and branch state.
type Status struct {
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Detached bool
	Unborn   bool // the branch has no commits yet
	Files    []FileStatus
}

// Clean reports whether there are no changes to commit.
func (s Status) Clean() bool { return len(s.Files) == 0 }

// FileStatus is one changed path. Index and Work hold git's status letters:
// 'M' modified, 'A' added, 'D' deleted, 'R' renamed, 'C' copied, '?' untracked.
type FileStatus struct {
	Path      string
	OldPath   string // set when the file was renamed or copied
	Index     byte
	Work      byte
	Untracked bool
}

// Patch is a unified diff.
type Patch struct {
	Text      string `json:"text"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
}

// Commit is one entry of the history.
type Commit struct {
	Hash    string `json:"hash"`
	Author  string `json:"author"`
	Email   string `json:"email"`
	Date    string `json:"date"` // RFC 3339
	Subject string `json:"subject"`
}

// Repo is a git repository. Paths passed to its methods are relative to Root
// and use forward slashes.
type Repo struct {
	Root string
}

// diffCap limits how much diff text is kept for one file.
const diffCap = 4 << 20

// Open returns the repository that contains dir, or a KindNotARepo error.
func Open(dir string) (*Repo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, &Error{Kind: KindPath, Op: "open", Err: err}
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return nil, &Error{Kind: KindNotARepo, Op: "open", Err: errors.New("not a directory")}
	}
	res, err := execGit(ctx0(), runner.Cmd{Dir: abs, Args: []string{"rev-parse", "--show-toplevel"}})
	if err != nil {
		if res == nil {
			var se *runner.StartError
			if errors.As(err, &se) && se.NotFound() {
				return nil, &Error{Kind: KindNoGit, Op: "rev-parse", Err: err}
			}
			return nil, err
		}
		return nil, &Error{Kind: KindNotARepo, Op: "rev-parse", Err: errors.New("not a git repository"), Output: res.Output}
	}
	root := strings.TrimSpace(res.Stdout)
	if root == "" {
		return nil, &Error{Kind: KindNotARepo, Op: "rev-parse", Err: errors.New("not a git repository")}
	}
	return &Repo{Root: root}, nil
}

// Status reads the branch and working tree state.
func (r *Repo) Status(ctx context.Context) (Status, error) {
	res, err := r.git(ctx, runner.Cmd{Env: []string{"GIT_OPTIONAL_LOCKS=0"}},
		"status", "--porcelain=v2", "-z", "--branch", "--untracked-files=all")
	if err != nil {
		return Status{}, wrap("status", res, err)
	}
	return parseStatus(res.Stdout)
}

func parseStatus(out string) (Status, error) {
	var st Status
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		switch {
		case f == "":
		case strings.HasPrefix(f, "# branch.oid "):
			st.Unborn = strings.TrimSpace(f[len("# branch.oid "):]) == "(initial)"
		case strings.HasPrefix(f, "# branch.head "):
			head := strings.TrimSpace(f[len("# branch.head "):])
			st.Detached = head == "(detached)"
			if !st.Detached {
				st.Branch = head
			}
		case strings.HasPrefix(f, "# branch.upstream "):
			st.Upstream = strings.TrimSpace(f[len("# branch.upstream "):])
		case strings.HasPrefix(f, "# branch.ab "):
			parts := strings.Fields(f[len("# branch.ab "):])
			if len(parts) == 2 {
				st.Ahead, _ = strconv.Atoi(strings.TrimPrefix(parts[0], "+"))
				st.Behind, _ = strconv.Atoi(strings.TrimPrefix(parts[1], "-"))
			}
		case strings.HasPrefix(f, "1 "):
			// "1 XY sub mH mI mW hH hI path"
			parts := strings.SplitN(f, " ", 9)
			if len(parts) != 9 || len(parts[1]) != 2 {
				return st, fmt.Errorf("git status: cannot parse %q", f)
			}
			st.Files = append(st.Files, FileStatus{Index: parts[1][0], Work: parts[1][1], Path: parts[8]})
		case strings.HasPrefix(f, "2 "):
			// "2 XY sub mH mI mW hH hI X<score> path" NUL "origPath"
			parts := strings.SplitN(f, " ", 10)
			if len(parts) != 10 || len(parts[1]) != 2 {
				return st, fmt.Errorf("git status: cannot parse %q", f)
			}
			fs := FileStatus{Index: parts[1][0], Work: parts[1][1], Path: parts[9]}
			if i+1 < len(fields) {
				fs.OldPath = fields[i+1]
				i++
			}
			st.Files = append(st.Files, fs)
		case strings.HasPrefix(f, "u "):
			// "u XY sub m1 m2 m3 mW h1 h2 h3 path"
			parts := strings.SplitN(f, " ", 11)
			if len(parts) != 11 || len(parts[1]) != 2 {
				return st, fmt.Errorf("git status: cannot parse %q", f)
			}
			st.Files = append(st.Files, FileStatus{Index: parts[1][0], Work: parts[1][1], Path: parts[10]})
		case strings.HasPrefix(f, "? "):
			st.Files = append(st.Files, FileStatus{Path: f[2:], Index: '?', Work: '?', Untracked: true})
		}
	}
	return st, nil
}

// Diff returns the unified diff of one path. staged selects the index
// against HEAD instead of the working tree against the index. An untracked
// file is diffed against an empty file.
func (r *Repo) Diff(ctx context.Context, path string, staged bool) (Patch, error) {
	rel, err := r.rel(path)
	if err != nil {
		return Patch{}, err
	}
	args := []string{"-c", "core.quotePath=false", "--literal-pathspecs", "diff", "--no-color", "--no-ext-diff", "--find-renames"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--", rel)
	res, err := r.git(ctx, runner.Cmd{MaxOutput: diffCap}, args...)
	if err != nil {
		return Patch{}, wrap("diff", res, err)
	}
	if !staged && res.Stdout == "" {
		untracked, err := r.untracked(ctx, rel)
		if err != nil {
			return Patch{}, err
		}
		if untracked {
			res, err = r.diffAgainstEmpty(ctx, rel, "--no-color", "--no-ext-diff")
			if err != nil {
				return Patch{}, err
			}
		}
	}
	text := res.Stdout
	return Patch{
		Text:      text,
		Binary:    strings.Contains(text, "Binary files ") || strings.Contains(text, "GIT binary patch"),
		Truncated: res.Truncated,
	}, nil
}

// DiffStat returns the number of added and deleted lines for one path. A
// binary file counts as zero.
func (r *Repo) DiffStat(ctx context.Context, path string, staged bool) (added, deleted int, err error) {
	rel, err := r.rel(path)
	if err != nil {
		return 0, 0, err
	}
	args := []string{"--literal-pathspecs", "diff", "--numstat"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--", rel)
	res, err := r.git(ctx, runner.Cmd{}, args...)
	if err != nil {
		return 0, 0, wrap("diff", res, err)
	}
	line := strings.TrimSpace(firstLine(res.Stdout))
	if line == "" && !staged {
		untracked, err := r.untracked(ctx, rel)
		if err != nil {
			return 0, 0, err
		}
		if untracked {
			res, err = r.diffAgainstEmpty(ctx, rel, "--numstat")
			if err != nil {
				return 0, 0, err
			}
			line = strings.TrimSpace(firstLine(res.Stdout))
		}
	}
	if line == "" {
		return 0, 0, nil
	}
	parts := strings.SplitN(line, "\t", 3)
	if len(parts) < 2 {
		return 0, 0, fmt.Errorf("git diff: cannot parse %q", line)
	}
	if parts[0] == "-" || parts[1] == "-" {
		return 0, 0, nil // binary
	}
	added, _ = strconv.Atoi(parts[0])
	deleted, _ = strconv.Atoi(parts[1])
	return added, deleted, nil
}

// untracked reports whether rel is an untracked file that is not ignored.
func (r *Repo) untracked(ctx context.Context, rel string) (bool, error) {
	res, err := r.git(ctx, runner.Cmd{}, "--literal-pathspecs", "ls-files", "--others", "--exclude-standard", "-z", "--", rel)
	if err != nil {
		return false, wrap("ls-files", res, err)
	}
	return res.Stdout != "", nil
}

// diffAgainstEmpty runs `git diff --no-index` between an empty file and
// rel, which is how an untracked file is shown. Anything that is not a
// regular file has no such diff.
func (r *Repo) diffAgainstEmpty(ctx context.Context, rel string, flags ...string) (*runner.Result, error) {
	fi, err := os.Lstat(filepath.Join(r.Root, filepath.FromSlash(rel)))
	if err != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
		// A missing, non-regular or empty file has nothing to show: git would
		// only print a "new file mode" header with no content.
		return &runner.Result{}, nil
	}
	args := append([]string{"-c", "core.quotePath=false", "--literal-pathspecs", "diff"}, flags...)
	args = append(args, "--no-index", "--", os.DevNull, rel)
	res, err := r.git(ctx, runner.Cmd{MaxOutput: diffCap}, args...)
	if err != nil && !isExit(err, 1) {
		// Exit status 1 just means the files differ.
		return res, wrap("diff", res, err)
	}
	return res, nil
}

// Stage adds paths to the index.
func (r *Repo) Stage(ctx context.Context, paths []string) error {
	args, err := r.pathArgs("add", nil, paths)
	if err != nil {
		return err
	}
	res, err := r.git(ctx, runner.Cmd{}, args...)
	if err != nil {
		return wrap("add", res, err)
	}
	return nil
}

// Unstage removes paths from the index, keeping the working tree as is.
func (r *Repo) Unstage(ctx context.Context, paths []string) error {
	born, err := r.hasHead(ctx)
	if err != nil {
		return err
	}
	cmd, flags := "restore", []string{"--staged"}
	if !born {
		// Without a commit to restore from, drop the entries from the index.
		cmd, flags = "rm", []string{"--cached", "-q"}
	}
	args, err := r.pathArgs(cmd, flags, paths)
	if err != nil {
		return err
	}
	res, err := r.git(ctx, runner.Cmd{}, args...)
	if err != nil {
		return wrap(cmd, res, err)
	}
	return nil
}

// Commit records the staged changes and returns the new commit's hash.
func (r *Repo) Commit(ctx context.Context, message string) (string, error) {
	if strings.TrimSpace(message) == "" {
		return "", &Error{Kind: KindOther, Op: "commit", Err: errors.New("commit message is empty")}
	}
	// Exit status 1 from --quiet means the index differs from HEAD.
	if res, err := r.git(ctx, runner.Cmd{}, "diff", "--cached", "--quiet"); err == nil {
		return "", &Error{Kind: KindNothingToCommit, Op: "commit", Err: errors.New("nothing staged to commit")}
	} else if !isExit(err, 1) {
		return "", wrap("commit", res, err)
	}
	// Refuse to commit under an identity git had to guess from the machine.
	if res, err := r.git(ctx, runner.Cmd{}, "-c", "user.useConfigOnly=true", "var", "GIT_COMMITTER_IDENT"); err != nil {
		if isExit(err, 128) {
			return "", &Error{Kind: KindNoIdentity, Op: "commit", Err: errors.New("no committer identity is configured"), Output: res.Stderr}
		}
		return "", wrap("commit", res, err)
	}
	res, err := r.git(ctx, runner.Cmd{Stdin: message}, "commit", "--file=-", "--cleanup=verbatim")
	if err != nil {
		return "", wrap("commit", res, err)
	}
	head, err := r.git(ctx, runner.Cmd{}, "rev-parse", "HEAD")
	if err != nil {
		return "", wrap("rev-parse", head, err)
	}
	return strings.TrimSpace(head.Stdout), nil
}

// Log returns the most recent commits, newest first.
func (r *Repo) Log(ctx context.Context, limit int) ([]Commit, error) {
	if limit <= 0 {
		limit = 20
	}
	born, err := r.hasHead(ctx)
	if err != nil {
		return nil, err
	}
	if !born {
		return nil, nil
	}
	// With -z each record is terminated by NUL instead of a newline.
	res, err := r.git(ctx, runner.Cmd{}, "log", "-z", "-n", strconv.Itoa(limit), "--format=%H%x00%an%x00%ae%x00%aI%x00%s")
	if err != nil {
		return nil, wrap("log", res, err)
	}
	return parseCommits(res.Stdout)
}

// parseCommits decodes the -z --format=%H%x00%an%x00%ae%x00%aI%x00%s output
// shared by Log and FileHistory.
func parseCommits(stdout string) ([]Commit, error) {
	// Stdout is rebuilt line by line and ends with a newline; the NUL that
	// terminates the last record comes before it.
	out := strings.TrimSuffix(stdout, "\n")
	fields := strings.Split(out, "\x00")
	if n := len(fields); n > 0 && fields[n-1] == "" {
		fields = fields[:n-1]
	}
	if len(out) == 0 {
		return nil, nil
	}
	if len(fields)%5 != 0 {
		return nil, fmt.Errorf("git log: cannot parse %d fields", len(fields))
	}
	commits := make([]Commit, 0, len(fields)/5)
	for i := 0; i < len(fields); i += 5 {
		commits = append(commits, Commit{
			Hash: fields[i], Author: fields[i+1], Email: fields[i+2], Date: fields[i+3], Subject: fields[i+4],
		})
	}
	return commits, nil
}

// FileHistory returns the commits that touched rel, newest first, at most
// limit entries. An untracked file yields no commits rather than an error.
func (r *Repo) FileHistory(ctx context.Context, rel string, limit int) ([]Commit, error) {
	if limit <= 0 {
		limit = 30
	}
	clean, err := r.rel(rel)
	if err != nil {
		return nil, err
	}
	born, err := r.hasHead(ctx)
	if err != nil || !born {
		return nil, err
	}
	res, err := r.git(ctx, runner.Cmd{}, "--literal-pathspecs", "log", "-z", "-n", strconv.Itoa(limit),
		"--format=%H%x00%an%x00%ae%x00%aI%x00%s", "--", clean)
	if err != nil {
		return nil, wrap("log", res, err)
	}
	return parseCommits(res.Stdout)
}

// ShowFile returns the content of rel at a commit revision. The revision is
// restricted to hex object names so it cannot smuggle in git options.
func (r *Repo) ShowFile(ctx context.Context, rev, rel string) (string, error) {
	if !validRev(rev) {
		return "", &Error{Kind: KindPath, Op: "show", Err: fmt.Errorf("invalid revision %q", rev)}
	}
	clean, err := r.rel(rel)
	if err != nil {
		return "", err
	}
	res, err := r.git(ctx, runner.Cmd{}, "show", rev+":"+clean)
	if err != nil {
		return "", wrap("show", res, err)
	}
	if len(res.Stdout) > diffCap {
		return "", &Error{Kind: KindOther, Op: "show", Err: fmt.Errorf("file at %s is larger than %d bytes", rev, diffCap)}
	}
	return res.Stdout, nil
}

func validRev(rev string) bool {
	if len(rev) < 4 || len(rev) > 64 {
		return false
	}
	for _, c := range rev {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// Fetch downloads the remote history without changing the working tree.
func (r *Repo) Fetch(ctx context.Context) error {
	res, err := r.git(ctx, runner.Cmd{}, "fetch")
	if err != nil {
		return wrap("fetch", res, err)
	}
	return nil
}

// Pull integrates the upstream branch into the current one, fast-forward only.
// It never creates a merge commit or rebases: when the local branch has its
// own commits it fails with KindNonFastForward and leaves everything alone.
func (r *Repo) Pull(ctx context.Context) (string, error) {
	st, err := r.Status(ctx)
	if err != nil {
		return "", err
	}
	if st.Detached || st.Branch == "" {
		return "", &Error{Kind: KindOther, Op: "pull", Err: errors.New("HEAD is detached; check out a branch first")}
	}
	if st.Unborn {
		return "", &Error{Kind: KindOther, Op: "pull", Err: errors.New("the current branch has no commits yet")}
	}
	if st.Upstream == "" {
		return "", &Error{Kind: KindOther, Op: "pull", Err: errors.New("the current branch has no upstream; push it first to set one")}
	}
	res, err := r.git(ctx, runner.Cmd{}, "pull", "--ff-only")
	if err == nil {
		return res.Output, nil
	}
	lower := strings.ToLower(outputOf(res))
	if strings.Contains(lower, "not possible to fast-forward") ||
		strings.Contains(lower, "diverging branches") ||
		strings.Contains(lower, "have diverged") {
		return "", &Error{Kind: KindNonFastForward, Op: "pull", Err: errors.New("the local branch and the remote have diverged"), Output: outputOf(res)}
	}
	return "", wrap("pull", res, err)
}

// Push sends the current branch to its upstream, setting the upstream when
// the branch has none. It never forces. The returned text is git's report of
// what it pushed.
func (r *Repo) Push(ctx context.Context) (string, error) {
	st, err := r.Status(ctx)
	if err != nil {
		return "", err
	}
	if st.Detached || st.Branch == "" {
		return "", &Error{Kind: KindOther, Op: "push", Err: errors.New("HEAD is detached; check out a branch first")}
	}
	args := []string{"push", "--porcelain"}
	if st.Upstream == "" {
		remote, err := r.defaultRemote(ctx)
		if err != nil {
			return "", err
		}
		if remote == "" {
			return "", &Error{Kind: KindRemote, Op: "push", Err: errors.New("no remote is configured")}
		}
		args = append(args, "--set-upstream", remote, st.Branch)
	}
	res, err := r.git(ctx, runner.Cmd{}, args...)
	if err == nil {
		return res.Output, nil
	}
	if res != nil && strings.Contains(res.Stdout, "[rejected]") {
		// Tell "the remote has newer commits" apart from other rejections by
		// looking at the history after a fetch.
		if r.Fetch(ctx) == nil {
			if after, serr := r.Status(ctx); serr == nil && after.Behind > 0 {
				return "", &Error{Kind: KindNonFastForward, Op: "push", Err: errors.New("the remote has commits you do not have"), Output: res.Output}
			}
		}
		return "", &Error{Kind: KindRejected, Op: "push", Err: errors.New("the remote rejected the push"), Output: res.Output}
	}
	return "", wrap("push", res, err)
}

// defaultRemote returns "origin" when it exists, otherwise the first remote.
func (r *Repo) defaultRemote(ctx context.Context) (string, error) {
	res, err := r.git(ctx, runner.Cmd{}, "remote")
	if err != nil {
		return "", wrap("remote", res, err)
	}
	remotes := strings.Fields(res.Stdout)
	if len(remotes) == 0 {
		return "", nil
	}
	for _, name := range remotes {
		if name == "origin" {
			return name, nil
		}
	}
	return remotes[0], nil
}

// hasHead reports whether the repository has at least one commit.
func (r *Repo) hasHead(ctx context.Context) (bool, error) {
	res, err := r.git(ctx, runner.Cmd{}, "rev-parse", "-q", "--verify", "HEAD")
	if err == nil {
		return true, nil
	}
	if isExit(err, 1) {
		return false, nil
	}
	return false, wrap("rev-parse", res, err)
}

// pathArgs builds "git --literal-pathspecs cmd flags... -- paths...".
func (r *Repo) pathArgs(cmd string, flags []string, paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, &Error{Kind: KindPath, Op: cmd, Err: errors.New("no paths given")}
	}
	args := append([]string{"--literal-pathspecs", cmd}, flags...)
	args = append(args, "--")
	for _, p := range paths {
		rel, err := r.rel(p)
		if err != nil {
			return nil, err
		}
		args = append(args, rel)
	}
	return args, nil
}

// rel validates that path names a file inside the repository and returns it
// cleaned, with forward slashes.
func (r *Repo) rel(path string) (string, error) {
	outside := &Error{Kind: KindPath, Op: "path", Err: fmt.Errorf("%q is not a file inside the repository", path)}
	if path == "" || filepath.IsAbs(path) || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) {
		return "", outside
	}
	clean := filepath.Clean(filepath.FromSlash(path))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", outside
	}
	return filepath.ToSlash(clean), nil
}

// git runs a git command in the repository.
func (r *Repo) git(ctx context.Context, c runner.Cmd, args ...string) (*runner.Result, error) {
	c.Args = args
	c.Dir = r.Root
	return execGit(ctx, c)
}

// execGit executes git and returns its result. A non-zero exit status is
// reported as an *exitError; an error of any other type means the command
// never ran to completion.
func execGit(ctx context.Context, c runner.Cmd) (*runner.Result, error) {
	c.Path = "git"
	c.Env = append([]string{"LC_ALL=C", "GIT_TERMINAL_PROMPT=0"}, c.Env...)
	res, err := runner.Run(ctx, c, nil)
	if err != nil {
		return res, err
	}
	if res.ExitCode != 0 {
		return res, &exitError{res.ExitCode}
	}
	return res, nil
}

func ctx0() context.Context { return context.Background() }

// wrap turns a failed command into an *Error.
func wrap(op string, res *runner.Result, err error) error {
	if err == nil {
		return nil
	}
	var se *runner.StartError
	if errors.As(err, &se) && se.NotFound() {
		return &Error{Kind: KindNoGit, Op: op, Err: err}
	}
	var ee *exitError
	if errors.As(err, &ee) {
		kind := classifyRemote(res, err)
		return &Error{Kind: kind, Op: op, Err: err, Output: outputOf(res)}
	}
	return &Error{Kind: KindOther, Op: op, Err: err, Output: outputOf(res)}
}

// classifyRemote guesses the kind of a network or permission failure from
// git's (English, because of LC_ALL=C) messages.
func classifyRemote(res *runner.Result, err error) Kind {
	lower := strings.ToLower(outputOf(res))
	switch {
	case strings.Contains(lower, "authentication failed"),
		strings.Contains(lower, "could not read username"),
		strings.Contains(lower, "could not read password"),
		strings.Contains(lower, "permission denied (publickey)"),
		strings.Contains(lower, "invalid username or password"),
		strings.Contains(lower, "terminal prompts disabled"),
		strings.Contains(lower, "support for password authentication was removed"):
		return KindAuth
	case strings.Contains(lower, "does not appear to be a git repository"),
		strings.Contains(lower, "could not resolve host"),
		strings.Contains(lower, "could not read from remote repository"),
		strings.Contains(lower, "unable to access"),
		strings.Contains(lower, "no configured push destination"),
		strings.Contains(lower, "does not have any commits yet"):
		return KindRemote
	}
	return KindOther
}

func outputOf(res *runner.Result) string {
	if res == nil {
		return ""
	}
	return res.Output
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// lastLines returns up to n non-empty lines from the end of s.
func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	var kept []string
	for i := len(lines) - 1; i >= 0 && len(kept) < n; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			kept = append([]string{lines[i]}, kept...)
		}
	}
	return strings.Join(kept, "\n")
}
