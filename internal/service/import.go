package service

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/post"
	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"
)

// ImportResult reports what ImportMarkdown copied into the site.
type ImportResult struct {
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	Errors   []string `json:"errors"`
}

var reWikiEmbed = regexp.MustCompile(`!\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)
var reWikiLink = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)

// convertObsidian turns common Obsidian wiki links into Markdown links.
func convertObsidian(text string) string {
	text = reWikiEmbed.ReplaceAllStringFunc(text, func(m string) string {
		sub := reWikiEmbed.FindStringSubmatch(m)
		target := strings.TrimSpace(sub[1])
		alt := strings.TrimSpace(sub[2])
		if alt == "" {
			alt = path.Base(target)
		}
		return fmt.Sprintf("![%s](%s)", alt, target)
	})
	text = reWikiLink.ReplaceAllStringFunc(text, func(m string) string {
		sub := reWikiLink.FindStringSubmatch(m)
		target := strings.TrimSpace(sub[1])
		alias := strings.TrimSpace(sub[2])
		if alias == "" {
			alias = strings.TrimSuffix(path.Base(target), path.Ext(target))
		}
		link := target
		if !strings.Contains(link, "#") && path.Ext(link) == "" {
			link += ".md"
		}
		return fmt.Sprintf("[%s](%s)", alias, link)
	})
	return text
}

func uniqueName(dir, base string) string {
	name := base
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s-%d%s", stem, i, ext)
	}
}

// ImportMarkdown copies Markdown files from a folder (for example an
// Obsidian vault) into the site's drafts or posts folder. Obsidian wiki
// links are converted to Markdown links.
func (s *PostService) ImportMarkdown(sourceDir string, layout string) (ImportResult, error) {
	site, err := s.core.open()
	if err != nil {
		return ImportResult{}, err
	}
	sourceDir = strings.TrimSpace(sourceDir)
	if sourceDir == "" {
		return ImportResult{}, errf("import.source", "", "没有选择源文件夹")
	}
	abs, err := filepath.Abs(sourceDir)
	if err != nil {
		return ImportResult{}, errf("import.source", "", "无效的文件夹：%v", err)
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return ImportResult{}, errf("import.source", "", "源文件夹不存在：%s", sourceDir)
	}
	paths := site.paths()
	draft := strings.ToLower(strings.TrimSpace(layout)) == "draft"
	var destDir string
	if draft && paths.Drafts != "" {
		destDir = paths.Drafts
	} else {
		destDir = paths.Posts
		if destDir == "" {
			destDir = paths.Drafts
		}
	}
	if destDir == "" {
		return ImportResult{}, errf("import.dest", "", "站点没有可写入的文章或草稿目录")
	}
	destAbs := site.abs(destDir)
	if err := os.MkdirAll(destAbs, 0o755); err != nil {
		return ImportResult{}, wrap(err)
	}
	out := ImportResult{Errors: []string{}}
	_ = filepath.WalkDir(abs, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != abs && (strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".md") && !strings.HasSuffix(lower, ".markdown") {
			return nil
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			out.Skipped++
			return nil
		}
		text := convertObsidian(strings.ReplaceAll(string(raw), "\r\n", "\n"))
		if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "+++\n") {
			title := strings.TrimSuffix(name, path.Ext(name))
			text = "---\ntitle: " + yamlScalar(title) + "\ndate: " + time.Now().Format(post.DateLayout) + "\n---\n\n" + text
		}
		parsed, perr := parsePost(site.eng, []byte(text))
		if perr != nil {
			out.Skipped++
			if len(out.Errors) < 10 {
				out.Errors = append(out.Errors, fmt.Sprintf("%s: %v", name, perr))
			}
			return nil
		}
		if strings.TrimSpace(parsed.Title) == "" {
			parsed.Title = strings.TrimSuffix(name, path.Ext(name))
		}
		if draft && paths.Drafts == "" {
			visible := false
			parsed.Published = &visible
		}
		data, berr := parsed.Bytes()
		if berr != nil {
			out.Skipped++
			if len(out.Errors) < 10 {
				out.Errors = append(out.Errors, fmt.Sprintf("%s: %v", name, berr))
			}
			return nil
		}
		target := uniqueName(destAbs, name)
		if werr := writeFileAtomic(filepath.Join(destAbs, target), data, 0o644); werr != nil {
			out.Skipped++
			if len(out.Errors) < 10 {
				out.Errors = append(out.Errors, fmt.Sprintf("%s: %v", name, werr))
			}
			return nil
		}
		out.Imported++
		return nil
	})
	return out, nil
}

func yamlScalar(s string) string {
	b, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Sprintf("%q", s)
	}
	return strings.TrimSuffix(string(b), "\n")
}

func textFromHTMLNode(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
}

func renderNode(n *html.Node) string {
	var buf bytes.Buffer
	_ = html.Render(&buf, n)
	return buf.String()
}

// htmlTitleAndMain extracts the document title and prefers <article>/<main>
// as the conversion source.
func htmlTitleAndMain(raw string) (string, string) {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return "", raw
	}
	var title string
	var article, main *html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "title":
				if title == "" && n.FirstChild != nil {
					title = strings.TrimSpace(n.FirstChild.Data)
				}
			case "article":
				if article == nil {
					article = n
				}
			case "main":
				if main == nil {
					main = n
				}
			case "script", "style", "noscript":
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if article != nil {
		return title, renderNode(article)
	}
	if main != nil {
		return title, renderNode(main)
	}
	return title, raw
}

// ClipURL downloads a web page and saves it as a draft.
func (s *PostService) ClipURL(rawURL string) (PostDetail, error) {
	rawURL = strings.TrimSpace(rawURL)
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return PostDetail{}, errf("clip.url", "", "请输入以 http:// 或 https:// 开头的网页地址")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return PostDetail{}, wrap(err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; InkDesk/"+s.core.st.Get().Language+")")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := client.Do(req)
	if err != nil {
		return PostDetail{}, errf("clip.fetch", "检查网址与网络连接", "无法下载网页：%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return PostDetail{}, errf("clip.fetch", "", "网页返回 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 6<<20))
	if err != nil {
		return PostDetail{}, errf("clip.fetch", "", "读取网页失败：%v", err)
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "html") && !strings.Contains(ct, "xml") {
		return PostDetail{}, errf("clip.fetch", "", "这个地址不是 HTML 网页：%s", ct)
	}
	return s.ClipHTML(rawURL, "", string(data))
}

// ClipHTML converts HTML (from the app or the browser extension) to Markdown
// and writes a draft.
func (s *PostService) ClipHTML(pageURL string, title string, rawHTML string) (PostDetail, error) {
	pageTitle, mainHTML := htmlTitleAndMain(rawHTML)
	if strings.TrimSpace(title) != "" {
		pageTitle = strings.TrimSpace(title)
	}
	if pageTitle == "" {
		if u, err := url.Parse(pageURL); err == nil {
			pageTitle = u.Host
		}
	}
	if pageTitle == "" {
		pageTitle = "Clip"
	}
	markdown, err := htmltomarkdown.ConvertString(mainHTML)
	if err != nil {
		return PostDetail{}, errf("clip.convert", "", "网页转换失败：%v", err)
	}
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return PostDetail{}, errf("clip.convert", "", "这个网页没有可提取的正文")
	}
	return s.createDraftMarkdown(pageTitle, markdown, pageURL)
}

func titleFromText(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimLeft(line, "#> -")
		line = strings.TrimSpace(line)
		runes := []rune(line)
		if len(runes) > 48 {
			runes = runes[:48]
		}
		if len(runes) > 0 {
			return string(runes)
		}
	}
	return "Clipboard"
}

// ClipText turns clipboard text into a draft (the first heading/line is used
// as the title).
func (s *PostService) ClipText(text string) (PostDetail, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return PostDetail{}, errf("clip.empty", "", "剪贴板里没有文本")
	}
	lines := strings.Split(trimmed, "\n")
	title := titleFromText(trimmed)
	body := trimmed
	if len(lines) > 1 && strings.HasPrefix(strings.TrimSpace(lines[0]), "#") {
		body = strings.TrimSpace(strings.Join(lines[1:], "\n"))
	}
	return s.createDraftMarkdown(title, body, "")
}

func (s *PostService) createDraftMarkdown(title, body, sourceURL string) (PostDetail, error) {
	site, err := s.core.open()
	if err != nil {
		return PostDetail{}, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Clip"
	}
	for attempt := 0; attempt < 5; attempt++ {
		candidate := title
		if attempt > 0 {
			candidate = fmt.Sprintf("%s (%d)", title, attempt+1)
		}
		res, err := site.eng.NewPost(site.root, engine.NewPostRequest{
			Title: candidate, Layout: "draft", Date: time.Now(),
		})
		if err != nil {
			return PostDetail{}, errf("clip.create", "", "无法新建草稿：%v", err)
		}
		rel, err := cleanRel(res.Path)
		if err != nil {
			return PostDetail{}, err
		}
		if _, err := os.Stat(site.abs(rel)); err == nil {
			continue
		}
		p, err := parsePost(site.eng, res.Content)
		if err != nil {
			return PostDetail{}, errf("clip.create", "", "无法生成草稿：%v", err)
		}
		p.Title = candidate
		if p.Date == "" {
			p.Date = time.Now().Format(post.DateLayout)
		}
		p.Body = "\n" + strings.TrimSpace(body) + "\n"
		if sourceURL != "" {
			// Replace any existing source extra.
			next := make([]post.Extra, 0, len(p.Extra)+1)
			for _, e := range p.Extra {
				if e.Key != "source" {
					next = append(next, e)
				}
			}
			next = append(next, post.Extra{Key: "source", Raw: yamlScalar(sourceURL)})
			p.Extra = next
		}
		out, err := p.Bytes()
		if err != nil {
			return PostDetail{}, errf("clip.create", "", "无法生成草稿内容：%v", err)
		}
		if err := writeFileAtomic(site.abs(rel), out, 0o644); err != nil {
			return PostDetail{}, errf("clip.create", "", "写入草稿失败：%v", err)
		}
		return s.detailFrom(site, rel, kindOfRel(site.paths(), rel), out)
	}
	return PostDetail{}, errf("post.exists", "换一个标题再试", "已经存在同名草稿：%s", title)
}
