package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/runner"
)

// Branch is one local branch.
type Branch struct {
	Name     string `json:"name"`
	Upstream string `json:"upstream"`
	Current  bool   `json:"current"`
}

// CommitDetail is a commit with its changed files and patch.
type CommitDetail struct {
	Commit    Commit   `json:"commit"`
	Files     []string `json:"files"`
	Patch     string   `json:"patch"`
	Truncated bool     `json:"truncated"`
}

// Branches lists local branches, with the current branch first.
func (r *Repo) Branches(ctx context.Context) ([]Branch, error) {
	res, err := r.git(ctx, runner.Cmd{}, "for-each-ref",
		"--format=%(refname:short)%00%(upstream:short)%00%(HEAD)", "refs/heads")
	if err != nil {
		return nil, wrap("branch", res, err)
	}
	var out []Branch
	for _, line := range strings.Split(strings.TrimRight(res.Stdout, "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) < 3 {
			continue
		}
		out = append(out, Branch{Name: parts[0], Upstream: parts[1], Current: strings.TrimSpace(parts[2]) == "*"})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func validBranchName(name string) error {
	if name == "" || len(name) > 200 {
		return errors.New("branch name is empty or too long")
	}
	if strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\r\n~^:?*[\\") || strings.Contains(name, "..") || strings.HasSuffix(name, ".lock") {
		return fmt.Errorf("invalid branch name %q", name)
	}
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") {
		return fmt.Errorf("invalid branch name %q", name)
	}
	return nil
}

// SwitchBranch checks out an existing local branch. Git refuses the switch
// when it would overwrite uncommitted changes, so nothing is lost.
func (r *Repo) SwitchBranch(ctx context.Context, name string) (string, error) {
	if err := validBranchName(name); err != nil {
		return "", &Error{Kind: KindOther, Op: "switch", Err: err}
	}
	if res, err := r.git(ctx, runner.Cmd{}, "check-ref-format", "--branch", name); err != nil {
		return "", &Error{Kind: KindOther, Op: "switch", Err: err, Output: outputOf(res)}
	}
	res, err := r.git(ctx, runner.Cmd{}, "switch", name)
	if err != nil {
		return "", wrap("switch", res, err)
	}
	return res.Output, nil
}

// CommitDetail returns the metadata, changed file list and patch of a commit.
func (r *Repo) CommitDetail(ctx context.Context, rev string) (CommitDetail, error) {
	if !validRev(rev) {
		return CommitDetail{}, &Error{Kind: KindPath, Op: "show", Err: fmt.Errorf("invalid revision %q", rev)}
	}
	metaRes, err := r.git(ctx, runner.Cmd{}, "show", "-s", "--format=%H%x00%an%x00%ae%x00%aI%x00%s", rev)
	if err != nil {
		return CommitDetail{}, wrap("show", metaRes, err)
	}
	commits, err := parseCommits(metaRes.Stdout)
	if err != nil || len(commits) == 0 {
		return CommitDetail{}, &Error{Kind: KindOther, Op: "show", Err: fmt.Errorf("cannot parse commit %s", rev)}
	}
	filesRes, err := r.git(ctx, runner.Cmd{}, "diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--root", rev)
	if err != nil {
		return CommitDetail{}, wrap("show", filesRes, err)
	}
	files := []string{}
	for _, f := range strings.Split(filesRes.Stdout, "\x00") {
		if f = strings.TrimSpace(f); f != "" {
			files = append(files, f)
		}
	}
	patchRes, err := r.git(ctx, runner.Cmd{}, "show", "--format=", "--patch", "--no-color", rev)
	if err != nil {
		return CommitDetail{}, wrap("show", patchRes, err)
	}
	patch := patchRes.Stdout
	truncated := false
	if len(patch) > diffCap {
		patch = patch[:diffCap]
		truncated = true
	}
	return CommitDetail{Commit: commits[0], Files: files, Patch: patch, Truncated: truncated}, nil
}

// CommitActivity counts commits per local calendar day since the given time.
func (r *Repo) CommitActivity(ctx context.Context, since time.Time) (map[string]int, error) {
	out := map[string]int{}
	born, err := r.hasHead(ctx)
	if err != nil || !born {
		return out, err
	}
	res, err := r.git(ctx, runner.Cmd{}, "log", "--since="+since.Format(time.RFC3339), "--date=short", "--pretty=format:%ad")
	if err != nil {
		return nil, wrap("log", res, err)
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out[line]++
		}
	}
	return out, nil
}

// ConflictFile holds the three stages of a conflicted file. Ours and Theirs
// are empty when that side deleted the file.
type ConflictFile struct {
	Path   string `json:"path"`
	Base   string `json:"base"`
	Ours   string `json:"ours"`
	Theirs string `json:"theirs"`
}

// ConflictContent reads the base/ours/theirs stages of a conflicted file.
func (r *Repo) ConflictContent(ctx context.Context, rel string) (ConflictFile, error) {
	clean, err := r.rel(rel)
	if err != nil {
		return ConflictFile{}, err
	}
	readStage := func(stage int) (string, error) {
		res, err := r.git(ctx, runner.Cmd{}, "show", fmt.Sprintf(":%d:%s", stage, clean))
		if err != nil {
			lower := strings.ToLower(outputOf(res))
			if strings.Contains(lower, "does not exist") || strings.Contains(lower, "exists on disk, but not in") ||
				strings.Contains(lower, "missing") || strings.Contains(lower, "fatal: path") || strings.Contains(lower, "unknown revision") {
				return "", nil
			}
			return "", wrap("show", res, err)
		}
		if len(res.Stdout) > diffCap {
			res.Stdout = res.Stdout[:diffCap]
		}
		return res.Stdout, nil
	}
	base, err := readStage(1)
	if err != nil {
		return ConflictFile{}, err
	}
	ours, err := readStage(2)
	if err != nil {
		return ConflictFile{}, err
	}
	theirs, err := readStage(3)
	if err != nil {
		return ConflictFile{}, err
	}
	return ConflictFile{Path: clean, Base: base, Ours: ours, Theirs: theirs}, nil
}
