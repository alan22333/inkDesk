package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/git"
	"github.com/alan22333/inkdesk/internal/platform"
	"github.com/alan22333/inkdesk/internal/post"
)

// PostService lists, reads, saves, creates, renames and deletes posts.
type PostService struct {
	core *Core

	searchMu    sync.Mutex
	searchCache map[string]searchCacheEntry

	schedMu sync.Mutex
}

type searchCacheEntry struct {
	modTime int64
	size    int64
	body    string
}

func NewPostService(core *Core) *PostService { return &PostService{core: core} }

// parsePost reads front matter using the engine's visibility dialect.
func parsePost(eng engine.Engine, raw []byte) (*post.Post, error) {
	if hp, ok := eng.(engine.HiddenRuleProvider); ok {
		if r := hp.HiddenRule(); r.Key != "" {
			return post.ParseWith(raw, post.Options{HiddenKey: r.Key, HiddenValue: r.HiddenValue})
		}
	}
	return post.ParseWith(raw, post.Options{})
}

// PostSummary is one row of the post list.
type PostSummary struct {
	Path       string         `json:"path"` // relative to the site root
	Title      string         `json:"title"`
	Date       string         `json:"date"`
	Tags       []string       `json:"tags"`
	Categories []string       `json:"categories"`
	Draft      bool           `json:"draft"` // lives in _drafts
	Page       bool           `json:"page"`  // a page under source/, not a post
	Published  *bool          `json:"published"`
	TOC        *bool          `json:"toc"`
	Words      int            `json:"words"`
	Excerpt    string         `json:"excerpt"`
	Size       int64          `json:"size"`
	ModTime    int64          `json:"modTime"` // unix milliseconds
	URL        string         `json:"url"`
	Warnings   []post.Warning `json:"warnings"`
	Broken     string         `json:"broken"` // why the file could not be parsed
}

// PostDetail is a post as shown in the editor.
type PostDetail struct {
	PostSummary
	Description string       `json:"description"`
	Body        string       `json:"body"`
	Extra       []post.Extra `json:"extra"`
	ContentHash string       `json:"contentHash"`
}

// SavePostRequest is the full editor state sent back on save.
type SavePostRequest struct {
	Path        string       `json:"path"`
	ContentHash string       `json:"contentHash"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Date        string       `json:"date"`
	Tags        []string     `json:"tags"`
	Categories  []string     `json:"categories"`
	TOC         *bool        `json:"toc"`
	Published   *bool        `json:"published"`
	Extra       []post.Extra `json:"extra"`
	Body        string       `json:"body"`
}

// CreatePostRequest asks for a new post file.
type CreatePostRequest struct {
	Title  string `json:"title"`
	Slug   string `json:"slug,omitempty"` // optional explicit file slug
	Layout string `json:"layout"`         // "post" (default), "draft" or "page"
	Date   string `json:"date,omitempty"` // optional YYYY-MM-DD HH:mm:ss; empty means now
}

// RenameRequest renames a post file inside its directory.
type RenameRequest struct {
	Path    string `json:"path"`
	NewName string `json:"newName"` // new file name including .md
}

// RenamePreview tells the UI what a rename would do before it happens.
type RenamePreview struct {
	OldPath    string `json:"oldPath"`
	NewPath    string `json:"newPath"`
	OldURL     string `json:"oldURL"`
	NewURL     string `json:"newURL"`
	URLChanged bool   `json:"urlChanged"`
	URLKnown   bool   `json:"urlKnown"`
	Exists     bool   `json:"exists"` // a file already has the new name
	Problem    string `json:"problem,omitempty"`
}

// postKind says where a file lives: a published post, a draft, or a page.
type postKind int

const (
	kindPost postKind = iota
	kindDraft
	kindPage
)

// kindOfRel classifies a validated post/page path.
func kindOfRel(paths engine.Paths, rel string) postKind {
	if paths.Posts != "" && strings.HasPrefix(rel, paths.Posts+"/") {
		return kindPost
	}
	if paths.Drafts != "" && strings.HasPrefix(rel, paths.Drafts+"/") {
		return kindDraft
	}
	return kindPage
}

// List returns every post in _posts, draft in _drafts and page under source.
func (s *PostService) List() ([]PostSummary, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	paths := site.paths()
	out := []PostSummary{}
	for _, dir := range []struct {
		rel  string
		kind postKind
	}{
		{paths.Posts, kindPost},
		{paths.Drafts, kindDraft},
	} {
		if dir.rel == "" {
			continue
		}
		out = append(out, s.walkMarkdown(site, dir.rel, dir.kind)...)
	}
	// Pages are Markdown files below source/ outside _posts and _drafts.
	if paths.SourceDir != "" {
		seen := make(map[string]bool, len(out))
		for _, p := range out {
			seen[p.Path] = true
		}
		for _, p := range s.walkMarkdown(site, paths.SourceDir, kindPage) {
			if seen[p.Path] {
				continue
			}
			seen[p.Path] = true
			out = append(out, p)
		}
	}
	return out, nil
}

// walkMarkdown collects Markdown files under dir, skipping hidden and
// underscore-prefixed entries (which includes _posts and _drafts).
func (s *PostService) walkMarkdown(site *openSite, dir string, kind postKind) []PostSummary {
	root := site.abs(dir)
	paths := site.paths()
	out := []PostSummary{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			if p != root && kind == kindPage {
				// Pages never include posts, drafts, or dependency folders.
				if name == "node_modules" || name == "vendor" {
					return filepath.SkipDir
				}
				if relOS, rerr := filepath.Rel(site.root, p); rerr == nil {
					rel := filepath.ToSlash(relOS)
					if rel == paths.Posts || rel == paths.Drafts {
						return filepath.SkipDir
					}
				}
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || !isPostFile(name) {
			return nil
		}
		relOS, err := filepath.Rel(site.root, p)
		if err != nil {
			return nil
		}
		info, _ := d.Info()
		out = append(out, s.summarize(site, filepath.ToSlash(relOS), kind, info))
		return nil
	})
	return out
}

func isPostFile(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown")
}

func (s *PostService) summarize(site *openSite, rel string, kind postKind, info fs.FileInfo) PostSummary {
	sum := PostSummary{Path: rel, Draft: kind == kindDraft, Page: kind == kindPage, Tags: []string{}, Categories: []string{}, Warnings: []post.Warning{}}
	if info != nil {
		sum.Size = info.Size()
		sum.ModTime = info.ModTime().UnixMilli()
	}
	raw, err := os.ReadFile(site.abs(rel))
	if err != nil {
		sum.Broken = "无法读取文件: " + err.Error()
		return sum
	}
	if info == nil {
		if fi, err := os.Stat(site.abs(rel)); err == nil {
			sum.Size = fi.Size()
			sum.ModTime = fi.ModTime().UnixMilli()
		}
	}
	p, err := parsePost(site.eng, raw)
	if err != nil {
		sum.Title = titleFromFile(rel)
		sum.Broken = err.Error()
		return sum
	}
	s.fillSummary(site, &sum, rel, p)
	return sum
}

func titleFromFile(rel string) string {
	base := path.Base(rel)
	return strings.TrimSuffix(base, path.Ext(base))
}

func (s *PostService) fillSummary(site *openSite, sum *PostSummary, rel string, p *post.Post) {
	sum.Title = p.Title
	sum.Date = post.NormalizeDate(p.Date)
	if p.Tags != nil {
		sum.Tags = p.Tags
	}
	if p.Categories != nil {
		sum.Categories = p.Categories
	}
	if p.Warnings != nil {
		sum.Warnings = p.Warnings
	}
	sum.TOC = p.TOC
	sum.Published = p.Published
	sum.Words = countWords(p.Body)
	sum.Excerpt = excerpt(p.Body)
	if !sum.Draft {
		u, err := site.eng.PostURL(site.root, rel, engine.PostRef{Title: p.Title, Date: p.Date, Categories: p.Categories})
		if err == nil {
			sum.URL = u
		}
	}
}

func countWords(body string) int {
	words, inWord := 0, false
	for _, r := range body {
		switch {
		case unicode.Is(unicode.Han, r):
			words++
			inWord = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if !inWord {
				words++
				inWord = true
			}
		default:
			inWord = false
		}
	}
	return words
}

func excerpt(body string) string {
	text := strings.Join(strings.Fields(body), " ")
	runes := []rune(text)
	if len(runes) > 120 {
		return string(runes[:120]) + "…"
	}
	return text
}

// Get reads one post for the editor.
func (s *PostService) Get(rel string) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	rel, kind, err := s.checkPostPath(site, rel)
	if err != nil {
		return PostDetail{}, err
	}
	raw, err := os.ReadFile(site.abs(rel))
	if err != nil {
		return PostDetail{}, errf("post.read", "", "无法读取文章：%v", err)
	}
	return s.detailFrom(site, rel, kind, raw)
}

func (s *PostService) detailFrom(site *openSite, rel string, kind postKind, raw []byte) (PostDetail, error) {
	p, err := parsePost(site.eng, raw)
	if err != nil {
		return PostDetail{}, errf("post.parse", "请检查 Front Matter 的 YAML 语法", "这篇文章的 Front Matter 无法解析：%v", err)
	}
	sum := PostSummary{Path: rel, Draft: kind == kindDraft, Page: kind == kindPage, Tags: []string{}, Categories: []string{}}
	if fi, err := os.Stat(site.abs(rel)); err == nil {
		sum.Size = fi.Size()
		sum.ModTime = fi.ModTime().UnixMilli()
	}
	s.fillSummary(site, &sum, rel, p)
	extra := p.Extra
	if extra == nil {
		extra = []post.Extra{}
	}
	return PostDetail{
		PostSummary: sum,
		Description: p.Description,
		Body:        p.Body,
		Extra:       extra,
		ContentHash: sha256hex(raw),
	}, nil
}

// checkPostPath validates that rel is a post under _posts, a draft under
// _drafts, or a Markdown page below the source directory.
func (s *PostService) checkPostPath(site *openSite, rel string) (clean string, kind postKind, err error) {
	clean, err = cleanRel(rel)
	if err != nil {
		return "", 0, err
	}
	paths := site.paths()
	switch {
	case paths.Posts != "" && strings.HasPrefix(clean, paths.Posts+"/"):
		return clean, kindPost, nil
	case paths.Drafts != "" && strings.HasPrefix(clean, paths.Drafts+"/"):
		return clean, kindDraft, nil
	case paths.SourceDir != "" && isPageRel(paths, clean):
		return clean, kindPage, nil
	}
	return "", 0, errf("post.outside", "只能编辑 _posts、_drafts 或 source 下的 Markdown 页面", "路径不在文章目录内：%q", rel)
}

// isPageRel reports whether clean is a Markdown page below the source dir:
// not inside an underscore/dot entry, and with a Markdown extension.
func isPageRel(paths engine.Paths, clean string) bool {
	if paths.SourceDir == "" {
		return false
	}
	if paths.Posts != "" && (clean == paths.Posts || strings.HasPrefix(clean, paths.Posts+"/")) {
		return false
	}
	if paths.Drafts != "" && (clean == paths.Drafts || strings.HasPrefix(clean, paths.Drafts+"/")) {
		return false
	}
	rest := clean
	if paths.SourceDir != "." {
		var ok bool
		rest, ok = strings.CutPrefix(clean, paths.SourceDir+"/")
		if !ok || rest == "" {
			return false
		}
	}
	segments := strings.Split(rest, "/")
	for _, seg := range segments {
		if seg == "" || strings.HasPrefix(seg, ".") || strings.HasPrefix(seg, "_") {
			return false
		}
		if paths.SourceDir == "." && (seg == "node_modules" || seg == "vendor") {
			return false
		}
	}
	return isPostFile(segments[len(segments)-1])
}

// isDirPage reports whether rel is an index page whose folder defines its URL
// (source/about/index.md -> /about/).
func isDirPage(rel string) bool {
	base := strings.ToLower(path.Base(rel))
	return base == "index.md" || base == "index.markdown"
}

// applySaveRequest parses raw and overlays the editor state on it. It does
// not touch the disk; Save and SaveConflictCopy share it.
func applySaveRequest(eng engine.Engine, raw []byte, req SavePostRequest) ([]byte, error) {
	p, err := parsePost(eng, raw)
	if err != nil {
		return nil, errf("post.parse", "请检查 Front Matter 的 YAML 语法", "这篇文章的 Front Matter 无法解析：%v", err)
	}

	p.Title = req.Title
	p.Description = req.Description
	// The editor shows the normalised date; only replace the source text
	// when the date actually changed.
	if post.NormalizeDate(req.Date) != post.NormalizeDate(p.Date) {
		p.Date = req.Date
	}
	p.Tags = req.Tags
	p.Categories = req.Categories
	p.TOC = req.TOC
	p.Published = req.Published
	p.Body = req.Body

	// Reconcile the extra fields: the request carries the full list.
	want := make(map[string]string, len(req.Extra))
	for _, e := range req.Extra {
		want[e.Key] = e.Raw
		if p.ExtraValue(e.Key) == e.Raw {
			continue
		}
		if err := p.SetExtra(e.Key, e.Raw); err != nil {
			return nil, errf("post.extra", "检查「"+e.Key+"」的 YAML 写法", "字段 %s 的值不是合法的 YAML：%v", e.Key, err)
		}
	}
	for _, key := range p.ExtraKeys() {
		if _, ok := want[key]; !ok {
			p.RemoveExtra(key)
		}
	}

	out, err := p.Bytes()
	if errors.Is(err, post.ErrNoFrontMatter) {
		// The file had no front matter and the request adds fields: create it.
		if err = p.EnableFrontMatter(); err == nil {
			out, err = p.Bytes()
		}
	}
	if err != nil {
		return nil, errf("post.save", "", "无法生成文章内容：%v", err)
	}
	return out, nil
}

// Save writes the editor state back to disk. Only fields whose values differ
// from the file are rewritten; everything else stays byte-for-byte.
func (s *PostService) Save(req SavePostRequest) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	rel, kind, err := s.checkPostPath(site, req.Path)
	if err != nil {
		return PostDetail{}, err
	}
	abs := site.abs(rel)
	raw, err := os.ReadFile(abs)
	if err != nil {
		return PostDetail{}, errf("post.read", "", "无法读取文章：%v", err)
	}
	if req.ContentHash != "" && sha256hex(raw) != req.ContentHash {
		return PostDetail{}, errf("post.conflict", "文件在磁盘上已被其他程序修改。重新加载后会看到最新内容。",
			"这篇文章在打开后被外部修改了")
	}
	out, err := applySaveRequest(site.eng, raw, req)
	if err != nil {
		return PostDetail{}, err
	}
	if string(out) != string(raw) {
		if err := s.core.backup(site, rel, raw); err != nil {
			return PostDetail{}, errf("post.backup", "", "备份旧文件失败，未保存：%v", err)
		}
		if err := writeFileAtomic(abs, out, 0o644); err != nil {
			return PostDetail{}, errf("post.write", "", "写入文章失败：%v", err)
		}
	}
	return s.detailFrom(site, rel, kind, out)
}

// SaveConflictCopy writes the editor's version of a conflicted post to the
// app's backups folder instead of over the file that changed on disk. The
// returned path tells the user where their copy went.
func (s *PostService) SaveConflictCopy(req SavePostRequest) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	rel, _, err := s.checkPostPath(site, req.Path)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(site.abs(rel))
	if err != nil {
		return "", errf("post.read", "", "无法读取文章：%v", err)
	}
	out, err := applySaveRequest(site.eng, raw, req)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(site.root))
	dir := filepath.Join(s.core.st.BackupDir(), hex.EncodeToString(sum[:4]), "conflicts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", errf("post.backup", "", "无法创建备份目录：%v", err)
	}
	name := time.Now().Format("20060102-150405.000") + "-" + strings.ReplaceAll(rel, "/", "-")
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, out, 0o644); err != nil {
		return "", errf("post.backup", "", "保存副本失败：%v", err)
	}
	return target, nil
}

// Create makes a new post file from the engine's scaffold.
func (s *PostService) Create(req CreatePostRequest) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	res, err := site.eng.NewPost(site.root, newPostRequest(req))
	if err != nil {
		return PostDetail{}, errf("post.create", "", "无法新建文章：%v", err)
	}
	rel, err := cleanRel(res.Path)
	if err != nil {
		return PostDetail{}, err
	}
	abs := site.abs(rel)
	if _, err := os.Stat(abs); err == nil {
		return PostDetail{}, errf("post.exists", "换一个标题，或先处理同名文件", "文件已存在：%s", rel)
	}
	if err := writeFileAtomic(abs, res.Content, 0o644); err != nil {
		return PostDetail{}, errf("post.write", "", "写入文章失败：%v", err)
	}
	return s.detailFrom(site, rel, kindOfRel(site.paths(), rel), res.Content)
}

// PreviewRename computes the effect of a rename without touching the disk.
func (s *PostService) PreviewRename(req RenameRequest) (RenamePreview, error) {
	site, err := s.core.open()
	if err != nil {
		return RenamePreview{}, err
	}
	rel, kind, err := s.checkPostPath(site, req.Path)
	if err != nil {
		return RenamePreview{}, err
	}
	newRel, perr := renamedRel(kind, site.paths().SourceDir, rel, req.NewName)
	if perr != "" {
		return RenamePreview{OldPath: rel, NewPath: rel, Problem: perr}, nil
	}
	pv := RenamePreview{OldPath: rel, NewPath: newRel}
	if kind == kindPage && isDirPage(newRel) && path.Dir(newRel) != site.paths().SourceDir {
		// A folder page is renamed as a whole, so a conflict is a folder.
		if _, err := os.Stat(filepath.Dir(site.abs(newRel))); err == nil {
			pv.Exists = true
		}
	} else if _, err := os.Stat(site.abs(newRel)); err == nil {
		pv.Exists = true
	}
	raw, err := os.ReadFile(site.abs(rel))
	if err != nil {
		return pv, nil
	}
	p, err := parsePost(site.eng, raw)
	if err != nil || kind == kindDraft {
		return pv, nil
	}
	ref := engine.PostRef{Title: p.Title, Date: p.Date, Categories: p.Categories}
	oldURL, err1 := site.eng.PostURL(site.root, rel, ref)
	newURL, err2 := site.eng.PostURL(site.root, newRel, ref)
	if err1 == nil && err2 == nil {
		pv.OldURL, pv.NewURL, pv.URLKnown = oldURL, newURL, true
		pv.URLChanged = oldURL != newURL
	}
	return pv, nil
}

// renamedRel validates NewName and returns the new path. Posts and drafts
// keep their directory; folder pages (source/name/index.md) are renamed by
// renaming the folder. A non-empty second result explains why the name is
// rejected.
func renamedRel(kind postKind, sourceDir, rel, newName string) (string, string) {
	name := strings.TrimSpace(newName)
	if name == "" {
		return "", "文件名不能为空"
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return "", "文件名不能包含路径分隔符"
	}
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return "", "文件名不能以 . 或 _ 开头"
	}
	if kind == kindPage && isDirPage(rel) && path.Dir(rel) != sourceDir {
		// Swap the page's own folder for the new name, keeping its parent.
		newRel := path.Join(path.Dir(path.Dir(rel)), name, path.Base(rel))
		if newRel == rel {
			return rel, ""
		}
		return newRel, ""
	}
	if !isPostFile(name) {
		name += ".md"
	}
	if name == path.Base(rel) {
		return rel, ""
	}
	return path.Join(path.Dir(rel), name), ""
}

// Rename moves a post file to a new name in the same directory.
func (s *PostService) Rename(req RenameRequest) (PostDetail, error) {
	pv, err := s.PreviewRename(req)
	if err != nil {
		return PostDetail{}, err
	}
	if pv.Problem != "" {
		return PostDetail{}, errf("post.rename", "", "无法重命名：%s", pv.Problem)
	}
	if pv.Exists {
		return PostDetail{}, errf("post.exists", "换一个文件名，或先处理同名文件", "文件已存在：%s", pv.NewPath)
	}
	if pv.OldPath == pv.NewPath {
		return s.Get(pv.OldPath)
	}
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	paths := site.paths()
	oldAbs, newAbs := site.abs(pv.OldPath), site.abs(pv.NewPath)
	if kind := kindOfRel(paths, pv.OldPath); kind == kindPage && isDirPage(pv.OldPath) && path.Dir(pv.OldPath) != paths.SourceDir {
		if err := os.MkdirAll(filepath.Dir(newAbs), 0o755); err != nil {
			return PostDetail{}, errf("post.rename", "", "重命名失败：%v", err)
		}
		if err := os.Rename(oldAbs, newAbs); err != nil {
			return PostDetail{}, errf("post.rename", "", "重命名失败：%v", err)
		}
		_ = os.Remove(filepath.Dir(oldAbs)) // only succeeds when the old folder is now empty
	} else if err := os.Rename(oldAbs, newAbs); err != nil {
		return PostDetail{}, errf("post.rename", "", "重命名失败：%v", err)
	}
	raw, err := os.ReadFile(newAbs)
	if err != nil {
		return PostDetail{}, err
	}
	return s.detailFrom(site, pv.NewPath, kindOfRel(paths, pv.NewPath), raw)
}

// Delete removes a post file. It is moved to the trash (or to the backups
// directory when no trash is available), never deleted outright.
func (s *PostService) Delete(rel string) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	clean, kind, err := s.checkPostPath(site, rel)
	if err != nil {
		return "", err
	}
	dirPage := kind == kindPage && isDirPage(clean) && path.Dir(clean) != site.paths().SourceDir
	abs := site.abs(clean)
	raw, err := os.ReadFile(abs)
	if err != nil {
		return "", errf("post.read", "", "无法读取文章：%v", err)
	}
	if err := s.core.backup(site, clean, raw); err != nil {
		return "", errf("post.backup", "", "备份失败，未删除：%v", err)
	}
	name := path.Base(clean)
	if dirPage {
		// Keep the folder name visible in the Trash instead of "index.md".
		name = path.Base(path.Dir(clean)) + path.Ext(clean)
	}
	where, err := s.core.trash(site, abs, name)
	if err != nil {
		return "", errf("post.delete", "", "移动到回收站失败：%v", err)
	}
	if dirPage {
		_ = os.Remove(filepath.Dir(abs)) // drop the page folder when nothing else is in it
	}
	return where, nil
}

// publishedDraftTarget asks the engine where a published draft belongs; most
// engines just move the file to _posts with the same name, Jekyll adds the
// YYYY-MM-DD- prefix its _posts require.
func publishedDraftTarget(site *openSite, clean string) (string, error) {
	if r, ok := site.eng.(engine.DraftPathResolver); ok {
		p, err := r.PublishedDraftPath(site.root, clean)
		if err != nil {
			return "", errf("post.publish", "", "无法计算发布后的文件名：%v", err)
		}
		return cleanRel(p)
	}
	paths := site.paths()
	if paths.Posts == "" || paths.Drafts == "" {
		return "", errf("post.publish", "", "站点没有草稿或文章目录")
	}
	return path.Join(paths.Posts, strings.TrimPrefix(clean, paths.Drafts+"/")), nil
}

func unpublishedPostTarget(site *openSite, clean string) (string, error) {
	if r, ok := site.eng.(engine.DraftPathResolver); ok {
		p, err := r.UnpublishedPostPath(site.root, clean)
		if err != nil {
			return "", errf("post.unpublish", "", "无法计算退回草稿后的文件名：%v", err)
		}
		return cleanRel(p)
	}
	paths := site.paths()
	if paths.Posts == "" || paths.Drafts == "" {
		return "", errf("post.unpublish", "", "站点没有草稿目录")
	}
	return path.Join(paths.Drafts, strings.TrimPrefix(clean, paths.Posts+"/")), nil
}

// Publish moves a draft from _drafts to _posts.
func (s *PostService) Publish(rel string) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	clean, kind, err := s.checkPostPath(site, rel)
	if err != nil {
		return PostDetail{}, err
	}
	if kind != kindDraft {
		return PostDetail{}, errf("post.publish", "", "这篇文章不在草稿目录中")
	}
	if site.paths().Posts == "" {
		return PostDetail{}, errf("post.publish", "", "站点没有文章目录")
	}
	newRel, err := publishedDraftTarget(site, clean)
	if err != nil {
		return PostDetail{}, err
	}
	if _, err := os.Stat(site.abs(newRel)); err == nil {
		return PostDetail{}, errf("post.exists", "先处理 _posts 中的同名文件", "文件已存在：%s", newRel)
	}
	if err := os.MkdirAll(filepath.Dir(site.abs(newRel)), 0o755); err != nil {
		return PostDetail{}, err
	}
	if err := os.Rename(site.abs(clean), site.abs(newRel)); err != nil {
		return PostDetail{}, errf("post.publish", "", "移动草稿失败：%v", err)
	}
	raw, err := os.ReadFile(site.abs(newRel))
	if err != nil {
		return PostDetail{}, err
	}
	return s.detailFrom(site, newRel, kindPost, raw)
}

// Unpublish moves a published post from _posts into _drafts. It is the
// reverse of Publish and keeps the file content unchanged.
func (s *PostService) Unpublish(rel string) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	clean, kind, err := s.checkPostPath(site, rel)
	if err != nil {
		return PostDetail{}, err
	}
	if kind != kindPost {
		return PostDetail{}, errf("post.unpublish", "", "只有 _posts 中的文章可以退回草稿")
	}
	newRel, err := unpublishedPostTarget(site, clean)
	if err != nil {
		return PostDetail{}, err
	}
	if _, err := os.Stat(site.abs(newRel)); err == nil {
		return PostDetail{}, errf("post.exists", "先处理 _drafts 中的同名文件", "文件已存在：%s", newRel)
	}
	if err := os.MkdirAll(filepath.Dir(site.abs(newRel)), 0o755); err != nil {
		return PostDetail{}, err
	}
	if err := os.Rename(site.abs(clean), site.abs(newRel)); err != nil {
		return PostDetail{}, errf("post.unpublish", "", "移动文章失败：%v", err)
	}
	raw, err := os.ReadFile(site.abs(newRel))
	if err != nil {
		return PostDetail{}, err
	}
	return s.detailFrom(site, newRel, kindDraft, raw)
}

// restoreAllowed reports whether trash sits in one of the places InkDesk
// moves deleted posts to, so Restore cannot be pointed at arbitrary files.
func (s *PostService) restoreAllowed(site *openSite, trash string) bool {
	trash = filepath.Clean(trash)
	if trash == "" || strings.ContainsRune(trash, 0) {
		return false
	}
	for _, dir := range platform.TrashDirs() {
		if dir != "" && filepath.Dir(trash) == filepath.Clean(dir) {
			return true
		}
	}
	sum := sha256.Sum256([]byte(site.root))
	dir := filepath.Join(s.core.st.BackupDir(), hex.EncodeToString(sum[:4]), "trash")
	return filepath.Dir(trash) == filepath.Clean(dir)
}

// Restore moves a post back from the trash to its original path. It is the
// undo for Delete and refuses to overwrite a file that now exists there.
func (s *PostService) Restore(trash string, rel string) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	clean, kind, err := s.checkPostPath(site, rel)
	if err != nil {
		return PostDetail{}, err
	}
	if !s.restoreAllowed(site, trash) {
		return PostDetail{}, errf("post.restore", "", "无法撤销：回收站位置不被信任：%s", trash)
	}
	fi, err := os.Stat(trash)
	if err != nil || fi.IsDir() {
		return PostDetail{}, errf("post.restore", "文件可能已被清理或移走；可从系统回收站手动找回", "找不到回收站中的文件：%s", trash)
	}
	abs := site.abs(clean)
	if _, err := os.Stat(abs); err == nil {
		return PostDetail{}, errf("post.exists", "重命名或删除原位置的文件后再试", "原位置已经有同名文件：%s", clean)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return PostDetail{}, errf("post.restore", "", "无法恢复文章：%v", err)
	}
	if err := os.Rename(trash, abs); err != nil {
		// Different volume: copy the bytes back and then drop the trashed copy.
		data, rerr := os.ReadFile(trash)
		if rerr != nil {
			return PostDetail{}, errf("post.restore", "", "无法读取回收站中的文件：%v", rerr)
		}
		if werr := writeFileAtomic(abs, data, 0o644); werr != nil {
			return PostDetail{}, errf("post.restore", "", "无法写回文章：%v", werr)
		}
		_ = os.Remove(trash)
	}
	platform.AfterRestore(trash)
	raw, err := os.ReadFile(abs)
	if err != nil {
		return PostDetail{}, errf("post.read", "", "无法读取恢复后的文章：%v", err)
	}
	return s.detailFrom(site, clean, kind, raw)
}

// SearchBodies returns the posts whose body contains every whitespace-
// separated term in query (case-insensitive). The post list filter only
// looks at metadata, so the UI asks for this separately.
func (s *PostService) SearchBodies(query string) ([]string, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	out := []string{}
	if len(terms) == 0 {
		return out, nil
	}
	list, err := s.List()
	if err != nil {
		return nil, err
	}
	s.searchMu.Lock()
	if s.searchCache == nil {
		s.searchCache = map[string]searchCacheEntry{}
	}
	cache := s.searchCache
	s.searchMu.Unlock()
	for _, sum := range list {
		if sum.Broken != "" {
			continue
		}
		s.searchMu.Lock()
		entry, ok := cache[sum.Path]
		s.searchMu.Unlock()
		if !ok || entry.modTime != sum.ModTime || entry.size != sum.Size {
			raw, err := os.ReadFile(site.abs(sum.Path))
			if err != nil {
				continue
			}
			p, err := parsePost(site.eng, raw)
			if err != nil {
				continue
			}
			entry = searchCacheEntry{modTime: sum.ModTime, size: sum.Size, body: strings.ToLower(p.Body)}
			s.searchMu.Lock()
			cache[sum.Path] = entry
			s.searchMu.Unlock()
		}
		match := true
		for _, term := range terms {
			if !strings.Contains(entry.body, term) {
				match = false
				break
			}
		}
		if match {
			out = append(out, sum.Path)
		}
	}
	// Drop cache entries for files that no longer exist in the list.
	searched := make(map[string]bool, len(list))
	for _, sum := range list {
		searched[sum.Path] = true
	}
	s.searchMu.Lock()
	for k := range cache {
		if !searched[k] {
			delete(cache, k)
		}
	}
	s.searchMu.Unlock()
	return out, nil
}

func (s *PostService) historyRepo(site *openSite) (*git.Repo, error) {
	r, err := git.Open(site.root)
	if err != nil {
		return nil, wrap(err)
	}
	return r, nil
}

// History lists the commits that changed one post, newest first. Untracked
// files simply have no history.
func (s *PostService) History(rel string) ([]git.Commit, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	clean, _, err := s.checkPostPath(site, rel)
	if err != nil {
		return nil, err
	}
	r, err := s.historyRepo(site)
	if err != nil {
		return nil, err
	}
	commits, err := r.FileHistory(context.Background(), clean, 30)
	if err != nil {
		return nil, wrap(err)
	}
	if commits == nil {
		commits = []git.Commit{}
	}
	return commits, nil
}

func (s *PostService) versionContent(site *openSite, clean, rev string) (string, error) {
	r, err := s.historyRepo(site)
	if err != nil {
		return "", err
	}
	content, err := r.ShowFile(context.Background(), rev, clean)
	if err != nil {
		return "", wrap(err)
	}
	return content, nil
}

// VersionContent returns the post's text at one commit, for previewing.
func (s *PostService) VersionContent(rel string, rev string) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	clean, _, err := s.checkPostPath(site, rel)
	if err != nil {
		return "", err
	}
	return s.versionContent(site, clean, rev)
}

// RestoreVersion writes the post's content from a commit back to the working
// tree. It backs up the current file first and never rewrites git history.
func (s *PostService) RestoreVersion(rel string, rev string) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	clean, kind, err := s.checkPostPath(site, rel)
	if err != nil {
		return PostDetail{}, err
	}
	content, err := s.versionContent(site, clean, rev)
	if err != nil {
		return PostDetail{}, err
	}
	abs := site.abs(clean)
	if old, rerr := os.ReadFile(abs); rerr == nil {
		if err := s.core.backup(site, clean, old); err != nil {
			return PostDetail{}, errf("post.backup", "", "备份当前版本失败，未恢复：%v", err)
		}
	} else if !os.IsNotExist(rerr) {
		return PostDetail{}, errf("post.read", "", "无法读取当前版本：%v", rerr)
	}
	if err := writeFileAtomic(abs, []byte(content), 0o644); err != nil {
		return PostDetail{}, errf("post.write", "", "写入文章失败：%v", err)
	}
	return s.detailFrom(site, clean, kind, []byte(content))
}
