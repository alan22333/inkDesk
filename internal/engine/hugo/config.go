package hugo

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/alan22333/inkdesk/internal/engine"
	"gopkg.in/yaml.v3"
)

type siteConfig struct {
	baseURL    string
	title      string
	theme      string
	publishDir string
	uglyURLs   bool
	permalinks any
}

var configCache engine.ConfigCache[siteConfig]

func readConfig(root string) siteConfig {
	files := make([]string, 0, len(configNames))
	for _, name := range configNames {
		files = append(files, filepath.Join(root, filepath.FromSlash(name)))
	}
	return configCache.Get(files, func() siteConfig {
		c := siteConfig{publishDir: "public"}
		file := configFile(root)
		if file == "" {
			return c
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return c
		}
		var data map[string]any
		if strings.HasSuffix(strings.ToLower(file), ".toml") {
			if _, err := toml.Decode(string(raw), &data); err != nil {
				return c
			}
		} else if err := yaml.Unmarshal(raw, &data); err != nil {
			return c
		}
		c.baseURL = asString(lookup(data, "baseURL"))
		c.title = asString(lookup(data, "title"))
		c.theme = asString(lookup(data, "theme"))
		if v := asString(lookup(data, "publishDir")); v != "" {
			c.publishDir = strings.TrimSuffix(v, "/")
		}
		c.uglyURLs = asBool(lookup(data, "uglyURLs"))
		c.permalinks = lookup(data, "permalinks")
		return c
	})
}

func lookup(m map[string]any, key string) any {
	if v, ok := m[key]; ok {
		return v
	}
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return nil
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	}
	return ""
}

func asBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return strings.EqualFold(x, "true")
	}
	return false
}

// permalinkFor returns the configured permalink pattern for a section, if any.
func (c siteConfig) permalinkFor(section string) string {
	switch p := c.permalinks.(type) {
	case string:
		return p
	case map[string]any:
		sec := strings.Trim(section, "/")
		try := func(k string) string {
			v := lookup(p, k)
			switch x := v.(type) {
			case string:
				return x
			case map[string]any:
				if s := asString(lookup(x, "pattern")); s != "" {
					return s
				}
				return asString(lookup(x, "path"))
			}
			return ""
		}
		for _, k := range []string{sec, "/" + sec + "/", ""} {
			if s := try(k); s != "" {
				return s
			}
		}
		// Map keys may be nested sections like "posts/tech".
		for k, v := range p {
			if strings.EqualFold(strings.Trim(k, "/"), sec) {
				if s, ok := v.(string); ok {
					return s
				}
			}
		}
	}
	return ""
}
