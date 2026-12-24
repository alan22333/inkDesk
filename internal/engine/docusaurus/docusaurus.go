// Package docusaurus is InkDesk's adapter for Docusaurus sites. Docusaurus
// keeps blog posts in blog/ and marks drafts with draft: true. Its site
// configuration is JavaScript/TypeScript, so the config forms are not
// available for this engine.
package docusaurus

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/platform"
	"github.com/alan22333/inkdesk/internal/runner"
	"gopkg.in/yaml.v3"
)

// Docusaurus implements engine.Engine for Docusaurus.
type Docusaurus struct{}

var _ engine.Engine = (*Docusaurus)(nil)
var _ engine.HiddenRuleProvider = (*Docusaurus)(nil)
var _ engine.ImageLayoutProvider = (*Docusaurus)(nil)
var _ engine.Cleaner = (*Docusaurus)(nil)

func (*Docusaurus) ID() string { return "docusaurus" }

var configFiles = []string{
	"docusaurus.config.js", "docusaurus.config.ts", "docusaurus.config.mjs", "docusaurus.config.cjs",
}

func configFile(root string) string {
	for _, name := range configFiles {
		if fi, err := os.Stat(filepath.Join(root, name)); err == nil && !fi.IsDir() {
			return name
		}
	}
	return ""
}

func packageHasDocusaurus(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return false
	}
	var pkg struct {
		Dependencies map[string]any `json:"dependencies"`
		DevDeps      map[string]any `json:"devDependencies"`
	}
	if json.Unmarshal(b, &pkg) != nil {
		return false
	}
	if _, ok := pkg.Dependencies["@docusaurus/core"]; ok {
		return true
	}
	if _, ok := pkg.DevDeps["@docusaurus/core"]; ok {
		return true
	}
	return false
}

// Detect reports whether root is a Docusaurus project: it has a Docusaurus
// config file or depends on @docusaurus/core, plus a blog directory or
// package.json.
func (*Docusaurus) Detect(root string) bool {
	if configFile(root) == "" && !packageHasDocusaurus(root) {
		return false
	}
	return isDir(filepath.Join(root, "blog")) || isFile(filepath.Join(root, "package.json"))
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// Paths maps out a Docusaurus project.
func (*Docusaurus) Paths(root string) engine.Paths {
	return engine.Paths{
		SiteConfig: "", // docusaurus.config.js is not YAML/TOML
		SourceDir:  "",
		Posts:      "blog",
		Drafts:     "", // drafts are draft: true posts in blog/
		PublicDir:  "build",
		Images:     "static/images",
	}
}

// FrontMatter lists the fields InkDesk edits as structured values.
func (*Docusaurus) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "draft", Label: "草稿", Type: engine.TypeBool},
	}
}

// HiddenRule tells the post reader that draft: true hides a post.
func (*Docusaurus) HiddenRule() engine.HiddenRule {
	return engine.HiddenRule{Key: "draft", HiddenValue: true}
}

// ImageLayout stores pasted images under static/<localDir>; Docusaurus
// serves static/ at the site root.
func (*Docusaurus) ImageLayout(root string, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	localDir = strings.Trim(localDir, "/")
	return engine.ImageLayout{Dir: path.Join("static", localDir), URLPrefix: "/" + localDir}
}

// ConfigSchemas exposes the JavaScript/TypeScript config read-only.
func (*Docusaurus) ConfigSchemas(root string) []engine.ConfigSchema {
	file := configFile(root)
	if file == "" {
		return nil
	}
	return []engine.ConfigSchema{{
		ID:       "site",
		Label:    "站点配置（Docusaurus）",
		File:     file,
		Groups:   []engine.FieldGroup{},
		ReadOnly: true,
	}}
}

func cliPath(root string) (string, error) {
	for _, rel := range []string{
		"node_modules/@docusaurus/core/bin/docusaurus.mjs",
		"node_modules/@docusaurus/core/bin/docusaurus.js",
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if isFile(p) {
			return p, nil
		}
	}
	return "", errors.New("Docusaurus is not installed in this site (node_modules/@docusaurus/core is missing). Run `npm install` first.")
}

func command(root string, extra ...string) (runner.Cmd, error) {
	cli, err := cliPath(root)
	if err != nil {
		return runner.Cmd{}, err
	}
	node, err := platform.FindNode()
	if err != nil {
		return runner.Cmd{}, err
	}
	pathEnv := filepath.Dir(node) + string(os.PathListSeparator) + os.Getenv("PATH")
	return runner.Cmd{
		Path: node,
		Args: append([]string{cli}, extra...),
		Dir:  root,
		Env:  []string{"PATH=" + pathEnv, "BROWSER=none"},
	}, nil
}

// PreviewCommand runs the Docusaurus development server on localhost.
func (*Docusaurus) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	// Docusaurus shows draft posts in the dev server already.
	return command(root, "start", "--host", "127.0.0.1", "--port", strconv.Itoa(port), "--no-open")
}

// BuildCommand runs the production build into build/.
func (*Docusaurus) BuildCommand(root string) (runner.Cmd, error) {
	return command(root, "build")
}

// CleanCommand is not used: Docusaurus implements Cleaner.
func (*Docusaurus) CleanCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("docusaurus cleans by removing build/ and .docusaurus/")
}

// Clean removes the build output and the .docusaurus cache.
func (*Docusaurus) Clean(root string) error {
	if err := os.RemoveAll(filepath.Join(root, "build")); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(root, ".docusaurus"))
	return nil
}

// SiteURL parses url and baseUrl from docusaurus.config.*.
func (*Docusaurus) SiteURL(root string) string {
	file := configFile(root)
	if file == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		return ""
	}
	text := string(b)
	url := regexField(text, "url")
	if url == "" {
		return ""
	}
	base := regexField(text, "baseUrl")
	u := strings.TrimSuffix(url, "/")
	if base != "" && base != "/" {
		u += "/" + strings.Trim(base, "/")
	}
	return strings.TrimSuffix(u, "/")
}

var reField = func(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^\s*` + name + `\s*:\s*['"]([^'"]+)['"]`)
}

func regexField(text, name string) string {
	m := reField(name).FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return m[1]
}

// Health reports missing Node.js or Docusaurus dependencies.
func (*Docusaurus) Health(root string) []string {
	var issues []string
	if _, err := platform.FindNode(); err != nil {
		issues = append(issues, "node-missing")
	}
	if _, err := cliPath(root); err != nil {
		issues = append(issues, "docusaurus-deps-missing")
	}
	return issues
}

// DeployCommand: Docusaurus has no built-in deploy step; pushing is done with Git.
func (*Docusaurus) DeployCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("Docusaurus 没有内置部署命令；请使用部署页的 Git 提交并推送")
}

// NewPost creates a blog post in blog/YYYY-MM-DD-slug.md. Drafts are the
// same file with draft: true.
func (*Docusaurus) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return engine.NewPostResult{}, errors.New("the title is empty")
	}
	layout := strings.ToLower(strings.TrimSpace(req.Layout))
	if layout == "page" {
		return engine.NewPostResult{}, errors.New("Docusaurus 的独立页面是 React 组件，无法用 Markdown 创建；请新建文章")
	}
	date := req.Date
	if date.IsZero() {
		date = time.Now()
	}
	slug := slugify(title)
	if custom := strings.TrimSpace(req.Slug); custom != "" {
		slug = slugify(custom)
	}
	rel := path.Join("blog", date.Format("2006-01-02")+"-"+slug+".md")
	draft := layout == "draft"
	content := fmt.Sprintf("---\ntitle: %s\ndate: %s\ndraft: %t\ntags: []\n---\n\n", yamlQuote(title), date.Format("2006-01-02 15:04:05"), draft)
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

// PostURL computes the default Docusaurus blog URL /blog/YYYY/MM/DD/slug.
func (*Docusaurus) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	rel := filepath.ToSlash(relPath)
	base := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
	date := parseDate(ref.Date)
	prefix, slug, ok := datePrefix(base)
	if ok {
		if d := parseDate(prefix); !d.IsZero() {
			date = d
		}
	} else {
		slug = base
	}
	if slug == "" {
		slug = base
	}
	return fmt.Sprintf("/blog/%s/%s/%s/%s/", date.Format("2006"), date.Format("01"), date.Format("02"), slug), nil
}

func datePrefix(name string) (prefix, rest string, ok bool) {
	if len(name) > 11 && name[4] == '-' && name[7] == '-' && name[10] == '-' {
		for i := 0; i < 10; i++ {
			if i == 4 || i == 7 {
				continue
			}
			if name[i] < '0' || name[i] > '9' {
				return "", name, false
			}
		}
		return name[:10], name[11:], true
	}
	return "", name, false
}

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02"} {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t
		}
	}
	return time.Now()
}
