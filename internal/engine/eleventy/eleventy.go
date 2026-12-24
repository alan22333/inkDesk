// Package eleventy is InkDesk's adapter for Eleventy (11ty) sites. Eleventy
// has no fixed content layout; the adapter looks for its common folders and
// shows the JS/TS config read-only.
package eleventy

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

// Eleventy implements engine.Engine for Eleventy.
type Eleventy struct{}

var _ engine.Engine = (*Eleventy)(nil)
var _ engine.HiddenRuleProvider = (*Eleventy)(nil)
var _ engine.ImageLayoutProvider = (*Eleventy)(nil)
var _ engine.Cleaner = (*Eleventy)(nil)

func (*Eleventy) ID() string { return "eleventy" }

var configNames = []string{
	".eleventy.js", ".eleventy.cjs", ".eleventy.mjs",
	"eleventy.config.js", "eleventy.config.cjs", "eleventy.config.mjs", "eleventy.config.ts",
}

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

func packageHasEleventy(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, `"@11ty/eleventy"`) || strings.Contains(s, `"eleventy"`)
}

// Detect reports whether root looks like an Eleventy project.
func (*Eleventy) Detect(root string) bool {
	return configFile(root) != "" || packageHasEleventy(root)
}

// layout returns the content source root and the posts folder.
func layout(root string) (source string, posts string) {
	for _, rel := range []string{
		"src/posts", "src/blog", "posts", "blog", "content/posts", "content/blog", "content",
	} {
		if isDir(filepath.Join(root, filepath.FromSlash(rel))) {
			switch {
			case strings.HasPrefix(rel, "src/"):
				return "src", rel
			case strings.HasPrefix(rel, "content"):
				if rel == "content" {
					return "content", "content"
				}
				return "content", rel
			default:
				return ".", rel
			}
		}
	}
	source = "."
	if isDir(filepath.Join(root, "src")) {
		source = "src"
	} else if isDir(filepath.Join(root, "content")) {
		source = "content"
	}
	if source == "." {
		return ".", "posts"
	}
	return source, path.Join(source, "posts")
}

// Paths maps out an Eleventy project.
func (*Eleventy) Paths(root string) engine.Paths {
	source, posts := layout(root)
	return engine.Paths{
		SiteConfig: "",
		SourceDir:  source,
		Posts:      posts,
		Drafts:     "",
		PublicDir:  "_site",
		Images:     "images",
	}
}

func (*Eleventy) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "draft", Label: "草稿", Type: engine.TypeBool},
	}
}

func (*Eleventy) HiddenRule() engine.HiddenRule {
	return engine.HiddenRule{Key: "draft", HiddenValue: true}
}

func (*Eleventy) ImageLayout(root string, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	localDir = strings.Trim(localDir, "/")
	return engine.ImageLayout{Dir: localDir, URLPrefix: "/" + localDir}
}

func (*Eleventy) ConfigSchemas(root string) []engine.ConfigSchema {
	file := configFile(root)
	if file == "" {
		return nil
	}
	return []engine.ConfigSchema{{
		ID:       "site",
		Label:    "站点配置（Eleventy）",
		File:     file,
		Groups:   []engine.FieldGroup{},
		ReadOnly: true,
	}}
}

func cliPath(root string) (string, error) {
	for _, rel := range []string{
		"node_modules/@11ty/eleventy/cmd.cjs", "node_modules/@11ty/eleventy/cmd.js",
		"node_modules/.bin/eleventy",
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if isFile(p) {
			return p, nil
		}
	}
	return "", errors.New("Eleventy is not installed in this site (node_modules/@11ty/eleventy is missing). Run `npm install` first.")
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

// PreviewCommand runs `eleventy --serve` on the given port.
func (*Eleventy) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	return command(root, "--serve", "--port="+strconv.Itoa(port))
}

// BuildCommand runs the Eleventy build into _site.
func (*Eleventy) BuildCommand(root string) (runner.Cmd, error) {
	return command(root)
}

func (*Eleventy) CleanCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("eleventy cleans by removing _site/ and .eleventy-cache/")
}

func (*Eleventy) Clean(root string) error {
	if err := os.RemoveAll(filepath.Join(root, "_site")); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(root, ".eleventy-cache"))
	_ = os.RemoveAll(filepath.Join(root, ".cache"))
	return nil
}

var urlRe = regexp.MustCompile(`"url"\s*:\s*"([^"]+)"`)

func (*Eleventy) SiteURL(root string) string {
	for _, rel := range []string{
		"src/_data/site.json", "_data/site.json", "src/_data/metadata.json", "_data/metadata.json",
	} {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			if m := urlRe.FindStringSubmatch(string(b)); m != nil {
				return strings.TrimSuffix(m[1], "/")
			}
		}
	}
	return ""
}

func (*Eleventy) Health(root string) []string {
	var issues []string
	if _, err := platform.FindNode(); err != nil {
		issues = append(issues, "node-missing")
	}
	if _, err := cliPath(root); err != nil {
		issues = append(issues, "eleventy-deps-missing")
	}
	return issues
}

func (*Eleventy) DeployCommand(root string) (runner.Cmd, error) {
	return runner.Cmd{}, errors.New("Eleventy 没有内置部署命令；请使用部署页的 Git 提交并推送")
}

// NewPost creates a Markdown file in the posts folder or source root.
func (*Eleventy) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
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
	kind := strings.ToLower(strings.TrimSpace(req.Layout))
	source, posts := layout(root)
	rel := path.Join(posts, slug+".md")
	if kind == "page" {
		rel = path.Join(source, slug+".md")
	}
	draft := kind == "draft"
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

// PostURL returns a best-effort Eleventy route from the file path.
func (*Eleventy) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	rel := filepath.ToSlash(relPath)
	source, _ := layout(root)
	if source != "." {
		rel = strings.TrimPrefix(rel, source+"/")
	}
	rel = strings.TrimSuffix(rel, path.Ext(rel))
	if path.Base(rel) == "index" {
		dir := path.Dir(rel)
		if dir == "." {
			return "/", nil
		}
		return "/" + dir + "/", nil
	}
	return "/" + rel + "/", nil
}
