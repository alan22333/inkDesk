package service

import (
	"os"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/post"
)

func parseUserDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, l := range []string{
		post.DateLayout, time.RFC3339, "2006-01-02 15:04", "2006-01-02T15:04",
		"2006-01-02", "2006-01-02 15:04:05 -0700",
	} {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func newPostRequest(req CreatePostRequest) engine.NewPostRequest {
	date := time.Now()
	if t, ok := parseUserDate(req.Date); ok {
		date = t
	}
	return engine.NewPostRequest{Title: req.Title, Slug: req.Slug, Layout: req.Layout, Date: date}
}

// PreviewCreate computes the path a new post would be created at without
// writing anything, so the dialog can show the resulting file name live.
func (s *PostService) PreviewCreate(req CreatePostRequest) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	res, err := site.eng.NewPost(site.root, newPostRequest(req))
	if err != nil {
		return "", errf("post.create", "", "无法新建文章：%v", err)
	}
	rel, err := cleanRel(res.Path)
	if err != nil {
		return "", err
	}
	return rel, nil
}

// editPosts applies fn to every valid Markdown post in paths and writes back
// only files whose front matter actually changed.
func (s *PostService) editPosts(paths []string, fn func(p *post.Post) bool) (int, error) {
	site, err := s.core.open()
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, rawPath := range paths {
		rel, kind, err := s.checkPostPath(site, rawPath)
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(site.abs(rel))
		if err != nil {
			continue
		}
		p, err := parsePost(site.eng, raw)
		if err != nil {
			continue
		}
		if !fn(p) {
			continue
		}
		out, err := p.Bytes()
		if err != nil {
			return changed, wrap(err)
		}
		if string(out) == string(raw) {
			continue
		}
		if err := s.core.backup(site, rel, raw); err != nil {
			return changed, errf("post.backup", "", "备份旧文件失败，未修改：%v", err)
		}
		if err := writeFileAtomic(site.abs(rel), out, 0o644); err != nil {
			return changed, errf("post.write", "", "写入文章失败：%v", err)
		}
		changed++
		_ = kind
	}
	return changed, nil
}

func splitTaxonomy(s string) []string {
	parts := strings.Split(s, "/")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// UpdateTaxonomy renames, merges or removes a tag or category path across
// all posts. Passing an empty `to` removes it. It returns how many posts
// were updated.
func (s *PostService) UpdateTaxonomy(kind string, from string, to string) (int, error) {
	if _, err := s.core.open(); err != nil {
		return 0, err
	}
	from = strings.TrimSpace(from)
	to = strings.TrimSpace(to)
	if from == "" {
		return 0, errf("post.taxonomy", "", "原标签或分类不能为空")
	}
	list, err := s.List()
	if err != nil {
		return 0, err
	}
	paths := make([]string, 0, len(list))
	for _, sum := range list {
		if sum.Broken == "" {
			paths = append(paths, sum.Path)
		}
	}
	switch kind {
	case "tags":
		if from == to {
			return 0, nil
		}
		return s.editPosts(paths, func(p *post.Post) bool {
			changed := false
			next := make([]string, 0, len(p.Tags))
			for _, tag := range p.Tags {
				if tag == from {
					changed = true
					if to == "" {
						continue
					}
					if !containsString(next, to) {
						next = append(next, to)
					}
					continue
				}
				if !containsString(next, tag) {
					next = append(next, tag)
				}
			}
			if changed {
				p.Tags = next
			}
			return changed
		})
	case "categories":
		fromParts := splitTaxonomy(from)
		toParts := splitTaxonomy(to)
		if len(fromParts) == 0 || slicesEqual(fromParts, toParts) {
			return 0, nil
		}
		return s.editPosts(paths, func(p *post.Post) bool {
			cats := p.Categories
			if len(cats) < len(fromParts) {
				return false
			}
			for i := range fromParts {
				if cats[i] != fromParts[i] {
					return false
				}
			}
			changed := false
			rest := cats[len(fromParts):]
			next := append(append([]string{}, toParts...), rest...)
			if !slicesEqual(next, cats) {
				changed = true
				if len(next) == 0 {
					p.Categories = []string{}
				} else {
					p.Categories = next
				}
			}
			return changed
		})
	default:
		return 0, errf("post.taxonomy", "", "不支持的项目类型：%q", kind)
	}
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// AddTagToPosts adds a tag to the selected posts (skipping ones that already
// have it) and returns how many posts changed.
func (s *PostService) AddTagToPosts(paths []string, tag string) (int, error) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return 0, errf("post.taxonomy", "", "标签不能为空")
	}
	return s.editPosts(paths, func(p *post.Post) bool {
		if containsString(p.Tags, tag) {
			return false
		}
		p.Tags = append(append([]string{}, p.Tags...), tag)
		return true
	})
}

// RemoveTagFromPosts removes a tag from the selected posts.
func (s *PostService) RemoveTagFromPosts(paths []string, tag string) (int, error) {
	tag = strings.TrimSpace(tag)
	return s.editPosts(paths, func(p *post.Post) bool {
		next := make([]string, 0, len(p.Tags))
		changed := false
		for _, t := range p.Tags {
			if t == tag {
				changed = true
				continue
			}
			next = append(next, t)
		}
		if changed {
			p.Tags = next
		}
		return changed
	})
}
