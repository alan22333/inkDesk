// Package engine defines the adapter between InkDesk and a static site
// generator. The kernel and the UI know only these types; everything that
// depends on a particular generator (Hexo, Hugo, Jekyll, Docusaurus) lives in
// an implementation of Engine.
package engine

import (
	"time"

	"github.com/alan22333/inkdesk/internal/runner"
)

// FieldType describes how a value is edited in the UI and stored in YAML.
type FieldType string

const (
	TypeString FieldType = "string"
	TypeText   FieldType = "text" // multi-line string
	TypeNumber FieldType = "number"
	TypeBool   FieldType = "bool"
	TypeSelect FieldType = "select" // a string chosen from Options
	TypeList   FieldType = "list"   // a list of strings
	TypeMap    FieldType = "map"    // a mapping of string to string
)

// Option is one choice of a select field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field describes one editable config value.
type Field struct {
	Path    []string  `json:"path"` // key path in the YAML document
	Label   string    `json:"label"`
	Help    string    `json:"help"`
	Type    FieldType `json:"type"`
	Options []Option  `json:"options,omitempty"` // for TypeSelect
}

// FieldGroup is a titled group of fields in the config form.
type FieldGroup struct {
	Label  string  `json:"label"`
	Fields []Field `json:"fields"`
}

// ConfigSchema describes the editable fields of one config file. ReadOnly
// schemas are shown as text only (e.g. JavaScript/TypeScript configs that
// InkDesk cannot safely rewrite).
type ConfigSchema struct {
	ID       string       `json:"id"` // stable identifier: "site" or "theme"
	Label    string       `json:"label"`
	File     string       `json:"file"` // path relative to the site root, forward slashes
	Groups   []FieldGroup `json:"groups"`
	ReadOnly bool         `json:"readOnly,omitempty"`
}

// Paths locates the important directories and files of a site. All values
// are relative to the site root and use forward slashes; a value is empty
// when the thing does not exist.
type Paths struct {
	SiteConfig  string `json:"siteConfig"`  // _config.yml
	SourceDir   string `json:"sourceDir"`   // source
	Posts       string `json:"posts"`       // source/_posts
	Drafts      string `json:"drafts"`      // source/_drafts
	PublicDir   string `json:"publicDir"`   // public
	ThemeDir    string `json:"themeDir"`    // themes/next
	ThemeConfig string `json:"themeConfig"` // themes/next/_config.yml
	Scaffolds   string `json:"scaffolds"`   // scaffolds
	Images      string `json:"images"`      // source/images, the default local image folder
}

// FrontMatterField describes a known front matter field.
type FrontMatterField struct {
	Key   string    `json:"key"`
	Label string    `json:"label"`
	Type  FieldType `json:"type"`
	Quick bool      `json:"quick"` // shown in the summary bar
}

// NewPostRequest asks the engine to prepare a new post file.
type NewPostRequest struct {
	Title  string
	Slug   string    // optional explicit file slug; empty derives it from Title
	Layout string    // "post", "draft", "page"; empty means the site default
	Date   time.Time // zero means now
}

// NewPostResult is a new post file ready to be written.
type NewPostResult struct {
	Path    string // relative to the site root, forward slashes
	Content []byte
}

// PostRef is what the engine needs to know about an existing post to work
// out where it is published.
type PostRef struct {
	Title      string
	Date       string   // front matter date text
	Categories []string // category chain, outermost first
}

// Engine is a static site generator adapter.
type Engine interface {
	ID() string
	Detect(root string) bool
	Paths(root string) Paths
	FrontMatter() []FrontMatterField
	ConfigSchemas(root string) []ConfigSchema

	// PreviewCommand serves the site locally on the loopback interface.
	// drafts asks the engine to include _drafts posts in the served site.
	PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error)
	// BuildCommand generates the site. CleanCommand removes generated output.
	BuildCommand(root string) (runner.Cmd, error)
	CleanCommand(root string) (runner.Cmd, error)

	// NewPost computes the file path and scaffold content for a new post.
	NewPost(root string, req NewPostRequest) (NewPostResult, error)
	// PostURL returns the site-relative URL of a published post, e.g.
	// "/2025/12/28/hello/". It is used to warn when a rename changes a URL.
	PostURL(root string, relPath string, ref PostRef) (string, error)

	// SiteURL is the public base URL configured for the site, without a
	// trailing slash. It may be empty.
	SiteURL(root string) string
	// Health returns issue codes for things that stop the engine from
	// working, e.g. "node-missing" or "hexo-deps-missing".
	Health(root string) []string
	// DeployCommand runs the engine's own deploy step, when one is
	// configured.
	DeployCommand(root string) (runner.Cmd, error)
}

// HiddenRule tells the post reader which front matter key marks a post as
// hidden. The default is {Key: "published", HiddenValue: false}; Hugo and
// Docusaurus use {Key: "draft", HiddenValue: true}.
type HiddenRule struct {
	Key         string
	HiddenValue bool
}

// HiddenRuleProvider is implemented by engines whose front matter dialect is
// not the default `published: false`.
type HiddenRuleProvider interface {
	HiddenRule() HiddenRule
}

// ImageLayout locates where a site keeps local images and how their URLs map
// to that folder (e.g. Hugo: static/images -> /images).
type ImageLayout struct {
	Dir       string // site-relative folder, including the user's local dir
	URLPrefix string // URL prefix, without trailing slash, e.g. "/images"
}

// ImageLayoutProvider lets an engine choose the image folder. Engines without
// it fall back to <SourceDir>/<localDir>.
type ImageLayoutProvider interface {
	ImageLayout(root string, localDir string) ImageLayout
}

// Cleaner is an optional interface for engines that clean generated output
// without an external command.
type Cleaner interface {
	Clean(root string) error
}

// DraftPathResolver is implemented by engines whose draft-to-post move
// changes the file name (Jekyll adds the YYYY-MM-DD- prefix).
type DraftPathResolver interface {
	PublishedDraftPath(root string, draftRel string) (string, error)
	UnpublishedPostPath(root string, postRel string) (string, error)
}

var registry []Engine

// Register makes e available to Detect. Engines register themselves from
// main, in the order they should be tried.
func Register(e Engine) {
	registry = append(registry, e)
}

// Detect returns the first registered engine that recognises root.
func Detect(root string) (Engine, bool) {
	for _, e := range registry {
		if e.Detect(root) {
			return e, true
		}
	}
	return nil, false
}

// Get returns the registered engine with the given ID.
func Get(id string) (Engine, bool) {
	for _, e := range registry {
		if e.ID() == id {
			return e, true
		}
	}
	return nil, false
}

// IDs lists the registered engine IDs in detection order.
func IDs() []string {
	out := make([]string, len(registry))
	for i, e := range registry {
		out[i] = e.ID()
	}
	return out
}
