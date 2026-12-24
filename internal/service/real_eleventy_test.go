package service

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRealEleventyBuildAndPreview(t *testing.T) {
	dir := os.Getenv("INKDESK_REAL_ELEVENTY_DIR")
	if dir == "" {
		t.Skip("set INKDESK_REAL_ELEVENTY_DIR to an Eleventy project with node_modules to run")
	}
	a := newAppForRoot(t, dir)
	site, err := a.app.CurrentSite()
	if err != nil || site == nil || site.Engine != "eleventy" {
		t.Fatalf("site = %+v, %v", site, err)
	}
	pv := NewPreviewService(a.core)
	res, err := pv.Build(false)
	if err != nil || !res.OK {
		t.Fatalf("build = %+v, %v", res, err)
	}
	info, err := pv.StartPreview(0, false)
	if err != nil {
		t.Fatal(err)
	}
	defer pv.StopPreview()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(info.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "11ty Real") {
		t.Errorf("preview status=%d body=%s", resp.StatusCode, body)
	}
}
