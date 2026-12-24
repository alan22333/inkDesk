// Package vitepress is InkDesk's adapter for VitePress sites. VitePress keeps
// content in Markdown files next to its .vitepress config folder; its site
// configuration is TypeScript/JavaScript and is shown read-only.
package vitepress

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

// VitePress implements engine.Engine for VitePress.
type VitePress struct{}

var _ engine.Engine = (*VitePress)(nil)
var _ engine.HiddenRuleProvider = (*VitePress)(nil)
var _ engine.ImageLayoutProvider = (*VitePress)(nil)
var _ engine.Cleaner = (*VitePress)(nil)

func (*VitePress) ID() string { return "vitepress" }

var configNames = []string{"config.ts", "config.mts", "config.js", "config.mjs", "config.cts", "config.cjs"}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func packageHasVitePress(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, `"vitepress"`)
}

// contentRoot returns the folder containing .vitepress ("" when missing).
func contentRoot(root string) string {
	for _, base := range []string{".", "docs", "src"} {
		dir := filepath.Join(root, filepath.FromSlash(base), ".vitepress")
		if isDir(dir) {
			for _, name := range configNames {
				if isFile(filepath.Join(dir, name)) {
					if base == "." {
						return "."
					}
					return base
				}
			}
			if base == "." {
				return "."
			}
			return base
		}
	}
	return ""
}

func configFile(root string) string {
	base := contentRoot(root)
	if base == "" {
		return ""
	}
	for _, name := range configNames {
		rel := path.Join(base, ".vitepress", name)
		if isFile(filepath.Join(root, filepath.FromSlash(rel))) {
			return rel
		}
	}
	return ""
}

// Detect reports whether root looks like a VitePress project.
func (*VitePress) Detect(root string) bool {
	if contentRoot(root) != "" {
		return true
	}
	return packageHasVitePress(root) && (isDir(filepath.Join(root, "docs")) || isDir(filepath.Join(root, "src")) || isDir(filepath.Join(root, ".vitepress")))
}

// paths helpers
func (v *VitePress) contentDir(root string) string {
	base := contentRoot(root)
	if base == "" {
		return "."
	}
	return base
}

func postsDir(root string) string {
	base := contentRoot(root)
	if base == "" {
		base = "."
	}
	for _, name := range []string{"posts", "blog", "_posts"} {
		rel := path.Join(base, name)
		if isDir(filepath.Join(root, filepath.FromSlash(rel))) {
			return rel
		}
	}
	return base
}

// Paths maps out a VitePress project.
func (v *VitePress) Paths(root string) engine.Paths {
	base := v.contentDir(root)
	configDir := path.Join(base, ".vitepress")
	posts := postsDir(root)
	images := path.Join(base, "public", "images")
	if base == "." {
		images = "public/images"
	}
	return engine.Paths{
		SiteConfig: "",
		SourceDir:  base,
		Posts:      posts,
		Drafts:     "",
		PublicDir:  path.Join(configDir, "dist"),
		Images:     images,
	}
}

// FrontMatter lists the fields InkDesk edits as structured values.
func (*VitePress) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "draft", Label: "草稿", Type: engine.TypeBool},
	}
}

func (*VitePress) HiddenRule() engine.HiddenRule {
	return engine.HiddenRule{Key: "draft", HiddenValue: true}
}

func (v *VitePress) ImageLayout(root string, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	localDir = strings.Trim(localDir, "/")
	base := v.contentDir(root)
	dir := path.Join(base, "public", localDir)
	if base == "." {
		dir = path.Join("public", localDir)
	}
	return engine.ImageLayout{Dir: dir, URLPrefix: "/" + localDir}
}

// ConfigSchemas exposes the JavaScript/TypeScript config read-only.
func (v *VitePress) ConfigSchemas(root string) []engine.ConfigSchema {
	file := configFile(root)
	if file == "" {
		return nil
	}
	return []engine.ConfigSchema{{
		ID:       "site",
		Label:    "站点配置（VitePress）",
		File:     file,
		Groups:   []engine.FieldGroup{},
		ReadOnly: true,
	}}
}

func cliPath(root string) (string, error) {
	for _, rel := range []string{"node_modules/vitepress/bin/vitepress.js", "node_modules/.bin/vitepress"} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if isFile(p) {
			return p, nil
		}
	}
	return "", errors.New("VitePress is not installed in this site (node_modules/vitepress is missing). Run `npm install` first.")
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
	return runner.Cmd{Path: node, Args: append([]string{cli}, extra...), Dir: root, Env: []string{"PATH=" + pathEnv}}, nil
}

func (v *VitePress) rootArg(root string) string {
	base := v.contentDir(root)
	if base == "." {
		return "."
	}
	return base
}

// PreviewCommand runs the VitePress dev server bound to localhost.
func (v *VitePress) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	return command(root, "dev", v.rootArg(root), "--host", "127.0.0.1", "--port", strconv.Itoa(port))
}

// BuildCommand runs the production build into .vitepress/dist.
func (v *VitePress) BuildCommand(root string) (runner.Cmd, error) {
	return command(root, "build", v.rootArg(root))
}

func (*VitePress) CleanCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("vitepress cleans by removing .vitepress/dist and .vitepress/cache")
}

// Clean removes build output and cache.
func (v *VitePress) Clean(root string) error {
	cfg := path.Join(v.contentDir(root), ".vitepress")
	if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(cfg), "dist")); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(root, filepath.FromSlash(cfg), "cache"))
	return nil
}

func (*VitePress) SiteURL(root string) string { return "" }

func (*VitePress) Health(root string) []string {
	var issues []string
	if _, err := platform.FindNode(); err != nil {
		issues = append(issues, "node-missing")
	}
	if _, err := cliPath(root); err != nil {
		issues = append(issues, "vitepress-deps-missing")
	}
	return issues
}

func (*VitePress) DeployCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("VitePress 没有内置部署命令；请使用部署页的 Git 提交并推送")
}

// NewPost creates a Markdown file with YAML front matter.
func (v *VitePress) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return engine.NewPostResult{}, errors.New("the title is empty")
	}
	date := req.Date
	if date.IsZero() {
		date = time.Now()
	}
	slug := slugify(title)
	if custom := strings.TrimSpace(req.Slug); custom != "" {
		slug = slugify(custom)
	}
	layout := strings.ToLower(strings.TrimSpace(req.Layout))
	base := v.contentDir(root)
	rel := path.Join(postsDir(root), slug+".md")
	if layout == "page" {
		rel = path.Join(base, slug+".md")
	}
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

// PostURL returns the clean route VitePress serves for a Markdown file.
func (v *VitePress) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	rel := filepath.ToSlash(relPath)
	base := v.contentDir(root)
	if base != "." {
		rel = strings.TrimPrefix(rel, base+"/")
	}
	noExt := strings.TrimSuffix(rel, path.Ext(rel))
	if path.Base(noExt) == "index" {
		dir := path.Dir(noExt)
		if dir == "." {
			return "/", nil
		}
		return "/" + dir + "/", nil
	}
	return "/" + noExt, nil
}
