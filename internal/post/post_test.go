package post

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// realPost mirrors the front matter style used by the author's Hexo blog:
// title / description / tags / toc / date / categories, unquoted date.
const realPost = `---
title: 2025年终总结
description: '自己主观的总结一下就要结束的2025'
tags: ['芜杂心绪']
toc: true
date: 2025-12-28 14:16:39
categories:
    - 其他
    - 随笔
---

![2025](https://pic1.imgdb.cn/item/69312a851f1698c4ff092d74.jpg)

年初的时候开始在这个博客里记录一些知识。
`

func mustParse(t *testing.T, src string) *Post {
	t.Helper()
	p, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return p
}

func mustBytes(t *testing.T, p *Post) string {
	t.Helper()
	out, err := p.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	return string(out)
}

func assertRoundTrip(t *testing.T, src string) {
	t.Helper()
	if got := mustBytes(t, mustParse(t, src)); got != src {
		t.Errorf("round trip changed the file\n--- want ---\n%q\n--- got ---\n%q", src, got)
	}
}

func hasWarning(p *Post, substr string) bool {
	for _, w := range p.Warnings {
		if strings.Contains(w.Code, substr) || strings.Contains(w.Message, substr) {
			return true
		}
	}
	return false
}

func TestParseReadsKnownFields(t *testing.T) {
	p := mustParse(t, realPost)
	if p.Title != "2025年终总结" {
		t.Errorf("Title = %q", p.Title)
	}
	if p.Description != "自己主观的总结一下就要结束的2025" {
		t.Errorf("Description = %q", p.Description)
	}
	if len(p.Tags) != 1 || p.Tags[0] != "芜杂心绪" {
		t.Errorf("Tags = %#v", p.Tags)
	}
	if len(p.Categories) != 2 || p.Categories[0] != "其他" || p.Categories[1] != "随笔" {
		t.Errorf("Categories = %#v", p.Categories)
	}
	if p.Date != "2025-12-28 14:16:39" {
		t.Errorf("Date = %q", p.Date)
	}
	if p.TOC == nil || !*p.TOC {
		t.Errorf("TOC = %v, want pointer to true", p.TOC)
	}
	if !strings.HasPrefix(p.Body, "\n![2025]") {
		t.Errorf("Body = %q", p.Body)
	}
	if len(p.Extra) != 0 || len(p.Warnings) != 0 {
		t.Errorf("Extra = %#v, Warnings = %#v", p.Extra, p.Warnings)
	}
}

func TestParseKeepsUnknownFieldsVerbatim(t *testing.T) {
	src := `---
title: A
date: 2026-01-01 00:00:00
# a comment
top: true
cover: /images/a.png
mathjax: false
---

body
`
	p := mustParse(t, src)
	if len(p.Extra) != 3 {
		t.Fatalf("Extra = %#v, want 3 entries", p.Extra)
	}
	byKey := map[string]string{}
	for _, e := range p.Extra {
		byKey[e.Key] = e.Raw
	}
	if byKey["top"] != "true" || byKey["cover"] != "/images/a.png" || byKey["mathjax"] != "false" {
		t.Errorf("Extra raw values = %#v", byKey)
	}
	assertRoundTrip(t, src)
}

func TestParseNoFrontMatter(t *testing.T) {
	p := mustParse(t, "# Just markdown\n")
	if p.Title != "" || len(p.Extra) != 0 {
		t.Errorf("unexpected metadata: %+v", p)
	}
	if p.Body != "# Just markdown\n" {
		t.Errorf("Body = %q", p.Body)
	}
	assertRoundTrip(t, "# Just markdown\n")
}

func TestParseUnterminatedFrontMatterIsBody(t *testing.T) {
	// hexo-front-matter treats an unclosed "---" as ordinary content, so
	// the file is opaque: editing metadata is refused until the user opts in.
	src := "---\ntitle: A\n"
	p := mustParse(t, src)
	if p.Title != "" || p.Body != src {
		t.Errorf("got %+v", p)
	}
	if !hasWarning(p, "closing") {
		t.Errorf("Warnings = %#v, want one about the missing closing fence", p.Warnings)
	}
	assertRoundTrip(t, src)

	// A stray front matter edit must not silently discard the title.
	p.Title = "B"
	if _, err := p.Bytes(); err == nil {
		t.Fatal("want error when editing metadata of a file with no front matter")
	}
	assertRoundTrip(t, src)

	if err := p.EnableFrontMatter(); err != nil {
		t.Fatal(err)
	}
	p.Title = "B"
	if got := mustBytes(t, p); got != "---\ntitle: B\n---\n---\ntitle: A\n" {
		t.Errorf("got %q", got)
	}
}

func TestParseInvalidYAMLIsError(t *testing.T) {
	_, err := Parse([]byte("---\ntitle: [unclosed\n---\n\nbody\n"))
	if err == nil {
		t.Fatal("want error for invalid YAML front matter")
	}
}

func TestParseCRLFFileHasNoFrontMatter(t *testing.T) {
	// hexo-front-matter's regex requires "\n" right after the fence, so a
	// CRLF file has no front matter as far as Hexo is concerned.
	src := strings.ReplaceAll(realPost, "\n", "\r\n")
	p := mustParse(t, src)
	if p.Title != "" || p.Body != src {
		t.Errorf("got Title=%q Body=%q", p.Title, p.Body)
	}
	if !hasWarning(p, "CRLF") {
		t.Errorf("Warnings = %#v, want one about CRLF", p.Warnings)
	}
	assertRoundTrip(t, src)
}

func TestParseEmptyFrontMatterIsBody(t *testing.T) {
	src := "---\n---\n\nbody\n"
	p := mustParse(t, src)
	if p.Body != src || p.Title != "" {
		t.Errorf("got %+v", p)
	}
	assertRoundTrip(t, src)
}

func TestParseNonMappingFrontMatterIsBody(t *testing.T) {
	for _, src := range []string{"---\njust text\n---\nbody\n", "---\n- a\n- b\n---\nbody\n", "---\nnull\n---\nbody\n"} {
		p := mustParse(t, src)
		if p.Body != src || p.Title != "" {
			t.Errorf("%q: got %+v", src, p)
		}
		if !hasWarning(p, "mapping") {
			t.Errorf("%q: Warnings = %#v", src, p.Warnings)
		}
		assertRoundTrip(t, src)
	}
}

func TestParseJSONFrontMatterIsBody(t *testing.T) {
	src := ";;;\n{\"title\": \"A\"}\n;;;\nbody\n"
	p := mustParse(t, src)
	if p.Body != src || p.Title != "" {
		t.Errorf("got %+v", p)
	}
	if !hasWarning(p, ";;;") {
		t.Errorf("Warnings = %#v", p.Warnings)
	}
	assertRoundTrip(t, src)
}

func TestParseSingleQuotedTitleKeepsApostrophe(t *testing.T) {
	p := mustParse(t, "---\ntitle: 'It''s fine'\n---\n\nx\n")
	if p.Title != "It's fine" {
		t.Errorf("Title = %q", p.Title)
	}
	assertRoundTrip(t, "---\ntitle: 'It''s fine'\n---\n\nx\n")
}

func TestParseScalarCategoriesAndTags(t *testing.T) {
	// Hexo accepts a bare string where a list is expected.
	p := mustParse(t, "---\ntitle: A\ncategories: 技术\ntags: Go\n---\n\nx\n")
	if len(p.Categories) != 1 || p.Categories[0] != "技术" {
		t.Errorf("Categories = %#v", p.Categories)
	}
	if len(p.Tags) != 1 || p.Tags[0] != "Go" {
		t.Errorf("Tags = %#v", p.Tags)
	}
}

func TestParseNestedCategoriesKeptRaw(t *testing.T) {
	// Nested arrays mean several independent hierarchies in Hexo; flattening
	// them would misrepresent the post, so they are kept untouched.
	src := "---\ntitle: A\ncategories:\n  - [技术, Go]\n  - [其他]\n---\n\nx\n"
	p := mustParse(t, src)
	if p.Categories != nil {
		t.Errorf("Categories = %#v, want nil", p.Categories)
	}
	if len(p.Extra) != 1 || p.Extra[0].Key != "categories" {
		t.Fatalf("Extra = %#v", p.Extra)
	}
	if p.Extra[0].Raw != "  - [技术, Go]\n  - [其他]" {
		t.Errorf("Raw = %q", p.Extra[0].Raw)
	}
	if !hasWarning(p, "categories") {
		t.Errorf("Warnings = %#v", p.Warnings)
	}
	assertRoundTrip(t, src)

	p.Categories = []string{"技术"}
	if got := mustBytes(t, p); got != "---\ntitle: A\ncategories:\n  - 技术\n---\n\nx\n" {
		t.Errorf("after structured edit:\n%q", got)
	}
}

func TestParseKeepsRawDateText(t *testing.T) {
	src := "---\ntitle: A\ndate: '2025-12-28 14:16:39'\n---\n\nx\n"
	p := mustParse(t, src)
	if p.Date != "2025-12-28 14:16:39" {
		t.Errorf("Date = %q", p.Date)
	}
	assertRoundTrip(t, src)
}

func TestParseDateVariantsAreNotRewritten(t *testing.T) {
	for _, line := range []string{
		"date: 2025-12-28 14:16:39",
		"date: 2025-12-28T14:16:39",
		"date: 2025-12-28",
		"date: 2025-12-28 14:16",
		"date: 2025-12-28T14:16:39+08:00",
	} {
		src := "---\ntitle: A\n" + line + "\n---\n\nx\n"
		p := mustParse(t, src)
		if p.Date != strings.TrimPrefix(line, "date: ") {
			t.Errorf("%s: Date = %q", line, p.Date)
		}
		assertRoundTrip(t, src)
	}
}

func TestParseDraftFlag(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\npublished: false\n---\n\nx\n")
	if p.Published == nil || *p.Published {
		t.Errorf("Published = %v", p.Published)
	}
}

func TestParseWarnsAboutSingularAliases(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\ncategory: 技术\n---\n\nx\n")
	if !hasWarning(p, "category") {
		t.Errorf("Warnings = %#v", p.Warnings)
	}
}

func TestParseNullKnownFieldsAreAbsent(t *testing.T) {
	p := mustParse(t, "---\ntitle:\ntags:\ncategories:\ntoc:\n---\n\nx\n")
	if p.Title != "" || p.Tags != nil || p.Categories != nil || p.TOC != nil {
		t.Errorf("got %+v", p)
	}
	if len(p.Extra) != 0 {
		t.Errorf("Extra = %#v, want empty", p.Extra)
	}
}

func TestFenceVariants(t *testing.T) {
	// The closing fence must repeat the opening fence exactly.
	src := "----\ntitle: A\n----\nbody\n"
	if p := mustParse(t, src); p.Title != "A" || p.Body != "body\n" {
		t.Errorf("four dashes: %+v", p)
	}
	assertRoundTrip(t, src)

	// A shorter line inside does not close a four-dash block.
	src = "----\ntitle: A\n---\nx\n----\nbody\n"
	if p := mustParse(t, src); p.Title != "A" || p.Body != "body\n" {
		t.Errorf("shorter fence inside: %+v", p)
	}
	assertRoundTrip(t, src)

	// A longer line closes a three-dash block; the extra dash is content.
	src = "---\ntitle: A\n----\nbody\n"
	if p := mustParse(t, src); p.Title != "A" || p.Body != "-\nbody\n" {
		t.Errorf("longer closing fence: Title=%q Body=%q", p.Title, p.Body)
	}
	assertRoundTrip(t, src)

	// Text after the closing fence on the same line is content.
	src = "---\ntitle: A\n--- \nbody\n"
	if p := mustParse(t, src); p.Title != "A" || p.Body != " \nbody\n" {
		t.Errorf("trailing space: Title=%q Body=%q", p.Title, p.Body)
	}
	assertRoundTrip(t, src)

	// No newline at the end of the file.
	src = "---\ntitle: A\n---"
	if p := mustParse(t, src); p.Title != "A" || p.Body != "" {
		t.Errorf("no final newline: %+v", p)
	}
	assertRoundTrip(t, src)
}

func TestBytesRoundTripUnchanged(t *testing.T) {
	assertRoundTrip(t, realPost)
}

func TestBytesRoundTripPreservesCommentsAndBlankLines(t *testing.T) {
	src := `---
# 标题
title: A   # 行尾注释

# 关于标签
tags:
  - x
categories: [技术]
---

body
`
	assertRoundTrip(t, src)
}

func TestBytesAfterBodyEditKeepsFrontMatter(t *testing.T) {
	p := mustParse(t, realPost)
	p.Body = "\n新的一段。\n"
	got := mustBytes(t, p)
	wantHead := `---
title: 2025年终总结
description: '自己主观的总结一下就要结束的2025'
tags: ['芜杂心绪']
toc: true
date: 2025-12-28 14:16:39
categories:
    - 其他
    - 随笔
---
`
	if !strings.HasPrefix(got, wantHead) {
		t.Errorf("front matter changed:\n%s", got)
	}
	if !strings.HasSuffix(got, "\n新的一段。\n") {
		t.Errorf("body not written: %q", got)
	}
}

func TestBytesAfterKnownFieldEdit(t *testing.T) {
	p := mustParse(t, realPost)
	p.Title = "新的标题"
	p.Tags = []string{"Go", "面试"}
	p.TOC = boolPtr(false)
	got := mustBytes(t, p)

	if !strings.Contains(got, "title: 新的标题\n") {
		t.Errorf("title not updated:\n%s", got)
	}
	if !strings.Contains(got, "toc: false\n") {
		t.Errorf("toc not updated:\n%s", got)
	}
	if !strings.Contains(got, "tags: [Go, 面试]\n") {
		t.Errorf("tags not updated:\n%s", got)
	}
	// Untouched fields keep their original formatting.
	if !strings.Contains(got, "description: '自己主观的总结一下就要结束的2025'\n") {
		t.Errorf("description formatting lost:\n%s", got)
	}
	if !strings.Contains(got, "date: 2025-12-28 14:16:39\n") {
		t.Errorf("date formatting lost:\n%s", got)
	}
	if !strings.Contains(got, "categories:\n    - 其他\n    - 随笔\n") {
		t.Errorf("categories formatting lost:\n%s", got)
	}
	if strings.Count(got, "---") != 2 {
		t.Errorf("unexpected fences:\n%s", got)
	}

	p2 := mustParse(t, got)
	if p2.Title != "新的标题" || len(p2.Tags) != 2 || p2.TOC == nil || *p2.TOC {
		t.Errorf("re-parsed = %+v", p2)
	}
}

func TestBytesKeepsCommentsOnEditedFields(t *testing.T) {
	src := "---\n# about title\ntitle: A # tail\ntoc: true\n---\n\nx\n"
	p := mustParse(t, src)
	p.Title = "B"
	p.TOC = boolPtr(false)
	if got := mustBytes(t, p); got != "---\n# about title\ntitle: B # tail\ntoc: false\n---\n\nx\n" {
		t.Errorf("got %q", got)
	}
}

func TestBytesNoOpAssignmentIsByteExact(t *testing.T) {
	src := "---\ntitle: 'A'\ntags: [x]\n---\n\nx\n"
	p := mustParse(t, src)
	p.Title = "A"
	p.Tags = []string{"x"}
	assertRoundTrip(t, src)
	if got := mustBytes(t, p); got != src {
		t.Errorf("second write changed the file: %q", got)
	}
}

func TestBytesDateEditNormalizes(t *testing.T) {
	cases := map[string]string{
		"2026-03-04T05:06":      "2026-03-04 05:06:00",
		"2026-03-04 05:06":      "2026-03-04 05:06:00",
		"2026-03-04":            "2026-03-04 00:00:00",
		"2026-03-04 05:06:07":   "2026-03-04 05:06:07",
		"2026-03-04T05:06:07.9": "2026-03-04 05:06:07",
	}
	for in, want := range cases {
		p := mustParse(t, "---\ntitle: A\ndate: 2025-01-01 00:00:00\n---\n\nx\n")
		p.Date = in
		got := mustBytes(t, p)
		if !strings.Contains(got, "date: "+want+"\n") {
			t.Errorf("%q -> %q, want date: %s", in, got, want)
		}
		// js-yaml must read it back as a timestamp, not a string.
		if p2 := mustParse(t, got); p2.Date != want {
			t.Errorf("%q: re-parsed Date = %q", in, p2.Date)
		}
	}
}

func TestBytesDateWithUnknownFormatKeepsText(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\ndate: 2025-01-01 00:00:00\n---\n\nx\n")
	p.Date = "someday"
	if got := mustBytes(t, p); !strings.Contains(got, "date: someday\n") {
		t.Errorf("got %q", got)
	}
}

func TestBytesClearsStringFieldByRemovingKey(t *testing.T) {
	for _, field := range []string{"title", "description", "date"} {
		p := mustParse(t, realPost)
		switch field {
		case "title":
			p.Title = ""
		case "description":
			p.Description = ""
		case "date":
			p.Date = ""
		}
		got := mustBytes(t, p)
		if strings.Contains(got, field+":") {
			t.Errorf("%s still present:\n%s", field, got)
		}
		if p2 := mustParse(t, got); p2.Title != "" && field == "title" {
			t.Errorf("title = %q", p2.Title)
		}
	}
}

func TestBytesClearsListWithEmptyList(t *testing.T) {
	p := mustParse(t, realPost)
	p.Tags = []string{}
	p.Categories = []string{}
	got := mustBytes(t, p)
	if !strings.Contains(got, "tags: []\n") || !strings.Contains(got, "categories: []\n") {
		t.Errorf("got:\n%s", got)
	}
}

func TestBytesAddsNewFieldAtEnd(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\n---\n\nbody\n")
	if err := p.SetExtra("cover", "/images/a.png"); err != nil {
		t.Fatal(err)
	}
	if got := mustBytes(t, p); got != "---\ntitle: A\ncover: /images/a.png\n---\n\nbody\n" {
		t.Errorf("got %q", got)
	}
}

func TestBytesAddsKnownFieldAtEnd(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\n---\n\nbody\n")
	p.TOC = boolPtr(true)
	p.Categories = []string{"技术"}
	if got := mustBytes(t, p); got != "---\ntitle: A\ncategories:\n  - 技术\ntoc: true\n---\n\nbody\n" {
		t.Errorf("got %q", got)
	}
}

func TestBytesRemovesExtraField(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\ntop: true\n---\n\nbody\n")
	p.RemoveExtra("top")
	if got := mustBytes(t, p); got != "---\ntitle: A\n---\n\nbody\n" {
		t.Errorf("got %q", got)
	}
}

func TestSetExtraReplacesValue(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\ntop: true\n---\n\nbody\n")
	if err := p.SetExtra("top", "false"); err != nil {
		t.Fatal(err)
	}
	if got := mustBytes(t, p); got != "---\ntitle: A\ntop: false\n---\n\nbody\n" {
		t.Errorf("got %q", got)
	}
}

func TestSetExtraRejectsInvalidYAML(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\n---\n\nx\n")
	if err := p.SetExtra("bad", "[unclosed"); err == nil {
		t.Fatal("want error for invalid YAML value")
	}
	if err := p.SetExtra("bad", "a\nb"); err == nil {
		t.Fatal("want error for multiple values")
	}
	if len(p.Extra) != 0 {
		t.Errorf("Extra = %#v after rejected values", p.Extra)
	}
}

func TestSetExtraRejectsKnownField(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\n---\n\nx\n")
	if err := p.SetExtra("title", "B"); err == nil {
		t.Fatal("want error for a known field")
	}
}

func TestExtraValueAndKeys(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\ntop: true\ncover: /a.png\n---\n\nx\n")
	if got := p.ExtraValue("top"); got != "true" {
		t.Errorf("top = %q", got)
	}
	if got := p.ExtraValue("missing"); got != "" {
		t.Errorf("missing = %q", got)
	}
	if keys := p.ExtraKeys(); len(keys) != 2 || keys[0] != "top" || keys[1] != "cover" {
		t.Errorf("ExtraKeys = %#v", keys)
	}
}

func TestBytesRefusesMetadataWithoutFrontMatter(t *testing.T) {
	src := "# Hello\n"
	p := mustParse(t, src)
	p.Title = "Hello"
	if _, err := p.Bytes(); err == nil {
		t.Fatal("want error: a file without front matter must not gain fields silently")
	}
	assertRoundTrip(t, src)
	if err := p.EnableFrontMatter(); err != nil {
		t.Fatal(err)
	}
	if got := mustBytes(t, p); got != "---\ntitle: Hello\n---\n# Hello\n" {
		t.Errorf("got %q", got)
	}
}

func TestBytesCreatesFrontMatterWhenMissing(t *testing.T) {
	p := mustParse(t, "# Hello\n")
	if err := p.EnableFrontMatter(); err != nil {
		t.Fatal(err)
	}
	p.Title = "Hello"
	p.Description = "d"
	p.Date = "2026-01-02 03:04:05"
	p.Tags = []string{"a", "b"}
	p.Categories = []string{"技术", "Go"}
	p.TOC = boolPtr(true)
	if err := p.SetExtra("cover", "/a.png"); err != nil {
		t.Fatal(err)
	}
	want := "---\ntitle: Hello\ndescription: d\ndate: 2026-01-02 03:04:05\ntags: [a, b]\ncategories:\n  - 技术\n  - Go\ntoc: true\ncover: /a.png\n---\n# Hello\n"
	if got := mustBytes(t, p); got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestEnableFrontMatterIsIdempotent(t *testing.T) {
	p := mustParse(t, realPost)
	if err := p.EnableFrontMatter(); err != nil {
		t.Fatal(err)
	}
	assertRoundTrip(t, realPost)
}

func TestBytesDropsFencesWhenFrontMatterBecomesEmpty(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\n---\n\nbody\n")
	p.Title = ""
	if got := mustBytes(t, p); got != "\nbody\n" {
		t.Errorf("got %q", got)
	}
}

func TestBytesQuotesAmbiguousStrings(t *testing.T) {
	p := mustParse(t, "---\ntitle: A\n---\n\nx\n")
	p.Title = "true"
	if err := p.SetExtra("n", "123"); err != nil {
		t.Fatal(err)
	}
	p2 := mustParse(t, mustBytes(t, p))
	if p2.Title != "true" {
		t.Errorf("Title = %q, want string \"true\"", p2.Title)
	}
	if got := p2.ExtraValue("n"); got != "123" {
		t.Errorf("n = %q, want string \"123\"", got)
	}
}

func TestBytesPreservesTrailingBlankLineInFrontMatter(t *testing.T) {
	src := "---\ntitle: A\n\n---\n\nbody\n"
	p := mustParse(t, src)
	p.Title = "B"
	if got := mustBytes(t, p); got != "---\ntitle: B\n\n---\n\nbody\n" {
		t.Errorf("got %q", got)
	}
}

func TestBytesIsRepeatable(t *testing.T) {
	p := mustParse(t, realPost)
	p.Title = "B"
	p.Tags = []string{"x"}
	first := mustBytes(t, p)
	if second := mustBytes(t, p); second != first {
		t.Errorf("second write differs:\n%q\n%q", first, second)
	}
	p.Title = "2025年终总结"
	p.Tags = []string{"芜杂心绪"}
	if got := mustBytes(t, p); got != realPost {
		t.Errorf("reverting the fields did not restore the file:\n%q", got)
	}
}

func TestRealPostsRoundTrip(t *testing.T) {
	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Skipf("no fixtures: %v", err)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("testdata", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		p, err := Parse(raw)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		out, err := p.Bytes()
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		if string(out) != string(raw) {
			t.Errorf("%s: round trip changed the file", e.Name())
		}
		if p.Title == "" || p.Date == "" {
			t.Errorf("%s: Title=%q Date=%q", e.Name(), p.Title, p.Date)
		}
		n++
	}
	if n == 0 {
		t.Fatal("no fixtures found")
	}
}

// TestCorpusRoundTrip checks every post of a real blog, read-only. Set
// INKDESK_TEST_BLOG to the blog root to enable it.
func TestCorpusRoundTrip(t *testing.T) {
	root := os.Getenv("INKDESK_TEST_BLOG")
	if root == "" {
		t.Skip("set INKDESK_TEST_BLOG to a blog root to run this")
	}
	entries, err := os.ReadDir(filepath.Join(root, "source", "_posts"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, "source", "_posts", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		p, err := Parse(raw)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		out, err := p.Bytes()
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		if string(out) != string(raw) {
			t.Errorf("%s: round trip changed the file", e.Name())
		}
		n++
	}
	t.Logf("%d posts round-tripped", n)
}

func boolPtr(b bool) *bool { return &b }

func TestTOMLFrontMatterRoundTrip(t *testing.T) {
	raw := "+++\n# keep me\ntitle = \"Old\"\ndate = 2024-05-06T07:08:09+08:00\ntags = [\"go\", \"hugo\"]\ncategories = [\"技术\"]\ndraft = true\ncustom = 3\n+++\n\nBody text.\n"
	opts := Options{HiddenKey: "draft", HiddenValue: true}
	p, err := ParseWith([]byte(raw), opts)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Old" || p.Published == nil || *p.Published {
		t.Fatalf("parsed = %+v pub=%v", p, p.Published)
	}
	if got := NormalizeDate(p.Date); got != "2024-05-06 07:08:09" {
		t.Errorf("date = %q (raw %q)", got, p.Date)
	}
	if len(p.Tags) != 2 || p.Tags[0] != "go" || len(p.Categories) != 1 {
		t.Errorf("tags/cats = %v %v", p.Tags, p.Categories)
	}
	foundCustom := false
	for _, e := range p.Extra {
		if e.Key == "custom" {
			foundCustom = true
		}
	}
	if !foundCustom {
		t.Errorf("extra = %+v", p.Extra)
	}
	p.Title = "New Title"
	p.Tags = []string{"go"}
	visible := true
	p.Published = &visible
	p.Body = "\nChanged body.\n"
	out, err := p.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	for _, want := range []string{"+++\n", "# keep me", `title = "New Title"`, `draft = false`, `tags = ["go"]`, "custom = 3", "Changed body."} {
		if !strings.Contains(text, want) {
			t.Errorf("output missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "published") {
		t.Errorf("published key leaked into TOML front matter:\n%s", text)
	}
	p2, err := ParseWith(out, opts)
	if err != nil {
		t.Fatalf("reparse: %v\n%s", err, text)
	}
	if p2.Title != "New Title" || p2.Published == nil || !*p2.Published {
		t.Errorf("reparsed = %+v", p2)
	}
}

func TestDraftDialectOnYAML(t *testing.T) {
	opts := Options{HiddenKey: "draft", HiddenValue: true}
	p, err := ParseWith([]byte("---\ntitle: Hidden\ndraft: true\n---\nbody\n"), opts)
	if err != nil {
		t.Fatal(err)
	}
	if p.Published == nil || *p.Published {
		t.Fatalf("draft:true should read as hidden, got %v", p.Published)
	}
	visible := true
	p.Published = &visible
	out, err := p.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "draft: false") || strings.Contains(string(out), "published") {
		t.Errorf("written front matter:\n%s", out)
	}
	p2, err := ParseWith(out, opts)
	if err != nil {
		t.Fatal(err)
	}
	if p2.Published == nil || !*p2.Published {
		t.Errorf("published after write = %v", p2.Published)
	}
}

func TestNormalizeDateWithTimezone(t *testing.T) {
	cases := map[string]string{
		"2024-05-06T07:08:09+08:00": "2024-05-06 07:08:09",
		"2024-05-06T07:08:09Z":      "2024-05-06 07:08:09",
		"2024-05-06":                "2024-05-06 00:00:00",
	}
	for in, want := range cases {
		if got := NormalizeDate(in); got != want {
			t.Errorf("NormalizeDate(%q) = %q, want %q", in, got, want)
		}
	}
}
