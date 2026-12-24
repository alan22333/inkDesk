package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alan22333/inkdesk/internal/settings"
)

const b64PNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

func newAppForRoot(t *testing.T, root string) *testApp {
	t.Helper()
	st, err := settings.Open(filepath.Join(t.TempDir(), "cfg"))
	if err != nil {
		t.Fatal(err)
	}
	core := NewCore(st)
	a := &testApp{
		core:   core,
		app:    NewAppService(core),
		posts:  NewPostService(core),
		config: NewConfigService(core),
		deploy: NewDeployService(core),
		images: NewImageService(core),
		st:     st,
	}
	if _, err := a.app.OpenSite(root); err != nil {
		t.Fatal(err)
	}
	return a
}

func mustWrite(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHugoSiteFlow(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "hugo.toml", "# site config\nbaseURL = \"https://hugo.example/\"\ntitle = \"Old Title\"\ntheme = \"ananke\"\n[params]\n  author = \"Alan\"\n")
	mustWrite(t, root, "content/posts/hello.md", "---\ntitle: Hello\ndate: 2024-05-06T07:08:09+08:00\ndraft: false\n---\n\nHello body.\n")
	mustWrite(t, root, "content/posts/toml-draft.md", "+++\n# keep this comment\ntitle = \"TOML Draft\"\ndate = 2024-05-07T08:00:00+08:00\ndraft = true\ntags = [\"go\"]\n+++\n\nDraft body.\n")
	mustWrite(t, root, "content/about.md", "---\ntitle: About\n---\n\nAbout page.\n")
	mustWrite(t, root, "archetypes/default.md", "---\ntitle: \"{{ .Title }}\"\ndate: {{ .Date }}\n---\n\n")
	mustWrite(t, root, "themes/ananke/hugo.toml", "name = \"ananke\"\n")

	a := newAppForRoot(t, root)
	site, err := a.app.CurrentSite()
	if err != nil || site == nil {
		t.Fatalf("CurrentSite: %v", err)
	}
	if site.Engine != "hugo" {
		t.Fatalf("Engine = %q, want hugo", site.Engine)
	}
	if site.SiteURL != "https://hugo.example" {
		t.Errorf("SiteURL = %q", site.SiteURL)
	}

	list, err := a.posts.List()
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]PostSummary{}
	for _, p := range list {
		byPath[p.Path] = p
	}
	if len(list) != 3 {
		t.Fatalf("List = %d entries: %+v", len(list), list)
	}
	if _, ok := byPath["content/posts/hello.md"]; !ok {
		t.Errorf("missing post row; got %v", byPath)
	}
	draft, ok := byPath["content/posts/toml-draft.md"]
	if !ok {
		t.Fatalf("missing TOML front matter post; got %v", byPath)
	}
	if draft.Title != "TOML Draft" || draft.Published == nil || *draft.Published {
		t.Errorf("draft summary = %+v", draft)
	}
	if page, ok := byPath["content/about.md"]; !ok || !page.Page || page.Draft {
		t.Errorf("page row = %+v (ok=%v)", page, ok)
	}
	// Posts folder must not be listed twice as pages.
	if byPath["content/posts/hello.md"].Page {
		t.Error("post was also marked as a page")
	}

	// Edit the TOML-front-matter draft and publish it via the toggle.
	detail, err := a.posts.Get("content/posts/toml-draft.md")
	if err != nil {
		t.Fatal(err)
	}
	visible := true
	updated, err := a.posts.Save(SavePostRequest{
		Path: detail.Path, ContentHash: detail.ContentHash, Title: "TOML Published",
		Date: detail.Date, Tags: detail.Tags, TOC: detail.TOC, Published: &visible, Extra: detail.Extra, Body: "\nPublished body.\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Published == nil || !*updated.Published {
		t.Errorf("after save published = %v", updated.Published)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "content", "posts", "toml-draft.md"))
	text := string(raw)
	for _, want := range []string{"+++", "# keep this comment", `title = "TOML Published"`, "draft = false", "Published body."} {
		if !strings.Contains(text, want) {
			t.Errorf("file after save missing %q:\n%s", want, text)
		}
	}

	// TOML config editing keeps comments and other keys.
	files, err := a.config.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 1 || files[0].Schema.ID != "site" || files[0].Schema.File != "hugo.toml" || files[0].Error != "" {
		t.Fatalf("config list = %+v", files)
	}
	var themeReadOnly bool
	for _, f := range files {
		if f.Schema.ID == "theme" && f.Schema.ReadOnly && f.Schema.File == "themes/ananke/hugo.toml" {
			themeReadOnly = true
		}
	}
	if !themeReadOnly {
		t.Errorf("theme read-only schema missing: %+v", files)
	}
	cf, err := a.config.SetValue("site", []string{"title"}, "New Title")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf.Raw, "# site config") || !strings.Contains(cf.Raw, `title = "New Title"`) || !strings.Contains(cf.Raw, "baseURL = \"https://hugo.example/\"") {
		t.Errorf("config after set:\n%s", cf.Raw)
	}
	if _, err := a.config.SaveRaw("site", "title = \n"); errCode(err) != "config.toml" {
		t.Errorf("invalid TOML raw err = %v", err)
	}

	// Images go under static/images and resolve back for the preview.
	stored, err := a.images.SaveImage("data:image/png;base64,"+b64PNG, "shot.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored.URL, "/images/") || !strings.HasPrefix(stored.Path, "static/images/") {
		t.Errorf("stored = %+v", stored)
	}
	if _, err := a.images.ReadImage(stored.URL); err != nil {
		t.Errorf("ReadImage(%s): %v", stored.URL, err)
	}

	// Creating posts and pages uses Hugo paths.
	if _, err := a.posts.Create(CreatePostRequest{Title: "New Post", Layout: "post"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "New Draft", Layout: "draft"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "content", "posts", "new-draft.md")); err != nil {
		t.Errorf("draft file missing: %v", err)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "Contact", Layout: "page"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "content", "contact.md")); err != nil {
		t.Errorf("page file missing: %v", err)
	}
}

func TestJekyllSiteFlow(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "_config.yml", "title: My Jekyll\nurl: https://example.com\nbaseurl: \"\"\npermalink: pretty\n")
	mustWrite(t, root, "Gemfile", "source 'https://rubygems.org'\ngem 'jekyll'\n")
	mustWrite(t, root, "_posts/2024-01-02-hello.md", "---\ntitle: Hello\ndate: 2024-01-02 10:00:00\ncategories: [Tech]\n---\n\nHello Jekyll.\n")
	mustWrite(t, root, "_drafts/idea.md", "---\ntitle: Idea\ndate: 2024-03-04 10:00:00\nlayout: post\n---\n\nDraft idea.\n")
	mustWrite(t, root, "about.md", "---\ntitle: About\nlayout: page\n---\n\nAbout Jekyll.\n")
	mustWrite(t, root, "_layouts/default.html", "<html></html>")
	mustWrite(t, root, "index.md", "---\ntitle: Home\n---\n\nHome.\n")

	a := newAppForRoot(t, root)
	site, _ := a.app.CurrentSite()
	if site == nil || site.Engine != "jekyll" {
		t.Fatalf("Engine = %v", site)
	}
	list, err := a.posts.List()
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]PostSummary{}
	for _, p := range list {
		paths[p.Path] = p
	}
	for _, want := range []string{"_posts/2024-01-02-hello.md", "_drafts/idea.md", "about.md", "index.md"} {
		if _, ok := paths[want]; !ok {
			t.Errorf("List missing %q; got %v", want, paths)
		}
	}
	if len(list) != 4 {
		t.Errorf("List has %d entries, want 4: %v", len(list), paths)
	}
	if got := paths["_posts/2024-01-02-hello.md"].URL; got != "/tech/2024/01/02/hello/" {
		t.Errorf("post URL = %q", got)
	}
	if got := paths["about.md"].URL; got != "/about.html" {
		t.Errorf("page URL = %q", got)
	}

	// Publish adds the date prefix; unpublish strips it again.
	pub, err := a.posts.Publish("_drafts/idea.md")
	if err != nil {
		t.Fatal(err)
	}
	if pub.Path != "_posts/2024-03-04-idea.md" || pub.Draft {
		t.Errorf("published = %+v", pub)
	}
	if _, err := os.Stat(filepath.Join(root, "_posts", "2024-03-04-idea.md")); err != nil {
		t.Errorf("published file missing: %v", err)
	}
	un, err := a.posts.Unpublish("_posts/2024-03-04-idea.md")
	if err != nil {
		t.Fatal(err)
	}
	if un.Path != "_drafts/idea.md" || !un.Draft {
		t.Errorf("unpublished = %+v", un)
	}

	// Images live at the site root under images/.
	stored, err := a.images.SaveImage("data:image/png;base64,"+b64PNG, "pic.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored.URL, "/images/") || !strings.HasPrefix(stored.Path, "images/") {
		t.Errorf("stored = %+v", stored)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(stored.Path))); err != nil {
		t.Errorf("image file missing: %v", err)
	}

	// Create post/draft/page.
	if _, err := a.posts.Create(CreatePostRequest{Title: "Fresh Post", Layout: "post"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "Fresh Draft", Layout: "draft"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "_drafts", "fresh-draft.md")); err != nil {
		t.Errorf("draft missing: %v", err)
	}

	// Config form is the YAML site config.
	files, err := a.config.List()
	if err != nil || len(files) != 1 || files[0].Schema.File != "_config.yml" {
		t.Fatalf("config files = %+v, %v", files, err)
	}
	if _, err := a.config.SetValue("site", []string{"title"}, "Renamed"); err != nil {
		t.Fatal(err)
	}
}

func TestDocusaurusSiteFlow(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "package.json", `{"name":"site","dependencies":{"@docusaurus/core":"^3.0.0"}}`)
	mustWrite(t, root, "docusaurus.config.js", "module.exports = { url: 'https://docs.example', baseUrl: '/' };\n")
	mustWrite(t, root, "blog/2024-01-02-hello.md", "---\ntitle: Hello\ndate: 2024-01-02 10:00:00\ndraft: false\n---\n\nHello Docusaurus.\n")
	mustWrite(t, root, "blog/draft.md", "---\ntitle: Draft Post\ndate: 2024-02-03 10:00:00\ndraft: true\n---\n\nDraft body.\n")

	a := newAppForRoot(t, root)
	site, _ := a.app.CurrentSite()
	if site == nil || site.Engine != "docusaurus" {
		t.Fatalf("Engine = %v", site)
	}
	list, _ := a.posts.List()
	byPath := map[string]PostSummary{}
	for _, p := range list {
		byPath[p.Path] = p
	}
	draft := byPath["blog/draft.md"]
	if draft.Title != "Draft Post" || draft.Published == nil || *draft.Published {
		t.Errorf("draft summary = %+v", draft)
	}
	if pub := byPath["blog/2024-01-02-hello.md"]; pub.Published != nil && !*pub.Published {
		t.Errorf("published flag wrong: %+v", pub)
	}

	// Publishing via the toggle writes draft: false.
	detail, err := a.posts.Get("blog/draft.md")
	if err != nil {
		t.Fatal(err)
	}
	visible := true
	if _, err := a.posts.Save(SavePostRequest{Path: detail.Path, ContentHash: detail.ContentHash, Title: detail.Title, Date: detail.Date, Tags: detail.Tags, TOC: detail.TOC, Published: &visible, Extra: detail.Extra, Body: detail.Body}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "blog", "draft.md"))
	if !strings.Contains(string(raw), "draft: false") {
		t.Errorf("file after publish:\n%s", raw)
	}

	// The JS config is exposed read-only.
	if files, err := a.config.List(); err != nil || len(files) != 1 || !files[0].Schema.ReadOnly {
		t.Errorf("config list = %+v, %v", files, err)
	}
	// Pages are React components; creating a Markdown page is rejected.
	if _, err := a.posts.Create(CreatePostRequest{Title: "Page", Layout: "page"}); errCode(err) != "post.create" {
		t.Errorf("page create err = %v", err)
	}
	if _, err := a.posts.Create(CreatePostRequest{Title: "New Post", Layout: "post"}); err != nil {
		t.Fatal(err)
	}
	stored, err := a.images.SaveImage("data:image/png;base64,"+b64PNG, "x.png")
	if err != nil || !strings.HasPrefix(stored.Path, "static/images/") || !strings.HasPrefix(stored.URL, "/images/") {
		t.Errorf("stored = %+v, %v", stored, err)
	}
}

func TestHugoContentRootNotDuplicated(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "hugo.toml", "baseURL = \"https://x/\"\n")
	mustWrite(t, root, "content/hello.md", "---\ntitle: Hello\n---\n\nbody\n")
	a := newAppForRoot(t, root)
	list, err := a.posts.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Path != "content/hello.md" || list[0].Page {
		t.Errorf("List = %+v", list)
	}
}

func TestVitePressAstroEleventyFlows(t *testing.T) {
	cases := []struct {
		id       string
		files    map[string]string
		postFrag string
	}{
		{
			id: "vitepress",
			files: map[string]string{
				"package.json":                            `{"devDependencies":{"vitepress":"^1.0.0"}}`,
				"docs/.vitepress/config.ts":               "export default {}\n",
				"docs/posts/hello.md":                     "---\ntitle: Hello VP\n---\n\nbody\n",
				"docs/index.md":                           "---\ntitle: Home\n---\n\nhome\n",
				"node_modules/vitepress/bin/vitepress.js": "// cli\n",
			},
			postFrag: "docs/posts/",
		},
		{
			id: "astro",
			files: map[string]string{
				"package.json":                `{"dependencies":{"astro":"^4.0.0"}}`,
				"astro.config.mjs":            "export default { site: 'https://astro.example' };\n",
				"src/content/blog/hello.md":   "---\ntitle: Hello Astro\n---\n\nbody\n",
				"src/pages/about.md":          "---\ntitle: About\n---\n\nabout\n",
				"node_modules/astro/astro.js": "// cli\n",
			},
			postFrag: "src/content/blog/",
		},
		{
			id: "eleventy",
			files: map[string]string{
				"package.json":                        `{"devDependencies":{"@11ty/eleventy":"^2.0.0"}}`,
				".eleventy.js":                        "module.exports = function () {};\n",
				"src/posts/hello.md":                  "---\ntitle: Hello 11ty\n---\n\nbody\n",
				"src/about.md":                        "---\ntitle: About\n---\n\nabout\n",
				"node_modules/@11ty/eleventy/cmd.cjs": "// cli\n",
			},
			postFrag: "src/posts/",
		},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			root := t.TempDir()
			for rel, content := range tc.files {
				mustWrite(t, root, rel, content)
			}
			a := newAppForRoot(t, root)
			site, err := a.app.CurrentSite()
			if err != nil || site == nil || site.Engine != tc.id {
				t.Fatalf("site = %+v, %v", site, err)
			}
			list, err := a.posts.List()
			if err != nil || len(list) == 0 {
				t.Fatalf("List = %+v, %v", list, err)
			}
			files, err := a.config.List()
			if err != nil || len(files) != 1 || !files[0].Schema.ReadOnly {
				t.Errorf("config List = %+v, %v", files, err)
			}
			created, err := a.posts.Create(CreatePostRequest{Title: "New Post", Slug: "new-one", Layout: "post"})
			if err != nil || !strings.HasPrefix(created.Path, tc.postFrag) {
				t.Errorf("Create = %+v, %v", created, err)
			}
			stored, err := a.images.SaveImage("data:image/png;base64,"+b64PNG, "pic.png")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := a.images.ReadImage(stored.URL); err != nil {
				t.Errorf("ReadImage(%s) = %v", stored.URL, err)
			}
		})
	}
}
