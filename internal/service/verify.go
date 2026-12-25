package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

const (
	verifyMaxTargets = 20
	verifyBodyLimit  = 512 << 10
	verifyTimeout    = 12 * time.Second
)

// VerifyTarget is one live URL to check after a push.
type VerifyTarget struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Title string `json:"title,omitempty"` // expected page title, optional
}

// VerifyResult is the outcome for one VerifyTarget.
type VerifyResult struct {
	Label      string `json:"label"`
	URL        string `json:"url"`
	FinalURL   string `json:"finalUrl,omitempty"`
	Status     int    `json:"status"`
	OK         bool   `json:"ok"`
	TitleMatch bool   `json:"titleMatch"`
	FoundTitle string `json:"foundTitle,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"` // invalid | timeout | network | http | title
	Error      string `json:"error,omitempty"`
	ElapsedMs  int64  `json:"elapsedMs"`
}

var verifyClient = &http.Client{
	Timeout: verifyTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return nil
	},
}

// VerifyURLs fetches each live URL after a deploy and checks the HTTP status
// and, when an expected title is given, that the page contains it.
func (s *AppService) VerifyURLs(targets []VerifyTarget) ([]VerifyResult, error) {
	if len(targets) > verifyMaxTargets {
		targets = targets[:verifyMaxTargets]
	}
	results := make([]VerifyResult, len(targets))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i := range targets {
		wg.Add(1)
		go func(i int, t VerifyTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = verifyOne(t)
		}(i, targets[i])
	}
	wg.Wait()
	return results, nil
}

func verifyOne(t VerifyTarget) (res VerifyResult) {
	res = VerifyResult{Label: t.Label, URL: t.URL}
	start := time.Now()
	defer func() { res.ElapsedMs = time.Since(start).Milliseconds() }()

	raw := strings.TrimSpace(t.URL)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		res.ErrorCode = "invalid"
		res.Error = "invalid URL"
		return res
	}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		res.ErrorCode = "invalid"
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "InkDesk-Verify/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
	resp, err := verifyClient.Do(req)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			res.ErrorCode = "timeout"
		} else {
			res.ErrorCode = "network"
		}
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()
	res.Status = resp.StatusCode
	if resp.Request != nil && resp.Request.URL != nil {
		res.FinalURL = resp.Request.URL.String()
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, verifyBodyLimit))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		res.ErrorCode = "http"
		res.Error = resp.Status
		return res
	}
	expected := strings.TrimSpace(t.Title)
	if expected != "" {
		title := extractHTMLTitle(body)
		res.FoundTitle = title
		res.TitleMatch = title != "" &&
			strings.Contains(strings.ToLower(title), strings.ToLower(expected))
		if !res.TitleMatch {
			res.ErrorCode = "title"
			res.Error = fmt.Sprintf("title was %q", title)
			return res
		}
	}
	res.OK = true
	return res
}

// extractHTMLTitle returns the text of the first <title> element, collapsing
// whitespace, or "" when the document has none.
func extractHTMLTitle(body []byte) string {
	z := html.NewTokenizer(bytes.NewReader(body))
	inTitle := false
	var b strings.Builder
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return collapseTitle(b.String())
		}
		switch tt {
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			if string(name) == "title" && !hasAttr {
				inTitle = true
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if string(name) == "title" && inTitle {
				return collapseTitle(b.String())
			}
		case html.TextToken:
			if inTitle {
				b.Write(z.Text())
			}
		}
	}
}

func collapseTitle(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
