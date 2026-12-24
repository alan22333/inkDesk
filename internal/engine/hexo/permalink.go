package hexo

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // site time zones must work on systems without zoneinfo
)

var reToken = regexp.MustCompile(`:([A-Za-z0-9_]+)`)

// expandPermalink replaces every :token in rule with the value lookup
// returns. An unknown token is an error: publishing a URL with a hole in it
// would be worse than not showing a URL at all.
func expandPermalink(rule string, lookup func(name string) (string, bool)) (string, error) {
	var b strings.Builder
	last := 0
	for _, m := range reToken.FindAllStringSubmatchIndex(rule, -1) {
		b.WriteString(rule[last:m[0]])
		name := rule[m[2]:m[3]]
		v, ok := lookup(name)
		if !ok {
			return "", fmt.Errorf("unknown permalink token :%s", name)
		}
		b.WriteString(v)
		last = m[1]
	}
	b.WriteString(rule[last:])
	return b.String(), nil
}

// parsePostFilename applies Hexo's parseFilename: it matches the file name
// against the new_post_name rule and returns the tokens found. When the rule
// has no :title token, or the name does not match, title falls back to the
// slugized name.
func parsePostFilename(newPostName, filename string) map[string]string {
	rule := trimExt(newPostName)
	name := trimExt(filename)
	segments := map[string]*regexp.Regexp{
		"year":    regexp.MustCompile(`(\d{4})`),
		"month":   regexp.MustCompile(`(\d{2})`),
		"day":     regexp.MustCompile(`(\d{2})`),
		"i_month": regexp.MustCompile(`(\d{1,2})`),
		"i_day":   regexp.MustCompile(`(\d{1,2})`),
		"hash":    regexp.MustCompile(`([0-9a-f]{12})`),
	}
	var expr strings.Builder
	var names []string
	expr.WriteString("^")
	last := 0
	for _, m := range reToken.FindAllStringSubmatchIndex(rule, -1) {
		expr.WriteString(regexp.QuoteMeta(rule[last:m[0]]))
		tok := rule[m[2]:m[3]]
		if re, ok := segments[tok]; ok {
			expr.WriteString(re.String())
		} else {
			expr.WriteString("(.+?)")
		}
		names = append(names, tok)
		last = m[1]
	}
	expr.WriteString(regexp.QuoteMeta(rule[last:]))
	expr.WriteString("$")

	out := map[string]string{}
	if re, err := regexp.Compile(expr.String()); err == nil {
		if match := re.FindStringSubmatch(name); match != nil {
			for i, n := range names {
				out[n] = match[i+1]
			}
		}
	}
	if _, ok := out["title"]; !ok {
		out["title"] = slugize(name, 0)
	}
	return out
}

func trimExt(s string) string {
	ext := path.Ext(s)
	return strings.TrimSuffix(s, ext)
}

// parseSiteDate reads a front matter date in the site's time zone. A date
// without a zone is wall-clock time in that zone; a date with a zone is an
// instant and is converted to it.
func parseSiteDate(text string, loc *time.Location) (time.Time, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return time.Time{}, errors.New("the post has no date")
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(loc), nil
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse date %q", text)
}

func siteLocation(tz string) *time.Location {
	if tz == "" {
		return time.Local
	}
	if loc, err := time.LoadLocation(tz); err == nil {
		return loc
	}
	return time.Local
}

// siteRoot returns the URL prefix the site is served under: "/" for a
// domain root, "/blog/" when the site's URL has a path (or config.root is
// set).
func siteRoot(c siteConfig) string {
	root := c.Root
	if root == "" && c.URL != "" {
		if u, err := url.Parse(c.URL); err == nil {
			root = u.Path
		}
	}
	if root == "" {
		root = "/"
	}
	if !strings.HasPrefix(root, "/") {
		root = "/" + root
	}
	if !strings.HasSuffix(root, "/") {
		root += "/"
	}
	return root
}

// hash12 is Hexo's :hash token: the first 12 hex digits of sha1(slug+unix).
func hash12(slug string, t time.Time) string {
	h := sha1.Sum([]byte(slug + strconv.FormatInt(t.Unix(), 10)))
	return hex.EncodeToString(h[:])[:12]
}

// categorySlug is Hexo's :category token: the slug of the deepest category
// (with its parents as path segments), or the default category.
func categorySlug(c siteConfig, cats []string) string {
	if len(cats) == 0 {
		return c.DefaultCategory
	}
	parts := make([]string, len(cats))
	for i, name := range cats {
		parts[i] = slugize(name, c.FilenameCase)
	}
	return strings.Join(parts, "/")
}

// postURL computes the published URL of a post from the permalink rule.
func postURL(c siteConfig, relPath, title, dateText string, categories []string) (string, error) {
	loc := siteLocation(c.Timezone)
	date, err := parseSiteDate(dateText, loc)
	if err != nil {
		return "", err
	}
	info := parsePostFilename(c.NewPostName, path.Base(relPath))
	slug := info["title"]
	meta := map[string]string{
		"title":      slug,
		"name":       path.Base(slug),
		"post_title": slugize(title, 1),
		"year":       date.Format("2006"),
		"month":      date.Format("01"),
		"day":        date.Format("02"),
		"i_month":    strconv.Itoa(int(date.Month())),
		"i_day":      strconv.Itoa(date.Day()),
		"hour":       date.Format("15"),
		"minute":     date.Format("04"),
		"second":     date.Format("05"),
		"category":   categorySlug(c, categories),
	}
	if slug != "" {
		meta["hash"] = hash12(slug, date)
	}
	for k, v := range c.PermalinkDefaults {
		if _, ok := meta[k]; !ok {
			meta[k] = fmt.Sprint(v)
		}
	}
	expanded, err := expandPermalink(c.Permalink, func(name string) (string, bool) {
		v, ok := meta[name]
		return v, ok
	})
	if err != nil {
		return "", err
	}
	root := siteRoot(c)
	if root == "/" {
		return "/" + strings.TrimPrefix(expanded, "/"), nil
	}
	return strings.TrimSuffix(root, "/") + "/" + strings.TrimPrefix(expanded, "/"), nil
}

// newPostPathRule expands the new_post_name rule for a post created at date.
func newPostPathRule(rule, slug string, date time.Time, defaults map[string]any) (string, error) {
	meta := map[string]string{
		"year":    date.Format("2006"),
		"month":   date.Format("01"),
		"day":     date.Format("02"),
		"i_month": strconv.Itoa(int(date.Month())),
		"i_day":   strconv.Itoa(date.Day()),
		"title":   slug,
		"hash":    hash12(slug, date),
	}
	for k, v := range defaults {
		if _, ok := meta[k]; !ok {
			meta[k] = fmt.Sprint(v)
		}
	}
	return expandPermalink(rule, func(name string) (string, bool) {
		v, ok := meta[name]
		return v, ok
	})
}

// pagePathOf reports whether relPath is a page: a Markdown file under the
// source directory that is not in _posts, _drafts or another underscore or
// dot directory. It returns the path below the source directory.
func pagePathOf(c siteConfig, relPath string) (string, bool) {
	src := strings.TrimSuffix(filepath.ToSlash(c.SourceDir), "/")
	if src == "" {
		src = "source"
	}
	rest, ok := strings.CutPrefix(relPath, src+"/")
	if !ok {
		return "", false
	}
	top := rest
	if i := strings.Index(rest, "/"); i >= 0 {
		top = rest[:i]
	}
	if strings.HasPrefix(top, "_") || strings.HasPrefix(top, ".") {
		return "", false
	}
	base := path.Base(rest)
	if strings.HasPrefix(base, "_") || strings.HasPrefix(base, ".") {
		return "", false
	}
	lower := strings.ToLower(rest)
	if !strings.HasSuffix(lower, ".md") && !strings.HasSuffix(lower, ".markdown") {
		return "", false
	}
	return rest, true
}

// pageURL turns a page path below the source directory into its public URL:
// "about/index.md" -> "/about/", "about.md" -> "/about.html".
func pageURL(c siteConfig, rest string) string {
	lower := strings.ToLower(rest)
	var rel string
	switch {
	case lower == "index.md" || lower == "index.markdown":
		rel = "/"
	case strings.HasSuffix(lower, "/index.md"):
		rel = "/" + rest[:len(rest)-len("index.md")]
	case strings.HasSuffix(lower, "/index.markdown"):
		rel = "/" + rest[:len(rest)-len("index.markdown")]
	case strings.HasSuffix(lower, ".markdown"):
		rel = "/" + rest[:len(rest)-len(".markdown")] + ".html"
	default:
		rel = "/" + rest[:len(rest)-len(".md")] + ".html"
	}
	root := siteRoot(c)
	if root == "/" {
		return rel
	}
	return strings.TrimSuffix(root, "/") + rel
}
