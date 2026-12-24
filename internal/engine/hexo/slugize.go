package hexo

import (
	"regexp"
	"strings"
)

// slugize turns a title into a file-name-safe slug, following hexo-util's
// slugize: diacritics are folded to ASCII, control characters removed, runs
// of punctuation and whitespace replaced by a single dash, and leading or
// trailing dashes trimmed. transform follows Hexo's filename_case:
// 1 lowercases, 2 uppercases, anything else leaves the case alone.
func slugize(s string, transform int) string {
	s = escapeDiacritic(s)
	s = reControl.ReplaceAllString(s, "")
	s = reSpecial.ReplaceAllString(s, "-")
	s = reDashRun.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	switch transform {
	case 1:
		s = strings.ToLower(s)
	case 2:
		s = strings.ToUpper(s)
	}
	return s
}

// The character classes below are the ones hexo-util uses.
var (
	reControl = regexp.MustCompile(`[\x00-\x1f]`)
	reSpecial = regexp.MustCompile(`[\s~` + "`" + `!@#$%^&*()\-_+=\[\]{}|\\;:"'<>,.?/]+`)
	reDashRun = regexp.MustCompile(`-{2,}`)
)

func escapeDiacritic(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if base, ok := diacriticsMap[r]; ok {
			b.WriteString(base)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
