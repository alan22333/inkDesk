package hexo

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/alan22333/inkdesk/internal/engine"
	"gopkg.in/yaml.v3"
)

// siteConfig is the subset of _config.yml that the adapter needs.
type siteConfig struct {
	URL               string         `yaml:"url"`
	Root              string         `yaml:"root"`
	Permalink         string         `yaml:"permalink"`
	PermalinkDefaults map[string]any `yaml:"permalink_defaults"`
	SourceDir         string         `yaml:"source_dir"`
	PublicDir         string         `yaml:"public_dir"`
	Theme             string         `yaml:"theme"`
	NewPostName       string         `yaml:"new_post_name"`
	DefaultLayout     string         `yaml:"default_layout"`
	DefaultCategory   string         `yaml:"default_category"`
	FilenameCase      int            `yaml:"filename_case"`
	Timezone          string         `yaml:"timezone"`
	Deploy            struct {
		Type string `yaml:"type"`
	} `yaml:"deploy"`
}

const (
	defaultNewPostName   = ":title.md"
	defaultDefaultLayout = "post"
	defaultCategory      = "uncategorized"
	defaultPermalink     = ":year/:month/:day/:title/"
)

var siteConfigCache engine.ConfigCache[siteConfig]

func readSiteConfig(root string) siteConfig {
	files := []string{
		filepath.Join(root, "_config.yml"),
		filepath.Join(root, "_config.yaml"),
	}
	return siteConfigCache.Get(files, func() siteConfig {
		var c siteConfig
		if name := siteConfigName(root); name != "" {
			if data, err := os.ReadFile(filepath.Join(root, name)); err == nil {
				_ = yaml.Unmarshal(data, &c)
			}
		}
		if c.SourceDir == "" {
			c.SourceDir = "source"
		}
		if c.PublicDir == "" {
			c.PublicDir = "public"
		}
		if c.NewPostName == "" {
			c.NewPostName = defaultNewPostName
		}
		if c.DefaultLayout == "" {
			c.DefaultLayout = defaultDefaultLayout
		}
		if c.DefaultCategory == "" {
			c.DefaultCategory = defaultCategory
		}
		if c.Permalink == "" {
			c.Permalink = defaultPermalink
		}
		return c
	})
}

// siteConfigName returns the config file in root, preferring _config.yml.
func siteConfigName(root string) string {
	for _, name := range []string{"_config.yml", "_config.yaml"} {
		if fi, err := os.Stat(filepath.Join(root, name)); err == nil && !fi.IsDir() {
			return name
		}
	}
	return ""
}

// themeConfigName returns the name of the _config.<ext> file in dir.
func themeConfigName(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var pick string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "_config.") {
			continue
		}
		if name == "_config.yml" {
			return name
		}
		if pick == "" {
			pick = name
		}
	}
	return pick
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// cleanPath joins relative path elements with forward slashes.
func cleanPath(elems ...string) string {
	return path.Join(elems...)
}
