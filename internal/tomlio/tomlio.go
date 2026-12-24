// Package tomlio reads TOML documents and applies small top-level edits while
// keeping the rest of the text (comments, ordering, blank lines) untouched.
//
// It exposes the same node-shaped queries as yamlio so that the post parser
// and the config page can treat YAML and TOML front matter / configs alike.
// Supported edits are top-level keys and one level of tables; that covers the
// fields InkDesk edits in Hugo configuration and front matter.
package tomlio

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// Doc is a TOML document that remembers its original text.
type Doc struct {
	src  []byte
	data map[string]any
}

// Load parses TOML text. An empty document is valid.
func Load(text string) (*Doc, error) {
	d := &Doc{src: []byte(text)}
	if strings.TrimSpace(text) == "" {
		d.data = map[string]any{}
		return d, nil
	}
	var data map[string]any
	if _, err := toml.Decode(text, &data); err != nil {
		return nil, err
	}
	if data == nil {
		data = map[string]any{}
	}
	d.data = data
	return d, nil
}

// Text returns the document text.
func (d *Doc) Text() string { return string(d.src) }

// Node returns the value at path as a YAML node, or nil when absent.
func (d *Doc) Node(path ...string) *yaml.Node {
	v, ok := lookup(d.data, path)
	if !ok {
		return nil
	}
	return toYAML(v)
}

// Keys returns the keys at path. At the root the source order is kept.
func (d *Doc) Keys(path ...string) []string {
	if len(path) == 0 {
		seen := map[string]bool{}
		var out []string
		for _, k := range topLevelKeys(string(d.src)) {
			if _, ok := d.data[k]; ok && !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
		var rest []string
		for k := range d.data {
			if !seen[k] {
				rest = append(rest, k)
			}
		}
		sort.Strings(rest)
		return append(out, rest...)
	}
	v, ok := lookup(d.data, path)
	if !ok {
		return nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Raw returns the value at path as YAML text, or "" when absent.
func (d *Doc) Raw(path ...string) string {
	n := d.Node(path...)
	if n == nil {
		return ""
	}
	b, err := yaml.Marshal(n)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(string(b), "\n")
}

// Set replaces the value at path, creating the key when absent.
func (d *Doc) Set(path []string, v any) error {
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return err
	}
	return d.SetNode(path, &n)
}

// SetRaw replaces the value at path with a YAML snippet.
func (d *Doc) SetRaw(path []string, raw string) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return errors.New("tomlio: raw value must be a single YAML value")
	}
	return d.SetNode(path, doc.Content[0])
}

// SetNode replaces the value at path with a prepared YAML node.
func (d *Doc) SetNode(path []string, val *yaml.Node) error {
	if len(path) == 0 {
		return errors.New("tomlio: empty path")
	}
	if val == nil || val.Kind == 0 || val.Kind == yaml.DocumentNode || val.Kind == yaml.AliasNode {
		return errors.New("tomlio: invalid value node")
	}
	text, err := encodeNode(val)
	if err != nil {
		return err
	}
	return d.commit(func(src string) (string, error) {
		if len(path) == 1 {
			return setKey(src, "", path[0], text)
		}
		if len(path) == 2 {
			return setKey(src, path[0], path[1], text)
		}
		return "", fmt.Errorf("tomlio: nested paths deeper than one table are not supported")
	})
}

// Delete removes the key at path.
func (d *Doc) Delete(path []string) error {
	if len(path) == 0 {
		return errors.New("tomlio: empty path")
	}
	return d.commit(func(src string) (string, error) {
		if len(path) == 1 {
			return deleteKey(src, "", path[0])
		}
		if len(path) == 2 {
			return deleteKey(src, path[0], path[1])
		}
		return "", fmt.Errorf("tomlio: nested paths deeper than one table are not supported")
	})
}

func (d *Doc) commit(edit func(string) (string, error)) error {
	next, err := edit(string(d.src))
	if err != nil {
		return err
	}
	var data map[string]any
	if _, err := toml.Decode(next, &data); err != nil {
		return err
	}
	if data == nil {
		data = map[string]any{}
	}
	d.src = []byte(next)
	d.data = data
	return nil
}

func lookup(data map[string]any, path []string) (any, bool) {
	var cur any = data
	for _, k := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[k]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func toYAML(v any) *yaml.Node {
	switch x := v.(type) {
	case map[string]any:
		n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			n.Content = append(n.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
				toYAML(x[k]),
			)
		}
		return n
	case []any:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, item := range x {
			n.Content = append(n.Content, toYAML(item))
		}
		return n
	case []map[string]any:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, item := range x {
			n.Content = append(n.Content, toYAML(item))
		}
		return n
	case []string:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, item := range x {
			n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: item})
		}
		return n
	case string:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: x}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(x)}
	case int64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(x, 10)}
	case int:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(x)}
	case float64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: strconv.FormatFloat(x, 'g', -1, 64)}
	case time.Time:
		// Keep dates readable as plain strings for the post editor.
		text := x.Format(time.RFC3339)
		if x.Hour() == 0 && x.Minute() == 0 && x.Second() == 0 && x.Nanosecond() == 0 && x.Location() == time.UTC {
			text = x.Format("2006-01-02")
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: text}
	default:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: fmt.Sprint(x)}
	}
}

var timestampLike = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?)?$`)

func encodeNode(n *yaml.Node) (string, error) {
	switch n.Kind {
	case yaml.ScalarNode:
		switch n.Tag {
		case "!!bool":
			if n.Value == "true" || n.Value == "false" {
				return n.Value, nil
			}
		case "!!int", "!!float":
			return n.Value, nil
		case "!!timestamp":
			if timestampLike.MatchString(n.Value) {
				if t, err := parseDate(n.Value); err == nil {
					return t.Format(time.RFC3339), nil
				}
				return n.Value, nil
			}
		}
		return quote(n.Value), nil
	case yaml.SequenceNode:
		parts := make([]string, 0, len(n.Content))
		for _, c := range n.Content {
			s, err := encodeNode(c)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case yaml.MappingNode:
		parts := make([]string, 0, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, err := encodeNode(n.Content[i])
			if err != nil {
				return "", err
			}
			val, err := encodeNode(n.Content[i+1])
			if err != nil {
				return "", err
			}
			parts = append(parts, key+" = "+val)
		}
		return "{ " + strings.Join(parts, ", ") + " }", nil
	}
	return "", fmt.Errorf("tomlio: unsupported node kind %d", n.Kind)
}

func quote(s string) string {
	return strconv.Quote(s)
}

func parseDate(s string) (time.Time, error) {
	for _, l := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("not a date")
}

func encodeKey(k string) string {
	if k == "" {
		return quote(k)
	}
	for _, r := range k {
		if !((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return quote(k)
		}
	}
	return k
}

var topKeyRe = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+|"[^"]*")\s*=`)

func topLevelKeys(src string) []string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "[") {
			break // tables start; the rest are not root keys
		}
		m := topKeyRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		k := m[1]
		if strings.HasPrefix(k, "\"") {
			k = strings.Trim(k, "\"")
		}
		out = append(out, k)
	}
	return out
}

// span describes the source range of a key's value, plus the surrounding
// piece of text where a missing key can be inserted.
type span struct {
	lineStart, keyLineEnd int // whole assignment lines (for delete/insert)
	valStart, valEnd      int
}

var keyQuotedRe = regexp.MustCompile(`^\s*(?:"([^"]+)"|([A-Za-z0-9_-]+))\s*=`)

// findTopKey finds a top-level assignment in src starting at offset start.
func findTopKey(src string, start int, key string) (span, bool) {
	for pos := start; pos < len(src); {
		lineEnd := strings.IndexByte(src[pos:], '\n')
		if lineEnd < 0 {
			lineEnd = len(src) - pos
		}
		line := src[pos : pos+lineEnd]
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			return span{}, false
		}
		m := keyQuotedRe.FindStringSubmatch(line)
		if m != nil {
			name := m[2]
			if m[1] != "" {
				name = m[1]
			}
			if name == key {
				eq := strings.IndexByte(line, '=')
				valStart := pos + eq + 1
				for valStart < len(src) && (src[valStart] == ' ' || src[valStart] == '\t') {
					valStart++
				}
				valEnd := valueEnd(src, valStart)
				lineStart := pos
				next := pos + lineEnd
				if next < len(src) {
					next++ // include newline
				}
				return span{lineStart: lineStart, keyLineEnd: next, valStart: valStart, valEnd: valEnd}, true
			}
		}
		if lineEnd == len(src)-pos {
			break
		}
		pos += lineEnd + 1
	}
	return span{}, false
}

// valueEnd scans from the first value byte until the value ends: a newline or
// comment when at bracket depth zero, or the matching closing bracket.
func valueEnd(src string, start int) int {
	depth := 0
	inBasic, inLiteral, escaped := false, false, false
	for i := start; i < len(src); i++ {
		c := src[i]
		if inBasic {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inBasic = false
			}
			continue
		}
		if inLiteral {
			if c == '\'' {
				inLiteral = false
			}
			continue
		}
		switch c {
		case '"':
			inBasic = true
		case '\'':
			inLiteral = true
		case '[', '{':
			depth++
		case ']', '}':
			if depth > 0 {
				depth--
			}
			if depth == 0 {
				return trimRightIdx(src, start, i+1)
			}
		case '#':
			if depth == 0 {
				return trimRightIdx(src, start, i)
			}
		case '\n':
			if depth == 0 {
				return trimRightIdx(src, start, i)
			}
		}
	}
	return trimRightIdx(src, start, len(src))
}

func trimRightIdx(src string, start, end int) int {
	for end > start && (src[end-1] == ' ' || src[end-1] == '\t' || src[end-1] == '\n' || src[end-1] == '\r') {
		end--
	}
	return end
}

func setKey(src, table, key, value string) (string, error) {
	if table == "" {
		if sp, ok := findTopKey(src, 0, key); ok {
			return src[:sp.valStart] + value + src[sp.valEnd:], nil
		}
		line := encodeKey(key) + " = " + value + "\n"
		// Insert after the last top-level assignment, before any table.
		insert := len(src)
		for pos := 0; pos < len(src); {
			lineEnd := strings.IndexByte(src[pos:], '\n')
			if lineEnd < 0 {
				lineEnd = len(src) - pos
			}
			line := src[pos : pos+lineEnd]
			if strings.HasPrefix(strings.TrimSpace(line), "[") {
				insert = pos
				break
			}
			pos += lineEnd + 1
			if lineEnd == 0 && pos > len(src) {
				break
			}
			if pos >= len(src) {
				break
			}
		}
		if insert == len(src) && len(src) > 0 && !strings.HasSuffix(src, "\n") {
			src += "\n"
			insert = len(src)
		}
		return src[:insert] + line + src[insert:], nil
	}
	// One level of [table]: find the section and edit inside it.
	secStart, secEnd, ok := tableSection(src, table)
	if !ok {
		sep := ""
		if len(src) > 0 && !strings.HasSuffix(src, "\n") {
			sep = "\n"
		}
		return src + sep + "\n[" + table + "]\n" + encodeKey(key) + " = " + value + "\n", nil
	}
	body := src[secStart:secEnd]
	// Within the table, assignments are written without leading indentation.
	if sp, ok := findTopKey(body, 0, key); ok {
		return src[:secStart] + body[:sp.valStart] + value + body[sp.valEnd:] + src[secEnd:], nil
	}
	insert := secEnd
	if insert > secStart && !strings.HasSuffix(src[:insert], "\n") {
		return src[:insert] + "\n" + encodeKey(key) + " = " + value + "\n" + src[insert:], nil
	}
	return src[:insert] + encodeKey(key) + " = " + value + "\n" + src[insert:], nil
}

func deleteKey(src, table, key string) (string, error) {
	if table == "" {
		sp, ok := findTopKey(src, 0, key)
		if !ok {
			return src, nil
		}
		return src[:sp.lineStart] + src[sp.keyLineEnd:], nil
	}
	secStart, secEnd, ok := tableSection(src, table)
	if !ok {
		return src, nil
	}
	body := src[secStart:secEnd]
	sp, ok := findTopKey(body, 0, key)
	if !ok {
		return src, nil
	}
	return src[:secStart] + body[:sp.lineStart] + body[sp.keyLineEnd:] + src[secEnd:], nil
}

// tableSection returns the [start,end) range of the body of [table], ending
// before the next table header.
func tableSection(src, table string) (int, int, bool) {
	header := "[" + table + "]"
	pos := 0
	start := -1
	for pos <= len(src) {
		lineEnd := strings.IndexByte(src[pos:], '\n')
		if lineEnd < 0 {
			lineEnd = len(src) - pos
		}
		line := strings.TrimSpace(src[pos : pos+lineEnd])
		if start < 0 {
			if line == header {
				start = pos + lineEnd
				if start < len(src) {
					start++
				}
			}
		} else if strings.HasPrefix(line, "[") {
			return start, pos, true
		}
		pos += lineEnd + 1
		if lineEnd == 0 && pos >= len(src) {
			break
		}
	}
	if start >= 0 {
		return start, len(src), true
	}
	return 0, 0, false
}
