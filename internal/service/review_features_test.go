package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHealthCheck(t *testing.T) {
	a, root := newTestApp(t)
	// Make the permalink depend on the front matter title so two posts can
	// collide on the same URL.
	cfg := readFile(t, root, "_config.yml")
	cfg = strings.Replace(cfg, "permalink: :year/:month/:day/:title/", "permalink: :year/:month/:day/:post_title/", 1)
	writeFile(t, root, "_config.yml", cfg)
	writeFile(t, root, "source/images/ok.png", "tiny")
	writeFile(t, root, "source/images/big.png", strings.Repeat("x", healthLargeImage+10))
	writeFile(t, root, "source/_posts/code.md", `---
title: Code
description: code sample
date: 2024-01-01 00:00:00
---

`+"```md\n![x](./missing-in-code.png)\n[dead](./missing-in-code.md)\n```\n"+`
Inline `+"`![y](./missing-inline.png)`"+`.

![](/images/ok.png)

![big](/images/big.png)

![](./missing.png)

[rel-dead](./missing-relative.md)

[ext](https://example.com/nope)
`)
	writeFile(t, root, "source/_posts/future.md", `---
title: Future
description: future post
date: 2099-01-01 00:00:00
tags: [Go]
---

hello
`)
	writeFile(t, root, "source/_posts/no-title.md", `---
date: 2024-02-02 00:00:00
description: no title
---

body
`)
	writeFile(t, root, "source/_posts/dup-a.md", `---
title: Same
date: 2024-03-04 05:06:07
description: a
tags: [go]
---
a
`)
	writeFile(t, root, "source/_posts/dup-b.md", `---
title: Same
date: 2024-03-04 05:06:07
description: b
---
b
`)

	report, err := a.posts.HealthCheck()
	if err != nil {
		t.Fatal(err)
	}
	find := func(code, target string) []HealthIssue {
		var out []HealthIssue
		for _, it := range report.Issues {
			if it.Code == code && (target == "" || it.Target == target) {
				out = append(out, it)
			}
		}
		return out
	}
	if len(find("missingImage", "./missing.png")) != 1 {
		t.Errorf("missingImage for ./missing.png not reported: %+v", report.Issues)
	}
	if got := find("missingImage", "./missing-in-code.png"); len(got) != 0 {
		t.Errorf("code fence image was reported: %+v", got)
	}
	if got := find("missingImage", "./missing-inline.png"); len(got) != 0 {
		t.Errorf("inline code image was reported: %+v", got)
	}
	if got := find("largeImage", "/images/big.png"); len(got) != 1 || got[0].Size <= healthLargeImage {
		t.Errorf("largeImage = %+v", got)
	}
	if got := find("missingAlt", "/images/ok.png"); len(got) != 1 {
		t.Errorf("missingAlt = %+v", got)
	}
	if got := find("missingAlt", "/images/big.png"); len(got) != 0 {
		t.Errorf("image with alt was reported as missingAlt: %+v", got)
	}
	if got := find("brokenLink", "./missing-relative.md"); len(got) != 1 {
		t.Errorf("brokenLink = %+v", got)
	}
	if got := find("brokenLink", "./missing-in-code.md"); len(got) != 0 {
		t.Errorf("code fence link was reported: %+v", got)
	}
	if got := find("futureDate", ""); len(got) == 0 {
		t.Errorf("futureDate not reported")
	}
	if got := find("missingTitle", ""); len(got) == 0 {
		t.Errorf("missingTitle not reported")
	}
	if got := find("duplicateUrl", ""); len(got) != 1 || !strings.Contains(got[0].Detail, "dup-a.md") {
		t.Errorf("duplicateUrl issues = %+v", got)
	}
	if got := find("duplicateTag", "Go"); len(got) != 1 {
		t.Errorf("duplicateTag Go = %+v", got)
	}
	if got := find("duplicateTag", "go"); len(got) != 1 {
		t.Errorf("duplicateTag go = %+v", got)
	}
	if report.Errors+report.Warnings+report.Infos != len(report.Issues) {
		t.Errorf("counts %d+%d+%d != %d", report.Errors, report.Warnings, report.Infos, len(report.Issues))
	}
	if len(report.Issues) > 0 && report.Issues[0].Severity != severityError {
		t.Errorf("issues not sorted by severity: first = %+v", report.Issues[0])
	}
	if report.Posts == 0 || report.Images == 0 || report.Links == 0 {
		t.Errorf("stats = posts %d images %d links %d", report.Posts, report.Images, report.Links)
	}
}

func TestVerifyURLs(t *testing.T) {
	a, _ := newTestApp(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<html><head><title>Alpha Blog</title></head><body>ok</body></html>")
		case "/post":
			_, _ = io.WriteString(w, "<html><head><title>Hello &amp; World | Alpha Blog</title></head></html>")
		case "/mismatch":
			_, _ = io.WriteString(w, "<title>Other Page</title>")
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "not found")
		case "/old":
			http.Redirect(w, r, "/post", http.StatusFound)
		}
	}))
	defer srv.Close()

	results, err := a.app.VerifyURLs([]VerifyTarget{
		{Label: "site", URL: srv.URL + "/"},
		{Label: "post", URL: srv.URL + "/post", Title: "Hello & World"},
		{Label: "wrong", URL: srv.URL + "/mismatch", Title: "Hello"},
		{Label: "missing", URL: srv.URL + "/missing"},
		{Label: "old", URL: srv.URL + "/old", Title: "Hello & World"},
		{Label: "bad", URL: "ftp://example.com/x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 6 {
		t.Fatalf("results = %d", len(results))
	}
	byLabel := map[string]VerifyResult{}
	for _, r := range results {
		byLabel[r.Label] = r
	}
	if r := byLabel["site"]; !r.OK || r.Status != 200 || r.ErrorCode != "" {
		t.Errorf("site = %+v", r)
	}
	if r := byLabel["post"]; !r.OK || !r.TitleMatch || r.FoundTitle != "Hello & World | Alpha Blog" {
		t.Errorf("post = %+v", r)
	}
	if r := byLabel["wrong"]; r.OK || r.TitleMatch || r.ErrorCode != "title" {
		t.Errorf("wrong = %+v", r)
	}
	if r := byLabel["missing"]; r.OK || r.Status != 404 || r.ErrorCode != "http" {
		t.Errorf("missing = %+v", r)
	}
	if r := byLabel["old"]; !r.OK || r.Status != 200 || r.FinalURL != srv.URL+"/post" || !r.TitleMatch {
		t.Errorf("old = %+v", r)
	}
	if r := byLabel["bad"]; r.OK || r.ErrorCode != "invalid" {
		t.Errorf("bad = %+v", r)
	}
}

func TestScheduledPublishing(t *testing.T) {
	a, root := newTestApp(t)
	draft := "source/_drafts/my-draft.md"
	// A future schedule stays pending and is listed.
	list, err := a.posts.SchedulePost(draft, time.Now().Add(time.Hour).UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Path != draft || list[0].Title != "My Draft" {
		t.Fatalf("schedule = %+v", list)
	}
	run, err := a.posts.ProcessScheduled()
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Published) != 0 || len(run.Scheduled) != 1 {
		t.Fatalf("future run = %+v", run)
	}
	if _, err := a.posts.UnschedulePost(draft); err != nil {
		t.Fatal(err)
	}
	if list, _ := a.posts.Schedules(); len(list) != 0 {
		t.Fatalf("after unschedule = %+v", list)
	}

	// A due draft is moved to the posts folder through the normal publish flow.
	if _, err := a.posts.SchedulePost(draft, time.Now().Add(-time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	run, err = a.posts.ProcessScheduled()
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Published) != 1 || run.Published[0].NewPath != "source/_posts/my-draft.md" {
		t.Fatalf("published run = %+v", run)
	}
	if _, err := os.Stat(filepath.Join(root, "source/_posts/my-draft.md")); err != nil {
		t.Errorf("published file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, draft)); !os.IsNotExist(err) {
		t.Errorf("draft file still exists: %v", err)
	}
	if list, _ := a.posts.Schedules(); len(list) != 0 {
		t.Errorf("schedule not cleared: %+v", list)
	}

	// A post that is already public is just dropped from the schedule.
	if _, err := a.posts.SchedulePost("source/_posts/hello.md", time.Now().Add(-time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	run, err = a.posts.ProcessScheduled()
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Published) != 0 || len(run.Scheduled) != 0 || len(run.Failed) != 0 {
		t.Fatalf("already-public run = %+v", run)
	}
}

func TestScheduledHiddenFrontMatter(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "hugo.toml", "baseURL = \"https://hugo.example/\"\ntitle = \"Hugo Site\"\n")
	mustWrite(t, root, "content/posts/hidden.md", "---\ntitle: Hidden Post\ndate: 2024-05-07T08:00:00+08:00\ndraft: true\n---\n\nHidden body.\n")
	a := newAppForRoot(t, root)
	if _, err := a.posts.SchedulePost("content/posts/hidden.md", time.Now().Add(-time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	run, err := a.posts.ProcessScheduled()
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Published) != 1 || run.Published[0].NewPath != "content/posts/hidden.md" {
		t.Fatalf("run = %+v", run)
	}
	raw, err := os.ReadFile(filepath.Join(root, "content/posts/hidden.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "draft: false") {
		t.Errorf("draft flag not cleared:\n%s", raw)
	}
	d, err := a.posts.Get("content/posts/hidden.md")
	if err != nil {
		t.Fatal(err)
	}
	if d.Published == nil || !*d.Published {
		t.Errorf("post still hidden: %+v", d.Published)
	}
}

func TestSnippets(t *testing.T) {
	a, _ := newTestApp(t)
	list, err := a.app.Snippets()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("seed snippets = %+v", list)
	}
	kinds := map[string]bool{}
	for _, s := range list {
		kinds[s.Kind] = true
	}
	if !kinds[snippetKindSnippet] || !kinds[snippetKindTemplate] {
		t.Errorf("seed kinds = %v", kinds)
	}

	out, err := a.app.SaveSnippet(Snippet{Name: "Callout", Kind: snippetKindSnippet, Content: "> **提示**："})
	if err != nil {
		t.Fatal(err)
	}
	var created *Snippet
	for i := range out {
		if out[i].Name == "Callout" {
			created = &out[i]
		}
	}
	if created == nil || created.ID == "" || created.CreatedAt == 0 {
		t.Fatalf("created snippet = %+v", out)
	}
	createdAt := created.CreatedAt

	out, err = a.app.SaveSnippet(Snippet{ID: created.ID, Name: "Callout 2", Kind: "invalid", Content: "changed"})
	if err != nil {
		t.Fatal(err)
	}
	var updated *Snippet
	for i := range out {
		if out[i].ID == created.ID {
			updated = &out[i]
		}
	}
	if updated == nil || updated.Name != "Callout 2" || updated.Kind != snippetKindSnippet || updated.Content != "changed" || updated.CreatedAt != createdAt {
		t.Fatalf("updated snippet = %+v", updated)
	}
	if _, err := a.app.SaveSnippet(Snippet{Name: "   "}); err == nil {
		t.Error("empty name accepted")
	}
	out, err = a.app.DeleteSnippet(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("after delete = %+v", out)
	}
	if _, err := os.Stat(filepath.Join(a.st.Dir(), "snippets.json")); err != nil {
		t.Errorf("snippet file missing: %v", err)
	}
	a2 := NewAppService(a.core)
	if again, err := a2.Snippets(); err != nil || len(again) != 2 {
		t.Errorf("reload snippets = %+v, %v", again, err)
	}
}

func TestCorruptScheduleAndSnippetFilesRecover(t *testing.T) {
	a, _ := newTestApp(t)
	schedPath := filepath.Join(a.st.Dir(), "schedules.json")
	if err := os.WriteFile(schedPath, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if list, err := a.posts.Schedules(); err != nil || len(list) != 0 {
		t.Fatalf("Schedules after corrupt file = %+v, %v", list, err)
	}
	if _, err := os.Stat(schedPath + ".bak"); err != nil {
		t.Errorf("corrupt schedule file not kept: %v", err)
	}

	snipPath := filepath.Join(a.st.Dir(), "snippets.json")
	if err := os.WriteFile(snipPath, []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if list, err := a.app.Snippets(); err != nil || len(list) != 2 {
		t.Fatalf("Snippets after corrupt file = %+v, %v", list, err)
	}
	if _, err := os.Stat(snipPath + ".bak"); err != nil {
		t.Errorf("corrupt snippets file not kept: %v", err)
	}
}
