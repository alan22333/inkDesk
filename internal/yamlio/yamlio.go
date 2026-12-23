// Package yamlio edits YAML documents in place.
//
// A document is parsed into a yaml.Node tree only to locate values. Edits are
// then applied as surgical text replacements on the original source, so
// comments, blank lines, indentation and key order survive a round trip byte
// for byte outside the value that changed.
package yamlio

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Doc is a YAML document that remembers its original text.
type Doc struct {
	src    []byte
	doc    yaml.Node
	indent int
}

// Load parses YAML text. An empty document is valid.
func Load(text string) (*Doc, error) {
	d := &Doc{src: []byte(text), indent: 2}
	if strings.TrimSpace(text) == "" {
		return d, nil
	}
	if err := yaml.Unmarshal(d.src, &d.doc); err != nil {
		return nil, err
	}
	if d.doc.Kind != yaml.DocumentNode || len(d.doc.Content) != 1 {
		return nil, errors.New("yamlio: expected a single YAML document")
	}
	d.indent = detectIndent(d.doc.Content[0], 2)
	return d, nil
}

// Text returns the current document text.
func (d *Doc) Text() string { return string(d.src) }

// Indent returns the block indentation width used for new nested lines.
func (d *Doc) Indent() int { return d.indent }

// SetIndent overrides the indentation width used for new nested lines.
func (d *Doc) SetIndent(n int) {
	if n > 0 {
		d.indent = n
	}
}

// Node returns the node at path, or nil when the path does not exist.
func (d *Doc) Node(path ...string) *yaml.Node {
	n := d.root()
	for _, k := range path {
		if n == nil || n.Kind != yaml.MappingNode {
			return nil
		}
		_, v := pair(n, k)
		if v == nil {
			return nil
		}
		n = v
	}
	return n
}

// Keys returns the keys of a mapping in document order. An empty path means
// the document root.
func (d *Doc) Keys(path ...string) []string {
	n := d.Node(path...)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	keys := make([]string, 0, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		keys = append(keys, n.Content[i].Value)
	}
	return keys
}

// Decode unmarshals the value at path into out. It reports false when the
// path does not exist.
func (d *Doc) Decode(out any, path ...string) (bool, error) {
	n := d.Node(path...)
	if n == nil {
		return false, nil
	}
	return true, n.Decode(out)
}

// Raw returns the source text of the value at path, or "" when the path does
// not exist.
func (d *Doc) Raw(path ...string) string {
	start, end, ok := d.valueSpan(path)
	if !ok {
		return ""
	}
	return string(d.src[start:end])
}

// Set replaces the value at path with v, creating the key when it is absent.
func (d *Doc) Set(path []string, v any) error {
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return err
	}
	return d.SetNode(path, &n)
}

// SetRaw replaces the value at path with a YAML snippet, creating the key
// when it is absent.
func (d *Doc) SetRaw(path []string, raw string) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return errors.New("yamlio: raw value must be a single YAML value")
	}
	return d.SetNode(path, doc.Content[0])
}

// SetNode replaces the value at path with a prepared node, creating the key
// when it is absent. Comments in the document are preserved; comments on the
// node itself are ignored.
func (d *Doc) SetNode(path []string, val *yaml.Node) error {
	if len(path) == 0 {
		return errors.New("yamlio: empty path")
	}
	if val == nil || val.Kind == 0 || val.Kind == yaml.DocumentNode || val.Kind == yaml.AliasNode {
		return errors.New("yamlio: invalid value node")
	}
	val.HeadComment, val.LineComment, val.FootComment = "", "", ""
	return d.commit(func(w *Doc) error { return w.set(path, val) })
}

// Delete removes the key at path together with its value.
func (d *Doc) Delete(path []string) error {
	if len(path) == 0 {
		return errors.New("yamlio: empty path")
	}
	return d.commit(func(w *Doc) error { return w.del(path) })
}

// commit applies an edit to a working copy and keeps it only when the result
// is valid YAML; otherwise the document is left exactly as it was.
func (d *Doc) commit(edit func(*Doc) error) error {
	w := &Doc{src: append([]byte(nil), d.src...), doc: d.doc, indent: d.indent}
	if err := edit(w); err != nil {
		return err
	}
	if err := w.reparse(); err != nil {
		return err
	}
	d.src, d.doc = w.src, w.doc
	return nil
}

func (d *Doc) root() *yaml.Node {
	if d.doc.Kind == yaml.DocumentNode && len(d.doc.Content) == 1 {
		return d.doc.Content[0]
	}
	return nil
}

// target describes where the last element of a path lives.
type target struct {
	parent   *yaml.Node // nil when the mapping is empty (null or no document)
	idx      int        // index of the key in parent, -1 when absent
	anchor   int        // insertion offset when parent is nil
	indent   int        // indentation of parent's keys
	inFlow   bool       // parent is a flow mapping
	explicit bool       // the key is written in explicit "? key" form
	prefix   []string   // keys to create as null before the final key
}

// valueCtx returns the context for spanning the value that follows the key
// at index i of mapping m.
func (d *Doc) valueCtx(m *yaml.Node, i int) target {
	return target{
		parent: m,
		idx:    i,
		indent: d.childIndent(m),
		inFlow: m.Style&yaml.FlowStyle != 0,
	}
}

// locate walks to the mapping that holds the last element of path.
func (d *Doc) locate(path []string) (target, error) {
	t := target{idx: -1}
	cur := d.root()
	if cur == nil || (isNull(cur) && cur.Value == "") {
		t.anchor = startMarkerEnd(d.src)
		t.prefix = path[:len(path)-1]
		return t, nil
	}
	if cur.Kind != yaml.MappingNode {
		return t, errors.New("yamlio: document root is not a mapping")
	}

	for i, k := range path {
		if cur.Kind != yaml.MappingNode {
			return t, fmt.Errorf("yamlio: %q is not a mapping", strings.Join(path[:i], "."))
		}
		idx, v := pair(cur, k)
		if i == len(path)-1 {
			t.parent, t.idx = cur, idx
			t.indent = d.childIndent(cur)
			t.inFlow = cur.Style&yaml.FlowStyle != 0
			if idx >= 0 {
				t.explicit = d.keyIsExplicit(cur.Content[idx])
			}
			return t, nil
		}
		if idx < 0 {
			return t, fmt.Errorf("yamlio: key %q not found", strings.Join(path[:i+1], "."))
		}
		if isNull(v) {
			// A null value stands in for an empty mapping: make it one and
			// insert the remaining keys under it.
			if cur.Style&yaml.FlowStyle != 0 {
				return t, errors.New("yamlio: cannot create a mapping inside a flow mapping")
			}
			key := cur.Content[idx]
			ctx := d.valueCtx(cur, idx)
			ks, ke, err := d.spanKey(key, ctx)
			if err != nil {
				return t, err
			}
			vs, ve, err := d.spanValue(v, ctx)
			if err != nil {
				return t, err
			}
			var anchor, indent int
			if d.lineNo(vs) != d.lineNo(ks) {
				// "foo:\n  null": remove the line, keeping its comment and
				// whatever trivia precedes it.
				end := lineEnd(d.src, ve)
				kept := ""
				if c := trailingComment(d.src, ve, end); c != "" {
					kept = pad(lineIndent(d.src, vs)) + c + "\n"
				}
				indent = lineIndent(d.src, vs)
				from := lineStart(d.src, vs)
				if end < len(d.src) {
					end++
				}
				d.replace(from, end, []byte(kept))
				anchor = from + len(kept)
			} else {
				colon := colonAfter(d.src, ke)
				if colon >= len(d.src) || d.src[colon] != ':' {
					return t, fmt.Errorf("yamlio: cannot locate the colon after key %q", key.Value)
				}
				end := lineEnd(d.src, colon)
				d.replace(colon+1, end, []byte(trailingComment(d.src, colon+1, end)))
				indent = lineIndent(d.src, ks) + d.indent
				anchor = lineEnd(d.src, ks)
				if anchor < len(d.src) {
					anchor++
				}
			}
			if err := d.reparse(); err != nil {
				return t, err
			}
			remaining := path[i+1:]
			t.parent = nil
			t.indent = indent
			t.anchor = anchor
			t.prefix = remaining[:len(remaining)-1]
			return t, nil
		}
		cur = v
	}
	return t, errors.New("yamlio: empty path")
}

func (d *Doc) keyIsExplicit(key *yaml.Node) bool {
	off, err := d.offset(key.Line, key.Column)
	if err != nil {
		return false
	}
	i := lineStart(d.src, off)
	for i < len(d.src) && (d.src[i] == ' ' || d.src[i] == '\t') {
		i++
	}
	return i < len(d.src) && d.src[i] == '?'
}

func (d *Doc) set(path []string, val *yaml.Node) error {
	t, err := d.locate(path)
	if err != nil {
		return err
	}
	if t.idx < 0 {
		return d.insertPair(t, path[len(path)-1], val)
	}
	parent := t.parent
	key, old := parent.Content[t.idx], parent.Content[t.idx+1]
	if t.explicit {
		return fmt.Errorf("yamlio: key %q uses explicit syntax and cannot be edited", key.Value)
	}
	if old.Kind == yaml.AliasNode {
		return fmt.Errorf("yamlio: %q is an alias and cannot be edited", strings.Join(path, "."))
	}

	ks, ke, err := d.spanKey(key, t)
	if err != nil {
		return err
	}
	vs, ve, err := d.spanValue(old, t)
	if err != nil {
		return err
	}
	colon := colonAfter(d.src, ke)
	if colon >= len(d.src) || d.src[colon] != ':' {
		return fmt.Errorf("yamlio: cannot locate the colon after key %q", key.Value)
	}
	keyLineEnd := lineEnd(d.src, colon)
	oldInline := isInline(old)
	sameLine := d.lineNo(vs) == d.lineNo(ks)
	tail := d.tailComment(old, t, ve)
	comment := d.lineComment(colon, vs, ve, tail)
	trivia := d.leadingTrivia(keyLineEnd, vs)

	if isNull(old) {
		if isNull(val) {
			return nil
		}
		end := lineEnd(d.src, ve)
		text, err := d.renderForKey(t.indent, val, comment)
		if err != nil {
			return err
		}
		// The newline at end stays in the document, so the text must not
		// end with one of its own.
		d.replace(colon+1, end, []byte(strings.TrimSuffix(text, "\n")))
		return nil
	}

	// A collection replacing a collection keeps its flow or block style.
	inline := isInline(val)
	if (val.Kind == yaml.SequenceNode || val.Kind == yaml.MappingNode) &&
		val.Kind == old.Kind && len(val.Content) > 0 && len(old.Content) > 0 {
		inline = old.Style&yaml.FlowStyle != 0
	}
	if t.inFlow {
		inline = true
	}

	if isBlockScalar(val) && strings.HasSuffix(val.Value, "\n") {
		if t.inFlow {
			return errors.New("yamlio: a block scalar cannot be written inside a flow mapping")
		}
		text, err := d.blockText(val, t.indent, t.indent)
		if err != nil {
			return err
		}
		header, body, _ := strings.Cut(text, "\n")
		out := " " + header + comment + "\n" + trivia + strings.TrimSuffix(body, "\n")
		d.replace(colon+1, lineEnd(d.src, ve), []byte(out))
		return nil
	}

	if inline {
		text, err := d.inlineText(val)
		if err != nil {
			return err
		}
		if !oldInline || !sameLine {
			// The old value did not fit on the key line: bring the new one
			// up to it.
			out := " " + text + comment
			if trivia != "" {
				out += "\n" + strings.TrimSuffix(trivia, "\n")
			}
			d.replace(colon+1, lineEnd(d.src, ve), []byte(out))
			return nil
		}
		d.replace(vs, ve, []byte(text))
		return nil
	}

	// The new value is a block collection.
	dash := t.indent + d.indent
	if old.Kind == yaml.SequenceNode && !oldInline && len(old.Content) > 0 {
		if off, err := d.offset(old.Content[0].Line, old.Content[0].Column); err == nil {
			dash = lineIndent(d.src, off)
		}
	}
	text, err := d.blockText(val, t.indent+d.indent, dash)
	if err != nil {
		return err
	}
	text = strings.TrimSuffix(text, "\n")
	if oldInline || sameLine {
		// The old value sat on the key line; its comment moves up with it.
		d.replace(colon+1, lineEnd(d.src, ve), []byte(comment+"\n"+trivia+text))
		return nil
	}
	if tail != "" {
		// Keep a comment that followed the last item.
		text = appendToLastLine(text, tail)
	}
	d.replace(vs, ve, []byte(text))
	return nil
}

func (d *Doc) del(path []string) error {
	t, err := d.locate(path)
	if err != nil {
		return err
	}
	if t.idx < 0 {
		return fmt.Errorf("yamlio: key %q not found", strings.Join(path, "."))
	}
	parent := t.parent
	key, val := parent.Content[t.idx], parent.Content[t.idx+1]
	if t.explicit {
		return fmt.Errorf("yamlio: key %q uses explicit syntax and cannot be deleted", key.Value)
	}
	if val.Kind == yaml.AliasNode {
		return fmt.Errorf("yamlio: %q is an alias and cannot be deleted", strings.Join(path, "."))
	}
	ks, _, err := d.spanKey(key, t)
	if err != nil {
		return err
	}
	_, ve, err := d.spanValue(val, t)
	if err != nil {
		return err
	}

	if t.inFlow {
		// Drop the pair and one adjacent ", " separator.
		if t.idx > 0 {
			_, prevEnd, err := d.spanValue(parent.Content[t.idx-1], t)
			if err != nil {
				return err
			}
			d.replace(prevEnd, ve, nil)
		} else if t.idx+2 < len(parent.Content) {
			nextStart, _, err := d.spanKey(parent.Content[t.idx+2], t)
			if err != nil {
				return err
			}
			d.replace(ks, nextStart, nil)
		} else {
			d.replace(ks, ve, nil)
		}
		return nil
	}

	start := lineStart(d.src, ks)
	end := lineEnd(d.src, ve)
	if end < len(d.src) {
		end++ // include the newline
	}
	d.replace(start, end, nil)
	return nil
}

// insertPair adds a new key/value pair: after the last entry of a block
// mapping, before the closing brace of a flow mapping, or at t.anchor when
// the mapping is empty.
func (d *Doc) insertPair(t target, key string, val *yaml.Node) error {
	var keyNode yaml.Node
	if err := keyNode.Encode(key); err != nil {
		return err
	}
	keyNode.HeadComment, keyNode.LineComment, keyNode.FootComment = "", "", ""
	keyText := encodeInline(&keyNode)

	if t.inFlow && t.parent != nil {
		_, pe, err := d.spanValue(t.parent, t)
		if err != nil {
			return err
		}
		closeAt := pe - 1
		if closeAt < 0 || d.src[closeAt] != '}' {
			return errors.New("yamlio: cannot locate closing brace")
		}
		text, err := d.inlineText(val)
		if err != nil {
			return err
		}
		var b strings.Builder
		if len(t.parent.Content) > 0 {
			b.WriteString(", ")
		}
		b.WriteString(keyText)
		b.WriteString(": ")
		b.WriteString(text)
		d.replace(closeAt, closeAt, []byte(b.String()))
		return nil
	}

	depth := len(t.prefix)
	text, err := d.renderForKey(t.indent+depth*d.indent, val, "")
	if err != nil {
		return err
	}
	var b strings.Builder
	for i, k := range t.prefix {
		var kn yaml.Node
		if err := kn.Encode(k); err != nil {
			return err
		}
		b.WriteString(pad(t.indent+i*d.indent) + encodeInline(&kn) + ":\n")
	}
	b.WriteString(pad(t.indent+depth*d.indent) + keyText + ":" + text)
	line := b.String()
	if !strings.HasSuffix(line, "\n") {
		line += "\n"
	}

	at := t.anchor
	if t.parent != nil && len(t.parent.Content) > 0 {
		last := t.parent.Content[len(t.parent.Content)-1]
		_, ve, err := d.spanValue(last, t)
		if err != nil {
			return err
		}
		at = lineEnd(d.src, ve)
		if at < len(d.src) {
			at++
		}
	}
	if at > 0 && at == len(d.src) && d.src[at-1] != '\n' {
		// The document has no final newline: keep it that way.
		line = "\n" + strings.TrimSuffix(line, "\n")
	}
	d.replace(at, at, []byte(line))
	return nil
}

func (d *Doc) reparse() error {
	d.doc = yaml.Node{}
	if strings.TrimSpace(string(d.src)) == "" {
		return nil
	}
	if err := yaml.Unmarshal(d.src, &d.doc); err != nil {
		return fmt.Errorf("yamlio: edit produced invalid YAML: %w", err)
	}
	if d.doc.Kind != yaml.DocumentNode || len(d.doc.Content) != 1 {
		return errors.New("yamlio: edit produced an unexpected document")
	}
	return nil
}

// lineComment returns the comment that follows the value being replaced: the
// key line's own comment when the value starts on a later line, otherwise
// the comment after the value on its line.
func (d *Doc) lineComment(colon, vs, ve int, tail string) string {
	if d.lineNo(vs) != d.lineNo(colon) {
		if c := trailingComment(d.src, colon+1, lineEnd(d.src, colon)); c != "" {
			return c
		}
		return tail
	}
	return trailingComment(d.src, ve, lineEnd(d.src, ve))
}

// tailComment returns the comment that follows the last text of a value on
// its final line, or "" when there is none.
func (d *Doc) tailComment(n *yaml.Node, t target, ve int) string {
	last, err := d.lastTextEnd(n, t)
	if err != nil || last <= 0 || last >= ve {
		return ""
	}
	return trailingComment(d.src, last, ve)
}

func (d *Doc) lastTextEnd(n *yaml.Node, t target) (int, error) {
	if len(n.Content) > 0 {
		return d.lastTextEnd(n.Content[len(n.Content)-1], t)
	}
	_, end, err := d.spanValue(n, t)
	return end, err
}

// leadingTrivia returns the comment or blank lines between a key's line and
// the first line of its value, or "" when there are none.
func (d *Doc) leadingTrivia(keyLineEnd, vs int) string {
	if keyLineEnd >= len(d.src) || d.src[keyLineEnd] != '\n' {
		return ""
	}
	start := keyLineEnd + 1
	if vs <= start || vs > len(d.src) || lineStart(d.src, vs) != vs {
		return ""
	}
	trivia := string(d.src[start:vs])
	for _, l := range strings.Split(strings.TrimSuffix(trivia, "\n"), "\n") {
		if trimmed := strings.TrimSpace(l); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			return ""
		}
	}
	return trivia
}

// spanKey returns the byte range of a key's text, excluding the ":". Keys
// are always single-line.
func (d *Doc) spanKey(key *yaml.Node, t target) (int, int, error) {
	if key == nil || key.Line == 0 {
		return 0, 0, errors.New("yamlio: key has no position")
	}
	start, err := d.offset(key.Line, key.Column)
	if err != nil {
		return 0, 0, err
	}
	return start, d.scalarLineEnd(key, start, t.inFlow), nil
}

// spanValue returns the byte range covering a value's text. A block
// collection starts at the beginning of its first item's line.
func (d *Doc) spanValue(n *yaml.Node, t target) (int, int, error) {
	if n == nil || n.Line == 0 {
		return 0, 0, errors.New("yamlio: node has no position")
	}
	start, err := d.offset(n.Line, n.Column)
	if err != nil {
		return 0, 0, err
	}
	switch n.Kind {
	case yaml.ScalarNode:
		if isBlockScalar(n) || n.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0 {
			return start, d.scalarLineEnd(n, start, t.inFlow), nil
		}
		return start, d.plainEnd(start, t), nil
	case yaml.AliasNode:
		return start, start + len(n.Value), nil
	default:
		if n.Style&yaml.FlowStyle == 0 {
			start = d.blockStart(n, start)
		}
		return start, d.collectionEnd(n, start), nil
	}
}

// valueSpan returns the source range of the value at path.
func (d *Doc) valueSpan(path []string) (int, int, bool) {
	n := d.root()
	if n == nil {
		return 0, 0, false
	}
	for i, k := range path {
		if n.Kind != yaml.MappingNode {
			return 0, 0, false
		}
		t := target{idx: -1, indent: d.childIndent(n), inFlow: n.Style&yaml.FlowStyle != 0}
		_, v := pair(n, k)
		if v == nil || v.Line == 0 {
			return 0, 0, false
		}
		if i == len(path)-1 {
			start, end, err := d.spanValue(v, t)
			if err != nil {
				return 0, 0, false
			}
			return start, end, true
		}
		n = v
	}
	return 0, 0, false
}

// blockStart returns the offset of the first line of a block collection.
func (d *Doc) blockStart(n *yaml.Node, start int) int {
	if len(n.Content) > 0 && n.Content[0].Line > 0 {
		if off, err := d.offset(n.Content[0].Line, n.Content[0].Column); err == nil {
			return lineStart(d.src, off)
		}
	}
	return lineStart(d.src, start)
}

// scalarLineEnd returns the end of a scalar that starts at start.
func (d *Doc) scalarLineEnd(n *yaml.Node, start int, inFlow bool) int {
	src := d.src
	switch {
	case n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0:
		q := byte('"')
		if n.Style&yaml.SingleQuotedStyle != 0 {
			q = '\''
		}
		i := start + 1
		for i < len(src) {
			if q == '"' && src[i] == '\\' {
				i += 2
				continue
			}
			if src[i] == q {
				if q == '\'' && i+1 < len(src) && src[i+1] == '\'' {
					i += 2
					continue
				}
				return i + 1
			}
			i++
		}
		return len(src)
	case isBlockScalar(n):
		return d.blockScalarEnd(start)
	default:
		return d.plainLineEnd(start, inFlow)
	}
}

// plainEnd returns the end of a plain scalar value. In block context the
// scalar may continue on following lines indented deeper than its key.
func (d *Doc) plainEnd(start int, t target) int {
	i := d.plainLineEnd(start, t.inFlow)
	if t.inFlow {
		return i
	}
	src := d.src
	for {
		j := nextContentLine(src, lineEnd(src, i)+1)
		if j >= len(src) || lineIndent(src, j) <= t.indent {
			break
		}
		i = d.plainLineEnd(j, false)
	}
	return i
}

// plainLineEnd returns the end of a plain scalar on one line: before a
// trailing comment, a ": " that starts a new key, or a flow indicator.
func (d *Doc) plainLineEnd(start int, inFlow bool) int {
	src := d.src
	limit := lineEnd(src, start)
	if inFlow {
		limit = flowValueEnd(src, start)
	}
	i := start
	for i < limit {
		c := src[i]
		if c == ':' && (i+1 >= limit || src[i+1] == ' ' || src[i+1] == '\t' ||
			(inFlow && isFlowIndicator(src[i+1]))) {
			break
		}
		if inFlow && isFlowIndicator(c) {
			break
		}
		i++
	}
	for i > start && (src[i-1] == ' ' || src[i-1] == '\t' || src[i-1] == '\r') {
		i--
	}
	if j := commentStart(src, start, i); j >= 0 {
		i = j
		for i > start && (src[i-1] == ' ' || src[i-1] == '\t') {
			i--
		}
	}
	return i
}

// flowValueEnd returns the end of a plain scalar inside a flow collection:
// the next ",", "]" or "}" at the same nesting level.
func flowValueEnd(src []byte, start int) int {
	depth := 0
	for i := start; i < len(src); i++ {
		switch c := src[i]; c {
		case '\'', '"':
			i++
			for i < len(src) && src[i] != c {
				if c == '"' && src[i] == '\\' {
					i++
				}
				i++
			}
		case '[', '{':
			depth++
		case ']', '}':
			if depth == 0 {
				return i
			}
			depth--
		case ',':
			if depth == 0 {
				return i
			}
		case '\n':
			return i
		}
	}
	return len(src)
}

// blockScalarEnd returns the end offset of a block scalar whose header
// ("|", ">", with modifiers) starts at start.
func (d *Doc) blockScalarEnd(start int) int {
	src := d.src
	headerEnd := lineEnd(src, start)
	first := nextContentLine(src, headerEnd+1)
	if first >= len(src) {
		return headerEnd
	}
	base := lineIndent(src, first)
	if base <= 0 {
		return headerEnd
	}
	end := headerEnd
	for i := headerEnd + 1; i < len(src); {
		e := lineEnd(src, i)
		if strings.TrimSpace(string(src[i:e])) == "" {
			// Blank line: part of the block if a deeper line follows.
			j := nextContentLine(src, e+1)
			if j < len(src) && lineIndent(src, j) >= base {
				end = lineEnd(src, j)
				i = j + 1
				continue
			}
			break
		}
		if lineIndent(src, i) < base {
			break
		}
		end = e
		i = e + 1
	}
	return end
}

func (d *Doc) collectionEnd(n *yaml.Node, start int) int {
	src := d.src
	if n.Style&yaml.FlowStyle != 0 {
		open, closing := byte('['), byte(']')
		if n.Kind == yaml.MappingNode {
			open, closing = '{', '}'
		}
		depth := 0
		for i := start; i < len(src); i++ {
			switch src[i] {
			case '\'', '"':
				q := src[i]
				i++
				for i < len(src) && src[i] != q {
					if q == '"' && src[i] == '\\' {
						i++
					}
					i++
				}
			case open:
				depth++
			case closing:
				depth--
				if depth == 0 {
					return i + 1
				}
			}
		}
		return len(src)
	}

	// Block collection: it continues over lines that are blank, comments, or
	// that belong to it by indentation.
	isSeq := n.Kind == yaml.SequenceNode
	base := lineIndent(src, start)
	first := start
	if len(n.Content) > 0 && n.Content[0].Line > 0 {
		if off, err := d.offset(n.Content[0].Line, n.Content[0].Column); err == nil {
			first = off
			base = lineIndent(src, off)
		}
	}
	end := lineEnd(src, first)
	for i := end + 1; i < len(src); {
		e := lineEnd(src, i)
		trimmed := strings.TrimSpace(string(src[i:e]))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			// Blank or comment line: belongs to the collection when a line
			// that continues it follows.
			j := nextContentLine(src, i)
			if j < len(src) && continuesItem(src, j, base, isSeq) {
				end = lineEnd(src, j)
				i = j + 1
				continue
			}
			break
		}
		if !continuesItem(src, i, base, isSeq) {
			break
		}
		end = e
		i = e + 1
	}
	return end
}

// continuesItem reports whether the line at off is part of a block
// collection whose first item sits at indentation base.
func continuesItem(src []byte, off, base int, isSeq bool) bool {
	ind := lineIndent(src, off)
	if ind > base {
		return true
	}
	if ind < base {
		return false
	}
	if !isSeq {
		return true // a sibling key of a block mapping
	}
	rest := src[off+ind:]
	return len(rest) > 0 && rest[0] == '-' &&
		(len(rest) == 1 || rest[1] == ' ' || rest[1] == '\t' || rest[1] == '\r' || rest[1] == '\n')
}

// nextContentLine returns the offset of the first line at or after off that
// is neither blank nor a comment, or len(src) when there is none.
func nextContentLine(src []byte, off int) int {
	for i := off; i < len(src); {
		e := lineEnd(src, i)
		if trimmed := strings.TrimSpace(string(src[i:e])); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			return i
		}
		i = e + 1
	}
	return len(src)
}

// offset converts a 1-based line and rune column into a byte offset.
func (d *Doc) offset(line, col int) (int, error) {
	off := 0
	for l := 1; l < line; l++ {
		i := bytes.IndexByte(d.src[off:], '\n')
		if i < 0 {
			return 0, fmt.Errorf("yamlio: line %d out of range", line)
		}
		off += i + 1
	}
	n := col - 1
	i := off
	for ; i < len(d.src) && n > 0; n-- {
		_, size := utf8.DecodeRune(d.src[i:])
		i += size
	}
	if n > 0 {
		return 0, fmt.Errorf("yamlio: column %d out of range on line %d", col, line)
	}
	return i, nil
}

func (d *Doc) lineNo(off int) int {
	return bytes.Count(d.src[:off], []byte{'\n'}) + 1
}

func (d *Doc) replace(start, end int, with []byte) {
	if start > end {
		start, end = end, start
	}
	out := make([]byte, 0, len(d.src)-(end-start)+len(with))
	out = append(out, d.src[:start]...)
	out = append(out, with...)
	out = append(out, d.src[end:]...)
	d.src = out
}

// inlineText renders a node on one line; collections use flow style.
func (d *Doc) inlineText(n *yaml.Node) (string, error) {
	if n.Kind == yaml.ScalarNode {
		if isBlockScalar(n) && strings.HasSuffix(n.Value, "\n") {
			return "", errors.New("yamlio: a block scalar cannot be written inline")
		}
		if isBlockScalar(n) {
			// Without a trailing newline there is nothing to anchor a block.
			c := *n
			c.Style = 0
			return encodeInline(&c), nil
		}
		return encodeInline(n), nil
	}
	c := *n
	c.Content = cloneNodes(n.Content)
	if c.Kind == yaml.SequenceNode || c.Kind == yaml.MappingNode {
		c.Style = yaml.FlowStyle
	}
	return encodeInline(&c), nil
}

// renderForKey renders a value to follow "key:" on the key's line, with the
// key's trailing comment (if any) kept in place.
func (d *Doc) renderForKey(indent int, val *yaml.Node, comment string) (string, error) {
	if isBlockScalar(val) && strings.HasSuffix(val.Value, "\n") {
		text, err := d.blockText(val, indent, indent)
		if err != nil {
			return "", err
		}
		header, body, _ := strings.Cut(text, "\n")
		return " " + header + comment + "\n" + body, nil
	}
	if isInline(val) {
		text, err := d.inlineText(val)
		if err != nil {
			return "", err
		}
		return " " + text + comment, nil
	}
	text, err := d.blockText(val, indent+d.indent, indent+d.indent)
	if err != nil {
		return "", err
	}
	return comment + "\n" + text, nil
}

// blockText renders a node as block lines. indent is the indentation of a
// mapping's keys; dash is the indentation of sequence dashes.
func (d *Doc) blockText(n *yaml.Node, indent, dash int) (string, error) {
	var b strings.Builder
	switch n.Kind {
	case yaml.ScalarNode:
		if isBlockScalar(n) && strings.HasSuffix(n.Value, "\n") {
			var buf strings.Builder
			enc := yaml.NewEncoder(&buf)
			if err := enc.Encode(n); err != nil {
				return "", err
			}
			_ = enc.Close()
			lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
			b.WriteString(lines[0] + "\n")
			body := lines[1:]
			base := -1
			for _, l := range body {
				if strings.TrimSpace(l) != "" {
					base = len(l) - len(strings.TrimLeft(l, " "))
					break
				}
			}
			for _, l := range body {
				if strings.TrimSpace(l) == "" {
					b.WriteString("\n")
					continue
				}
				rest := strings.TrimLeft(l, " ")
				if base >= 0 && len(l) >= base {
					rest = l[base:]
				}
				b.WriteString(pad(indent+d.indent) + rest + "\n")
			}
			return b.String(), nil
		}
		text, err := d.inlineText(n)
		if err != nil {
			return "", err
		}
		b.WriteString(text + "\n")
	case yaml.SequenceNode:
		if len(n.Content) == 0 {
			return "[]\n", nil
		}
		for _, item := range n.Content {
			text, err := d.blockItem(item, dash)
			if err != nil {
				return "", err
			}
			b.WriteString(text)
		}
	case yaml.MappingNode:
		if len(n.Content) == 0 {
			return "{}\n", nil
		}
		c := *n
		c.Style = 0
		c.Content = cloneNodes(n.Content)
		var buf strings.Builder
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(d.indent)
		if err := enc.Encode(&c); err != nil {
			return "", err
		}
		_ = enc.Close()
		for _, l := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
			if strings.TrimSpace(l) == "" {
				b.WriteString("\n")
			} else {
				b.WriteString(pad(indent) + l + "\n")
			}
		}
	default:
		return "", fmt.Errorf("yamlio: unsupported node kind %d", n.Kind)
	}
	return b.String(), nil
}

// blockItem renders one sequence item including its "- " prefix. Nested
// lines keep their indentation relative to the item's first line.
func (d *Doc) blockItem(item *yaml.Node, dash int) (string, error) {
	if isInline(item) && !(isBlockScalar(item) && strings.HasSuffix(item.Value, "\n")) {
		text, err := d.inlineText(item)
		if err != nil {
			return "", err
		}
		return pad(dash) + "- " + text + "\n", nil
	}
	text, err := d.blockText(item, 0, 0)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	var b strings.Builder
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			b.WriteString("\n")
			continue
		}
		if i == 0 {
			b.WriteString(pad(dash) + "- " + l + "\n")
		} else {
			b.WriteString(pad(dash+2) + l + "\n")
		}
	}
	return b.String(), nil
}

// childIndent returns the indentation for children of a mapping.
func (d *Doc) childIndent(m *yaml.Node) int {
	if m.Line > 0 {
		if off, err := d.offset(m.Line, m.Column); err == nil {
			return lineIndent(d.src, off)
		}
	}
	return 0
}

func pair(n *yaml.Node, key string) (int, *yaml.Node) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return i, n.Content[i+1]
		}
	}
	return -1, nil
}

func isNull(n *yaml.Node) bool {
	return n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

func isBlockScalar(n *yaml.Node) bool {
	return n != nil && n.Kind == yaml.ScalarNode && n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0
}

func isInline(n *yaml.Node) bool {
	if n == nil {
		return true
	}
	if n.Kind == yaml.ScalarNode || n.Kind == yaml.AliasNode {
		return true
	}
	return n.Style&yaml.FlowStyle != 0 || len(n.Content) == 0
}

func isFlowIndicator(c byte) bool {
	return c == ',' || c == '[' || c == ']' || c == '{' || c == '}'
}

func encodeInline(n *yaml.Node) string {
	var b strings.Builder
	enc := yaml.NewEncoder(&b)
	if err := enc.Encode(n); err != nil {
		return n.Value
	}
	_ = enc.Close()
	return strings.TrimRight(b.String(), "\n")
}

func cloneNodes(in []*yaml.Node) []*yaml.Node {
	out := make([]*yaml.Node, len(in))
	copy(out, in)
	return out
}

func pad(n int) string {
	if n < 0 {
		n = 0
	}
	return strings.Repeat(" ", n)
}

func lineStart(src []byte, off int) int {
	i := off
	if i > len(src) {
		i = len(src)
	}
	for i > 0 && src[i-1] != '\n' {
		i--
	}
	return i
}

func lineEnd(src []byte, off int) int {
	i := off
	if i > len(src) {
		i = len(src)
	}
	for i < len(src) && src[i] != '\n' {
		i++
	}
	return i
}

func lineIndent(src []byte, off int) int {
	ls := lineStart(src, off)
	i := ls
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return i - ls
}

// startMarkerEnd returns the offset just past a leading "---" document
// start marker, or 0 when there is none.
func startMarkerEnd(src []byte) int {
	if len(src) == 0 {
		return 0
	}
	e := lineEnd(src, 0)
	if strings.TrimRight(string(src[:e]), " \t\r") != "---" {
		return 0
	}
	if e < len(src) {
		return e + 1
	}
	return e
}

// trailingComment returns the comment (with one leading space) that follows
// a value between from and to, or "".
func trailingComment(src []byte, from, to int) string {
	if from < 0 || from > to || to > len(src) {
		return ""
	}
	s := strings.TrimRight(string(src[from:to]), " \t\r")
	i := strings.Index(s, "#")
	if i < 0 {
		return ""
	}
	if i > 0 && s[i-1] != ' ' && s[i-1] != '\t' {
		return ""
	}
	return " " + strings.TrimSpace(s[i:])
}

func appendToLastLine(text, comment string) string {
	if i := strings.LastIndex(text, "\n"); i >= 0 {
		return text[:i] + comment + text[i:]
	}
	return text + comment
}

// commentStart returns the offset of a trailing " #" comment between start
// and end, or -1.
func commentStart(src []byte, start, end int) int {
	for i := start; i < end; i++ {
		if src[i] == '#' && (i == start || src[i-1] == ' ' || src[i-1] == '\t') {
			return i
		}
	}
	return -1
}

// colonAfter returns the offset of the ":" that follows a key ending at ke.
func colonAfter(src []byte, ke int) int {
	i := ke
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	if i < len(src) && src[i] == ':' {
		return i
	}
	return ke
}

// detectIndent returns the indentation width of nested block values.
func detectIndent(n *yaml.Node, def int) int {
	if n == nil || n.Kind != yaml.MappingNode {
		return def
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if v.Line > k.Line && v.Column > 1 {
			return v.Column - 1
		}
	}
	return def
}
