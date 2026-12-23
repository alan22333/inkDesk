package yamlio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func mustLoad(t *testing.T, text string) *Doc {
	t.Helper()
	d, err := Load(text)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return d
}

func mustSet(t *testing.T, d *Doc, path []string, v any) {
	t.Helper()
	if err := d.Set(path, v); err != nil {
		t.Fatalf("Set(%v): %v", path, err)
	}
}

func mustDelete(t *testing.T, d *Doc, path []string) {
	t.Helper()
	if err := d.Delete(path); err != nil {
		t.Fatalf("Delete(%v): %v", path, err)
	}
}

func assertText(t *testing.T, d *Doc, want string) {
	t.Helper()
	if d.Text() != want {
		t.Errorf("text mismatch\n--- want ---\n%q\n--- got ---\n%q", want, d.Text())
	}
}

func TestSetScalarKeepsEverythingElseByteForByte(t *testing.T) {
	src := "# Site\ntitle: Hello there! I'm alan\nsubtitle: '这是我的博客'\n\n# URL\nurl: https://alan-blog.netlify.app\npermalink: :year/:month/:day/:title/\n"
	d := mustLoad(t, src)
	mustSet(t, d, []string{"title"}, "Hi")
	assertText(t, d, "# Site\ntitle: Hi\nsubtitle: '这是我的博客'\n\n# URL\nurl: https://alan-blog.netlify.app\npermalink: :year/:month/:day/:title/\n")
}

func TestSetKeepsTrailingComment(t *testing.T) {
	d := mustLoad(t, "darkmode: false # 暗黑模式\n")
	mustSet(t, d, []string{"darkmode"}, true)
	assertText(t, d, "darkmode: true # 暗黑模式\n")
}

func TestSetReplacesQuotedScalar(t *testing.T) {
	d := mustLoad(t, "subtitle: 'old'\ntitle: \"old: value\"\n")
	mustSet(t, d, []string{"subtitle"}, "new")
	mustSet(t, d, []string{"title"}, "x")
	assertText(t, d, "subtitle: new\ntitle: x\n")
}

func TestSetNumber(t *testing.T) {
	d := mustLoad(t, "per_page: 10\n")
	mustSet(t, d, []string{"per_page"}, 20)
	assertText(t, d, "per_page: 20\n")
}

func TestSetNestedKey(t *testing.T) {
	src := "index_generator:\n  path: ''\n  per_page: 10\n  order_by: -date\n"
	d := mustLoad(t, src)
	mustSet(t, d, []string{"index_generator", "per_page"}, 20)
	assertText(t, d, "index_generator:\n  path: ''\n  per_page: 20\n  order_by: -date\n")
}

func TestSetFlowListKeepsFlow(t *testing.T) {
	d := mustLoad(t, "tags: [a, b]\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x", "z"})
	assertText(t, d, "tags: [x, z]\nnext: 1\n")
}

func TestSetAmbiguousScalarInListStaysString(t *testing.T) {
	d := mustLoad(t, "tags: [a]\n")
	mustSet(t, d, []string{"tags"}, []string{"y", "no"})
	var got []string
	if ok, err := d.Decode(&got, "tags"); err != nil || !ok {
		t.Fatalf("Decode: ok=%v err=%v", ok, err)
	}
	if len(got) != 2 || got[0] != "y" || got[1] != "no" {
		t.Errorf("tags = %#v (text %q)", got, d.Text())
	}
}

func TestSetBlockListKeepsBlockAndIndent(t *testing.T) {
	d := mustLoad(t, "tags:\n    - a\n    - b\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x", "z"})
	assertText(t, d, "tags:\n    - x\n    - z\nnext: 1\n")
}

func TestSetBlockListFromNullUsesDefaultIndent(t *testing.T) {
	d := mustLoad(t, "tags:\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "tags:\n  - x\nnext: 1\n")
}

func TestSetListToScalar(t *testing.T) {
	d := mustLoad(t, "tags: [a]\n")
	mustSet(t, d, []string{"tags"}, "x")
	assertText(t, d, "tags: x\n")
}

func TestSetScalarToBlockList(t *testing.T) {
	d := mustLoad(t, "title: x\nnext: 1\n")
	mustSet(t, d, []string{"title"}, []string{"a", "b"})
	assertText(t, d, "title:\n  - a\n  - b\nnext: 1\n")
}

func TestSetNodeScalarToBlockList(t *testing.T) {
	d := mustLoad(t, "title: x # c\nnext: 1\n")
	n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, s := range []string{"a", "b"} {
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s})
	}
	if err := d.SetNode([]string{"title"}, n); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "title: # c\n  - a\n  - b\nnext: 1\n")
}

func TestInsertMissingKeyAfterLastEntry(t *testing.T) {
	d := mustLoad(t, "title: A\n\n# end\n")
	mustSet(t, d, []string{"subtitle"}, "B")
	assertText(t, d, "title: A\nsubtitle: B\n\n# end\n")
}

func TestInsertIntoNestedMapping(t *testing.T) {
	d := mustLoad(t, "a:\n  x: 1\nb: 2\n")
	mustSet(t, d, []string{"a", "z"}, 2)
	assertText(t, d, "a:\n  x: 1\n  z: 2\nb: 2\n")
}

func TestInsertAmbiguousKeyStaysString(t *testing.T) {
	d := mustLoad(t, "a:\n  x: 1\n")
	mustSet(t, d, []string{"a", "y"}, 2)
	var got map[string]any
	if ok, err := d.Decode(&got, "a"); err != nil || !ok {
		t.Fatalf("Decode: ok=%v err=%v", ok, err)
	}
	if v, ok := got["y"]; !ok || v != 2 {
		t.Errorf("a = %#v (text %q)", got, d.Text())
	}
}

func TestCreateMappingFromNullValue(t *testing.T) {
	d := mustLoad(t, "foo:\nbar: 1\n")
	mustSet(t, d, []string{"foo", "baz"}, "x")
	assertText(t, d, "foo:\n  baz: x\nbar: 1\n")
}

func TestSetMultilineFlowCollection(t *testing.T) {
	d := mustLoad(t, "tags: [a,\n  b]\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x", "z"})
	assertText(t, d, "tags: [x, z]\nnext: 1\n")
}

func TestSetLongFlowCollectionStaysValid(t *testing.T) {
	d := mustLoad(t, "tags: [a]\nnext: 1\n")
	items := make([]string, 30)
	for i := range items {
		items[i] = "item-with-a-fairly-long-name-" + string(rune('a'+i%26))
	}
	mustSet(t, d, []string{"tags"}, items)
	if !strings.HasSuffix(d.Text(), "\nnext: 1\n") {
		t.Errorf("next key lost:\n%s", d.Text())
	}
	var got []string
	if ok, err := d.Decode(&got, "tags"); err != nil || !ok {
		t.Fatalf("Decode: ok=%v err=%v", ok, err)
	}
	if len(got) != 30 {
		t.Errorf("got %d items", len(got))
	}
}

func TestSetMultilinePlainScalar(t *testing.T) {
	d := mustLoad(t, "description: this is\n  a long value\nnext: 1\n")
	mustSet(t, d, []string{"description"}, "short")
	assertText(t, d, "description: short\nnext: 1\n")
}

func TestSetBlockScalar(t *testing.T) {
	d := mustLoad(t, "desc: |\n  line1\n  line2\nnext: 1\n")
	mustSet(t, d, []string{"desc"}, "x")
	assertText(t, d, "desc: x\nnext: 1\n")
}

func TestSetNewBlockScalar(t *testing.T) {
	d := mustLoad(t, "desc: x\nnext: 1\n")
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a\nb\n", Style: yaml.LiteralStyle}
	if err := d.SetNode([]string{"desc"}, n); err != nil {
		t.Fatal(err)
	}
	var got string
	if _, err := d.Decode(&got, "desc"); err != nil {
		t.Fatal(err)
	}
	if got != "a\nb\n" {
		t.Errorf("desc = %q", got)
	}
	if !strings.HasSuffix(d.Text(), "next: 1\n") {
		t.Errorf("next key lost:\n%s", d.Text())
	}
}

func TestSetInFlowMapping(t *testing.T) {
	d := mustLoad(t, "social: {GitHub: https://github.com/a, Email: mailto:a@b}\n")
	mustSet(t, d, []string{"social", "GitHub"}, "https://github.com/b")
	assertText(t, d, "social: {GitHub: https://github.com/b, Email: mailto:a@b}\n")
}

func TestSetNestedFlowListInsideBlock(t *testing.T) {
	d := mustLoad(t, "menu:\n  home: /\n  tags: [a, b]\n")
	mustSet(t, d, []string{"menu", "tags"}, []string{"x"})
	assertText(t, d, "menu:\n  home: /\n  tags: [x]\n")
}

func TestSetTimestampNode(t *testing.T) {
	d := mustLoad(t, "date: 2025-01-01 00:00:00\n")
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: "2026-03-04 05:06:00"}
	if err := d.SetNode([]string{"date"}, n); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "date: 2026-03-04 05:06:00\n")
}

func TestSetSpecialStringsRoundTrip(t *testing.T) {
	cases := []string{"true", "123", "a: b", "#hash", " leading", "multi\nline", "null", "2025-01-01", "yes", "*star", "&amp", "- dash", "tab\there", "quote's", `dq"x`, "结尾。", "a # b"}
	for _, v := range cases {
		d := mustLoad(t, "t: x\n")
		if err := d.Set([]string{"t"}, v); err != nil {
			t.Errorf("%q: %v", v, err)
			continue
		}
		var got any
		ok, err := d.Decode(&got, "t")
		if err != nil || !ok {
			t.Errorf("%q: Decode ok=%v err=%v (text %q)", v, ok, err, d.Text())
			continue
		}
		if s, isStr := got.(string); !isStr || s != v {
			t.Errorf("%q: got %#v (text %q)", v, got, d.Text())
		}
	}
}

func TestSetChineseValue(t *testing.T) {
	d := mustLoad(t, "title: old\n")
	mustSet(t, d, []string{"title"}, "新的标题")
	assertText(t, d, "title: 新的标题\n")
}

func TestDeleteScalarEntry(t *testing.T) {
	d := mustLoad(t, "title: A\ntop: true\n\n# c\nnext: 1\n")
	if err := d.Delete([]string{"top"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "title: A\n\n# c\nnext: 1\n")
}

func TestDeleteBlockValue(t *testing.T) {
	d := mustLoad(t, "tags:\n  - a\n  - b\nnext: 1\n")
	if err := d.Delete([]string{"tags"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "next: 1\n")
}

func TestDeleteNestedKey(t *testing.T) {
	d := mustLoad(t, "a:\n  x: 1\n  y: 2\nb: 2\n")
	if err := d.Delete([]string{"a", "x"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "a:\n  y: 2\nb: 2\n")
}

func TestDeleteKeepsCommentAbove(t *testing.T) {
	d := mustLoad(t, "# about darkmode\ndarkmode: false\nnext: 1\n")
	if err := d.Delete([]string{"darkmode"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "# about darkmode\nnext: 1\n")
}

func TestDeleteLastEntryLeavesEmptyText(t *testing.T) {
	d := mustLoad(t, "only: 1\n")
	if err := d.Delete([]string{"only"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "")
}

func TestDeleteMissingKeyIsError(t *testing.T) {
	d := mustLoad(t, "a: 1\n")
	if err := d.Delete([]string{"b"}); err == nil {
		t.Fatal("want error")
	}
	assertText(t, d, "a: 1\n")
}

func TestEmptyDocument(t *testing.T) {
	d := mustLoad(t, "")
	mustSet(t, d, []string{"title"}, "A")
	assertText(t, d, "title: A\n")
	if d.Node("title") == nil {
		t.Error("Node(title) = nil after Set")
	}
}

func TestEmptyPathIsError(t *testing.T) {
	d := mustLoad(t, "a: 1\n")
	if err := d.Set(nil, "x"); err == nil {
		t.Fatal("want error for empty path")
	}
}

func TestMissingIntermediateKeyIsError(t *testing.T) {
	d := mustLoad(t, "a: 1\n")
	if err := d.Set([]string{"x", "y"}, 1); err == nil {
		t.Fatal("want error")
	}
	assertText(t, d, "a: 1\n")
}

func TestPathThroughScalarIsErrorAndTextUnchanged(t *testing.T) {
	d := mustLoad(t, "a: 1\n")
	if err := d.Set([]string{"a", "b"}, 1); err == nil {
		t.Fatal("want error")
	}
	assertText(t, d, "a: 1\n")
}

func TestLoadInvalidYAML(t *testing.T) {
	if _, err := Load("a: [unclosed\n"); err == nil {
		t.Fatal("want error")
	}
}

func TestCRLFIsPreserved(t *testing.T) {
	d := mustLoad(t, "title: A\r\nnext: 1\r\n")
	mustSet(t, d, []string{"title"}, "B")
	assertText(t, d, "title: B\r\nnext: 1\r\n")
}

func TestNodeAndDecode(t *testing.T) {
	d := mustLoad(t, "a:\n  b: [1, 2]\n")
	if n := d.Node("a", "b"); n == nil || n.Kind != yaml.SequenceNode {
		t.Errorf("Node(a,b) = %v", n)
	}
	if d.Node("a", "missing") != nil {
		t.Error("Node(a,missing) should be nil")
	}
	var got []int
	ok, err := d.Decode(&got, "a", "b")
	if err != nil || !ok || len(got) != 2 || got[1] != 2 {
		t.Errorf("Decode = %v %v %v", got, ok, err)
	}
	if ok, _ := d.Decode(&got, "nope"); ok {
		t.Error("Decode of missing path should report false")
	}
}

func TestIndentDetection(t *testing.T) {
	if d := mustLoad(t, "tags:\n    - a\n"); d.Indent() != 4 {
		t.Errorf("Indent = %d, want 4", d.Indent())
	}
	if d := mustLoad(t, "a:\n  b: 1\n"); d.Indent() != 2 {
		t.Errorf("Indent = %d, want 2", d.Indent())
	}
	if d := mustLoad(t, "a: 1\n"); d.Indent() != 2 {
		t.Errorf("Indent = %d, want default 2", d.Indent())
	}
	d := mustLoad(t, "a: 1\n")
	d.SetIndent(4)
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "a: 1\ntags:\n    - x\n")
}

// editCount is the number of line insertions plus deletions needed to turn a
// into b. A replaced line counts as two.
func editCount(a, b string) int {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	if len(la) == len(lb) {
		n := 0
		for i := range la {
			if la[i] != lb[i] {
				n++
			}
		}
		return n * 2
	}
	prev := make([]int, len(lb)+1)
	cur := make([]int, len(lb)+1)
	for i := 1; i <= len(la); i++ {
		for j := 1; j <= len(lb); j++ {
			if la[i-1] == lb[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev, cur = cur, prev
	}
	lcs := prev[len(lb)]
	return (len(la) - lcs) + (len(lb) - lcs)
}

func TestRealSiteConfigEditsTouchOneLine(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "site_config.yml"))
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	src := string(raw)
	d := mustLoad(t, src)

	mustSet(t, d, []string{"title"}, "InkDesk Test")
	if got := editCount(src, d.Text()); got != 2 {
		t.Errorf("title edit: %d line edits, want 2 (one replaced line)", got)
	}
	mustSet(t, d, []string{"index_generator", "per_page"}, 20)
	if got := editCount(src, d.Text()); got != 4 {
		t.Errorf("nested edit: %d line edits, want 4", got)
	}
	mustSet(t, d, []string{"new_key"}, "v")
	if got := editCount(src, d.Text()); got != 5 {
		t.Errorf("insert: %d line edits, want 5 (one added line)", got)
	}

	// The comments and blank lines of the original survive.
	after := d.Text()
	for _, marker := range []string{"# Hexo Configuration", "## Docs: https://hexo.io/docs/configuration.html", "# URL", "# Writing", "# Deployment"} {
		if !strings.Contains(after, marker) {
			t.Errorf("lost %q", marker)
		}
	}
	if strings.Count(after, "\n\n") != strings.Count(src, "\n\n") {
		t.Errorf("blank lines changed: %d -> %d", strings.Count(src, "\n\n"), strings.Count(after, "\n\n"))
	}
}

func TestRealThemeConfigEdits(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "next_config.yml"))
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	src := string(raw)
	d := mustLoad(t, src)

	mustSet(t, d, []string{"scheme"}, "Gemini")
	mustSet(t, d, []string{"darkmode"}, true)
	mustSet(t, d, []string{"menu", "home"}, "/ || fa fa-house")
	if got := editCount(src, d.Text()); got != 6 {
		t.Errorf("three replaced lines: %d line edits, want 6", got)
	}
	mustDelete(t, d, []string{"darkmode"})
	if got := editCount(src, d.Text()); got != 5 {
		t.Errorf("after delete: %d line edits, want 5", got)
	}
	if strings.Contains(d.Text(), "darkmode") {
		t.Error("darkmode still present")
	}
	if !strings.Contains(d.Text(), "# 暗黑模式\n\n") {
		t.Error("comment above the deleted key should stay")
	}
	if n := d.Node("scheme"); n == nil || n.Value != "Gemini" {
		t.Errorf("scheme = %v", n)
	}
}

func TestSetWithNonASCIIKey(t *testing.T) {
	d := mustLoad(t, "描述: 旧的值\nnext: 1\n")
	mustSet(t, d, []string{"描述"}, "新的值")
	assertText(t, d, "描述: 新的值\nnext: 1\n")
}

func TestSetWithNonASCIIKeyBeforeValue(t *testing.T) {
	d := mustLoad(t, "标题: 旧\n描述: 旧\n")
	mustSet(t, d, []string{"描述"}, "新")
	assertText(t, d, "标题: 旧\n描述: 新\n")
}

func TestInsertAfterDocumentStartMarker(t *testing.T) {
	d := mustLoad(t, "---\n")
	mustSet(t, d, []string{"title"}, "A")
	assertText(t, d, "---\ntitle: A\n")
}

func TestSetInDocumentWithStartMarker(t *testing.T) {
	d := mustLoad(t, "---\ntitle: A\nnext: 1\n")
	mustSet(t, d, []string{"title"}, "B")
	assertText(t, d, "---\ntitle: B\nnext: 1\n")
}

func TestInsertIntoFlowMapping(t *testing.T) {
	d := mustLoad(t, "social: {GitHub: https://a}\n")
	mustSet(t, d, []string{"social", "Email"}, "mailto:a@b")
	assertText(t, d, "social: {GitHub: https://a, Email: mailto:a@b}\n")
}

func TestInsertIntoEmptyFlowMapping(t *testing.T) {
	d := mustLoad(t, "social: {}\n")
	mustSet(t, d, []string{"social", "Email"}, "mailto:a@b")
	assertText(t, d, "social: {Email: mailto:a@b}\n")
}

func TestDeleteInFlowMapping(t *testing.T) {
	d := mustLoad(t, "social: {GitHub: https://a, Email: mailto:a@b}\n")
	if err := d.Delete([]string{"social", "GitHub"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "social: {Email: mailto:a@b}\n")
}

func TestDeleteLastInFlowMapping(t *testing.T) {
	d := mustLoad(t, "social: {GitHub: https://a, Email: mailto:a@b}\n")
	if err := d.Delete([]string{"social", "Email"}); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "social: {GitHub: https://a}\n")
}

func TestSetFlowCollectionOnNextLine(t *testing.T) {
	d := mustLoad(t, "tags:\n  [a, b]\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "tags: [x]\nnext: 1\n")
}

func TestSetKeyWithColonInQuotes(t *testing.T) {
	d := mustLoad(t, "\"a: b\": old\nnext: 1\n")
	mustSet(t, d, []string{"a: b"}, "new")
	assertText(t, d, "\"a: b\": new\nnext: 1\n")
}

func TestSetNullKeywordValue(t *testing.T) {
	d := mustLoad(t, "foo: null\nbar: 1\n")
	mustSet(t, d, []string{"foo", "baz"}, "x")
	assertText(t, d, "foo:\n  baz: x\nbar: 1\n")
}

func TestPathThroughSequenceIsError(t *testing.T) {
	src := "items:\n  - name: a\n    value: 1\n  - name: b\n    value: 2\n"
	d := mustLoad(t, src)
	if err := d.Set([]string{"items", "value"}, 9); err == nil {
		t.Fatal("want error")
	}
	assertText(t, d, src)
}

func TestInsertAfterBlockLastEntry(t *testing.T) {
	d := mustLoad(t, "tags:\n  - a\n")
	mustSet(t, d, []string{"title"}, "A")
	assertText(t, d, "tags:\n  - a\ntitle: A\n")
}

func TestInsertAfterScalarLastEntry(t *testing.T) {
	d := mustLoad(t, "a: 1\nb: 2\n")
	mustSet(t, d, []string{"c"}, 3)
	assertText(t, d, "a: 1\nb: 2\nc: 3\n")
}

func TestInsertAtEndWithoutTrailingNewline(t *testing.T) {
	d := mustLoad(t, "title: A")
	mustSet(t, d, []string{"subtitle"}, "B")
	assertText(t, d, "title: A\nsubtitle: B")
}

func TestSetListOfNumbers(t *testing.T) {
	d := mustLoad(t, "ids: [1]\n")
	mustSet(t, d, []string{"ids"}, []any{1, 2, 3})
	var got []int
	if ok, err := d.Decode(&got, "ids"); err != nil || !ok || len(got) != 3 || got[2] != 3 {
		t.Errorf("ids = %v ok=%v err=%v text=%q", got, ok, err, d.Text())
	}
}

func TestSetBoolAndNull(t *testing.T) {
	d := mustLoad(t, "a: 1\nb: 2\nc: 3\n")
	mustSet(t, d, []string{"a"}, true)
	mustSet(t, d, []string{"b"}, nil)
	mustSet(t, d, []string{"c"}, 1.5)
	assertText(t, d, "a: true\nb: null\nc: 1.5\n")
}

func TestSetKeepsDocumentValidForEveryScalarInRealConfig(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "next_config.yml"))
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	d := mustLoad(t, string(raw))
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(d.Text()), &root); err != nil {
		t.Fatalf("re-parse: %v", err)
	}
}

func TestSetBlockScalarKeepsTrailingComment(t *testing.T) {
	d := mustLoad(t, "desc: x # note\nnext: 1\n")
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a\nb\n", Style: yaml.LiteralStyle}
	if err := d.SetNode([]string{"desc"}, n); err != nil {
		t.Fatal(err)
	}
	var got string
	if _, err := d.Decode(&got, "desc"); err != nil {
		t.Fatalf("Decode: %v (text %q)", err, d.Text())
	}
	if got != "a\nb\n" {
		t.Errorf("desc = %q", got)
	}
	if !strings.Contains(d.Text(), "# note") {
		t.Errorf("comment lost:\n%s", d.Text())
	}
}

func TestSetNullOnItsOwnLineBecomesMapping(t *testing.T) {
	d := mustLoad(t, "foo:\n  null\nbar: 1\n")
	mustSet(t, d, []string{"foo", "baz"}, "x")
	assertText(t, d, "foo:\n  baz: x\nbar: 1\n")
}

func TestSetFlowValueOnKeyLineWithComment(t *testing.T) {
	d := mustLoad(t, "tags: [a] # keep\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x", "z"})
	assertText(t, d, "tags: [x, z] # keep\nnext: 1\n")
}

func TestSetNullValueKeepsComment(t *testing.T) {
	d := mustLoad(t, "foo: # c\nbar: 1\n")
	mustSet(t, d, []string{"foo"}, "x")
	assertText(t, d, "foo: x # c\nbar: 1\n")
}

func TestSetOffLineFlowCollectionToInline(t *testing.T) {
	d := mustLoad(t, "tags:\n  [a, b]\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, "x")
	assertText(t, d, "tags: x\nnext: 1\n")
}

func TestSetRejectsAliasValue(t *testing.T) {
	src := "base: &b\n  x: 1\nuse: *b\n"
	d := mustLoad(t, src)
	n := &yaml.Node{Kind: yaml.AliasNode, Value: "b"}
	if err := d.SetNode([]string{"use"}, n); err == nil {
		t.Fatal("want error for alias value")
	}
	assertText(t, d, src)
}

func TestCollectionInFlowMappingStaysFlow(t *testing.T) {
	d := mustLoad(t, "social: {GitHub: https://a}\n")
	mustSet(t, d, []string{"social", "GitHub"}, []string{"x"})
	assertText(t, d, "social: {GitHub: [x]}\n")
}

func TestInvalidNodeIsRejected(t *testing.T) {
	src := "a: 1\n"
	d := mustLoad(t, src)
	if err := d.SetNode([]string{"a"}, &yaml.Node{}); err == nil {
		t.Fatal("want error for an empty node")
	}
	assertText(t, d, src)
}

func TestExplicitKeyIsRejected(t *testing.T) {
	src := "? a\n: b\n"
	d := mustLoad(t, src)
	if err := d.Set([]string{"a"}, "x"); err == nil {
		t.Fatal("want error for an explicit key")
	}
	assertText(t, d, src)
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(d.Text()), &n); err != nil {
		t.Fatalf("document left invalid: %v", err)
	}
}

func TestLiteralScalarWithoutNewlineFallsBackToPlain(t *testing.T) {
	src := "desc: |\n  a\nnext: 1\n"
	d := mustLoad(t, src)
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x", Style: yaml.LiteralStyle}
	if err := d.SetNode([]string{"desc"}, n); err != nil {
		t.Fatalf("SetNode: %v", err)
	}
	assertText(t, d, "desc: x\nnext: 1\n")
}

func TestUnindentedBlockList(t *testing.T) {
	d := mustLoad(t, "tags:\n- a\n- b\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "tags:\n- x\nnext: 1\n")
}

func TestUnindentedBlockListDelete(t *testing.T) {
	d := mustLoad(t, "tags:\n- a\nnext: 1\n")
	mustDelete(t, d, []string{"tags"})
	assertText(t, d, "next: 1\n")
}

func TestBlockListOfMappingsEndsAtNextKey(t *testing.T) {
	src := "items:\n  - name: a\n    value: 1\n  - name: b\n    value: 2\nnext: 1\n"
	d := mustLoad(t, src)
	mustSet(t, d, []string{"items"}, []string{"x"})
	assertText(t, d, "items:\n  - x\nnext: 1\n")
}

func TestBlockListKeepsBlankLineAndCommentBetweenItems(t *testing.T) {
	src := "items:\n  - a\n\n  # about b\n  - b\nnext: 1\n"
	d := mustLoad(t, src)
	mustSet(t, d, []string{"items"}, []string{"x"})
	assertText(t, d, "items:\n  - x\nnext: 1\n")
}

func TestBlockListStopsBeforeCommentOfNextKey(t *testing.T) {
	src := "items:\n  - a\n\n# about next\nnext: 1\n"
	d := mustLoad(t, src)
	mustSet(t, d, []string{"items"}, []string{"x"})
	assertText(t, d, "items:\n  - x\n\n# about next\nnext: 1\n")
}

func TestSetNestedCollections(t *testing.T) {
	d := mustLoad(t, "x: 1\n")
	mustSet(t, d, []string{"x"}, map[string]any{"a": []string{"b", "c"}})
	assertText(t, d, "x:\n  a:\n    - b\n    - c\n")
	var got map[string][]string
	if ok, err := d.Decode(&got, "x"); err != nil || !ok || len(got["a"]) != 2 || got["a"][1] != "c" {
		t.Errorf("x = %#v ok=%v err=%v text=%q", got, ok, err, d.Text())
	}
}

func TestBlockScalarKeepsRelativeIndent(t *testing.T) {
	d := mustLoad(t, "desc: x\n")
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a\n  b\n", Style: yaml.LiteralStyle}
	if err := d.SetNode([]string{"desc"}, n); err != nil {
		t.Fatal(err)
	}
	var got string
	if _, err := d.Decode(&got, "desc"); err != nil {
		t.Fatal(err)
	}
	if got != "a\n  b\n" {
		t.Errorf("desc = %q (text %q)", got, d.Text())
	}
}

func TestSetBlockListUnderNestedKeyUsesChildIndent(t *testing.T) {
	d := mustLoad(t, "a:\n  b: 1\nc: 2\n")
	mustSet(t, d, []string{"a", "tags"}, []string{"x"})
	assertText(t, d, "a:\n  b: 1\n  tags:\n    - x\nc: 2\n")
}

func TestKeyWithSameTextOnNextLineIsNotContinuation(t *testing.T) {
	d := mustLoad(t, "tags:\n  - tags\nnext: 1\n")
	mustSet(t, d, []string{"next"}, 2)
	assertText(t, d, "tags:\n  - tags\nnext: 2\n")
}

func TestRawAndKeys(t *testing.T) {
	d := mustLoad(t, "title: A # c\ntags: ['x', 'y']\ncategories:\n    - a\n    - b\ndesc: |\n  l1\n  l2\n")
	if got := d.Keys(); len(got) != 4 || got[0] != "title" || got[3] != "desc" {
		t.Errorf("Keys = %#v", got)
	}
	cases := map[string]string{
		"title":      "A",
		"tags":       "['x', 'y']",
		"categories": "    - a\n    - b",
		"desc":       "|\n  l1\n  l2",
		"missing":    "",
	}
	for k, want := range cases {
		if got := d.Raw(k); got != want {
			t.Errorf("Raw(%q) = %q, want %q", k, got, want)
		}
	}
}

func TestRawInFlowMapping(t *testing.T) {
	d := mustLoad(t, "social: {GitHub: https://a, Email: mailto:a@b}\n")
	if got := d.Raw("social", "GitHub"); got != "https://a" {
		t.Errorf("Raw = %q", got)
	}
	if got := d.Raw("social"); got != "{GitHub: https://a, Email: mailto:a@b}" {
		t.Errorf("Raw(social) = %q", got)
	}
}

func TestSetRaw(t *testing.T) {
	d := mustLoad(t, "title: A\n")
	if err := d.SetRaw([]string{"top"}, "true"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetRaw([]string{"tags"}, "['a', 'b']"); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "title: A\ntop: true\ntags: ['a', 'b']\n")
	if err := d.SetRaw([]string{"bad"}, "[unclosed"); err == nil {
		t.Fatal("want error for invalid YAML")
	}
	if err := d.SetRaw([]string{"bad"}, " "); err == nil {
		t.Fatal("want error for an empty value")
	}
	assertText(t, d, "title: A\ntop: true\ntags: ['a', 'b']\n")
}

func TestSetBlockListKeepsItemComment(t *testing.T) {
	d := mustLoad(t, "tags:\n  - a # tail\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "tags:\n  - x # tail\nnext: 1\n")
}

func TestSetBlockListKeepsCommentOnFlowItem(t *testing.T) {
	d := mustLoad(t, "tags:\n  - [a, b] # tail\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "tags:\n  - x # tail\nnext: 1\n")
}

func TestSetInlineKeepsCommentBetweenKeyAndValue(t *testing.T) {
	d := mustLoad(t, "tags:\n  # about tags\n  - a\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, "x")
	assertText(t, d, "tags: x\n  # about tags\nnext: 1\n")
}

func TestSetBlockListKeepsCommentBetweenKeyAndValue(t *testing.T) {
	d := mustLoad(t, "tags:\n  # about tags\n  - a\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, []string{"x"})
	assertText(t, d, "tags:\n  # about tags\n  - x\nnext: 1\n")
}

func TestDeleteNullOnOwnLine(t *testing.T) {
	d := mustLoad(t, "foo:\n  null\nbar: 1\n")
	mustDelete(t, d, []string{"foo"})
	assertText(t, d, "bar: 1\n")
}

func TestDeleteNullKeyword(t *testing.T) {
	d := mustLoad(t, "foo: null\nbar: 1\n")
	mustDelete(t, d, []string{"foo"})
	assertText(t, d, "bar: 1\n")
}

func TestRawBlockMappingValue(t *testing.T) {
	d := mustLoad(t, "a:\n  x: 1\n  y: 2\nb: 2\n")
	if got := d.Raw("a"); got != "  x: 1\n  y: 2" {
		t.Errorf("Raw(a) = %q", got)
	}
}

func TestRawBlockListAtKeyIndent(t *testing.T) {
	d := mustLoad(t, "a:\n- x\n- y\nb: 1\n")
	if got := d.Raw("a"); got != "- x\n- y" {
		t.Errorf("Raw(a) = %q", got)
	}
}

func TestSetBlockScalarWhenOldValueContainsHash(t *testing.T) {
	d := mustLoad(t, "desc: \"a # b\"\nnext: 1\n")
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x\n", Style: yaml.LiteralStyle}
	if err := d.SetNode([]string{"desc"}, n); err != nil {
		t.Fatal(err)
	}
	assertText(t, d, "desc: |\n  x\nnext: 1\n")
}

func loadFixture(t *testing.T, name string) (string, *yaml.Node) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(raw), &root
}

// walkMappings calls fn for every mapping reachable through mapping keys,
// with the path of keys leading to it.
func walkMappings(n *yaml.Node, path []string, fn func(path []string, m *yaml.Node)) {
	switch {
	case n == nil:
		return
	case n.Kind == yaml.DocumentNode:
		if len(n.Content) == 1 {
			walkMappings(n.Content[0], path, fn)
		}
	case n.Kind == yaml.MappingNode:
		fn(path, n)
		for i := 0; i+1 < len(n.Content); i += 2 {
			walkMappings(n.Content[i+1], append(append([]string{}, path...), n.Content[i].Value), fn)
		}
	}
}

var realConfigs = []string{"site_config.yml", "next_config.yml"}

func TestEveryScalarInRealConfigsCanBeEdited(t *testing.T) {
	for _, name := range realConfigs {
		src, root := loadFixture(t, name)
		seen := map[string]bool{}
		walkMappings(root, nil, func(path []string, m *yaml.Node) {
			for i := 0; i+1 < len(m.Content); i += 2 {
				key, val := m.Content[i], m.Content[i+1]
				if val.Kind != yaml.ScalarNode || isBlockScalar(val) || isNull(val) || val.Line == 0 {
					continue
				}
				p := append(append([]string{}, path...), key.Value)
				id := strings.Join(p, "\x00")
				if seen[id] {
					continue
				}
				seen[id] = true

				probe := mustLoad(t, src)
				vs, ve, err := probe.spanValue(val, probe.valueCtx(m, i))
				if err != nil || probe.lineNo(vs) != key.Line || probe.lineNo(ve) != key.Line {
					continue // multi-line plain scalars are covered elsewhere
				}
				d := mustLoad(t, src)
				if err := d.Set(p, "inkdesk-probe"); err != nil {
					t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
					continue
				}
				var got string
				if ok, err := d.Decode(&got, p...); err != nil || !ok || got != "inkdesk-probe" {
					t.Errorf("%s: %s = %q ok=%v err=%v", name, strings.Join(p, "."), got, ok, err)
				}
				after := d.Text()
				s2, e2, ok := d.valueSpan(p)
				if !ok || after[:s2] != src[:vs] || after[e2:] != src[ve:] {
					t.Errorf("%s: %s: text outside the value changed", name, strings.Join(p, "."))
				}
				if n := editCount(src, after); n != 2 {
					t.Errorf("%s: %s: %d line edits, want 2", name, strings.Join(p, "."), n)
				}
			}
		})
		if len(seen) < 10 {
			t.Errorf("%s: only %d scalars walked", name, len(seen))
		}
	}
}

func TestEveryBlockListInRealConfigsCanBeReplaced(t *testing.T) {
	for _, name := range realConfigs {
		src, root := loadFixture(t, name)
		count := 0
		walkMappings(root, nil, func(path []string, m *yaml.Node) {
			for i := 0; i+1 < len(m.Content); i += 2 {
				key, val := m.Content[i], m.Content[i+1]
				if val.Kind != yaml.SequenceNode || val.Style&yaml.FlowStyle != 0 || val.Line == 0 {
					continue
				}
				p := append(append([]string{}, path...), key.Value)
				probe := mustLoad(t, src)
				vs, ve, err := probe.spanValue(val, probe.valueCtx(m, i))
				if err != nil {
					t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
					continue
				}
				d := mustLoad(t, src)
				if err := d.Set(p, []string{"probe"}); err != nil {
					t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
					continue
				}
				after := d.Text()
				s2, e2, ok := d.valueSpan(p)
				if !ok || after[:s2] != src[:vs] || after[e2:] != src[ve:] {
					t.Errorf("%s: %s: text outside the list changed", name, strings.Join(p, "."))
				}
				var got []string
				if ok, err := d.Decode(&got, p...); err != nil || !ok || len(got) != 1 || got[0] != "probe" {
					t.Errorf("%s: %s = %#v ok=%v err=%v", name, strings.Join(p, "."), got, ok, err)
				}
				count++
			}
		})
		t.Logf("%s: %d block lists", name, count)
	}
}

func TestEveryKeyInRealConfigsCanBeDeleted(t *testing.T) {
	for _, name := range realConfigs {
		src, root := loadFixture(t, name)
		count := 0
		seen := map[string]bool{}
		walkMappings(root, nil, func(path []string, m *yaml.Node) {
			if m.Style&yaml.FlowStyle != 0 {
				return
			}
			for i := 0; i+1 < len(m.Content); i += 2 {
				key, val := m.Content[i], m.Content[i+1]
				if key.Line == 0 || val.Kind == yaml.AliasNode {
					continue
				}
				p := append(append([]string{}, path...), key.Value)
				if seen[strings.Join(p, "\x00")] {
					continue
				}
				seen[strings.Join(p, "\x00")] = true
				probe := mustLoad(t, src)
				if probe.keyIsExplicit(key) {
					continue
				}
				ks, _, err := probe.spanKey(key, probe.valueCtx(m, i))
				if err != nil {
					t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
					continue
				}
				_, ve, err := probe.spanValue(val, probe.valueCtx(m, i))
				if err != nil {
					t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
					continue
				}
				start := lineStart(probe.src, ks)
				end := lineEnd(probe.src, ve)
				if end < len(probe.src) {
					end++
				}
				d := mustLoad(t, src)
				if err := d.Delete(p); err != nil {
					t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
					continue
				}
				if d.Text() != src[:start]+src[end:] {
					t.Errorf("%s: %s: unexpected text after delete", name, strings.Join(p, "."))
				}
				var n yaml.Node
				if err := yaml.Unmarshal([]byte(d.Text()), &n); err != nil {
					t.Errorf("%s: %s: invalid YAML after delete: %v", name, strings.Join(p, "."), err)
				}
				if d.Node(p...) != nil {
					t.Errorf("%s: %s still present", name, strings.Join(p, "."))
				}
				count++
			}
		})
		if count == 0 {
			t.Errorf("%s: no keys walked", name)
		}
	}
}

func TestInsertingIntoEveryBlockMappingTouchesNothingElse(t *testing.T) {
	for _, name := range realConfigs {
		src, root := loadFixture(t, name)
		count := 0
		walkMappings(root, nil, func(path []string, m *yaml.Node) {
			if m.Style&yaml.FlowStyle != 0 || len(m.Content) == 0 {
				return
			}
			last := len(m.Content) - 2
			probe := mustLoad(t, src)
			_, ve, err := probe.spanValue(m.Content[last+1], probe.valueCtx(m, last))
			if err != nil {
				t.Errorf("%s: %s: %v", name, strings.Join(path, "."), err)
				return
			}
			at := lineEnd(probe.src, ve)
			if at < len(probe.src) {
				at++
			}
			p := append(append([]string{}, path...), "inkdesk_probe")
			if probe.Node(p...) != nil {
				return
			}
			want := pad(probe.childIndent(m)) + "inkdesk_probe: 1\n"
			if at > 0 && at == len(src) && src[at-1] != '\n' {
				want = "\n" + strings.TrimSuffix(want, "\n")
			}
			d := mustLoad(t, src)
			if err := d.Set(p, 1); err != nil {
				t.Errorf("%s: %s: %v", name, strings.Join(p, "."), err)
				return
			}
			after := d.Text()
			head, tail := src[:at], src[at:]
			if !strings.HasPrefix(after, head) || !strings.HasSuffix(after, tail) {
				t.Errorf("%s: %s: text outside the insertion point changed", name, strings.Join(p, "."))
				return
			}
			mid := after[len(head) : len(after)-len(tail)]
			if mid != want {
				t.Errorf("%s: %s: insertion = %q, want %q", name, strings.Join(p, "."), mid, want)
			}
			var got int
			if ok, err := d.Decode(&got, p...); err != nil || !ok || got != 1 {
				t.Errorf("%s: %s = %v ok=%v err=%v", name, strings.Join(p, "."), got, ok, err)
			}
			count++
		})
		if count == 0 {
			t.Errorf("%s: no mappings walked", name)
		}
	}
}

func TestNullRootWithTextIsRejected(t *testing.T) {
	d := mustLoad(t, "null\n")
	if err := d.Set([]string{"title"}, "A"); err == nil {
		t.Fatal("want error for a non-mapping document")
	}
	assertText(t, d, "null\n")
}

func TestSetNullRootWithoutValueIsMapping(t *testing.T) {
	d := mustLoad(t, "---\n")
	mustSet(t, d, []string{"foo", "baz"}, "x")
	assertText(t, d, "---\nfoo:\n  baz: x\n")
}

func TestSetNullRootKeepsNestedIndent(t *testing.T) {
	d := mustLoad(t, "foo:\n  bar:\nnext: 1\n")
	mustSet(t, d, []string{"foo", "bar", "baz"}, "x")
	assertText(t, d, "foo:\n  bar:\n    baz: x\nnext: 1\n")
}

func TestBlockScalarInFlowMappingIsRejected(t *testing.T) {
	src := "social: {GitHub: https://a}\n"
	d := mustLoad(t, src)
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a\nb\n", Style: yaml.LiteralStyle}
	if err := d.SetNode([]string{"social", "GitHub"}, n); err == nil {
		t.Fatal("want error")
	}
	assertText(t, d, src)
}

func TestCommitRollsBackInvalidResult(t *testing.T) {
	src := "a: 1\nb: 2\n"
	d := mustLoad(t, src)
	err := d.commit(func(w *Doc) error {
		w.replace(0, len(w.src), []byte("a: [unclosed\n"))
		return nil
	})
	if err == nil {
		t.Fatal("want error for an edit that leaves invalid YAML")
	}
	assertText(t, d, src)
	if n := d.Node("a"); n == nil || n.Value != "1" {
		t.Errorf("a = %v after rollback", n)
	}
	if n := d.Node("b"); n == nil || n.Value != "2" {
		t.Errorf("b = %v after rollback", n)
	}
	// The document is still usable after a rollback.
	mustSet(t, d, []string{"a"}, 3)
	assertText(t, d, "a: 3\nb: 2\n")
}

func TestCommitKeepsErrorFromEdit(t *testing.T) {
	d := mustLoad(t, "a: 1\n")
	boom := errors.New("boom")
	if err := d.commit(func(*Doc) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	assertText(t, d, "a: 1\n")
}

func TestSetNullRootKeepsTrivia(t *testing.T) {
	d := mustLoad(t, "foo:\n  # about foo\n  null\nnext: 1\n")
	mustSet(t, d, []string{"foo", "baz"}, "x")
	assertText(t, d, "foo:\n  # about foo\n  baz: x\nnext: 1\n")
}

func TestSetScalarKeepsCommentOfLastItem(t *testing.T) {
	d := mustLoad(t, "tags:\n  - a # tail\nnext: 1\n")
	mustSet(t, d, []string{"tags"}, "x")
	assertText(t, d, "tags: x # tail\nnext: 1\n")
}

func TestSetBlockListKeepsCommentOfLastMappingItem(t *testing.T) {
	d := mustLoad(t, "items:\n  - name: a\n  - name: b # tail\nnext: 1\n")
	mustSet(t, d, []string{"items"}, []string{"x"})
	assertText(t, d, "items:\n  - x # tail\nnext: 1\n")
}
