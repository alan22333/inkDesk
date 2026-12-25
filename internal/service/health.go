package service

import (
	"net/url"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	severityError   = "error"
	severityWarning = "warning"
	severityInfo    = "info"

	healthLargeImage = 1 << 20 // 1 MB
)

// HealthIssue is one finding from the pre-flight check. Code is stable and
// localised by the UI; the remaining fields describe where to look.
type HealthIssue struct {
	Severity string `json:"severity"` // error | warning | info
	Code     string `json:"code"`
	PostPath string `json:"postPath,omitempty"`
	File     string `json:"file,omitempty"`   // site-relative file to reveal
	Target   string `json:"target,omitempty"` // link, image path, tag, URL or date
	Detail   string `json:"detail,omitempty"` // second path/name or extra context
	Line     int    `json:"line,omitempty"`   // line in the post body
	Size     int64  `json:"size,omitempty"`   // bytes, for largeImage
}

// HealthReport is the result of PostService.HealthCheck.
type HealthReport struct {
	Errors      int           `json:"errors"`
	Warnings    int           `json:"warnings"`
	Infos       int           `json:"infos"`
	Issues      []HealthIssue `json:"issues"`
	Posts       int           `json:"posts"`
	Links       int           `json:"links"`
	Images      int           `json:"images"`
	GeneratedAt int64         `json:"generatedAt"` // unix milliseconds
}

type mdRef struct {
	alt    string
	target string
	line   int
}

var (
	reHealthImg     = regexp.MustCompile(`!\[([^\]]*)\]\(\s*<?([^)>\s]+)>?(?:\s+["'][^)]*["'])?\s*\)`)
	reHealthHTMLImg = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc\s*=\s*["']([^"']+)["'][^>]*>`)
	reHealthHTMLAlt = regexp.MustCompile(`(?i)\balt\s*=\s*["']([^"']*)["']`)
	reHealthLink    = regexp.MustCompile(`\[([^\]]*)\]\(\s*<?([^)>\s]+)>?(?:\s+["'][^)]*["'])?\s*\)`)
	reHealthRefDef  = regexp.MustCompile(`(?m)^\s{0,3}\[[^\]]+\]:\s*<?([^\s>]+)>?`)
	reHealthInline  = regexp.MustCompile("`+[^`]*`+")
	reHealthScheme  = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)
)

func blankPreserve(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] != '\n' && b[i] != '\r' {
			b[i] = ' '
		}
	}
	return string(b)
}

// stripMarkdownCode blanks fenced and inline code while keeping byte offsets
// and line breaks intact so reported line numbers stay correct.
func stripMarkdownCode(md string) string {
	lines := strings.Split(md, "\n")
	inFence := false
	var fenceChar byte
	fenceLen := 0
	for i, line := range lines {
		trim := strings.TrimLeft(line, " \t")
		if inFence {
			n := 0
			for n < len(trim) && trim[n] == fenceChar {
				n++
			}
			if n >= fenceLen {
				inFence = false
			}
			lines[i] = blankPreserve(line)
			continue
		}
		if len(trim) >= 3 && (trim[0] == '`' || trim[0] == '~') {
			c := trim[0]
			n := 0
			for n < len(trim) && trim[n] == c {
				n++
			}
			if n >= 3 {
				inFence = true
				fenceChar, fenceLen = c, n
				lines[i] = blankPreserve(line)
				continue
			}
		}
	}
	out := strings.Join(lines, "\n")
	return reHealthInline.ReplaceAllStringFunc(out, blankPreserve)
}

func lineAt(s string, idx int) int {
	if idx < 0 {
		return 0
	}
	if idx > len(s) {
		idx = len(s)
	}
	return strings.Count(s[:idx], "\n") + 1
}

func scanMarkdownRefs(body string) (images []mdRef, links []mdRef) {
	codeFree := stripMarkdownCode(body)
	for _, loc := range reHealthImg.FindAllStringSubmatchIndex(codeFree, -1) {
		images = append(images, mdRef{
			alt:    codeFree[loc[2]:loc[3]],
			target: codeFree[loc[4]:loc[5]],
			line:   lineAt(codeFree, loc[0]),
		})
	}
	for _, loc := range reHealthHTMLImg.FindAllStringSubmatchIndex(codeFree, -1) {
		tag := codeFree[loc[0]:loc[1]]
		alt := ""
		if m := reHealthHTMLAlt.FindStringSubmatch(tag); m != nil {
			alt = m[1]
		}
		images = append(images, mdRef{
			alt:    alt,
			target: codeFree[loc[2]:loc[3]],
			line:   lineAt(codeFree, loc[0]),
		})
	}
	noImgs := reHealthImg.ReplaceAllStringFunc(codeFree, blankPreserve)
	for _, loc := range reHealthLink.FindAllStringSubmatchIndex(noImgs, -1) {
		links = append(links, mdRef{
			target: noImgs[loc[4]:loc[5]],
			line:   lineAt(noImgs, loc[0]),
		})
	}
	for _, loc := range reHealthRefDef.FindAllStringSubmatchIndex(noImgs, -1) {
		links = append(links, mdRef{
			target: noImgs[loc[2]:loc[3]],
			line:   lineAt(noImgs, loc[0]),
		})
	}
	return images, links
}

func healthSkipTarget(target string) bool {
	t := strings.TrimSpace(target)
	if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "//") {
		return true
	}
	if reHealthScheme.MatchString(t) {
		return true
	}
	return strings.Contains(t, "{{") || strings.Contains(t, "{%") || strings.Contains(t, "<%")
}

func cleanTargetURL(raw string) string {
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		raw = raw[:i]
	}
	if dec, err := url.PathUnescape(raw); err == nil {
		raw = dec
	}
	return strings.TrimSpace(raw)
}

func normalizePostURL(u string) string {
	u = strings.TrimSpace(u)
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	u = strings.TrimRight(u, "/")
	if u == "" {
		return "/"
	}
	return u
}

// healthAsset resolves an image reference (site-absolute or post-relative)
// through the same candidates the editor preview uses.
func (s *PostService) healthAsset(site *openSite, postRel, src string) (rel string, size int64, ok bool) {
	raw := cleanTargetURL(src)
	if raw == "" {
		return "", 0, false
	}
	paths := site.paths()
	var candidates []string
	if strings.HasPrefix(raw, "/") {
		clean := strings.TrimPrefix(raw, "/")
		layout := imageLayoutFor(site, s.core.st.Get().Image.LocalDir)
		prefix := strings.TrimRight(layout.URLPrefix, "/")
		if prefix != "" && strings.HasPrefix(raw, prefix+"/") {
			candidates = append(candidates, path.Join(layout.Dir, strings.TrimPrefix(raw, prefix+"/")))
		}
		if paths.SourceDir != "" {
			candidates = append(candidates, path.Join(paths.SourceDir, clean))
		}
		if paths.PublicDir != "" {
			candidates = append(candidates, path.Join(paths.PublicDir, clean))
		}
	} else {
		rawRel := strings.TrimPrefix(raw, "./")
		postClean := path.Clean(postRel)
		dir := path.Dir(postClean)
		stem := strings.TrimSuffix(postClean, path.Ext(postClean))
		candidates = append(candidates,
			path.Join(dir, rawRel),
			path.Join(stem, rawRel),
		)
		if paths.SourceDir != "" {
			candidates = append(candidates, path.Join(paths.SourceDir, rawRel))
		}
	}
	for _, c := range candidates {
		clean, err := cleanRel(c)
		if err != nil {
			continue
		}
		fi, err := os.Stat(site.abs(clean))
		if err == nil && !fi.IsDir() {
			return clean, fi.Size(), true
		}
	}
	return "", 0, false
}

// healthRelativeLinkFile reports whether a relative Markdown link points at
// an existing file. Only targets that look like files are resolved; routes
// without an extension are left alone.
func (s *PostService) healthRelativeLinkFile(site *openSite, postRel, target string) (string, bool) {
	raw := cleanTargetURL(target)
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasSuffix(raw, "/") {
		return "", false
	}
	base := path.Base(raw)
	if !strings.Contains(base, ".") {
		return "", true // extension-less relative links are treated as routes
	}
	rawRel := strings.TrimPrefix(raw, "./")
	postClean := path.Clean(postRel)
	dir := path.Dir(postClean)
	candidates := []string{
		path.Join(dir, rawRel),
		path.Join(site.paths().SourceDir, rawRel),
		rawRel,
	}
	for _, c := range candidates {
		clean, err := cleanRel(c)
		if err != nil {
			continue
		}
		if fi, err := os.Stat(site.abs(clean)); err == nil && !fi.IsDir() {
			return clean, true
		}
	}
	return "", false
}

func normalizeTagKey(tag string) string {
	return strings.ToLower(strings.Join(strings.Fields(tag), ""))
}

// HealthCheck scans every post for broken links/images, missing metadata,
// duplicate URLs and conflicting tag spellings before publishing.
func (s *PostService) HealthCheck() (HealthReport, error) {
	site, err := s.core.open()
	if err != nil {
		return HealthReport{}, err
	}
	list, err := s.List()
	if err != nil {
		return HealthReport{}, err
	}
	report := HealthReport{
		Issues:      []HealthIssue{},
		Posts:       len(list),
		GeneratedAt: time.Now().UnixMilli(),
	}
	add := func(issue HealthIssue) {
		switch issue.Severity {
		case severityError:
			report.Errors++
		case severityWarning:
			report.Warnings++
		default:
			report.Infos++
		}
		report.Issues = append(report.Issues, issue)
	}

	now := time.Now()
	urlOwner := map[string]string{}
	for _, sum := range list {
		if sum.Broken != "" {
			add(HealthIssue{Severity: severityError, Code: "brokenPost", PostPath: sum.Path, Detail: sum.Broken})
			continue
		}
		detail, gerr := s.Get(sum.Path)
		if gerr != nil {
			add(HealthIssue{Severity: severityError, Code: "brokenPost", PostPath: sum.Path, Detail: gerr.Error()})
			continue
		}
		if !sum.Page {
			if strings.TrimSpace(detail.Title) == "" {
				add(HealthIssue{Severity: severityWarning, Code: "missingTitle", PostPath: sum.Path})
			}
			if strings.TrimSpace(detail.Date) == "" {
				add(HealthIssue{Severity: severityWarning, Code: "missingDate", PostPath: sum.Path})
			} else if t, ok := parsePostDay(detail.Date); !ok {
				add(HealthIssue{Severity: severityWarning, Code: "badDate", PostPath: sum.Path, Target: detail.Date})
			} else if t.After(now) {
				add(HealthIssue{Severity: severityInfo, Code: "futureDate", PostPath: sum.Path, Target: t.Format("2006-01-02 15:04")})
			}
			if strings.TrimSpace(detail.Description) == "" {
				add(HealthIssue{Severity: severityWarning, Code: "missingDescription", PostPath: sum.Path})
			}
			if !sum.Draft && strings.TrimSpace(sum.URL) != "" {
				key := normalizePostURL(sum.URL)
				if prev, exists := urlOwner[key]; exists && prev != sum.Path {
					add(HealthIssue{Severity: severityError, Code: "duplicateUrl", PostPath: sum.Path, Target: key, Detail: prev})
				} else {
					urlOwner[key] = sum.Path
				}
			}
		}

		images, links := scanMarkdownRefs(detail.Body)
		for _, ref := range images {
			if healthSkipTarget(ref.target) {
				continue
			}
			report.Images++
			rel, size, ok := s.healthAsset(site, sum.Path, ref.target)
			if !ok {
				add(HealthIssue{Severity: severityError, Code: "missingImage", PostPath: sum.Path, Target: ref.target, Line: ref.line})
				continue
			}
			if strings.TrimSpace(ref.alt) == "" {
				add(HealthIssue{Severity: severityInfo, Code: "missingAlt", PostPath: sum.Path, Target: ref.target, File: rel, Line: ref.line})
			}
			if size >= healthLargeImage {
				add(HealthIssue{Severity: severityWarning, Code: "largeImage", PostPath: sum.Path, Target: ref.target, File: rel, Size: size, Line: ref.line})
			}
		}
		for _, ref := range links {
			if healthSkipTarget(ref.target) {
				continue
			}
			report.Links++
			if strings.HasPrefix(strings.TrimSpace(ref.target), "/") {
				// Absolute routes (tags, archives, pages) cannot be verified
				// from the source tree, so only known post URLs are checked.
				continue
			}
			if _, ok := s.healthRelativeLinkFile(site, sum.Path, ref.target); !ok {
				add(HealthIssue{Severity: severityWarning, Code: "brokenLink", PostPath: sum.Path, Target: ref.target, Line: ref.line})
			}
		}
	}

	// Tag spellings that collapse to the same key are likely duplicates.
	tagGroups := map[string]map[string]string{} // key -> original -> first post
	for _, sum := range list {
		if sum.Broken != "" || sum.Page {
			continue
		}
		for _, tag := range sum.Tags {
			if strings.TrimSpace(tag) == "" {
				continue
			}
			key := normalizeTagKey(tag)
			if tagGroups[key] == nil {
				tagGroups[key] = map[string]string{}
			}
			if _, ok := tagGroups[key][tag]; !ok {
				tagGroups[key][tag] = sum.Path
			}
		}
	}
	keys := make([]string, 0, len(tagGroups))
	for k := range tagGroups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		group := tagGroups[key]
		if len(group) < 2 {
			continue
		}
		names := make([]string, 0, len(group))
		for name := range group {
			names = append(names, name)
		}
		sort.Strings(names)
		for i, name := range names {
			others := make([]string, 0, len(names)-1)
			for j, other := range names {
				if i != j {
					others = append(others, other)
				}
			}
			add(HealthIssue{
				Severity: severityInfo,
				Code:     "duplicateTag",
				PostPath: group[name],
				Target:   name,
				Detail:   strings.Join(others, " / "),
			})
		}
	}

	rank := map[string]int{severityError: 0, severityWarning: 1, severityInfo: 2}
	sort.SliceStable(report.Issues, func(i, j int) bool {
		a, b := report.Issues[i], report.Issues[j]
		if rank[a.Severity] != rank[b.Severity] {
			return rank[a.Severity] < rank[b.Severity]
		}
		if a.PostPath != b.PostPath {
			return a.PostPath < b.PostPath
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Target < b.Target
	})
	return report, nil
}
