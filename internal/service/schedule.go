package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ScheduledPost is one entry in the site's publish schedule. Schedules are
// stored per site in InkDesk's config directory (not inside the blog repo).
type ScheduledPost struct {
	Path      string `json:"path"`
	Title     string `json:"title"`
	PublishAt int64  `json:"publishAt"` // unix milliseconds
}

// SchedulePublished reports one post that the scheduler published.
type SchedulePublished struct {
	Path    string `json:"path"`
	NewPath string `json:"newPath"`
	Title   string `json:"title"`
}

// ScheduleFailure reports a scheduled post that could not be published.
type ScheduleFailure struct {
	Path    string `json:"path"`
	Title   string `json:"title"`
	Code    string `json:"code"` // missing | publish | save
	Message string `json:"message,omitempty"`
}

// ScheduleRun is the result of ProcessScheduled.
type ScheduleRun struct {
	Published []SchedulePublished `json:"published"`
	Failed    []ScheduleFailure   `json:"failed"`
	Scheduled []ScheduledPost     `json:"scheduled"`
}

type scheduleFile struct {
	Sites map[string][]ScheduledPost `json:"sites"`
}

func (s *PostService) scheduleFilePath() string {
	return filepath.Join(s.core.st.Dir(), "schedules.json")
}

func loadScheduleFile(path string) (scheduleFile, error) {
	f := scheduleFile{Sites: map[string][]ScheduledPost{}}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &f); err != nil {
			return scheduleFile{Sites: map[string][]ScheduledPost{}}, err
		}
	}
	if f.Sites == nil {
		f.Sites = map[string][]ScheduledPost{}
	}
	return f, nil
}

func saveScheduleFile(path string, f scheduleFile) error {
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(raw, '\n'), 0o644)
}

func sortSchedules(list []ScheduledPost) []ScheduledPost {
	out := append([]ScheduledPost(nil), list...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].PublishAt != out[j].PublishAt {
			return out[i].PublishAt < out[j].PublishAt
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// Schedules lists the posts scheduled to be published for the open site.
func (s *PostService) Schedules() ([]ScheduledPost, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	s.schedMu.Lock()
	defer s.schedMu.Unlock()
	f, err := loadScheduleFile(s.scheduleFilePath())
	if err != nil {
		return nil, errf("schedule.read", "", "无法读取定时发布计划：%v", err)
	}
	return sortSchedules(f.Sites[site.root]), nil
}

// SchedulePost adds or updates the publish time of one post. A zero
// publishAt uses the post's own future date.
func (s *PostService) SchedulePost(path string, publishAt int64) ([]ScheduledPost, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	detail, err := s.Get(path)
	if err != nil {
		return nil, err
	}
	if detail.Page {
		return nil, errf("post.schedule.page", "", "页面不能加入定时发布")
	}
	title := detail.Title
	if strings.TrimSpace(title) == "" {
		title = titleFromFile(detail.Path)
	}
	if publishAt <= 0 {
		t, ok := parsePostDay(detail.Date)
		if !ok {
			return nil, errf("post.schedule.nodate", "先在文章中设置发布日期", "这篇文章没有可用的发布日期")
		}
		publishAt = t.UnixMilli()
	}

	s.schedMu.Lock()
	defer s.schedMu.Unlock()
	f, err := loadScheduleFile(s.scheduleFilePath())
	if err != nil {
		return nil, errf("schedule.read", "", "无法读取定时发布计划：%v", err)
	}
	list := f.Sites[site.root]
	replaced := false
	for i := range list {
		if list[i].Path == detail.Path {
			list[i] = ScheduledPost{Path: detail.Path, Title: title, PublishAt: publishAt}
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, ScheduledPost{Path: detail.Path, Title: title, PublishAt: publishAt})
	}
	list = sortSchedules(list)
	f.Sites[site.root] = list
	if err := saveScheduleFile(s.scheduleFilePath(), f); err != nil {
		return nil, errf("schedule.save", "", "无法保存定时发布计划：%v", err)
	}
	return append([]ScheduledPost(nil), list...), nil
}

// UnschedulePost removes one post from the schedule.
func (s *PostService) UnschedulePost(path string) ([]ScheduledPost, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	clean, err := cleanRel(path)
	if err != nil {
		return nil, err
	}
	s.schedMu.Lock()
	defer s.schedMu.Unlock()
	f, err := loadScheduleFile(s.scheduleFilePath())
	if err != nil {
		return nil, errf("schedule.read", "", "无法读取定时发布计划：%v", err)
	}
	list := f.Sites[site.root]
	kept := make([]ScheduledPost, 0, len(list))
	for _, e := range list {
		if e.Path != clean {
			kept = append(kept, e)
		}
	}
	f.Sites[site.root] = kept
	if err := saveScheduleFile(s.scheduleFilePath(), f); err != nil {
		return nil, errf("schedule.save", "", "无法保存定时发布计划：%v", err)
	}
	return append([]ScheduledPost(nil), kept...), nil
}

// ProcessScheduled publishes every scheduled post whose time has arrived.
// Drafts are moved/published through the normal flow; hidden front-matter
// posts get their visibility flipped. Running it when no entry is due is a
// cheap no-op and safe to call periodically.
func (s *PostService) ProcessScheduled() (ScheduleRun, error) {
	site, err := s.core.open()
	if err != nil {
		return ScheduleRun{}, err
	}
	s.schedMu.Lock()
	defer s.schedMu.Unlock()
	run := ScheduleRun{
		Published: []SchedulePublished{},
		Failed:    []ScheduleFailure{},
		Scheduled: []ScheduledPost{},
	}
	f, err := loadScheduleFile(s.scheduleFilePath())
	if err != nil {
		return run, errf("schedule.read", "", "无法读取定时发布计划：%v", err)
	}
	list := f.Sites[site.root]
	if len(list) == 0 {
		return run, nil
	}
	now := time.Now().UnixMilli()
	remaining := make([]ScheduledPost, 0, len(list))
	changed := false
	for _, entry := range list {
		if entry.PublishAt > now {
			remaining = append(remaining, entry)
			continue
		}
		changed = true
		detail, gerr := s.Get(entry.Path)
		if gerr != nil {
			run.Failed = append(run.Failed, ScheduleFailure{
				Path: entry.Path, Title: entry.Title, Code: "missing", Message: gerr.Error(),
			})
			continue
		}
		title := detail.Title
		if strings.TrimSpace(title) == "" {
			title = entry.Title
		}
		if detail.Draft {
			d, perr := s.Publish(entry.Path)
			if perr != nil {
				run.Failed = append(run.Failed, ScheduleFailure{
					Path: entry.Path, Title: title, Code: "publish", Message: perr.Error(),
				})
				continue
			}
			run.Published = append(run.Published, SchedulePublished{
				Path: entry.Path, NewPath: d.Path, Title: title,
			})
			continue
		}
		if detail.Published != nil && !*detail.Published {
			visible := true
			d, serr := s.Save(SavePostRequest{
				Path: detail.Path, ContentHash: detail.ContentHash,
				Title: detail.Title, Description: detail.Description, Date: detail.Date,
				Tags: detail.Tags, Categories: detail.Categories, TOC: detail.TOC,
				Published: &visible, Extra: detail.Extra, Body: detail.Body,
			})
			if serr != nil {
				run.Failed = append(run.Failed, ScheduleFailure{
					Path: entry.Path, Title: title, Code: "save", Message: serr.Error(),
				})
				continue
			}
			run.Published = append(run.Published, SchedulePublished{
				Path: entry.Path, NewPath: d.Path, Title: title,
			})
			continue
		}
		// Already visible: nothing to publish, just drop the stale schedule.
	}
	if changed {
		f.Sites[site.root] = remaining
		if err := saveScheduleFile(s.scheduleFilePath(), f); err != nil {
			return run, errf("schedule.save", "", "无法保存定时发布计划：%v", err)
		}
	}
	run.Scheduled = sortSchedules(remaining)
	return run, nil
}

// scheduleError is used by tests to inspect the wrapped error code.
func scheduleError(err error) string {
	if err == nil {
		return ""
	}
	var se *Error
	if errors.As(err, &se) {
		return se.Code
	}
	return fmt.Sprintf("%T", err)
}
