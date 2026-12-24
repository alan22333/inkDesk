package service

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRealDocusaurusBuildAndPreview(t *testing.T) {
	dir := os.Getenv("INKDESK_REAL_DOCUSAURUS_DIR")
	if dir == "" {
		t.Skip("set INKDESK_REAL_DOCUSAURUS_DIR to a Docusaurus project with node_modules to run")
	}
	a := newAppForRoot(t, dir)
	site, err := a.app.CurrentSite()
	if err != nil || site == nil || site.Engine != "docusaurus" {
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
	client := &http.Client{Timeout: 10 * time.Second}
	var resp *http.Response
	for i := 0; i < 20; i++ {
		resp, err = client.Get(info.URL)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "Docusaurus Real") {
		t.Errorf("preview status=%d body=%s", resp.StatusCode, body[:min(500, len(body))])
	}
}
