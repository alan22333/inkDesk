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
