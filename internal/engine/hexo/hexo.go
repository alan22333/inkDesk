// Package hexo is InkDesk's adapter for Hexo sites. It knows where Hexo
// keeps posts and configs, how it names new posts, how it derives URLs from
// permalinks, and which config fields the UI can edit.
package hexo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/runner"
	"gopkg.in/yaml.v3"
)

// Hexo implements engine.Engine for Hexo.
type Hexo struct{}

var _ engine.Engine = (*Hexo)(nil)

func (*Hexo) ID() string { return "hexo" }

// Detect reports whether root looks like a Hexo site: it has a _config.yml
// and a package.json that depends on hexo.
func (*Hexo) Detect(root string) bool {
	if siteConfigName(root) == "" {
		return false
	}
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return false
	}
	var pkg struct {
		Dependencies    map[string]any `json:"dependencies"`
		DevDependencies map[string]any `json:"devDependencies"`
		Hexo            struct {
			Version string `json:"version"`
		} `json:"hexo"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}
	_, dep := pkg.Dependencies["hexo"]
	_, devDep := pkg.DevDependencies["hexo"]
	return dep || devDep || pkg.Hexo.Version != ""
}

// Paths maps out a Hexo site, reading _config.yml for custom directories.
func (*Hexo) Paths(root string) engine.Paths {
	c := readSiteConfig(root)
	p := engine.Paths{
		SiteConfig: siteConfigName(root),
		SourceDir:  c.SourceDir,
		Posts:      cleanPath(c.SourceDir, "_posts"),
		Drafts:     cleanPath(c.SourceDir, "_drafts"),
		PublicDir:  c.PublicDir,
		Scaffolds:  "scaffolds",
		Images:     cleanPath(c.SourceDir, "images"),
	}
	if c.Theme != "" {
		candidates := []string{
			cleanPath("themes", c.Theme),
			cleanPath("node_modules", "hexo-theme-"+c.Theme),
		}
		for _, dir := range candidates {
			if isDir(filepath.Join(root, filepath.FromSlash(dir))) {
				p.ThemeDir = dir
				if name := themeConfigName(filepath.Join(root, filepath.FromSlash(dir))); name != "" {
					p.ThemeConfig = cleanPath(dir, name)
				}
				break
			}
		}
	}
	return p
}

// FrontMatter lists the fields InkDesk edits as structured values.
func (*Hexo) FrontMatter() []engine.FrontMatterField {
	return []engine.FrontMatterField{
		{Key: "title", Label: "标题", Type: engine.TypeString, Quick: true},
		{Key: "description", Label: "摘要", Type: engine.TypeText, Quick: true},
		{Key: "date", Label: "日期", Type: engine.TypeString, Quick: true},
		{Key: "categories", Label: "分类", Type: engine.TypeList, Quick: true},
		{Key: "tags", Label: "标签", Type: engine.TypeList, Quick: true},
		{Key: "toc", Label: "目录", Type: engine.TypeBool, Quick: true},
		{Key: "published", Label: "发布", Type: engine.TypeBool},
	}
}

// ConfigSchemas returns the editable field schemas for _config.yml and the
// active theme's config file (only NexT is described in v1).
func (h *Hexo) ConfigSchemas(root string) []engine.ConfigSchema {
	p := h.Paths(root)
	out := []engine.ConfigSchema{siteSchema(p.SiteConfig)}
	if p.ThemeConfig != "" && strings.EqualFold(readSiteConfig(root).Theme, "next") {
		out = append(out, nextThemeSchema(p.ThemeConfig))
	}
	return out
}

// PreviewCommand serves the site on the loopback interface. Hexo's server
// renders _drafts only when invoked with --draft (or render_drafts: true in
// _config.yml); the flag is undocumented but read from the CLI args.
func (h *Hexo) PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error) {
	args := []string{"server", "-p", strconv.Itoa(port), "-i", "127.0.0.1"}
	if drafts {
		args = append(args, "--draft")
	}
	return h.command(root, args...)
}

// BuildCommand generates the static site into public_dir.
func (h *Hexo) BuildCommand(root string) (runner.Cmd, error) {
	return h.command(root, "generate")
}

// CleanCommand removes generated output and caches.
func (h *Hexo) CleanCommand(root string) (runner.Cmd, error) {
	return h.command(root, "clean")
}

// command builds the command that runs the site's own Hexo CLI with node.
func (h *Hexo) command(root string, args ...string) (runner.Cmd, error) {
	bin := filepath.Join(root, "node_modules", "hexo", "bin", "hexo")
	if _, err := os.Stat(bin); err != nil {
		return runner.Cmd{}, fmt.Errorf("Hexo is not installed in this site (%s is missing). Run `npm install` in %s first.", filepath.ToSlash(filepath.Join("node_modules", "hexo")), root)
	}
	node, err := findNode()
	if err != nil {
		return runner.Cmd{}, err
	}
	pathEnv := filepath.Dir(node) + string(os.PathListSeparator) + os.Getenv("PATH")
	return runner.Cmd{
		Path: node,
		Args: append([]string{bin}, args...),
		Dir:  root,
		Env:  []string{"PATH=" + pathEnv},
	}, nil
}

// findNode locates the node executable. Apps launched from the macOS
// Finder do not inherit the shell PATH, so common install locations are
// tried when node is not on PATH.
func findNode() (string, error) {
	if p, err := exec.LookPath("node"); err == nil {
		return p, nil
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		"/opt/homebrew/bin/node",
		"/usr/local/bin/node",
	}
	if home != "" {
		candidates = append(candidates,
			filepath.Join(home, ".volta", "bin", "node"),
			filepath.Join(home, ".local", "bin", "node"),
			filepath.Join(home, "n", "bin", "node"),
		)
		// nvm and fnm installs
		for _, pattern := range []string{
			filepath.Join(home, ".nvm", "versions", "node", "*", "bin", "node"),
			filepath.Join(home, ".fnm", "node-versions", "*", "installation", "bin", "node"),
		} {
			if matches, _ := filepath.Glob(pattern); len(matches) > 0 {
				candidates = append(candidates, matches[len(matches)-1])
			}
		}
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c, nil
		}
	}
	return "", errors.New("Node.js was not found. Install Node.js (nodejs.org or `brew install node`) and reopen InkDesk.")
}

// NewPost computes the path and scaffold content for a new post file.
func (h *Hexo) NewPost(root string, req engine.NewPostRequest) (engine.NewPostResult, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return engine.NewPostResult{}, errors.New("the title is empty")
	}
	date := req.Date
	if date.IsZero() {
		date = time.Now()
	}
	c := readSiteConfig(root)
	layout := strings.ToLower(strings.TrimSpace(req.Layout))
	if layout == "" {
		layout = strings.ToLower(c.DefaultLayout)
	}
	slug := slugize(title, c.FilenameCase)
	ext := trimExt("x" + extOf(c.NewPostName)) // ".md"
	if ext == "" || ext == "x" {
		ext = ".md"
	}

	var rel string
	switch layout {
	case "draft":
		rel = cleanPath(c.SourceDir, "_drafts", slug+ext)
	case "page":
		rel = cleanPath(c.SourceDir, slug, "index"+ext)
	default:
		name, err := newPostPathRule(c.NewPostName, slug, date, c.PermalinkDefaults)
		if err != nil {
			return engine.NewPostResult{}, fmt.Errorf("new_post_name: %w", err)
		}
		if extOf(name) == "" {
			name += ext
		}
		rel = cleanPath(c.SourceDir, "_posts", name)
	}

	content, err := h.renderScaffold(root, layout, map[string]string{
		"title":  yamlScalar(title),
		"date":   date.Format("2006-01-02 15:04:05"),
		"layout": layout,
		"slug":   slug,
	})
	if err != nil {
		return engine.NewPostResult{}, err
	}
	return engine.NewPostResult{Path: rel, Content: content}, nil
}

var rePlaceholder = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)

// renderScaffold fills the {{ title }} and {{ date }} placeholders in the
// scaffold for layout the way `hexo new` does.
func (h *Hexo) renderScaffold(root, layout string, vars map[string]string) ([]byte, error) {
	text := ""
	for _, name := range []string{layout, "normal"} {
		p := filepath.Join(root, "scaffolds", name+".md")
		if b, err := os.ReadFile(p); err == nil {
			text = string(b)
			break
		}
	}
	if text == "" {
		text = defaultScaffold
	}
	fm, body, ok := splitScaffold(text)
	if !ok {
		return nil, fmt.Errorf("scaffolds/%s.md has no front matter block", layout)
	}
	rendered := rePlaceholder.ReplaceAllStringFunc(fm, func(m string) string {
		name := rePlaceholder.FindStringSubmatch(m)[1]
		return vars[name] // unknown names render empty, like swig does
	})
	out := "---\n" + rendered + "\n---\n" + body
	if _, err := parseYAMLMapping(rendered); err != nil {
		return nil, fmt.Errorf("scaffolds/%s.md does not produce valid YAML: %w", layout, err)
	}
	return []byte(out), nil
}

const defaultScaffold = "---\nlayout: {{ layout }}\ntitle: {{ title }}\ndate: {{ date }}\ntags:\n---\n"

// splitScaffold returns the text between the fences and everything after
// the closing fence.
func splitScaffold(text string) (fm, body string, ok bool) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return "", "", false
	}
	rest := text[len("---\n"):]
	if i := strings.Index(rest, "\n---\n"); i >= 0 {
		return rest[:i], rest[i+len("\n---\n"):], true
	}
	if strings.HasSuffix(rest, "\n---") {
		return rest[:len(rest)-len("\n---")], "", true
	}
	return "", "", false
}

func parseYAMLMapping(s string) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(s), &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("not a mapping")
	}
	return doc.Content[0], nil
}

// yamlScalar renders s as a YAML scalar, quoting it when needed.
func yamlScalar(s string) string {
	b, err := yaml.Marshal(s)
	if err != nil {
		return s
	}
	return strings.TrimSuffix(string(b), "\n")
}

func extOf(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[i:]
		}
		if name[i] == '/' {
			break
		}
	}
	return ""
}

// SiteURL is the public base URL configured for the site.
func (*Hexo) SiteURL(root string) string {
	return strings.TrimSuffix(readSiteConfig(root).URL, "/")
}

// Health reports engine issues: Node.js or the site's Hexo installation is
// missing.
func (*Hexo) Health(root string) []string {
	var issues []string
	if _, err := findNode(); err != nil {
		issues = append(issues, "node-missing")
	}
	if _, err := os.Stat(filepath.Join(root, "node_modules", "hexo", "bin", "hexo")); err != nil {
		issues = append(issues, "hexo-deps-missing")
	}
	return issues
}

// DeployCommand runs `hexo deploy`, which needs a deploy plugin configured
// in _config.yml under deploy.type.
func (h *Hexo) DeployCommand(root string) (runner.Cmd, error) {
	if strings.TrimSpace(readSiteConfig(root).Deploy.Type) == "" {
		return runner.Cmd{}, errors.New("_config.yml 的 deploy.type 未配置，无法使用 hexo deploy")
	}
	return h.command(root, "deploy")
}

// PostURL returns the path the post is published at, relative to the site
// root and starting with "/", e.g. "/2025/12/28/hello/". Pages (Markdown files
// under source/ outside _posts and _drafts) live at their source path instead.
func (h *Hexo) PostURL(root string, relPath string, ref engine.PostRef) (string, error) {
	c := readSiteConfig(root)
	p := filepath.ToSlash(relPath)
	if rest, ok := pagePathOf(c, p); ok {
		return pageURL(c, rest), nil
	}
	return postURL(c, p, ref.Title, ref.Date, ref.Categories)
}
