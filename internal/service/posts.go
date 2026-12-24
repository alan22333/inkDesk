package service

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/post"
)

// PostService lists, reads, saves, creates, renames and deletes posts.
type PostService struct {
	core *Core
}

func NewPostService(core *Core) *PostService { return &PostService{core: core} }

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
	Layout string `json:"layout"` // "post" (default), "draft" or "page"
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
		out = append(out, s.walkMarkdown(site, paths.SourceDir, kindPage)...)
	}
	return out, nil
}

// walkMarkdown collects Markdown files under dir, skipping hidden and
// underscore-prefixed entries (which includes _posts and _drafts).
func (s *PostService) walkMarkdown(site *openSite, dir string, kind postKind) []PostSummary {
	root := site.abs(dir)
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
			return nil
		}
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || !isPostFile(name) {
			return nil
		}
		relOS, err := filepath.Rel(site.root, p)
		if err != nil {
			return nil
		}
		out = append(out, s.summarize(site, filepath.ToSlash(relOS), kind))
		return nil
	})
	return out
}

func isPostFile(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown")
}

func (s *PostService) summarize(site *openSite, rel string, kind postKind) PostSummary {
	sum := PostSummary{Path: rel, Draft: kind == kindDraft, Page: kind == kindPage, Tags: []string{}, Categories: []string{}, Warnings: []post.Warning{}}
	raw, err := os.ReadFile(site.abs(rel))
	if err != nil {
		sum.Broken = "无法读取文件: " + err.Error()
		return sum
	}
	if fi, err := os.Stat(site.abs(rel)); err == nil {
		sum.Size = fi.Size()
		sum.ModTime = fi.ModTime().UnixMilli()
	}
	p, err := post.Parse(raw)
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
	p, err := post.Parse(raw)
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
	rest, ok := strings.CutPrefix(clean, paths.SourceDir+"/")
	if !ok || rest == "" {
		return false
	}
	segments := strings.Split(rest, "/")
	for _, seg := range segments {
		if seg == "" || strings.HasPrefix(seg, ".") || strings.HasPrefix(seg, "_") {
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
	p, err := post.Parse(raw)
	if err != nil {
		return PostDetail{}, errf("post.parse", "请检查 Front Matter 的 YAML 语法", "这篇文章的 Front Matter 无法解析：%v", err)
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
			return PostDetail{}, errf("post.extra", "检查「"+e.Key+"」的 YAML 写法", "字段 %s 的值不是合法的 YAML：%v", e.Key, err)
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
		return PostDetail{}, errf("post.save", "", "无法生成文章内容：%v", err)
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

// Create makes a new post file from the engine's scaffold.
func (s *PostService) Create(req CreatePostRequest) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	res, err := site.eng.NewPost(site.root, engine.NewPostRequest{Title: req.Title, Layout: req.Layout, Date: time.Now()})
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
	p, err := post.Parse(raw)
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
		return "", "Hexo 会忽略以 . 或 _ 开头的文件"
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
	paths := site.paths()
	newRel := path.Join(paths.Posts, strings.TrimPrefix(clean, paths.Drafts+"/"))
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
