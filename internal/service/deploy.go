package service

import (
	"context"
	"errors"

	"github.com/alan22333/inkdesk/internal/git"
)

// DeployService exposes the git working tree: status, diffs, staging,
// committing, pushing and fetching.
type DeployService struct {
	core *Core
}

func NewDeployService(core *Core) *DeployService { return &DeployService{core: core} }

// FileChange is one changed path in the working tree.
type FileChange struct {
	Path      string `json:"path"`
	OldPath   string `json:"oldPath,omitempty"`
	Index     string `json:"index"` // staged status letter: M A D R C U or .
	Work      string `json:"work"`  // worktree status letter: M A D R C U ? or .
	Untracked bool   `json:"untracked"`
	Staged    bool   `json:"staged"`
	Added     int    `json:"added"`
	Deleted   int    `json:"deleted"`
}

// DeployStatus is the git state of the open site.
type DeployStatus struct {
	IsRepo   bool         `json:"isRepo"`
	Branch   string       `json:"branch"`
	Upstream string       `json:"upstream"`
	Ahead    int          `json:"ahead"`
	Behind   int          `json:"behind"`
	Detached bool         `json:"detached"`
	Unborn   bool         `json:"unborn"`
	Files    []FileChange `json:"files"`
	Commits  []git.Commit `json:"commits"`
	Message  string       `json:"message,omitempty"` // why it is not a repo
}

func (s *DeployService) repo() (*git.Repo, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	r, err := git.Open(site.root)
	if err != nil {
		return nil, wrap(err)
	}
	return r, nil
}

// Status reads the branch, the changed files and the latest commits.
func (s *DeployService) Status() (DeployStatus, error) {
	site, err := s.core.open()
	if err != nil {
		return DeployStatus{}, err
	}
	r, err := git.Open(site.root)
	if err != nil {
		// Not a repository is a normal state the UI explains, not a failure.
		var ge *git.Error
		if errors.As(err, &ge) && ge.Kind == git.KindNotARepo {
			return DeployStatus{IsRepo: false, Files: []FileChange{}, Commits: []git.Commit{}, Message: "not-a-repo"}, nil
		}
		return DeployStatus{}, wrap(err)
	}
	return s.statusOf(r)
}

func (s *DeployService) statusOf(r *git.Repo) (DeployStatus, error) {
	ctx := context.Background()
	st, err := r.Status(ctx)
	if err != nil {
		return DeployStatus{}, wrap(err)
	}
	out := DeployStatus{
		IsRepo:   true,
		Branch:   st.Branch,
		Upstream: st.Upstream,
		Ahead:    st.Ahead,
		Behind:   st.Behind,
		Detached: st.Detached,
		Unborn:   st.Unborn,
		Files:    make([]FileChange, 0, len(st.Files)),
		Commits:  []git.Commit{},
	}
	for _, f := range st.Files {
		fc := FileChange{
			Path:      f.Path,
			OldPath:   f.OldPath,
			Index:     string(f.Index),
			Work:      string(f.Work),
			Untracked: f.Untracked,
			Staged:    !f.Untracked && f.Index != '.',
		}
		// Added/deleted lines across both staged and unstaged changes.
		if a, d, err := r.DiffStat(ctx, f.Path, false); err == nil {
			fc.Added += a
			fc.Deleted += d
		}
		if !f.Untracked && f.Index != '.' {
			if a, d, err := r.DiffStat(ctx, f.Path, true); err == nil {
				fc.Added += a
				fc.Deleted += d
			}
		}
		out.Files = append(out.Files, fc)
	}
	if log, err := r.Log(ctx, 5); err == nil && log != nil {
		out.Commits = log
	}
	return out, nil
}

// Diff returns the patch for one changed file.
func (s *DeployService) Diff(path string, staged bool) (git.Patch, error) {
	r, err := s.repo()
	if err != nil {
		return git.Patch{}, err
	}
	p, err := r.Diff(context.Background(), path, staged)
	if err != nil {
		return git.Patch{}, wrap(err)
	}
	return p, nil
}

// Stage adds paths to the git index and returns the fresh status.
func (s *DeployService) Stage(paths []string) (DeployStatus, error) {
	r, err := s.repo()
	if err != nil {
		return DeployStatus{}, err
	}
	if err := r.Stage(context.Background(), paths); err != nil {
		return DeployStatus{}, wrap(err)
	}
	return s.statusOf(r)
}

// Unstage removes paths from the git index and returns the fresh status.
func (s *DeployService) Unstage(paths []string) (DeployStatus, error) {
	r, err := s.repo()
	if err != nil {
		return DeployStatus{}, err
	}
	if err := r.Unstage(context.Background(), paths); err != nil {
		return DeployStatus{}, wrap(err)
	}
	return s.statusOf(r)
}

// Commit records the staged changes and returns the new commit hash.
func (s *DeployService) Commit(message string) (string, error) {
	r, err := s.repo()
	if err != nil {
		return "", err
	}
	sha, err := r.Commit(context.Background(), message)
	if err != nil {
		return "", wrap(err)
	}
	return sha, nil
}

// Push sends the current branch to its upstream and returns git's output.
func (s *DeployService) Push() (string, error) {
	r, err := s.repo()
	if err != nil {
		return "", err
	}
	out, err := r.Push(context.Background())
	if err != nil {
		return "", wrap(err)
	}
	return out, nil
}

// Pull integrates the upstream branch, fast-forward only, and returns git's
// output. Diverged branches fail without touching the working tree.
func (s *DeployService) Pull() (string, error) {
	r, err := s.repo()
	if err != nil {
		return "", err
	}
	out, err := r.Pull(context.Background())
	if err != nil {
		return "", wrap(err)
	}
	return out, nil
}

// Fetch refreshes the remote-tracking branches.
func (s *DeployService) Fetch() error {
	r, err := s.repo()
	if err != nil {
		return err
	}
	if err := r.Fetch(context.Background()); err != nil {
		return wrap(err)
	}
	return nil
}
