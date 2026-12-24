// Package post reads and writes Markdown posts with YAML front matter.
//
// Front matter is edited through yamlio, which rewrites only the values that
// changed. Everything else in the file, including comments, blank lines and
// the original quoting style, is preserved byte for byte.
//
// The split between front matter and body follows hexo-front-matter so that
// InkDesk sees exactly the metadata Hexo sees.
package post

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/tomlio"
	"github.com/alan22333/inkdesk/internal/yamlio"
	"gopkg.in/yaml.v3"
)

// DateLayout is the form Hexo writes and expects for post dates. It must stay
// unquoted with seconds so that js-yaml reads it as a timestamp.
const DateLayout = "2006-01-02 15:04:05"

var knownKeys = []string{"title", "description", "date", "tags", "categories", "toc", "published"}

var isKnown = func(key string) bool { return slices.Contains(knownKeys, key) }

// Options selects the front matter dialect of an engine. The zero value is
// the Hexo/Jekyll convention: `published: false` hides a post. Engines such
// as Hugo and Docusaurus use `draft: true` instead; HiddenKey / HiddenValue
// describe which key and value mean "hidden".
type Options struct {
	HiddenKey   string
	HiddenValue bool
}

func (o Options) normalized() Options {
	if o.HiddenKey == "" {
		o.HiddenKey = "published"
		o.HiddenValue = false
	}
	return o
}

// fmDoc is the document interface behind the front matter block. YAML and
// TOML front matter share it so the rest of the post logic stays format
// agnostic.
type fmDoc interface {
	Keys() []string
	Node(key string) *yaml.Node
	Raw(key string) string
	Set(path []string, v any) error
	SetRaw(path []string, raw string) error
	SetNode(path []string, val *yaml.Node) error
	Delete(path []string) error
	Text() string
}

type yamlFront struct{ d *yamlio.Doc }

func (y yamlFront) Keys() []string                 { return y.d.Keys() }
func (y yamlFront) Node(key string) *yaml.Node     { return y.d.Node(key) }
func (y yamlFront) Raw(key string) string          { return y.d.Raw(key) }
func (y yamlFront) Set(path []string, v any) error { return y.d.Set(path, v) }
func (y yamlFront) SetRaw(path []string, raw string) error {
	return y.d.SetRaw(path, raw)
}
func (y yamlFront) SetNode(path []string, val *yaml.Node) error {
	return y.d.SetNode(path, val)
}
func (y yamlFront) Delete(path []string) error { return y.d.Delete(path) }
func (y yamlFront) Text() string               { return y.d.Text() }

type tomlFront struct{ d *tomlio.Doc }

func (t tomlFront) Keys() []string                 { return t.d.Keys() }
func (t tomlFront) Node(key string) *yaml.Node     { return t.d.Node(key) }
func (t tomlFront) Raw(key string) string          { return t.d.Raw(key) }
func (t tomlFront) Set(path []string, v any) error { return t.d.Set(path, v) }
func (t tomlFront) SetRaw(path []string, raw string) error {
	return t.d.SetRaw(path, raw)
}
func (t tomlFront) SetNode(path []string, val *yaml.Node) error {
	return t.d.SetNode(path, val)
}
func (t tomlFront) Delete(path []string) error { return t.d.Delete(path) }
func (t tomlFront) Text() string               { return t.d.Text() }

// Extra is a front matter field that is not edited through a dedicated
// control. Raw holds the value's source text.
type Extra struct {
	Key string `json:"key"`
	Raw string `json:"raw"`
}

// Warning reports something the reader should know about the file. Code is
// stable and meant for the UI; Message is a fallback description.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Post is a Markdown post: structured known fields, other fields, and body.
type Post struct {
	Title       string
	Description string
	Date        string // source text of the date, see NormalizeDate
	Tags        []string
	Categories  []string
	TOC         *bool
	Published   *bool

	Body     string
	Extra    []Extra
	Warnings []Warning

	pre, post string // text before and after the front matter data
	doc       fmDoc  // nil when the file has no editable front matter
	hiddenKey string // "published" or "draft"
	hiddenVal bool   // the file value that means the post is hidden
	parsed    known  // values as read from the file
	// styles remembers how the file wrote the fields it parsed, so that
	// restoring an original value restores the original text.
	styles parsedStyles
	last   known // values as of the last read or write
	// lastExtra is the Extra list as of the last read or write.
	lastExtra []Extra
	// endsNL records whether the file had a blank line between the last
	// front matter field and the closing fence.
	endsNL bool
}

// known is the snapshot of structured fields used to detect changes.
type known struct {
	title       string
	description string
	date        string
	tags        []string
	categories  []string
	toc         *bool
	published   *bool
}

// scalarStyle remembers how a scalar was written so that restoring its
// original value restores the original text.
type scalarStyle struct {
	style yaml.Style
	tag   string
	valid bool
}

func styleOf(n *yaml.Node) scalarStyle {
	return scalarStyle{style: n.Style, tag: n.Tag, valid: true}
}

func (s scalarStyle) node(value string) *yaml.Node {
	tag := s.tag
	if tag == "" {
		tag = "!!str"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Style: s.style, Value: value}
}

// parsedStyles keeps the styles of parsed fields.
type parsedStyles struct {
	title, description, date scalarStyle
	tags, categories         []scalarStyle
}

// Parse splits raw file bytes into front matter and body using the default
// (Hexo) front matter dialect.
func Parse(raw []byte) (*Post, error) {
	return ParseWith(raw, Options{})
}

// ParseWith splits raw file bytes into front matter and body. YAML (---) and
// TOML (+++) front matter are both supported.
func ParseWith(raw []byte, opts Options) (*Post, error) {
	opts = opts.normalized()
	p := &Post{hiddenKey: opts.HiddenKey, hiddenVal: opts.HiddenValue}
	pre, data, post, body, warn := splitFrontMatter(string(raw))
	p.Body = body
	if warn != nil {
		p.Warnings = append(p.Warnings, *warn)
	}
	if data == "" {
		return p, nil // no front matter block: the whole file is body
	}
	// hexo-front-matter's data excludes the newline before the closing
	// fence. yamlio always works with newline-terminated text, so add that
	// newline for it and take it off again on write.
	endsNL := strings.HasSuffix(data, "\n")
	if !endsNL {
		data += "\n"
	}
	var doc fmDoc
	if strings.HasPrefix(pre, "+++") {
		td, err := tomlio.Load(data)
		if err != nil {
			return nil, fmt.Errorf("front matter: %w", err)
		}
		doc = tomlFront{d: td}
	} else {
		yd, err := yamlio.Load(data)
		if err != nil {
			return nil, fmt.Errorf("front matter: %w", err)
		}
		if root := yd.Node(); root == nil || root.Kind != yaml.MappingNode {
			// Hexo treats front matter that is not a mapping as ordinary text.
			p.Body = string(raw)
			p.Warnings = append(p.Warnings, Warning{
				Code:    "frontmatter.not_mapping",
				Message: "front matter is not a key: value mapping",
			})
			return p, nil
		}
		doc = yamlFront{d: yd}
	}
	p.pre, p.post, p.doc, p.endsNL = pre, post, doc, endsNL
	if err := p.read(doc); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Post) read(doc fmDoc) error {
	var styles parsedStyles
	for _, key := range doc.Keys() {
		n := doc.Node(key)
		switch key {
		case "title", "description":
			if isNullNode(n) {
				continue
			}
			if n.Kind != yaml.ScalarNode {
				p.keepRaw(doc, key, "is not a single value and is kept as raw text")
				continue
			}
			var s string
			if err := n.Decode(&s); err != nil {
				return fmt.Errorf("front matter field %q: %w", key, err)
			}
			if key == "title" {
				p.Title, styles.title = s, styleOf(n)
			} else {
				p.Description, styles.description = s, styleOf(n)
			}
		case "date":
			if isNullNode(n) {
				continue
			}
			if n.Kind != yaml.ScalarNode {
				p.keepRaw(doc, key, "is not a single value and is kept as raw text")
				continue
			}
			var s string
			if err := n.Decode(&s); err != nil {
				return fmt.Errorf("front matter field %q: %w", key, err)
			}
			p.Date, styles.date = s, styleOf(n)
		case "tags", "categories":
			if isNullNode(n) {
				continue
			}
			items, itemStyles, ok := stringList(n)
			if !ok {
				p.keepRaw(doc, key, "is not a plain list and is kept as raw text")
				continue
			}
			if key == "tags" {
				p.Tags, styles.tags = items, itemStyles
			} else {
				p.Categories, styles.categories = items, itemStyles
			}
		case "toc":
			if isNullNode(n) {
				continue
			}
			var b bool
			if n.Kind != yaml.ScalarNode || n.Decode(&b) != nil {
				p.keepRaw(doc, key, "is not a boolean and is kept as raw text")
				continue
			}
			p.TOC = &b
		case p.hiddenKey:
			if isNullNode(n) {
				continue
			}
			var b bool
			if n.Kind != yaml.ScalarNode || n.Decode(&b) != nil {
				p.keepRaw(doc, key, "is not a boolean and is kept as raw text")
				continue
			}
			visible := b != p.hiddenVal
			p.Published = &visible
		default:
			p.Extra = append(p.Extra, Extra{Key: key, Raw: doc.Raw(key)})
			if key == "category" || key == "tag" {
				p.Warnings = append(p.Warnings, Warning{
					Code:    "field.alias." + key,
					Message: key + " is an alias for " + key + "s in Hexo; edit the plural form instead",
				})
			}
		}
	}
	p.parsed = known{
		title: p.Title, description: p.Description, date: p.Date,
		tags: p.Tags, categories: p.Categories, toc: p.TOC, published: p.Published,
	}
	p.last = p.parsed
	p.lastExtra = slices.Clone(p.Extra)
	p.styles = styles
	return nil
}

// keepRaw stores a known field that could not be read as its usual type in
// Extra, so that it is written back untouched.
func (p *Post) keepRaw(doc fmDoc, key, why string) {
	p.Extra = append(p.Extra, Extra{Key: key, Raw: doc.Raw(key)})
	p.Warnings = append(p.Warnings, Warning{
		Code:    "field.raw." + key,
		Message: key + " " + why,
	})
}

// ErrNoFrontMatter is returned by Bytes when metadata was edited on a file
// whose front matter Hexo would not recognise (none, unterminated, CRLF, or
// not a mapping). Such a file is written back unchanged until
// EnableFrontMatter is called.
var ErrNoFrontMatter = errors.New("post: the file has no front matter Hexo can read; call EnableFrontMatter first")

// EnableFrontMatter starts a new front matter block above the content of a
// file that has none Hexo can read. It is a no-op when the file already has
// front matter.
func (p *Post) EnableFrontMatter() error {
	if p.doc != nil {
		return nil
	}
	yd, err := yamlio.Load("")
	if err != nil {
		return err
	}
	p.doc, p.pre, p.post, p.endsNL = yamlFront{d: yd}, "---\n", "---\n", true
	p.parsed, p.last, p.styles, p.lastExtra = known{}, known{}, parsedStyles{}, nil
	return nil
}

// Bytes serialises the post back to file bytes.
func (p *Post) Bytes() ([]byte, error) {
	if p.doc == nil {
		if !p.hasFields() {
			return []byte(p.Body), nil
		}
		return nil, ErrNoFrontMatter
	}
	if err := p.apply(); err != nil {
		return nil, err
	}
	fm := p.doc.Text()
	if strings.TrimSpace(fm) == "" {
		return []byte(p.Body), nil // nothing left: drop the fences
	}
	if !p.endsNL {
		fm = strings.TrimSuffix(fm, "\n")
	}
	return []byte(p.pre + fm + p.post + p.Body), nil
}

func (p *Post) hasFields() bool {
	return p.Title != "" || p.Description != "" || p.Date != "" ||
		p.Tags != nil || p.Categories != nil || p.TOC != nil || p.Published != nil ||
		len(p.Extra) > 0
}

// apply writes the structured fields into the front matter, touching only
// the ones whose value changed since the last read or write.
func (p *Post) apply() error {
	doc := p.doc
	if err := p.writeString(doc, "title", p.Title, p.last.title, p.parsed.title, p.styles.title); err != nil {
		return err
	}
	if err := p.writeString(doc, "description", p.Description, p.last.description, p.parsed.description, p.styles.description); err != nil {
		return err
	}
	if err := p.writeDate(doc); err != nil {
		return err
	}
	if err := p.writeList(doc, "tags", p.Tags, p.last.tags, p.parsed.tags, p.styles.tags, yaml.FlowStyle); err != nil {
		return err
	}
	if err := p.writeList(doc, "categories", p.Categories, p.last.categories, p.parsed.categories, p.styles.categories, 0); err != nil {
		return err
	}
	if err := p.writeBool(doc, "toc", p.TOC, p.last.toc); err != nil {
		return err
	}
	if err := p.writeHiddenBool(doc); err != nil {
		return err
	}
	if err := p.writeExtra(doc); err != nil {
		return err
	}

	p.last = known{
		title: p.Title, description: p.Description, date: p.Date,
		tags: p.Tags, categories: p.Categories, toc: p.TOC, published: p.Published,
	}
	p.lastExtra = slices.Clone(p.Extra)
	return nil
}

func (p *Post) writeString(doc fmDoc, key, cur, last, parsed string, st scalarStyle) error {
	if cur == last {
		return nil
	}
	if cur == "" {
		return deleteKey(doc, key)
	}
	if cur == parsed && st.valid {
		return doc.SetNode([]string{key}, st.node(cur))
	}
	return doc.Set([]string{key}, cur)
}

func (p *Post) writeDate(doc fmDoc) error {
	if p.Date == p.last.date {
		return nil
	}
	if p.Date == "" {
		return deleteKey(doc, "date")
	}
	text := NormalizeDate(p.Date)
	if !isTimestampText(text) {
		return doc.Set([]string{"date"}, text)
	}
	st := scalarStyle{tag: "!!timestamp"}
	if text == p.parsed.date && p.styles.date.valid {
		st = p.styles.date
	}
	return doc.SetNode([]string{"date"}, st.node(text))
}

func (p *Post) writeList(doc fmDoc, key string, cur, last, parsed []string, styles []scalarStyle, style yaml.Style) error {
	if slices.Equal(cur, last) {
		return nil
	}
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: style}
	used := make([]bool, len(parsed))
	for _, v := range cur {
		item := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
		for j, pv := range parsed {
			if !used[j] && pv == v && j < len(styles) {
				used[j] = true
				item = styles[j].node(v)
				break
			}
		}
		seq.Content = append(seq.Content, item)
	}
	return doc.SetNode([]string{key}, seq)
}

func (p *Post) writeBool(doc fmDoc, key string, cur, last *bool) error {
	if equalBool(cur, last) {
		return nil
	}
	if cur == nil {
		return deleteKey(doc, key)
	}
	return doc.Set([]string{key}, *cur)
}

func (p *Post) writeHiddenBool(doc fmDoc) error {
	if equalBool(p.Published, p.last.published) {
		return nil
	}
	if p.Published == nil {
		return deleteKey(doc, p.hiddenKey)
	}
	raw := *p.Published != p.hiddenVal
	return doc.Set([]string{p.hiddenKey}, raw)
}

func (p *Post) writeExtra(doc fmDoc) error {
	last := make(map[string]string, len(p.lastExtra))
	for _, e := range p.lastExtra {
		last[e.Key] = e.Raw
	}
	cur := make(map[string]bool, len(p.Extra))
	for _, e := range p.Extra {
		cur[e.Key] = true
		if isKnown(e.Key) && p.structuredSet(e.Key) {
			continue // the dedicated field replaced the raw value
		}
		if raw, ok := last[e.Key]; ok && raw == e.Raw {
			continue
		}
		if err := doc.SetRaw([]string{e.Key}, e.Raw); err != nil {
			return fmt.Errorf("field %q: %w", e.Key, err)
		}
	}
	for _, e := range p.lastExtra {
		if !cur[e.Key] {
			if err := deleteKey(doc, e.Key); err != nil {
				return err
			}
		}
	}
	return nil
}

// structuredSet reports whether the dedicated field for key holds a value.
func (p *Post) structuredSet(key string) bool {
	switch key {
	case "title":
		return p.Title != ""
	case "description":
		return p.Description != ""
	case "date":
		return p.Date != ""
	case "tags":
		return p.Tags != nil
	case "categories":
		return p.Categories != nil
	case "toc":
		return p.TOC != nil
	case "published", "draft":
		return key == p.hiddenKey && p.Published != nil
	}
	return false
}

// SetExtra adds or replaces a field that has no dedicated control. The
// value must be a single YAML value that can be written on one line or as a
// block collection.
func (p *Post) SetExtra(key, raw string) error {
	if key == "" {
		return errors.New("field name is empty")
	}
	if isKnown(key) && p.ExtraValue(key) == "" && !slices.ContainsFunc(p.Extra, func(e Extra) bool { return e.Key == key }) {
		return fmt.Errorf("%q has a dedicated field", key)
	}
	if err := validateRaw(raw); err != nil {
		return err
	}
	for i := range p.Extra {
		if p.Extra[i].Key == key {
			p.Extra[i].Raw = raw
			return nil
		}
	}
	p.Extra = append(p.Extra, Extra{Key: key, Raw: raw})
	return nil
}

func validateRaw(raw string) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return errors.New("value must be a single YAML value")
	}
	n := doc.Content[0]
	if n.Kind == yaml.ScalarNode && strings.Contains(raw, "\n") {
		// A multi-line scalar is re-encoded on one line, which would change
		// its meaning; only block scalars with a final newline survive.
		block := n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0
		if !block || !strings.HasSuffix(n.Value, "\n") {
			return errors.New("multi-line values must be written as a block scalar ending with a newline")
		}
	}
	return nil
}

// RemoveExtra deletes a field that has no dedicated control.
func (p *Post) RemoveExtra(key string) {
	for i := range p.Extra {
		if p.Extra[i].Key == key {
			p.Extra = append(p.Extra[:i], p.Extra[i+1:]...)
			return
		}
	}
}

// ExtraValue returns the source text of a field that has no dedicated
// control, or "" when the field is absent.
func (p *Post) ExtraValue(key string) string {
	for _, e := range p.Extra {
		if e.Key == key {
			return e.Raw
		}
	}
	return ""
}

// ExtraKeys lists those fields in document order.
func (p *Post) ExtraKeys() []string {
	keys := make([]string, len(p.Extra))
	for i, e := range p.Extra {
		keys[i] = e.Key
	}
	return keys
}

// NormalizeDate turns the date forms Hexo accepts without a timezone into
// DateLayout. Values that carry a timezone or are not dates are kept as is.
func NormalizeDate(s string) string {
	s = strings.TrimSpace(s)
	layouts := []string{
		DateLayout, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999",
		time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04Z07:00", "2006-01-02",
		"2006-01-02T15:04", "2006-01-02 15:04",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format(DateLayout)
		}
	}
	return s
}

var timestampText = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?)?$`)

// isTimestampText reports whether js-yaml would read text as a Date.
func isTimestampText(s string) bool { return timestampText.MatchString(s) }

func deleteKey(doc fmDoc, key string) error {
	if doc.Node(key) == nil {
		return nil
	}
	return doc.Delete([]string{key})
}

func equalBool(a, b *bool) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func isNullNode(n *yaml.Node) bool {
	return n == nil || (n.Kind == yaml.ScalarNode && n.Tag == "!!null")
}

func stringList(n *yaml.Node) ([]string, []scalarStyle, bool) {
	switch n.Kind {
	case yaml.ScalarNode:
		return []string{n.Value}, []scalarStyle{styleOf(n)}, true
	case yaml.SequenceNode:
		items := make([]string, 0, len(n.Content))
		styles := make([]scalarStyle, 0, len(n.Content))
		for _, c := range n.Content {
			if c.Kind != yaml.ScalarNode || c.Tag == "!!null" {
				return nil, nil, false
			}
			items = append(items, c.Value)
			styles = append(styles, styleOf(c))
		}
		return items, styles, true
	}
	return nil, nil, false
}

// splitFrontMatter separates the text before the front matter data, the data
// itself, the text after it, and the body, following hexo-front-matter:
//
//   - "---" (three or more dashes) on the first line opens a block, which is
//     closed by the next line that starts with the same fence;
//   - ";;;" opens a JSON block, which is not supported;
//   - without an opening fence, text up to the first line that starts with a
//     fence is treated as front matter.
//
// When there is no front matter block, data is empty and body is the whole
// text.
func splitFrontMatter(text string) (pre, data, post, body string, warn *Warning) {
	open, ok := fenceRun(text)
	if !ok {
		return splitWithoutOpeningFence(text)
	}
	rest := text[len(open):]
	if open[0] == ';' {
		return "", "", "", text, &Warning{
			Code:    "frontmatter.json",
			Message: ";;; JSON front matter is not supported yet",
		}
	}
	if strings.HasPrefix(rest, "\r\n") {
		return "", "", "", text, &Warning{
			Code:    "frontmatter.crlf",
			Message: "CRLF line endings: Hexo does not read front matter from this file",
		}
	}
	if !strings.HasPrefix(rest, "\n") || len(rest) < 2 {
		return "", "", "", text, nil
	}
	// The data needs at least one character before the closing fence.
	idx := strings.Index(rest[2:], "\n"+open)
	if idx < 0 {
		return "", "", "", text, &Warning{
			Code:    "frontmatter.unterminated",
			Message: "front matter starts with " + open + " but has no closing " + open,
		}
	}
	dataEnd := 2 + idx
	after := rest[dataEnd+1+len(open):]
	post = "\n" + open
	if strings.HasPrefix(after, "\n") {
		post += "\n"
		after = after[1:]
	}
	return open + "\n", rest[1:dataEnd], post, after, nil
}

func splitWithoutOpeningFence(text string) (pre, data, post, body string, warn *Warning) {
	for i := 2; i < len(text); i++ {
		if text[i-1] != '\n' {
			continue
		}
		run, ok := fenceRun(text[i:])
		if !ok {
			continue
		}
		if run[0] == ';' {
			return "", "", "", text, &Warning{
				Code:    "frontmatter.json",
				Message: ";;; JSON front matter is not supported yet",
			}
		}
		after := text[i+len(run):]
		post = "\n" + run
		if strings.HasPrefix(after, "\n") {
			post += "\n"
			after = after[1:]
		}
		return "", text[:i-1], post, after, nil
	}
	return "", "", "", text, nil
}

// fenceRun returns the run of three or more identical dashes or semicolons
// at the start of s.
func fenceRun(s string) (string, bool) {
	if s == "" || (s[0] != '-' && s[0] != ';' && s[0] != '+') {
		return "", false
	}
	i := 1
	for i < len(s) && s[i] == s[0] {
		i++
	}
	if i < 3 {
		return "", false
	}
	return s[:i], true
}
