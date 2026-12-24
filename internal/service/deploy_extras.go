package service

import (
	"context"
	"os"
	"path/filepath"

	"github.com/alan22333/inkdesk/internal/git"
)

// Branches lists the local branches of the open site.
func (s *DeployService) Branches() ([]git.Branch, error) {
	r, err := s.repo()
	if err != nil {
		return nil, err
	}
	branches, err := r.Branches(context.Background())
	if err != nil {
		return nil, wrap(err)
	}
	if branches == nil {
		branches = []git.Branch{}
	}
	return branches, nil
}

// SwitchBranch checks out a local branch and returns the fresh status.
func (s *DeployService) SwitchBranch(name string) (DeployStatus, error) {
	r, err := s.repo()
	if err != nil {
		return DeployStatus{}, err
	}
	if _, err := r.SwitchBranch(context.Background(), name); err != nil {
		return DeployStatus{}, wrap(err)
	}
	return s.statusOf(r)
}

// CommitDetail returns the changed files and patch of one commit.
func (s *DeployService) CommitDetail(hash string) (git.CommitDetail, error) {
	r, err := s.repo()
	if err != nil {
		return git.CommitDetail{}, err
	}
	detail, err := r.CommitDetail(context.Background(), hash)
	if err != nil {
		return git.CommitDetail{}, wrap(err)
	}
	return detail, nil
}

// RestoreFileFromCommit writes a file's content from a commit back to the
// working tree. Git history is untouched and the previous file is backed up.
func (s *DeployService) RestoreFileFromCommit(hash string, rel string) error {
	site, err := s.core.open()
	if err != nil {
		return err
	}
	clean, err := cleanRel(rel)
	if err != nil {
		return err
	}
	r, err := git.Open(site.root)
	if err != nil {
		return wrap(err)
	}
	if filepath.Clean(r.Root) != filepath.Clean(site.root) {
		return errf("deploy.restore", "只能在博客根目录就是 Git 仓库根目录时恢复文件", "仓库根目录与站点目录不一致：%s", r.Root)
	}
	content, err := r.ShowFile(context.Background(), hash, clean)
	if err != nil {
		return wrap(err)
	}
	abs := site.abs(clean)
	if old, rerr := os.ReadFile(abs); rerr == nil {
		if berr := s.core.backup(site, clean, old); berr != nil {
			return errf("post.backup", "", "备份当前文件失败，未恢复：%v", berr)
		}
	} else if !os.IsNotExist(rerr) {
		return errf("post.read", "", "无法读取当前文件：%v", rerr)
	}
	if werr := writeFileAtomic(abs, []byte(content), 0o644); werr != nil {
		return errf("post.write", "", "写入文件失败：%v", werr)
	}
	return nil
}

// SyncResult is the outcome of a fetch + fast-forward sync.
type SyncResult struct {
	Fetched  bool         `json:"fetched"`
	Pulled   bool         `json:"pulled"`
	Diverged bool         `json:"diverged"`
	Ahead    int          `json:"ahead"`
	Behind   int          `json:"behind"`
	Status   DeployStatus `json:"status"`
}

// Sync fetches from the remote and fast-forwards when the local branch is
// strictly behind. When both sides have commits it reports Diverged and
// changes nothing.
func (s *DeployService) Sync() (SyncResult, error) {
	r, err := s.repo()
	if err != nil {
		return SyncResult{}, err
	}
	ctx := context.Background()
	if err := r.Fetch(ctx); err != nil {
		return SyncResult{}, wrap(err)
	}
	st, err := r.Status(ctx)
	if err != nil {
		return SyncResult{}, wrap(err)
	}
	res := SyncResult{Fetched: true, Ahead: st.Ahead, Behind: st.Behind}
	if st.Behind > 0 && st.Ahead == 0 && !st.Detached && !st.Unborn {
		if _, err := r.Pull(ctx); err != nil {
			return SyncResult{}, wrap(err)
		}
		res.Pulled = true
	} else if st.Behind > 0 && st.Ahead > 0 {
		res.Diverged = true
	}
	status, err := s.statusOf(r)
	if err != nil {
		return SyncResult{}, err
	}
	res.Status = status
	res.Ahead, res.Behind = status.Ahead, status.Behind
	return res, nil
}

// ConflictContent returns the base/ours/theirs stages of a conflicted file
// so the UI can show a side-by-side comparison.
func (s *DeployService) ConflictContent(path string) (git.ConflictFile, error) {
	r, err := s.repo()
	if err != nil {
		return git.ConflictFile{}, err
	}
	out, err := r.ConflictContent(context.Background(), path)
	if err != nil {
		return git.ConflictFile{}, wrap(err)
	}
	return out, nil
}

// ResolveConflict writes content over a conflicted file (backing up the
// working copy first) and stages it as resolved.
func (s *DeployService) ResolveConflict(path string, content string) (DeployStatus, error) {
	site, err := s.core.open()
	if err != nil {
		return DeployStatus{}, err
	}
	clean, err := cleanRel(path)
	if err != nil {
		return DeployStatus{}, err
	}
	r, err := s.repo()
	if err != nil {
		return DeployStatus{}, err
	}
	abs := site.abs(clean)
	if content != "" {
		if old, rerr := os.ReadFile(abs); rerr == nil {
			if berr := s.core.backup(site, clean, old); berr != nil {
				return DeployStatus{}, errf("post.backup", "", "备份当前文件失败：%v", berr)
			}
		}
		if err := writeFileAtomic(abs, []byte(content), 0o644); err != nil {
			return DeployStatus{}, errf("post.write", "", "写入文件失败：%v", err)
		}
	}
	if err := r.Stage(context.Background(), []string{clean}); err != nil {
		return DeployStatus{}, wrap(err)
	}
	return s.statusOf(r)
}
