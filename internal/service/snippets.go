package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Snippet is a reusable text fragment or new-post template. Content may use
// {{title}}, {{date}}, {{time}}, {{year}}, {{filename}} and {{cursor}}.
type Snippet struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // "snippet" or "template"
	Description string `json:"description,omitempty"`
	Content     string `json:"content"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type snippetFile struct {
	Snippets []Snippet `json:"snippets"`
}

const (
	snippetKindSnippet  = "snippet"
	snippetKindTemplate = "template"
	snippetMaxContent   = 256 << 10
)

func (s *AppService) snippetFilePath() string {
	return filepath.Join(s.core.st.Dir(), "snippets.json")
}

func readSnippetFile(path string) ([]Snippet, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f snippetFile
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &f); err != nil {
			// Preserve the damaged file and fall back to an empty library
			// (Snippets reseeds defaults) instead of making the dialog unusable.
			_ = os.Rename(path, path+".bak")
			return nil, nil
		}
	}
	if f.Snippets == nil {
		return []Snippet{}, nil
	}
	return f.Snippets, nil
}

func writeSnippetFile(path string, list []Snippet) error {
	if list == nil {
		list = []Snippet{}
	}
	raw, err := json.MarshalIndent(snippetFile{Snippets: list}, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(raw, '\n'), 0o644)
}

func newSnippetID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "s-" + hex.EncodeToString(b[:])
	}
	return "s-" + strings.ReplaceAll(time.Now().Format("150405.000000000"), ".", "")
}

func defaultSnippets(lang string) []Snippet {
	now := time.Now().UnixMilli()
	if lang == "en" {
		return []Snippet{
			{
				ID: "seed-more", Name: "Read more divider", Kind: snippetKindSnippet,
				Description: "Hide the rest of the post behind Hexo's more tag.",
				Content:     "<!-- more -->\n", CreatedAt: now, UpdatedAt: now,
			},
			{
				ID: "seed-tech", Name: "Tech article outline", Kind: snippetKindTemplate,
				Description: "A ready outline for a tutorial post.",
				Content:     "## Background\n\n\n## Steps\n\n1. \n\n## Notes\n\n\n## Summary\n\n",
				CreatedAt:   now, UpdatedAt: now,
			},
		}
	}
	return []Snippet{
		{
			ID: "seed-more", Name: "阅读更多分隔", Kind: snippetKindSnippet,
			Description: "插入摘要分隔，列表页只显示分隔前的内容。",
			Content:     "<!-- more -->\n", CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "seed-tech", Name: "技术文章模板", Kind: snippetKindTemplate,
			Description: "适用于教程与原理总结的文章骨架。",
			Content:     "## 背景\n\n\n## 核心思路\n\n\n## 实践步骤\n\n1. \n\n## 总结\n\n",
			CreatedAt:   now, UpdatedAt: now,
		},
	}
}

func normalizeSnippet(in Snippet) (Snippet, error) {
	in.ID = strings.TrimSpace(in.ID)
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Kind = strings.TrimSpace(in.Kind)
	if in.Kind != snippetKindTemplate {
		in.Kind = snippetKindSnippet
	}
	if in.Name == "" {
		return in, errf("snippet.name", "", "片段名称不能为空")
	}
	if len(in.Name) > 120 {
		return in, errf("snippet.name", "", "片段名称过长")
	}
	if len(in.Content) > snippetMaxContent {
		return in, errf("snippet.content", "", "片段内容过长（上限 256 KB）")
	}
	return in, nil
}

// Snippets lists the user's snippets and templates. On first run a couple of
// starter entries are seeded so the feature is discoverable.
func (s *AppService) Snippets() ([]Snippet, error) {
	s.snipMu.Lock()
	defer s.snipMu.Unlock()
	path := s.snippetFilePath()
	list, err := readSnippetFile(path)
	if err != nil {
		return nil, errf("snippet.read", "", "无法读取片段库：%v", err)
	}
	if list == nil {
		list = defaultSnippets(s.core.st.Get().Language)
		if err := writeSnippetFile(path, list); err != nil {
			return nil, errf("snippet.save", "", "无法保存片段库：%v", err)
		}
	}
	return append([]Snippet(nil), list...), nil
}

// SaveSnippet creates a snippet (empty ID) or updates an existing one and
// returns the fresh list.
func (s *AppService) SaveSnippet(in Snippet) ([]Snippet, error) {
	in, err := normalizeSnippet(in)
	if err != nil {
		return nil, err
	}
	s.snipMu.Lock()
	defer s.snipMu.Unlock()
	path := s.snippetFilePath()
	list, err := readSnippetFile(path)
	if err != nil {
		return nil, errf("snippet.read", "", "无法读取片段库：%v", err)
	}
	if list == nil {
		list = []Snippet{}
	}
	now := time.Now().UnixMilli()
	found := false
	for i := range list {
		if in.ID != "" && list[i].ID == in.ID {
			in.CreatedAt = list[i].CreatedAt
			if in.CreatedAt == 0 {
				in.CreatedAt = now
			}
			in.UpdatedAt = now
			list[i] = in
			found = true
			break
		}
	}
	if !found {
		if in.ID == "" {
			in.ID = newSnippetID()
		}
		in.CreatedAt = now
		in.UpdatedAt = now
		list = append(list, in)
	}
	if err := writeSnippetFile(path, list); err != nil {
		return nil, errf("snippet.save", "", "无法保存片段库：%v", err)
	}
	return append([]Snippet(nil), list...), nil
}

// DeleteSnippet removes a snippet by ID and returns the fresh list.
func (s *AppService) DeleteSnippet(id string) ([]Snippet, error) {
	s.snipMu.Lock()
	defer s.snipMu.Unlock()
	path := s.snippetFilePath()
	list, err := readSnippetFile(path)
	if err != nil {
		return nil, errf("snippet.read", "", "无法读取片段库：%v", err)
	}
	kept := make([]Snippet, 0, len(list))
	for _, item := range list {
		if item.ID != id {
			kept = append(kept, item)
		}
	}
	if err := writeSnippetFile(path, kept); err != nil {
		return nil, errf("snippet.save", "", "无法保存片段库：%v", err)
	}
	return kept, nil
}
