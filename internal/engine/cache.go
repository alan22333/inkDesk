package engine

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

// ConfigCache memoises a parsed engine config while its source files keep
// the same modification time and size. Engines call Get from their
// readConfig helpers, which otherwise re-read and re-parse the config file
// for every post URL during a post list scan.
type ConfigCache[T any] struct {
	mu  sync.Mutex
	key string
	val T
	ok  bool
}

// Get returns the cached value while every file in files is unchanged;
// otherwise it calls load and stores the result.
func (c *ConfigCache[T]) Get(files []string, load func() T) T {
	key := configCacheKey(files)
	c.mu.Lock()
	if c.ok && c.key == key {
		v := c.val
		c.mu.Unlock()
		return v
	}
	c.mu.Unlock()
	v := load()
	c.mu.Lock()
	c.key, c.val, c.ok = key, v, true
	c.mu.Unlock()
	return v
}

func configCacheKey(files []string) string {
	var b strings.Builder
	for _, f := range files {
		if f == "" {
			continue
		}
		b.WriteString(f)
		b.WriteByte('|')
		if fi, err := os.Stat(f); err == nil {
			b.WriteString(strconv.FormatInt(fi.ModTime().UnixNano(), 10))
			b.WriteByte(':')
			b.WriteString(strconv.FormatInt(fi.Size(), 10))
		} else {
			b.WriteString("missing")
		}
		b.WriteByte('\n')
	}
	return b.String()
}
