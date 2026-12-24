// Package astro is InkDesk's adapter for Astro sites. Astro content usually
// lives under src/content or src/pages; its astro.config.* is JS/TS and is
// shown read-only.
package astro

import (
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

// Astro implements engine.Engine for Astro.
type Astro struct{}

var _ engine.Engine = (*Astro)(nil)
var _ engine.HiddenRuleProvider = (*Astro)(nil)
var _ engine.ImageLayoutProvider = (*Astro)(nil)
var _ engine.Cleaner = (*Astro)(nil)

func (*Astro) ID() string { return "astro" }

var configNames = []string{"astro.config.mjs", "astro.config.ts", "astro.config.js", "astro.config.cjs"}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func configFile(root string) string {
	for _, name := range configNames {
		if isFile(filepath.Join(root, name)) {
			return name
		}
	}
	return ""
}

func packageHasAstro(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, `"astro"`)
}

// Detect reports whether root is an Astro project.
func (*Astro) Detect(root string) bool {
	if configFile(root) != "" {
		return true
	}
	return packageHasAstro(root) && (isDir(filepath.Join(root, "src")) || isDir(filepath.Join(root, "public")))
}

func postsDir(root string) string {
	for _, rel := range []string{
		"src/content/blog", "src/content/posts", "src/content/post",
		"src/pages/blog", "src/pages/posts", "src/pages/post",
	} {
		if isDir(filepath.Join(root, filepath.FromSlash(rel))) {
			return rel
		}
	}
	return "src/content/blog"
}

// Paths maps out an Astro project.
func (*Astro) Paths(root string) engine.Paths {
	return engine.Paths{
		SiteConfig: "",
		SourceDir:  "src",
		Posts:      postsDir(root),
		Drafts:     "",
		PublicDir:  "dist",
		Images:     "public/images",
	}
}

func (*Astro) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "draft", Label: "草稿", Type: engine.TypeBool},
	}
}

func (*Astro) HiddenRule() engine.HiddenRule {
	return engine.HiddenRule{Key: "draft", HiddenValue: true}
}

func (*Astro) ImageLayout(root string, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	localDir = strings.Trim(localDir, "/")
	return engine.ImageLayout{Dir: path.Join("public", localDir), URLPrefix: "/" + localDir}
}

func (*Astro) ConfigSchemas(root string) []engine.ConfigSchema {
	file := configFile(root)
	if file == "" {
		return nil
	}
	return []engine.ConfigSchema{{
		ID:       "site",
		Label:    "站点配置（Astro）",
		File:     file,
		Groups:   []engine.FieldGroup{},
		ReadOnly: true,
	}}
}

func cliPath(root string) (string, error) {
	for _, rel := range []string{"node_modules/astro/astro.js", "node_modules/.bin/astro"} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if isFile(p) {
			return p, nil
		}
	}
	return "", errors.New("Astro is not installed in this site (node_modules/astro is missing). Run `npm install` first.")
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
	return runner.Cmd{Path: node, Args: append([]string{cli}, extra...), Dir: root, Env: []string{"PATH=" + pathEnv, "BROWSER=none"}}, nil
}

// PreviewCommand runs `astro dev` on localhost.
func (*Astro) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	return command(root, "dev", "--host", "127.0.0.1", "--port", strconv.Itoa(port))
}

// BuildCommand runs `astro build` into dist/.
func (*Astro) BuildCommand(root string) (runner.Cmd, error) {
	return command(root, "build")
}

func (*Astro) CleanCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("astro cleans by removing dist/ and .astro/")
}

// Clean removes the build output and generated types.
func (*Astro) Clean(root string) error {
	if err := os.RemoveAll(filepath.Join(root, "dist")); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(root, ".astro"))
	return nil
}

var siteRe = regexp.MustCompile(`\bsite\s*:\s*['"]([^'"]+)['"]`)

func (*Astro) SiteURL(root string) string {
	file := configFile(root)
	if file == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		return ""
	}
	if m := siteRe.FindStringSubmatch(string(b)); m != nil {
		return strings.TrimSuffix(m[1], "/")
	}
	return ""
}

func (*Astro) Health(root string) []string {
	var issues []string
	if _, err := platform.FindNode(); err != nil {
		issues = append(issues, "node-missing")
	}
	if _, err := cliPath(root); err != nil {
		issues = append(issues, "astro-deps-missing")
	}
	return issues
}

func (*Astro) DeployCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("Astro 没有内置部署命令；请使用部署页的 Git 提交并推送")
}

// NewPost creates content collection posts in src/content/blog or pages in
// src/pages.
func (*Astro) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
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
	rel := path.Join(postsDir(root), slug+".md")
	if layout == "page" {
		rel = path.Join("src", "pages", slug+".md")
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

// PostURL gives a best-effort route for Astro content and pages.
func (*Astro) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	rel := filepath.ToSlash(relPath)
	noExt := strings.TrimSuffix(rel, path.Ext(rel))
	slug := path.Base(noExt)
	switch {
	case strings.HasPrefix(noExt, "src/pages/"):
		rest := strings.TrimPrefix(noExt, "src/pages/")
		if path.Base(rest) == "index" {
			dir := path.Dir(rest)
			if dir == "." {
				return "/", nil
			}
			return "/" + dir + "/", nil
		}
		return "/" + rest + "/", nil
	case strings.Contains(noExt, "/content/"):
		parts := strings.SplitN(noExt, "/content/", 2)
		sub := path.Dir(parts[1])
		if sub == "." || sub == "" {
			return "/" + slug + "/", nil
		}
		return "/" + path.Join(sub, slug) + "/", nil
	default:
		return "/" + slug + "/", nil
	}
}
