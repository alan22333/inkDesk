package service

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alan22333/inkdesk/internal/settings"
)

func TestConfigList(t *testing.T) {
	a, _ := newTestApp(t)
	files, err := a.config.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %d, want site + theme", len(files))
	}
	byID := map[string]ConfigFile{}
	for _, f := range files {
		byID[f.Schema.ID] = f
	}
	site := byID["site"]
	if !site.Exists || site.Schema.File != "_config.yml" {
		t.Errorf("site = %+v", site.Schema)
	}
	val := map[string]any{}
	for _, v := range site.Values {
		val[strings.Join(v.Path, ".")] = v.Value
	}
	if val["title"] != "Hello there! I'm alan" {
		t.Errorf("title = %v", val["title"])
	}
	if val["render_drafts"] != false {
		t.Errorf("render_drafts = %v", val["render_drafts"])
	}
	if val["per_page"] != float64(10) {
		t.Errorf("per_page = %v", val["per_page"])
	}
	skip, ok := val["skip_render"].([]string)
	if !ok || len(skip) != 2 {
		t.Errorf("skip_render = %#v", val["skip_render"])
	}

	theme := byID["theme"]
	tval := map[string]any{}
	for _, v := range theme.Values {
		tval[strings.Join(v.Path, ".")] = v.Value
	}
	if tval["scheme"] != "Muse" {
		t.Errorf("scheme = %v", tval["scheme"])
	}
	menu, ok := tval["menu"].([]Pair)
	if !ok || len(menu) != 5 || menu[0].Key != "home" || menu[4].Key != "archives" {
		t.Errorf("menu = %#v", tval["menu"])
	}
	if c := theme.Comments["sidebar.position"]; !strings.Contains(c, "侧边栏位置") {
		t.Errorf("comment for sidebar.position = %q", c)
	}
}

func diffLines(t *testing.T, before, after string) []string {
	t.Helper()
	b := strings.Split(before, "\n")
	c := strings.Split(after, "\n")
	if len(b) != len(c) {
		return []string{"<line count changed>", "", ""}
	}
	var diff []string
	for i := range b {
		if b[i] != c[i] {
			diff = append(diff, c[i])
		}
	}
	return diff
}

func TestConfigSetValueTypes(t *testing.T) {
	a, root := newTestApp(t)
	const cfgFile = "_config.yml"
	before := readFile(t, root, cfgFile)

	// String.
	if _, err := a.config.SetValue("site", []string{"title"}, "新的标题"); err != nil {
		t.Fatal(err)
	}
	after := readFile(t, root, cfgFile)
	diff := diffLines(t, before, after)
	if len(diff) != 1 || diff[0] != "title: 新的标题" {
		t.Errorf("diff = %v", diff)
	}
	before = after

	// Bool.
	if _, err := a.config.SetValue("site", []string{"render_drafts"}, true); err != nil {
		t.Fatal(err)
	}
	after = readFile(t, root, cfgFile)
	diff = diffLines(t, before, after)
	if len(diff) != 1 || diff[0] != "render_drafts: true" {
		t.Errorf("diff = %v", diff)
	}
	before = after

	// Number.
	if _, err := a.config.SetValue("site", []string{"per_page"}, float64(20)); err != nil {
		t.Fatal(err)
	}
	after = readFile(t, root, cfgFile)
	diff = diffLines(t, before, after)
	if len(diff) != 1 || diff[0] != "per_page: 20" {
		t.Errorf("diff = %v", diff)
	}
	before = after

	// List: the block list stays a block list.
	if _, err := a.config.SetValue("site", []string{"skip_render"}, []any{"only.md"}); err != nil {
		t.Fatal(err)
	}
	after = readFile(t, root, cfgFile)
	if !strings.Contains(after, "skip_render:\n  - only.md\n") {
		t.Errorf("skip_render section:\n%s", after)
	}

	// Nested number.
	if _, err := a.config.SetValue("site", []string{"index_generator", "per_page"}, float64(5)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readFile(t, root, cfgFile), "  per_page: 5\n") {
		t.Error("index_generator.per_page not updated")
	}

	// Unknown path and wrong type are reported.
	if _, err := a.config.SetValue("site", []string{"nope"}, "x"); errCode(err) != "config.field" {
		t.Errorf("err = %v", err)
	}
	if _, err := a.config.SetValue("site", []string{"render_drafts"}, "not a bool"); errCode(err) != "config.value" {
		t.Errorf("err = %v", err)
	}
}

func TestConfigSetMapPreservesOrder(t *testing.T) {
	a, root := newTestApp(t)
	before := readFile(t, root, "themes/next/_config.yml")
	pairs := []any{
		map[string]any{"key": "home", "value": "/ || fa fa-home"},
		map[string]any{"key": "about", "value": "/about/ || fa fa-user"},
		map[string]any{"key": "tags", "value": "/tags/ || fa fa-tags"},
		map[string]any{"key": "categories", "value": "/categories/ || fa fa-th"},
		map[string]any{"key": "archives", "value": "/archives/ || fa fa-archive"},
		map[string]any{"key": "links", "value": "/links/ || fa fa-link"},
	}
	if _, err := a.config.SetValue("theme", []string{"menu"}, pairs); err != nil {
		t.Fatal(err)
	}
	after := readFile(t, root, "themes/next/_config.yml")
	want := "menu:\n  home: / || fa fa-home\n  about: /about/ || fa fa-user\n  tags: /tags/ || fa fa-tags\n  categories: /categories/ || fa fa-th\n  archives: /archives/ || fa fa-archive\n  links: /links/ || fa fa-link\n"
	if !strings.Contains(after, want) {
		t.Errorf("menu block:\n%s", after[strings.Index(after, "menu:")-40:strings.Index(after, "menu_settings")])
	}
	// The rest of the file is untouched.
	i1 := strings.Index(before, "menu:")
	i2 := strings.Index(after, "menu:")
	if before[:i1] != after[:i2] {
		t.Error("text before menu changed")
	}
	if before[strings.Index(before, "menu_settings"):] != after[strings.Index(after, "menu_settings"):] {
		t.Error("text after menu changed")
	}
}

func TestConfigSaveRaw(t *testing.T) {
	a, root := newTestApp(t)
	const cfgFile = "_config.yml"
	before := readFile(t, root, cfgFile)

	if _, err := a.config.SaveRaw("site", "title: [unclosed\n"); errCode(err) != "config.yaml" {
		t.Fatalf("err = %v", err)
	}
	if readFile(t, root, cfgFile) != before {
		t.Error("invalid raw save changed the file")
	}
	if _, err := a.config.SaveRaw("site", "- just\n- a list\n"); errCode(err) != "config.yaml" {
		t.Errorf("non-mapping root accepted: %v", err)
	}

	// A real edit: change the title in the raw text.
	edited := strings.Replace(before, "title: Hello there! I'm alan", "title: Raw Title", 1)
	cf, err := a.config.SaveRaw("site", edited)
	if err != nil {
		t.Fatal(err)
	}
	if readFile(t, root, cfgFile) != edited {
		t.Error("file content differs from the raw text")
	}
	for _, v := range cf.Values {
		if len(v.Path) == 1 && v.Path[0] == "title" && v.Value != "Raw Title" {
			t.Errorf("value not refreshed: %v", v.Value)
		}
	}
}

func TestPreviewStatusWithoutServer(t *testing.T) {
	a, _ := newTestApp(t)
	st := a.previewStatus()
	if st.Running || st.URL != "" {
		t.Errorf("status = %+v", st)
	}
}

// previewStatus is a test helper around the preview state.
func (a *testApp) previewStatus() PreviewInfo { return NewPreviewService(a.core).PreviewStatus() }

func TestPreviewStartWithoutDepsExplainsNpmInstall(t *testing.T) {
	a, _ := newTestApp(t)
	_, err := NewPreviewService(a.core).StartPreview(0, false)
	if err == nil {
		t.Fatal("want error when hexo dependencies are missing")
	}
	if !strings.Contains(err.Error(), "npm install") {
		t.Errorf("err = %v, want a hint to run npm install", err)
	}
}

func TestImageSaveLocal(t *testing.T) {
	a, root := newTestApp(t)
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("fake png"))
	got, err := a.images.SaveImage(data, "screenshot.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.URL, "/images/") || !strings.HasSuffix(got.URL, "/screenshot.png") {
		t.Errorf("URL = %q", got.URL)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(got.Path))); err != nil {
		t.Errorf("image file missing: %v", err)
	}

	// A custom local dir from settings applies.
	if err := a.app.UpdateSettings(settings.ImageSettings{Provider: "local", LocalDir: "uploads"}, "zh", ""); err != nil {
		t.Fatal(err)
	}
	got2, err := a.images.SaveImage(data, "a.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got2.URL, "/uploads/") {
		t.Errorf("URL = %q", got2.URL)
	}
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func TestDeployFlow(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	a, root := newTestApp(t)

	// Not a repository yet: Status explains that instead of failing.
	st, err := a.deploy.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.IsRepo || st.Message != "not-a-repo" {
		t.Errorf("status = %+v", st)
	}
	if _, err := a.deploy.Commit("x"); errCode(err) != "git.not_a_repo" {
		t.Errorf("err = %v", err)
	}

	// Initialise a repository with a bare remote and the initial commit.
	remote := filepath.Join(t.TempDir(), "remote.git")
	gitRun(t, t.TempDir(), "init", "--bare", "-b", "main", remote)
	gitRun(t, root, "init", "-b", "main")
	gitRun(t, root, "config", "user.name", "Test")
	gitRun(t, root, "config", "user.email", "test@example.com")
	writeFile(t, root, ".gitignore", "public/\nnode_modules/\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-m", "init")
	gitRun(t, root, "remote", "add", "origin", remote)
	gitRun(t, root, "push", "-u", "origin", "main")

	st, err = a.deploy.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !st.IsRepo || st.Branch != "main" || st.Upstream != "origin/main" || len(st.Files) != 0 {
		t.Errorf("status = %+v", st)
	}
	if len(st.Commits) == 0 || st.Commits[0].Subject != "init" {
		t.Errorf("Commits = %+v", st.Commits)
	}

	// Modify a post through the post service, then deploy it.
	d, err := a.posts.Get("source/_posts/hello.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.posts.Save(SavePostRequest{Path: d.Path, ContentHash: d.ContentHash, Title: d.Title, Date: d.Date, TOC: d.TOC, Body: "\nnew line 1\nnew line 2\n"}); err != nil {
		t.Fatal(err)
	}

	st, err = a.deploy.Status()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) != 1 {
		t.Fatalf("Files = %+v", st.Files)
	}
	f := st.Files[0]
	if f.Path != "source/_posts/hello.md" || f.Work != "M" || f.Staged || f.Added == 0 {
		t.Errorf("file = %+v", f)
	}

	// Diff shows the change.
	patch, err := a.deploy.Diff(f.Path, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(patch.Text, "+new line 1") {
		t.Errorf("patch = %q", patch.Text)
	}

	// Commit with nothing staged explains what to do.
	if _, err := a.deploy.Commit("msg"); errCode(err) != "git.nothing_to_commit" {
		t.Errorf("err = %v", err)
	}

	st, err = a.deploy.Stage([]string{f.Path})
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Files) != 1 || !st.Files[0].Staged || st.Files[0].Index != "M" {
		t.Errorf("after stage: %+v", st.Files)
	}
	st, err = a.deploy.Unstage([]string{f.Path})
	if err != nil {
		t.Fatal(err)
	}
	if st.Files[0].Staged {
		t.Errorf("after unstage: %+v", st.Files)
	}
	if _, err := a.deploy.Stage([]string{f.Path}); err != nil {
		t.Fatal(err)
	}
	sha, err := a.deploy.Commit("更新 hello")
	if err != nil {
		t.Fatal(err)
	}
	if len(sha) < 7 {
		t.Errorf("sha = %q", sha)
	}
	st, _ = a.deploy.Status()
	if len(st.Files) != 0 || st.Ahead != 1 {
		t.Errorf("after commit: files=%v ahead=%d", st.Files, st.Ahead)
	}
	out, err := a.deploy.Push()
	if err != nil {
		t.Fatal(err)
	}
	if out == "" {
		t.Error("push output is empty")
	}
	st, _ = a.deploy.Status()
	if st.Ahead != 0 {
		t.Errorf("Ahead after push = %d", st.Ahead)
	}
	if err := a.deploy.Fetch(); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateSettingsAppearance(t *testing.T) {
	a, _ := newTestApp(t)
	img := settings.ImageSettings{Provider: "local", LocalDir: "images"}
	if err := a.app.UpdateSettings(img, "zh", "light"); err != nil {
		t.Fatal(err)
	}
	if got := a.st.Get().Appearance; got != "light" {
		t.Errorf("Appearance = %q, want light", got)
	}
	// Passing "" keeps the stored value; unknown values are rejected.
	if err := a.app.UpdateSettings(img, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := a.st.Get().Appearance; got != "light" {
		t.Errorf("Appearance after empty update = %q, want light", got)
	}
	if err := a.app.UpdateSettings(img, "", "sepia"); errCode(err) != "settings.appearance" {
		t.Errorf("err = %v, want settings.appearance", err)
	}
	if err := a.app.UpdateSettings(img, "fr", "light"); errCode(err) != "settings.language" {
		t.Errorf("err = %v, want settings.language", err)
	}
}

func TestImageReadSiteImage(t *testing.T) {
	a, root := newTestApp(t)
	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0}
	writeBytes := func(rel string, data []byte) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeBytes("source/images/2026/12/pic.png", png)
	writeBytes("source/images/a b.png", png)
	writeBytes("public/assets/logo.png", png)
	writeBytes("source/notes.txt", []byte("plain text"))

	got, err := a.images.ReadImage("/images/2026/12/pic.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Errorf("data URL = %.40q", got)
	}
	if got, err := a.images.ReadImage("/images/a%20b.png?v=1"); err != nil || !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Errorf("escaped path: %v %q", err, got)
	}
	if _, err := a.images.ReadImage("/assets/logo.png"); err != nil {
		t.Errorf("public dir fallback: %v", err)
	}
	if _, err := a.images.ReadImage("/notes.txt"); errCode(err) != "image.type" {
		t.Errorf("non-image err = %v", err)
	}
	for _, bad := range []string{"/images/none.png", "../etc/passwd", "/../../etc/passwd"} {
		if _, err := a.images.ReadImage(bad); err == nil {
			t.Errorf("ReadImage(%q) succeeded, want error", bad)
		}
	}
}

func TestAddMenuItem(t *testing.T) {
	a, _ := newTestApp(t)
	before, err := a.config.List()
	if err != nil {
		t.Fatal(err)
	}
	var themeRaw string
	for _, f := range before {
		if f.Schema.ID == "theme" {
			themeRaw = f.Raw
		}
	}
	f, err := a.config.AddMenuItem("新的页面", "/新的页面/ || fa fa-file")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.Raw, "新的页面: /新的页面/ || fa fa-file") {
		t.Errorf("raw after AddMenuItem:\n%s", f.Raw)
	}
	// Every original line survives in order; only the new pair is inserted.
	for _, line := range strings.Split(strings.TrimRight(themeRaw, "\n"), "\n") {
		if !strings.Contains(f.Raw, line) {
			t.Errorf("original line lost: %q", line)
		}
	}
	var menu []Pair
	for _, v := range f.Values {
		if strings.Join(v.Path, ".") == "menu" {
			menu, _ = v.Value.([]Pair)
		}
	}
	found := false
	for _, p := range menu {
		if p.Key == "新的页面" && p.Value == "/新的页面/ || fa fa-file" {
			found = true
		}
	}
	if !found {
		t.Errorf("menu values = %#v", menu)
	}
	if _, err := a.config.AddMenuItem("新的页面", "/again/ || fa fa-file"); err == nil {
		t.Error("duplicate menu key accepted")
	} else if se, ok := err.(*Error); !ok || se.Code != "config.menu.exists" {
		t.Errorf("duplicate err = %v", err)
	}
	if _, err := a.config.AddMenuItem("bad: name", "/x/ || fa fa-file"); err == nil {
		t.Error("key with colon accepted")
	}
}

func TestImageReadRelativeToPost(t *testing.T) {
	a, root := newTestApp(t)
	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0}
	writeBytes := func(rel string, data []byte) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeBytes("source/_posts/sibling.png", png)
	writeBytes("source/_posts/hello/asset.png", png)
	writeBytes("source/images/root.png", png)
	writeBytes("source/_posts/notes.txt", []byte("plain text"))

	const post = "source/_posts/hello.md"
	for _, ref := range []string{"./sibling.png", "sibling.png", "./asset.png?v=2", "images/root.png", "/images/root.png"} {
		got, err := a.images.ReadImageFrom(post, ref)
		if err != nil {
			t.Errorf("ReadImageFrom(%q): %v", ref, err)
			continue
		}
		if !strings.HasPrefix(got, "data:image/png;base64,") {
			t.Errorf("ReadImageFrom(%q) = %.40q", ref, got)
		}
	}
	if _, err := a.images.ReadImageFrom(post, "./notes.txt"); errCode(err) != "image.type" {
		t.Errorf("non-image err = %v", err)
	}
	for _, bad := range []string{"../../../etc/passwd", "./missing.png"} {
		if _, err := a.images.ReadImageFrom(post, bad); err == nil {
			t.Errorf("ReadImageFrom(%q) succeeded, want error", bad)
		}
	}
}

func TestCloseHooks(t *testing.T) {
	a, _ := newTestApp(t)
	finished, aborted := 0, 0
	requested := 0
	a.core.SetCloseHooks(func() { requested++ }, func() { finished++ }, func() { aborted++ })
	a.app.FinishClose()
	a.app.AbortClose()
	if finished != 1 || aborted != 1 || requested != 0 {
		t.Errorf("hooks: finished=%d aborted=%d requested=%d", finished, aborted, requested)
	}
	// nil hooks must be harmless (tests and headless runs).
	a.core.SetCloseHooks(nil, nil, nil)
	a.app.FinishClose()
	a.app.AbortClose()
}
