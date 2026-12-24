package service

import (
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alan22333/inkdesk/internal/settings"
)

// TestE2ECopy exercises the whole service layer against a throwaway copy of a
// real Hexo blog. Prepare one with:
//
//	git clone /path/to/blog $INKDESK_E2E_DIR/my-blog
//	ln -s /path/to/blog/node_modules $INKDESK_E2E_DIR/my-blog/node_modules
//	git init --bare $INKDESK_E2E_DIR/origin.git
//	git -C $INKDESK_E2E_DIR/my-blog remote set-url origin $INKDESK_E2E_DIR/origin.git
//	git -C $INKDESK_E2E_DIR/my-blog push -u origin main
//
// The test is opt-in so the normal suite never needs Node, Hexo or network.
func TestE2ECopy(t *testing.T) {
	dir := os.Getenv("INKDESK_E2E_DIR")
	if dir == "" {
		t.Skip("set INKDESK_E2E_DIR to run the end-to-end service test")
	}
	root := filepath.Join(dir, "my-blog")
	if _, err := os.Stat(filepath.Join(root, "node_modules")); err != nil {
		t.Skipf("copy is missing node_modules: %v", err)
	}
	t.Setenv("INKDESK_NO_TRASH", "1")

	st, err := settings.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	core := NewCore(st)
	app := NewAppService(core)
	posts := NewPostService(core)
	config := NewConfigService(core)
	preview := NewPreviewService(core)
	deploy := NewDeployService(core)
	images := NewImageService(core)
	t.Cleanup(func() { _ = preview.StopPreview() })

	info, err := app.OpenSite(root)
	if err != nil {
		t.Fatal(err)
	}
	if info.Engine != "hexo" {
		t.Fatalf("engine = %q, want hexo", info.Engine)
	}
	t.Logf("opened %s: site=%s posts=%s theme=%s issues=%v", info.Name, info.Paths.SiteConfig, info.Paths.Posts, info.Paths.ThemeConfig, info.Issues)

	// 1. The list reads the whole corpus.
	list, err := posts.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 50 {
		t.Fatalf("expected a full corpus, got %d posts", len(list))
	}
	t.Logf("listed %d posts", len(list))

	// Pick a post whose file ends with a newline so a body append cannot
	// legitimately rewrite its last line.
	var rel string
	for _, p := range list {
		if p.Draft || p.Broken != "" || !strings.HasPrefix(p.Path, "source/_posts/") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p.Path)))
		if err != nil || !strings.HasSuffix(string(b), "\n") {
			continue
		}
		rel = p.Path
		break
	}
	if rel == "" {
		t.Fatal("no suitable post with a trailing newline found")
	}
	t.Logf("editing %s", rel)
	det, err := posts.Get(rel)
	if err != nil {
		t.Fatalf("get %s: %v", rel, err)
	}
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	fmBefore := frontMatterBlock(t, string(before))

	// 2. Saving only the body leaves every front matter byte alone.
	marker := "\n<!-- inkdesk e2e marker -->\n"
	if _, err := posts.Save(SavePostRequest{
		Path: det.Path, ContentHash: det.ContentHash,
		Title: det.Title, Description: det.Description, Date: det.Date,
		Tags: det.Tags, Categories: det.Categories, TOC: det.TOC, Published: det.Published,
		Extra: det.Extra, Body: det.Body + marker,
	}); err != nil {
		t.Fatalf("save body: %v", err)
	}
	after, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	if got := frontMatterBlock(t, string(after)); got != fmBefore {
		t.Fatalf("front matter changed:\n--- before ---\n%s\n--- after ---\n%s", fmBefore, got)
	}
	if !strings.HasSuffix(string(after), marker) {
		t.Fatalf("body edit missing from saved file")
	}
	if changed := gitOut(t, root, "-c", "core.quotepath=false", "diff", "--name-only"); changed != rel {
		t.Fatalf("expected only %s modified, git says:\n%s", rel, changed)
	}
	// A pure append must not delete any line.
	if removed := diffRemovedLines(gitOut(t, root, "diff", "--", rel)); len(removed) > 0 {
		t.Fatalf("append-only edit removed lines: %q", removed)
	}

	// 3. A form-level config edit rewrites one line and keeps the comments.
	cfgFiles, err := config.List()
	if err != nil {
		t.Fatal(err)
	}
	var siteFile *ConfigFile
	for i := range cfgFiles {
		if cfgFiles[i].Schema.ID == "site" {
			siteFile = &cfgFiles[i]
		}
	}
	if siteFile == nil || len(siteFile.Values) == 0 {
		t.Fatalf("no site config in List(): %+v", cfgFiles)
	}
	siteBefore, err := os.ReadFile(filepath.Join(root, "_config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	newTitle := "InkDesk E2E " + time.Now().Format("150405")
	if _, err := config.SetValue("site", []string{"title"}, newTitle); err != nil {
		t.Fatalf("set title: %v", err)
	}
	siteAfter, err := os.ReadFile(filepath.Join(root, "_config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	numstat := gitOut(t, root, "diff", "--numstat", "--", "_config.yml")
	if numstat != "1\t1\t_config.yml" {
		t.Fatalf("expected a one-line change in _config.yml, got numstat %q\ndiff:\n%s", numstat, gitOut(t, root, "diff", "--", "_config.yml"))
	}
	if got, want := commentLines(string(siteAfter)), commentLines(string(siteBefore)); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("comment lines changed after config edit")
	}
	if !strings.Contains(string(siteAfter), "title: "+newTitle) {
		t.Fatalf("new title not written to _config.yml")
	}
	var themeFile *ConfigFile
	for i := range cfgFiles {
		if cfgFiles[i].Schema.ID == "theme" {
			themeFile = &cfgFiles[i]
		}
	}
	if themeFile == nil {
		t.Fatalf("NexT theme schema missing from List()")
	}
	if len(themeFile.Schema.Groups) == 0 || themeFile.Raw == "" {
		t.Fatalf("theme config has no schema groups or raw text")
	}
	t.Logf("theme config: %d groups, %d bytes raw", len(themeFile.Schema.Groups), len(themeFile.Raw))

	// 4. Build the site with the real Hexo toolchain.
	res, err := preview.Build(false)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if !res.OK {
		t.Fatalf("build failed: exit=%d hint=%s\n%s", res.ExitCode, res.Hint, res.Output)
	}
	if _, err := os.Stat(filepath.Join(root, "public", "index.html")); err != nil {
		t.Fatalf("public/index.html missing after build: %v", err)
	}
	t.Logf("build ok in %d ms", res.DurationMs)

	// 5. Preview server answers HTTP, then stops cleanly.
	pv, err := preview.StartPreview(0, false)
	if err != nil {
		t.Fatalf("start preview: %v", err)
	}
	if !pv.Running || pv.URL == "" || pv.Port == 0 {
		t.Fatalf("preview not running: %+v", pv)
	}
	resp, err := http.Get(pv.URL)
	if err != nil {
		t.Fatalf("GET %s: %v", pv.URL, err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("preview returned %d", resp.StatusCode)
	}
	if len(body) == 0 {
		t.Fatalf("preview returned an empty page")
	}
	t.Logf("preview at %s served %d bytes; title present=%v", pv.URL, len(body), strings.Contains(string(body), newTitle))
	if err := preview.StopPreview(); err != nil {
		t.Fatalf("stop preview: %v", err)
	}
	if st := preview.PreviewStatus(); st.Running {
		t.Fatalf("preview still running after stop: %+v", st)
	}

	// 6. Rename preview warns about the URL change without touching disk.
	rp, err := posts.PreviewRename(RenameRequest{Path: rel, NewName: "inkdesk-renamed"})
	if err != nil {
		t.Fatal(err)
	}
	if rp.Problem != "" || rp.Exists {
		t.Fatalf("unexpected rename problem: %+v", rp)
	}
	if !rp.URLKnown || !rp.URLChanged || rp.OldURL == rp.NewURL {
		t.Fatalf("expected a URL-change warning, got %+v", rp)
	}
	if rp.NewPath != "source/_posts/inkdesk-renamed.md" {
		t.Fatalf("new path = %q", rp.NewPath)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rp.NewPath))); err == nil {
		t.Fatalf("PreviewRename created the new file")
	}
	t.Logf("rename preview: %s -> %s", rp.OldURL, rp.NewURL)

	// 7. Create a post from the scaffold, then delete it again.
	title := "InkDesk E2E " + time.Now().Format("150405")
	created, err := posts.Create(CreatePostRequest{Title: title, Layout: "post"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	createdAbs := filepath.Join(root, filepath.FromSlash(created.Path))
	raw, err := os.ReadFile(createdAbs)
	if err != nil {
		t.Fatalf("created file missing: %v", err)
	}
	if !strings.Contains(string(raw), "title: "+title) {
		t.Fatalf("created post has wrong front matter:\n%s", raw)
	}
	if _, err := posts.Delete(created.Path); err != nil {
		t.Fatalf("delete created post: %v", err)
	}
	if _, err := os.Stat(createdAbs); !os.IsNotExist(err) {
		t.Fatalf("deleted post still exists: %v", err)
	}

	// 7a. Pages (layout "page") live in their own folder, can be edited,
	// renamed as a folder and deleted again.
	page, err := posts.Create(CreatePostRequest{Title: "InkDesk E2E 页面 " + time.Now().Format("150405"), Layout: "page"})
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	if !page.Page || page.Draft || !strings.HasPrefix(page.Path, info.Paths.SourceDir+"/") || !strings.HasSuffix(page.Path, "/index.md") {
		t.Fatalf("created page = %+v", page)
	}
	if page.URL == "" || !strings.HasSuffix(page.URL, "/") || page.URL == "/" {
		t.Fatalf("page URL = %q", page.URL)
	}
	pd, err := posts.Get(page.Path)
	if err != nil {
		t.Fatalf("get page: %v", err)
	}
	if _, err := posts.Save(SavePostRequest{
		Path: pd.Path, ContentHash: pd.ContentHash, Title: pd.Title, Date: pd.Date, TOC: pd.TOC,
		Body: "# 页面\n\n页面正文\n",
	}); err != nil {
		t.Fatalf("save page: %v", err)
	}
	rpp, err := posts.PreviewRename(RenameRequest{Path: page.Path, NewName: "inkdesk-e2e-page"})
	if err != nil {
		t.Fatalf("preview page rename: %v", err)
	}
	wantNew := path.Join(path.Dir(path.Dir(page.Path)), "inkdesk-e2e-page", "index.md")
	if rpp.NewPath != wantNew || !rpp.URLChanged || !rpp.URLKnown || !strings.HasSuffix(rpp.NewURL, "/inkdesk-e2e-page/") {
		t.Fatalf("page rename preview = %+v (want new path %s)", rpp, wantNew)
	}
	moved, err := posts.Rename(RenameRequest{Path: page.Path, NewName: "inkdesk-e2e-page"})
	if err != nil {
		t.Fatalf("rename page: %v", err)
	}
	if moved.Path != wantNew || !moved.Page {
		t.Fatalf("renamed page = %+v", moved)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path.Dir(page.Path)))); !os.IsNotExist(err) {
		t.Fatalf("old page folder still exists after rename: %v", err)
	}
	if _, err := posts.Delete(moved.Path); err != nil {
		t.Fatalf("delete page: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path.Dir(moved.Path)))); !os.IsNotExist(err) {
		t.Fatalf("page folder still exists after delete: %v", err)
	}
	t.Logf("page lifecycle: %s -> %s", page.Path, rpp.NewURL)

	// 7b. Pasting an image stores it under the site's image folder.
	pngURL := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="
	stored, err := images.SaveImage(pngURL, "e2e 截图.png")
	if err != nil {
		t.Fatalf("save image: %v", err)
	}
	if !strings.HasPrefix(stored.URL, "/images/") {
		t.Fatalf("image url = %q", stored.URL)
	}
	imgAbs := filepath.Join(root, filepath.FromSlash(stored.Path))
	if _, err := os.Stat(imgAbs); err != nil {
		t.Fatalf("stored image missing at %s: %v", imgAbs, err)
	}
	_ = os.Remove(imgAbs) // keep the working tree clean for the deploy step
	t.Logf("image stored at %s -> %s", stored.Path, stored.URL)

	// 8. Commit and push to the bare remote.
	status, err := deploy.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !status.IsRepo {
		t.Fatalf("not a repo: %s", status.Message)
	}
	diff, err := deploy.Diff(rel, false)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if !strings.Contains(diff.Text, "inkdesk e2e marker") {
		t.Fatalf("diff does not show the body edit:\n%s", diff.Text)
	}
	staged, err := deploy.Stage([]string{rel, "_config.yml"})
	if err != nil {
		t.Fatalf("stage: %v", err)
	}
	for _, f := range staged.Files {
		if (f.Path == rel || f.Path == "_config.yml") && !f.Staged {
			t.Fatalf("%s not staged after Stage()", f.Path)
		}
	}
	msg := "e2e: verify services " + time.Now().Format("15:04:05")
	sha, err := deploy.Commit(msg)
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	pushOut, err := deploy.Push()
	if err != nil {
		t.Fatalf("push: %v\n%s", err, pushOut)
	}
	remoteHead := gitOut(t, filepath.Join(dir, "origin.git"), "rev-parse", "main")
	if remoteHead != sha {
		t.Fatalf("remote main = %s, want %s", remoteHead, sha)
	}
	if err := deploy.Fetch(); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	after2, err := deploy.Status()
	if err != nil {
		t.Fatal(err)
	}
	if len(after2.Files) != 0 {
		t.Fatalf("working tree not clean after commit: %+v", after2.Files)
	}
	t.Logf("committed %s and pushed to the bare remote", sha[:7])
}

func frontMatterBlock(t *testing.T, s string) string {
	t.Helper()
	if !strings.HasPrefix(s, "---\n") {
		t.Fatalf("no front matter at the start of the file")
	}
	rest := s[4:]
	i := strings.Index(rest, "\n---\n")
	if i < 0 {
		t.Fatalf("front matter closing fence not found")
	}
	return s[:4+i+5]
}

func commentLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			out = append(out, strings.TrimRight(l, " \t"))
		}
	}
	return out
}

func diffRemovedLines(patch string) []string {
	var out []string
	for _, l := range strings.Split(patch, "\n") {
		if strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "---") {
			out = append(out, l)
		}
	}
	return out
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}
