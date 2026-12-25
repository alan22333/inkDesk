// Package jekyll is InkDesk's adapter for Jekyll sites. Jekyll uses YAML
// front matter and configuration, stores posts in _posts with a
// YYYY-MM-DD-slug.md file name and keeps drafts in _drafts.
package jekyll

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

// Jekyll implements engine.Engine for Jekyll.
type Jekyll struct{}

var _ engine.Engine = (*Jekyll)(nil)
var _ engine.ImageLayoutProvider = (*Jekyll)(nil)
var _ engine.Cleaner = (*Jekyll)(nil)
var _ engine.DraftPathResolver = (*Jekyll)(nil)

func (*Jekyll) ID() string { return "jekyll" }

// Detect reports whether root looks like a Jekyll site: _config.yml plus a
// Gemfile, layouts or post folders, and not a Hexo package manifest.
func (*Jekyll) Detect(root string) bool {
	if !isFile(filepath.Join(root, "_config.yml")) {
		return false
	}
	if isFile(filepath.Join(root, "package.json")) {
		if b, err := os.ReadFile(filepath.Join(root, "package.json")); err == nil && strings.Contains(string(b), `"hexo"`) {
			return false
		}
	}
	return isFile(filepath.Join(root, "Gemfile")) ||
		isDir(filepath.Join(root, "_layouts")) ||
		isDir(filepath.Join(root, "_posts")) ||
		isDir(filepath.Join(root, "_drafts"))
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

type siteConfig struct {
	title       string
	description string
	url         string
	baseurl     string
	permalink   string
	source      string
	destination string
	theme       string
	timezone    string
	markdown    string
}

var configCache engine.ConfigCache[siteConfig]

func readConfig(root string) siteConfig {
	file := filepath.Join(root, "_config.yml")
	return configCache.Get([]string{file}, func() siteConfig {
		c := siteConfig{source: ".", destination: "_site"}
		b, err := os.ReadFile(file)
		if err != nil {
			return c
		}
		var data map[string]any
		if yaml.Unmarshal(b, &data) != nil {
			return c
		}
		str := func(key string) string {
			if v, ok := data[key].(string); ok {
				return strings.TrimSpace(v)
			}
			return ""
		}
		c.title = str("title")
		c.description = str("description")
		c.url = str("url")
		c.baseurl = str("baseurl")
		c.permalink = str("permalink")
		c.theme = str("theme")
		c.timezone = str("timezone")
		c.markdown = str("markdown")
		if s := str("source"); s != "" && s != "./" {
			c.source = strings.Trim(strings.TrimPrefix(s, "./"), "/")
			if c.source == "" {
				c.source = "."
			}
		}
		if d := str("destination"); d != "" {
			c.destination = strings.Trim(strings.TrimPrefix(d, "./"), "/")
			if c.destination == "" {
				c.destination = "_site"
			}
		}
		return c
	})
}

func (c siteConfig) sourcePrefix() string {
	if c.source == "." || c.source == "" {
		return ""
	}
	return c.source
}

func (c siteConfig) join(parts ...string) string {
	all := parts
	if p := c.sourcePrefix(); p != "" {
		all = append([]string{p}, parts...)
	}
	return path.Join(all...)
}

// Paths maps out a Jekyll site.
func (*Jekyll) Paths(root string) engine.Paths {
	c := readConfig(root)
	return engine.Paths{
		SiteConfig: "_config.yml",
		SourceDir:  c.source,
		Posts:      c.join("_posts"),
		Drafts:     c.join("_drafts"),
		PublicDir:  c.destination,
		Images:     c.join("images"),
	}
}

// FrontMatter lists the fields InkDesk edits as structured values.
func (*Jekyll) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "categories", Label: "分类", Type: engine.TypeList, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "published", Label: "发布", Type: engine.TypeBool},
	}
}

// ImageLayout stores pasted images at <source>/<localDir>; Jekyll copies
// folders that do not start with _ into the generated site.
func (*Jekyll) ImageLayout(root string, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	localDir = strings.Trim(localDir, "/")
	c := readConfig(root)
	return engine.ImageLayout{Dir: c.join(localDir), URLPrefix: "/" + localDir}
}

// ConfigSchemas describes the common fields of _config.yml.
func (j *Jekyll) ConfigSchemas(root string) []engine.ConfigSchema {
	return []engine.ConfigSchema{siteSchema()}
}

// runPrefix returns the executable and leading args (bundle exec jekyll or
// a direct jekyll).
func runPrefix(root string) (string, []string, error) {
	if isFile(filepath.Join(root, "Gemfile")) {
		bin, err := findBundle()
		if err != nil {
			return "", nil, err
		}
		return bin, []string{"exec", "jekyll"}, nil
	}
	bin, err := findJekyll()
	if err != nil {
		return "", nil, err
	}
	return bin, nil, nil
}

func cmdFor(root string, extra ...string) (runner.Cmd, error) {
	bin, prefix, err := runPrefix(root)
	if err != nil {
		return runner.Cmd{}, err
	}
	pathEnv := filepath.Dir(bin) + string(os.PathListSeparator) + os.Getenv("PATH")
	return runner.Cmd{
		Path: bin,
		Args: append(append([]string{}, prefix...), extra...),
		Dir:  root,
		Env:  []string{"PATH=" + pathEnv},
	}, nil
}

// PreviewCommand runs `jekyll serve` on the loopback interface. Drafts are
// included with --drafts.
func (*Jekyll) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	args := []string{"serve", "--host", "127.0.0.1", "--port", strconv.Itoa(port)}
	if drafts {
		args = append(args, "--drafts")
	}
	return cmdFor(root, args...)
}

// BuildCommand runs `jekyll build`.
func (*Jekyll) BuildCommand(root string) (runner.Cmd, error) {
	return cmdFor(root, "build")
}

// CleanCommand is not used: Jekyll implements the optional Cleaner interface.
func (*Jekyll) CleanCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("jekyll cleans by removing the destination directory")
}

// Clean removes the destination directory and Jekyll caches.
func (*Jekyll) Clean(root string) error {
	c := readConfig(root)
	dest := c.destination
	if dest == "" || dest == "." || dest == ".." || strings.HasPrefix(filepath.Clean(dest), "..") {
		return fmt.Errorf("refusing to remove destination %q", dest)
	}
	if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(dest))); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(root, ".jekyll-cache"))
	_ = os.Remove(filepath.Join(root, ".jekyll-metadata"))
	return nil
}

func findJekyll() (string, error) {
	home, _ := os.UserHomeDir()
	cands := commonGemCandidates(home, "jekyll")
	return platform.FindBinary("jekyll", cands...)
}

func findBundle() (string, error) {
	home, _ := os.UserHomeDir()
	cands := commonGemCandidates(home, "bundle")
	return platform.FindBinary("bundle", cands...)
}

func commonGemCandidates(home, name string) []string {
	var cands []string
	for _, d := range platform.CommonBinDirs() {
		cands = append(cands, filepath.Join(d, name))
	}
	if home != "" {
		cands = append(cands,
			filepath.Join(home, ".gem", "ruby", "*", "bin", name),
			filepath.Join(home, ".local", "share", "gem", "ruby", "*", "bin", name),
			filepath.Join(home, "bin", name),
			filepath.Join(home, ".rbenv", "shims", name),
			filepath.Join(home, ".asdf", "installs", "ruby", "*", "bin", name),
		)
	}
	cands = append(cands, "/opt/homebrew/lib/ruby/gems/*/bin/"+name, "/usr/local/lib/ruby/gems/*/bin/"+name)
	return cands
}

// SiteURL combines url and baseurl from _config.yml.
func (*Jekyll) SiteURL(root string) string {
	c := readConfig(root)
	if c.url == "" {
		return ""
	}
	u := strings.TrimSuffix(c.url, "/")
	base := strings.Trim(c.baseurl, "/")
	if base != "" {
		u += "/" + base
	}
	return strings.TrimSuffix(u, "/")
}

// Health reports whether the jekyll/bundle command needed by this site exists.
func (*Jekyll) Health(root string) []string {
	if _, _, err := runPrefix(root); err != nil {
		return []string{"jekyll-missing"}
	}
	return nil
}

// DeployCommand: Jekyll has no built-in deploy step; pushing is done with Git.
func (*Jekyll) DeployCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("Jekyll 没有内置部署命令；请使用部署页的 Git 提交并推送")
}

// NewPost creates a post, draft or page with YAML front matter. Posts get
// the YYYY-MM-DD-slug.md name Jekyll requires.
func (*Jekyll) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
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
	c := readConfig(root)
	slug := slugify(title)
	if custom := strings.TrimSpace(req.Slug); custom != "" {
		slug = slugify(custom)
	}
	ext := ".md"
	var rel string
	switch layout {
	case "draft":
		rel = c.join("_drafts", slug+ext)
	case "page":
		rel = c.join(slug + ext)
	default:
		rel = c.join("_posts", date.Format("2006-01-02")+"-"+slug+ext)
	}
	pageLayout := "post"
	if layout == "page" {
		pageLayout = "page"
	}
	content := fmt.Sprintf("---\ntitle: %s\ndate: %s\nlayout: %s\n---\n\n", yamlQuote(title), date.Format("2006-01-02 15:04:05"), pageLayout)
	return engine.NewPostResult{Path: rel, Content: []byte(content)}, nil
}

func yamlQuote(s string) string {
	b, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSuffix(string(b), "\n")
}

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

var datePrefixRe = func(name string) (prefix, rest string, ok bool) {
	if len(name) > 11 && name[4] == '-' && name[7] == '-' && name[10] == '-' {
		for i, c := range []byte(name[:10]) {
			if i == 4 || i == 7 {
				continue
			}
			if c < '0' || c > '9' {
				return "", name, false
			}
		}
		return name[:10], name[11:], true
	}
	return "", name, false
}

// PublishedDraftPath turns _drafts/slug.md into _posts/YYYY-MM-DD-slug.md.
func (*Jekyll) PublishedDraftPath(root string, draftRel string) (string, error) {
	c := readConfig(root)
	base := path.Base(draftRel)
	if _, _, ok := datePrefixRe(base); ok {
		return c.join("_posts", base), nil
	}
	date := time.Now()
	// Prefer a date already in the draft's front matter.
	if raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(draftRel))); err == nil {
		var fm map[string]any
		if yaml.Unmarshal([]byte(frontMatterOnly(string(raw))), &fm) == nil {
			switch v := fm["date"].(type) {
			case string:
				if t := parseJekyllDate(v); !t.IsZero() {
					date = t
				}
			case time.Time:
				date = v
			}
		}
	}
	return c.join("_posts", date.Format("2006-01-02")+"-"+base), nil
}

// UnpublishedPostPath turns _posts/YYYY-MM-DD-slug.md into _drafts/slug.md.
func (*Jekyll) UnpublishedPostPath(root string, postRel string) (string, error) {
	c := readConfig(root)
	base := path.Base(postRel)
	if _, rest, ok := datePrefixRe(base); ok {
		base = rest
	}
	return c.join("_drafts", base), nil
}

func frontMatterOnly(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return ""
	}
	rest := text[5:]
	if i := strings.Index(rest, "\n---"); i >= 0 {
		return rest[:i]
	}
	return ""
}

func parseJekyllDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range []string{"2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05", time.RFC3339, "2006-01-02"} {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t
		}
	}
	return time.Time{}
}

// PostURL computes the Jekyll URL from permalink (date/pretty/none/ordinal or
// a pattern) for posts, and the source path for pages.
func (*Jekyll) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	c := readConfig(root)
	rel := filepath.ToSlash(relPath)
	posts := c.join("_posts")
	if strings.HasPrefix(rel, posts+"/") {
		return c.postURL(rel, posts, ref), nil
	}
	if rel == posts {
		return "/", nil
	}
	return c.pageURL(rel), nil
}

func (c siteConfig) pageURL(rel string) string {
	if p := c.sourcePrefix(); p != "" {
		rel = strings.TrimPrefix(rel, p+"/")
	}
	ext := path.Ext(rel)
	noExt := strings.TrimSuffix(rel, ext)
	if path.Base(noExt) == "index" {
		dir := path.Dir(noExt)
		if dir == "." {
			return "/"
		}
		return "/" + dir + "/"
	}
	return "/" + noExt + ".html"
}

func (c siteConfig) postURL(rel, posts string, ref engine.PostRef) string {
	name := path.Base(rel)
	name = strings.TrimSuffix(name, path.Ext(name))
	filenameDate, rest, ok := datePrefixRe(name)
	date := parseJekyllDate(ref.Date)
	if date.IsZero() {
		if ok {
			date = parseJekyllDate(filenameDate)
		} else {
			date = time.Now()
		}
	}
	slug := rest
	if !ok {
		slug = name
	}
	// Jekyll strips the date prefix into :title/:slug.
	if slug == "" {
		slug = name
	}
	pattern := c.permalink
	switch pattern {
	case "", "date":
		pattern = "/:categories/:year/:month/:day/:title:output_ext"
	case "pretty":
		pattern = "/:categories/:year/:month/:day/:title/"
	case "none":
		pattern = "/:categories/:title:output_ext"
	case "ordinal":
		pattern = "/:categories/:year/:y_day/:title:output_ext"
	case "weekdate":
		pattern = "/:categories/:year/W:week-:short_day/:title:output_ext"
	}
	cats := make([]string, 0, len(ref.Categories))
	for _, cat := range ref.Categories {
		if s := slugify(cat); s != "" {
			cats = append(cats, s)
		}
	}
	_, week := date.ISOWeek()
	repl := map[string]string{
		"year":        date.Format("2006"),
		"short_year":  date.Format("06"),
		"month":       date.Format("01"),
		"i_month":     strconv.Itoa(int(date.Month())),
		"short_month": strings.ToLower(date.Format("Jan")),
		"long_month":  strings.ToLower(date.Format("January")),
		"day":         date.Format("02"),
		"i_day":       strconv.Itoa(date.Day()),
		"y_day":       date.Format("002"),
		"short_day":   strings.ToLower(date.Format("Mon")),
		"long_day":    strings.ToLower(date.Format("Monday")),
		"week":        strconv.Itoa(week),
		"title":       slug,
		"slug":        slug,
		"name":        slug,
		"categories":  strings.Join(cats, "/"),
		"output_ext":  ".html",
	}
	out := pattern
	for k, v := range repl {
		out = strings.ReplaceAll(out, ":"+k, v)
	}
	for strings.Contains(out, "//") {
		out = strings.ReplaceAll(out, "//", "/")
	}
	if !strings.HasPrefix(out, "/") {
		out = "/" + out
	}
	return out
}
