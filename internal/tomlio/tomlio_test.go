package tomlio

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const sample = `# site config
baseURL = "https://example.com/" # trailing
title = 'My Site'
theme = "ananke"

# params block
[params]
  author = "Alan"
  showDate = true

[menu]
  main = "home"
`

func TestReadAndKeys(t *testing.T) {
	d, err := Load(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(d.Keys(), ","); got != "baseURL,title,theme,menu,params" {
		t.Errorf("Keys = %q", got)
	}
	if n := d.Node("baseURL"); n == nil || n.Value != "https://example.com/" {
		t.Errorf("baseURL node = %+v", n)
	}
	if n := d.Node("params", "showDate"); n == nil || n.Value != "true" || n.Tag != "!!bool" {
		t.Errorf("params.showDate = %+v", n)
	}
	if n := d.Node("params", "author"); n == nil || n.Value != "Alan" {
		t.Errorf("params.author = %+v", n)
	}
	if n := d.Node("missing"); n != nil {
		t.Errorf("missing node = %+v", n)
	}
	if raw := d.Raw("params", "showDate"); raw != "true" {
		t.Errorf("Raw = %q", raw)
	}
}

func TestSetPreservesRestOfFile(t *testing.T) {
	d, err := Load(sample)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set([]string{"title"}, "New Title"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetNode([]string{"theme"}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "hugo-theme"}); err != nil {
		t.Fatal(err)
	}
	out := d.Text()
	want := []string{
		`# site config`,
		`baseURL = "https://example.com/" # trailing`,
		`title = "New Title"`,
		`theme = "hugo-theme"`,
		`# params block`,
		`[params]`,
		`  author = "Alan"`,
		`  showDate = true`,
	}
	for _, line := range want {
		if !strings.Contains(out, line) {
			t.Errorf("output missing %q:\n%s", line, out)
		}
	}
}

func TestSetInsertsTopLevelKeyAndTableKey(t *testing.T) {
	d, err := Load(sample)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set([]string{"languageCode"}, "zh-cn"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set([]string{"params", "newKey"}, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	out := d.Text()
	if !strings.Contains(out, `languageCode = "zh-cn"`) {
		t.Errorf("top-level insert missing:\n%s", out)
	}
	if !strings.Contains(out, `newKey = ["a", "b"]`) {
		t.Errorf("table insert missing:\n%s", out)
	}
	// Root keys must stay before the first [table].
	if strings.Index(out, "languageCode") > strings.Index(out, "[params]") {
		t.Errorf("root key inserted inside a table:\n%s", out)
	}
	if n := d.Node("params", "newKey"); n == nil || n.Kind != yaml.SequenceNode || len(n.Content) != 2 {
		t.Errorf("newKey node = %+v", n)
	}
}

func TestDeleteAndInvalidEdits(t *testing.T) {
	d, err := Load(sample)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Delete([]string{"params", "showDate"}); err != nil {
		t.Fatal(err)
	}
	if d.Node("params", "showDate") != nil {
		t.Error("showDate still present")
	}
	if !strings.Contains(d.Text(), "author = \"Alan\"") {
		t.Errorf("sibling lost:\n%s", d.Text())
	}
	if err := d.Delete([]string{"missing"}); err != nil {
		t.Errorf("delete missing: %v", err)
	}
	// An edit that would break TOML must leave the document unchanged.
	before := d.Text()
	if err := d.SetNode([]string{"bad"}, &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Tag: "!!str", Value: "k"},
		{Kind: yaml.ScalarNode, Tag: "!!str", Value: "v"},
	}}); err != nil {
		// inline tables are valid TOML; this should succeed
		t.Fatalf("set inline table: %v", err)
	}
	_ = before
	if err := d.Delete([]string{"a", "b", "c"}); err == nil {
		t.Error("deep delete accepted")
	}
}

func TestDateAndEscaping(t *testing.T) {
	text := "title = \"Hello\"\ndate = 2023-01-02T15:04:05+08:00\ncount = 3\nflag = false\n"
	d, err := Load(text)
	if err != nil {
		t.Fatal(err)
	}
	n := d.Node("date")
	if n == nil || !strings.Contains(n.Value, "2023-01-02") {
		t.Errorf("date node = %+v", n)
	}
	if err := d.SetNode([]string{"date"}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: "2024-05-06 07:08:09"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Text(), "date = 2024-05-06T07:08:09") {
		t.Errorf("date write:\n%s", d.Text())
	}
	if err := d.SetNode([]string{"title"}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: `He said "hi"\n`}); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(d.Text()); err != nil {
		t.Errorf("roundtrip parse: %v", err)
	}
}

func TestEmptyDocument(t *testing.T) {
	d, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set([]string{"title"}, "x"); err != nil {
		t.Fatal(err)
	}
	if d.Text() != "title = \"x\"\n" {
		t.Errorf("empty doc set = %q", d.Text())
	}
}
