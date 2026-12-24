// Package hugo is InkDesk's adapter for Hugo sites. Hugo uses YAML or TOML
// front matter and configuration; posts live in content/ and drafts are
// marked with draft: true instead of a _drafts folder.
package hugo

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/platform"
	"github.com/alan22333/inkdesk/internal/runner"
	"gopkg.in/yaml.v3"
)

// Hugo implements engine.Engine for Hugo.
type Hugo struct{}

var _ engine.Engine = (*Hugo)(nil)
var _ engine.HiddenRuleProvider = (*Hugo)(nil)
var _ engine.ImageLayoutProvider = (*Hugo)(nil)
var _ engine.Cleaner = (*Hugo)(nil)

func (*Hugo) ID() string { return "hugo" }

var configNames = []string{
	"hugo.toml", "hugo.yaml", "hugo.yml",
	"config.toml", "config.yaml", "config.yml",
	"config/_default/hugo.toml", "config/_default/hugo.yaml", "config/_default/hugo.yml",
	"config/_default/config.toml", "config/_default/config.yaml", "config/_default/config.yml",
}

func configFile(root string) string {
	for _, name := range configNames {
		if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(name))); err == nil && !fi.IsDir() {
			return name
		}
	}
	return ""
}

// Detect reports whether root looks like a Hugo site: a Hugo config file and
// a content or archetypes directory.
func (*Hugo) Detect(root string) bool {
	if configFile(root) == "" {
		return false
	}
	return isDir(filepath.Join(root, "content")) || isDir(filepath.Join(root, "archetypes"))
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// postsDir picks the conventional content subsection used for posts. When
// none of the usual subsections exists but content/ already holds Markdown,
// every content page is treated as a post (Hugo's default behaviour).
func postsDir(root string) string {
	for _, d := range []string{"content/posts", "content/blog", "content/post"} {
		if isDir(filepath.Join(root, filepath.FromSlash(d))) {
			return d
		}
	}
	content := filepath.Join(root, "content")
	found := false
	_ = filepath.WalkDir(content, func(p string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			if p != content && strings.HasPrefix(d.Name(), "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			found = true
		}
		return nil
	})
	if found {
		return "content"
	}
	return "content/posts"
}

// Paths maps out a Hugo site.
func (*Hugo) Paths(root string) engine.Paths {
	c := readConfig(root)
	p := engine.Paths{
		SiteConfig: configFile(root),
		SourceDir:  "content",
		Posts:      postsDir(root),
		Drafts:     "", // Hugo marks drafts with draft: true
		PublicDir:  c.publishDir,
		Scaffolds:  "archetypes",
		Images:     "static/images",
	}
	if c.theme != "" {
		dir := path.Join("themes", c.theme)
		if isDir(filepath.Join(root, filepath.FromSlash(dir))) {
			p.ThemeDir = dir
			for _, name := range []string{"hugo.toml", "hugo.yaml", "hugo.yml", "theme.toml", "config.toml", "config.yaml"} {
				rel := path.Join(dir, name)
				if isFile(filepath.Join(root, filepath.FromSlash(rel))) {
					p.ThemeConfig = rel
					break
				}
			}
		}
	}
	return p
}

// FrontMatter lists the fields InkDesk edits as structured values.
func (*Hugo) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "categories", Label: "分类", Type: engine.TypeList, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "draft", Label: "草稿", Type: engine.TypeBool},
	}
}

// HiddenRule tells the post reader that draft: true hides a post.
func (*Hugo) HiddenRule() engine.HiddenRule {
	return engine.HiddenRule{Key: "draft", HiddenValue: true}
}

// ImageLayout stores pasted images under static/<localDir>; Hugo serves
// static/ at the site root.
func (*Hugo) ImageLayout(root string, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	localDir = strings.Trim(localDir, "/")
	return engine.ImageLayout{Dir: path.Join("static", localDir), URLPrefix: "/" + localDir}
}

// ConfigSchemas describes the common top-level fields of the site config.
func (h *Hugo) ConfigSchemas(root string) []engine.ConfigSchema {
	file := configFile(root)
	if file == "" {
		return nil
	}
	out := []engine.ConfigSchema{siteSchema(file)}
	if p := h.Paths(root); p.ThemeConfig != "" {
		out = append(out, engine.ConfigSchema{
			ID:       "theme",
			Label:    "主题配置（Hugo）",
			File:     p.ThemeConfig,
			Groups:   []engine.FieldGroup{},
			ReadOnly: true,
		})
	}
	return out
}

// PreviewCommand runs hugo server on the loopback interface. Drafts are
// included with --buildDrafts.
func (*Hugo) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	bin, err := findHugo()
	if err != nil {
		return runner.Cmd{}, err
	}
	args := []string{"server", "--bind", "127.0.0.1", "--port", strconv.Itoa(port)}
	if drafts {
		args = append(args, "--buildDrafts")
	}
	return runner.Cmd{Path: bin, Args: args, Dir: root}, nil
}

// BuildCommand runs hugo into the configured publish directory.
func (*Hugo) BuildCommand(root string) (runner.Cmd, error) {
	bin, err := findHugo()
	if err != nil {
		return runner.Cmd{}, err
	}
	c := readConfig(root)
	args := []string{"--destination", c.publishDir}
	return runner.Cmd{Path: bin, Args: args, Dir: root}, nil
}

// CleanCommand is not used: Hugo implements the optional Cleaner interface.
func (*Hugo) CleanCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("hugo cleans by removing the publish directory")
}

// Clean removes the publish directory.
func (*Hugo) Clean(root string) error {
	pub := readConfig(root).publishDir
	if pub == "" || pub == "." || pub == ".." || strings.HasPrefix(filepath.Clean(pub), "..") {
		return fmt.Errorf("refusing to remove publishDir %q", pub)
	}
	return os.RemoveAll(filepath.Join(root, filepath.FromSlash(pub)))
}

func findHugo() (string, error) {
	home, _ := os.UserHomeDir()
	cands := []string{"/opt/homebrew/bin/hugo", "/usr/local/bin/hugo", "/usr/bin/hugo"}
	for _, d := range platform.CommonBinDirs() {
		cands = append(cands, filepath.Join(d, "hugo"))
	}
	if home != "" {
		cands = append(cands, filepath.Join(home, "go", "bin", "hugo"), filepath.Join(home, ".local", "bin", "hugo"))
	}
	return platform.FindBinary("hugo", cands...)
}

// SiteURL returns baseURL without a trailing slash.
func (*Hugo) SiteURL(root string) string {
	return strings.TrimSuffix(readConfig(root).baseURL, "/")
}

// Health reports whether the hugo binary is available.
func (*Hugo) Health(root string) []string {
	if _, err := findHugo(); err != nil {
		return []string{"hugo-missing"}
	}
	return nil
}

// DeployCommand: Hugo has no built-in deploy step; pushing is done with Git.
func (*Hugo) DeployCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("Hugo 没有内置部署命令；请使用部署页的 Git 提交并推送")
}

// NewPost creates a Markdown file with YAML front matter from an archetype
// when one exists, otherwise from a built-in template. Drafts live in the
// posts folder and carry draft: true.
func (h *Hugo) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return engine.NewPostResult{}, errors.New("the title is empty")
	}
	date := req.Date
	if date.IsZero() {
		date = time.Now()
	}
	layout := strings.ToLower(strings.TrimSpace(req.Layout))
	if layout == "" {
		layout = "post"
	}
	slug := slugify(title)
	if custom := strings.TrimSpace(req.Slug); custom != "" {
		slug = slugify(custom)
	}
	ext := ".md"
	var rel string
	switch layout {
	case "page":
		rel = path.Join("content", slug+ext)
	default:
		rel = path.Join(postsDir(root), slug+ext)
	}
	content := h.renderArchetype(root, layout, title, date, slug)
	content = setDraftFrontMatter(content, layout == "draft")
	return engine.NewPostResult{Path: rel, Content: content}, nil
}

// renderArchetype fills title/date/slug placeholders in archetypes/<layout>.md
// or archetypes/default.md. TOML archetypes and templates with unknown
// expressions fall back to the built-in YAML template.
func (h *Hugo) renderArchetype(root, layout, title string, date time.Time, slug string) []byte {
	for _, name := range []string{layout, "default"} {
		b, err := os.ReadFile(filepath.Join(root, "archetypes", name+".md"))
		if err != nil {
			continue
		}
		text := strings.ReplaceAll(string(b), "\r\n", "\n")
		if !strings.HasPrefix(text, "---\n") {
			continue // TOML archetype (+++) is not editable here
		}
		rendered := strings.NewReplacer(
			"{{ .Title }}", yamlQuote(title), "{{.Title}}", yamlQuote(title),
			"{{ .Date }}", date.Format(time.RFC3339), "{{.Date}}", date.Format(time.RFC3339),
			"{{ .Name }}", slug, "{{.Name}}", slug,
		).Replace(text)
		if strings.Contains(rendered, "{{") {
			continue
		}
		// Only trust the archetype if its front matter is still a YAML mapping.
		fm, _, ok := splitYAMLFrontMatter(rendered)
		if !ok {
			continue
		}
		var node yaml.Node
		if err := yaml.Unmarshal([]byte(fm), &node); err != nil || len(node.Content) == 0 || node.Content[0].Kind != yaml.MappingNode {
			continue
		}
		return []byte(rendered)
	}
	return []byte(fmt.Sprintf("---\ntitle: %s\ndate: %s\ndraft: false\n---\n\n", yamlQuote(title), date.Format(time.RFC3339)))
}

func setDraftFrontMatter(content []byte, draft bool) []byte {
	text := string(content)
	if !strings.HasPrefix(text, "---\n") {
		return content
	}
	rest := text[4:]
	i := strings.Index(rest, "\n---")
	if i < 0 {
		return content
	}
	value := "false"
	if draft {
		value = "true"
	}
	lines := strings.Split(rest[:i], "\n")
	found := false
	for idx, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "draft:") {
			lines[idx] = "draft: " + value
			found = true
			break
		}
	}
	if !found {
		lines = append(lines, "draft: "+value)
	}
	return []byte("---\n" + strings.Join(lines, "\n") + rest[i:])
}

func splitYAMLFrontMatter(text string) (fm, body string, ok bool) {
	if !strings.HasPrefix(text, "---\n") {
		return "", "", false
	}
	rest := text[len("---\n"):]
	i := strings.Index(rest, "\n---")
	if i < 0 {
		return "", "", false
	}
	after := rest[i+4:]
	return rest[:i], strings.TrimPrefix(after, "\n"), true
}

func yamlQuote(s string) string {
	b, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSuffix(string(b), "\n")
}

// slugify approximates Hugo's urlize for file names.
func slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == '.' || r == '_':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "post"
	}
	return out
}

// PostURL computes the Hugo URL: by default content-relative path, or the
// configured permalinks pattern for the section. It supports the common
// tokens :year :month :day :monthname :weekdayname :section :sections :title
// :slug :filename.
func (h *Hugo) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	c := readConfig(root)
	rel := filepath.ToSlash(relPath)
	rest := strings.TrimPrefix(rel, "content/")
	rest = strings.TrimSuffix(rest, path.Ext(rest))
	base := path.Base(rest)
	if base == "_index" {
		rest = path.Dir(rest)
	} else {
		rest = path.Dir(rest)
		if rest == "." {
			rest = base
		} else {
			rest = path.Join(rest, base)
		}
	}
	// Section is the first path element of the content-relative path.
	section := ""
	if i := strings.Index(rest, "/"); i >= 0 {
		section = rest[:i]
	} else {
		section = rest
	}
	pattern := c.permalinkFor(section)
	if pattern == "" {
		if c.uglyURLs {
			return "/" + rest + ".html", nil
		}
		if rest == "" {
			return "/", nil
		}
		return "/" + rest + "/", nil
	}
	date := parseDate(ref.Date)
	name := path.Base(rest)
	// Strip a leading YYYY-MM-DD- from filenames for :slug/:filename tokens.
	slug := name
	if len(slug) > 11 && slug[4] == '-' && slug[7] == '-' && slug[10] == '-' {
		slug = slug[11:]
	}
	repl := map[string]string{
		"year":        date.Format("2006"),
		"month":       date.Format("01"),
		"monthname":   strings.ToLower(date.Format("January")),
		"day":         date.Format("02"),
		"yearday":     date.Format("002"),
		"weekday":     strconv.Itoa(int(date.Weekday())),
		"weekdayname": strings.ToLower(date.Format("Monday")),
		"section":     section,
		"sections":    path.Dir(rest),
		"title":       slug,
		"slug":        slug,
		"filename":    slug,
	}
	out := pattern
	for k, v := range repl {
		out = strings.ReplaceAll(out, ":"+k, v)
	}
	if !strings.HasPrefix(out, "/") {
		out = "/" + out
	}
	if !strings.HasSuffix(out, "/") && !strings.HasSuffix(out, ".html") && !strings.HasSuffix(out, ".xml") {
		out += "/"
	}
	return out, nil
}

func parseDate(s string) time.Time {
	for _, l := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02"} {
		if t, err := time.ParseInLocation(l, strings.TrimSpace(s), time.Local); err == nil {
			return t
		}
	}
	return time.Now()
}
