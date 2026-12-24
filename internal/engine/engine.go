// Package engine defines the adapter between InkDesk and a static site
// generator. The kernel and the UI know only these types; everything that
// depends on a particular generator (Hexo today, Hugo and Jekyll later)
// lives in an implementation of Engine.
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
	Value string
	Label string
}

// Field describes one editable config value.
type Field struct {
	Path    []string // key path in the YAML document
	Label   string
	Help    string
	Type    FieldType
	Options []Option // for TypeSelect
}

// FieldGroup is a titled group of fields in the config form.
type FieldGroup struct {
	Label  string
	Fields []Field
}

// ConfigSchema describes the editable fields of one config file.
type ConfigSchema struct {
	ID     string // stable identifier: "site" or "theme"
	Label  string
	File   string // path relative to the site root, forward slashes
	Groups []FieldGroup
}

// Paths locates the important directories and files of a site. All values
// are relative to the site root and use forward slashes; a value is empty
// when the thing does not exist.
type Paths struct {
	SiteConfig  string // _config.yml
	SourceDir   string // source
	Posts       string // source/_posts
	Drafts      string // source/_drafts
	PublicDir   string // public
	ThemeDir    string // themes/next
	ThemeConfig string // themes/next/_config.yml
	Scaffolds   string // scaffolds
	Images      string // source/images, the default local image folder
}

// FrontMatterField describes a known front matter field.
type FrontMatterField struct {
	Key   string
	Label string
	Type  FieldType
	Quick bool // shown in the summary bar
}

// NewPostRequest asks the engine to prepare a new post file.
type NewPostRequest struct {
	Title  string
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
	PreviewCommand(root string, port int) (runner.Cmd, error)
	// BuildCommand generates the site. CleanCommand removes generated output.
	BuildCommand(root string) (runner.Cmd, error)
	CleanCommand(root string) (runner.Cmd, error)

	// NewPost computes the file path and scaffold content for a new post.
	NewPost(root string, req NewPostRequest) (NewPostResult, error)
	// PostURL returns the site-relative URL of a published post, e.g.
	// "/2025/12/28/hello/". It is used to warn when a rename changes a URL.
	PostURL(root string, relPath string, ref PostRef) (string, error)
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
