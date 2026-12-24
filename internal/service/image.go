package service

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/image"
)

// ImageService stores pasted or dropped images using the configured provider.
type ImageService struct {
	core *Core
}

func NewImageService(core *Core) *ImageService { return &ImageService{core: core} }

// SaveImage decodes dataURL (data:image/png;base64,...) and stores it.
func (s *ImageService) SaveImage(dataURL string, filename string) (image.Stored, error) {
	data, err := decodeDataURL(dataURL)
	if err != nil {
		return image.Stored{}, errf("image.decode", "", "无法读取图片数据：%v", err)
	}
	target, err := s.target()
	if err != nil {
		return image.Stored{}, err
	}
	stored, err := image.Save(data, filename, target, time.Now())
	if err != nil {
		return image.Stored{}, errf("image.save", "在设置中检查图片方案", "保存图片失败：%v", err)
	}
	return stored, nil
}

func (s *ImageService) target() (image.Target, error) {
	st := s.core.st.Get()
	t := image.Target{
		HTTP:     st.Image.Provider == "http",
		LocalDir: st.Image.LocalDir,
		Endpoint: image.Endpoint{
			URL:     st.Image.HTTP.Endpoint,
			Field:   st.Image.HTTP.Field,
			Headers: st.Image.HTTP.Headers,
			URLPath: st.Image.HTTP.URLPath,
		},
	}
	if !t.HTTP {
		site, err := s.core.open()
		if err != nil {
			return image.Target{}, err
		}
		t.SiteRoot = site.root
		l := imageLayoutFor(site, st.Image.LocalDir)
		t.Dir, t.URLPrefix = l.Dir, l.URLPrefix
	}
	return t, nil
}

func imageLayoutFor(site *openSite, localDir string) engine.ImageLayout {
	if strings.Trim(localDir, "/") == "" {
		localDir = "images"
	}
	if lp, ok := site.eng.(engine.ImageLayoutProvider); ok {
		return lp.ImageLayout(site.root, localDir)
	}
	src := site.paths().SourceDir
	if src == "" {
		src = "source"
	}
	local := strings.Trim(localDir, "/")
	return engine.ImageLayout{Dir: path.Join(src, local), URLPrefix: "/" + local}
}

// imageDirCandidate maps an uploaded-image URL (e.g. "/images/2026/12/a.png")
// to the folder the engine stores local images in.
func imageDirCandidate(site *openSite, localDir, clean string) string {
	lp, ok := site.eng.(engine.ImageLayoutProvider)
	if !ok {
		return ""
	}
	layout := lp.ImageLayout(site.root, localDir)
	prefix := strings.Trim(layout.URLPrefix, "/")
	if prefix == "" || layout.Dir == "" {
		return ""
	}
	if clean == prefix {
		return layout.Dir
	}
	if rest, ok := strings.CutPrefix(clean, prefix+"/"); ok {
		return path.Join(layout.Dir, rest)
	}
	return ""
}

func decodeDataURL(dataURL string) ([]byte, error) {
	payload := dataURL
	if i := strings.Index(payload, ","); strings.HasPrefix(payload, "data:") && i >= 0 {
		payload = payload[i+1:]
	}
	return base64.StdEncoding.DecodeString(payload)
}

// maxPreviewImageBytes caps what the editor preview will inline.
const maxPreviewImageBytes = 20 << 20

// ReadImage resolves a site-relative URL such as "/images/2026/12/pic.png"
// to a data URL so the editor preview can show locally stored images. It
// looks in the source directory first and then in the generated public one.
func (s *ImageService) ReadImage(urlPath string) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	raw := decodeImageRef(urlPath)
	raw = strings.TrimPrefix(raw, "/")
	clean, err := cleanRel(raw)
	if err != nil {
		return "", err
	}
	paths := site.paths()
	var candidates []string
	if paths.SourceDir != "" {
		candidates = append(candidates, path.Join(paths.SourceDir, clean))
	}
	if paths.PublicDir != "" {
		candidates = append(candidates, path.Join(paths.PublicDir, clean))
	}
	if c := imageDirCandidate(site, s.core.st.Get().Image.LocalDir, clean); c != "" {
		candidates = append(candidates, c)
	}
	return findImage(site, candidates, urlPath)
}

// ReadImageFrom resolves an image reference found in a post. Site-absolute
// references ("/images/...") behave like ReadImage; relative ones ("pic.png",
// "./pic.png") are looked up next to the post and in its Hexo asset folder
// (<post>/pic.png), then fall back to site-root paths under source/ and
// public/.
func (s *ImageService) ReadImageFrom(postPath string, src string) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(strings.TrimSpace(src), "/") {
		return s.ReadImage(src)
	}
	postClean, err := cleanRel(postPath)
	if err != nil {
		return "", err
	}
	raw := decodeImageRef(src)
	if raw == "" {
		return "", errf("image.read", "", "找不到图片：%s", src)
	}
	dir := path.Dir(postClean)
	stem := strings.TrimSuffix(postClean, path.Ext(postClean))
	var candidates []string
	for _, c := range []string{path.Join(dir, raw), path.Join(stem, raw)} {
		clean, cerr := cleanRel(c)
		if cerr != nil {
			continue
		}
		candidates = append(candidates, clean)
	}
	// Finally let the site-absolute lookup try source/ and public/.
	if clean, cerr := cleanRel(strings.TrimPrefix(raw, "./")); cerr == nil {
		paths := site.paths()
		if paths.SourceDir != "" {
			candidates = append(candidates, path.Join(paths.SourceDir, clean))
		}
		if paths.PublicDir != "" {
			candidates = append(candidates, path.Join(paths.PublicDir, clean))
		}
		if c := imageDirCandidate(site, s.core.st.Get().Image.LocalDir, clean); c != "" {
			candidates = append(candidates, c)
		}
	}
	return findImage(site, candidates, src)
}

func decodeImageRef(ref string) string {
	raw := strings.TrimSpace(ref)
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		raw = raw[:i]
	}
	if unescaped, err := url.PathUnescape(raw); err == nil {
		raw = unescaped
	}
	return raw
}

func findImage(site *openSite, candidates []string, shown string) (string, error) {
	seen := map[string]bool{}
	for _, rel := range candidates {
		if seen[rel] {
			continue
		}
		seen[rel] = true
		abs := site.abs(rel)
		fi, statErr := os.Stat(abs)
		if statErr != nil || fi.IsDir() || fi.Size() > maxPreviewImageBytes {
			continue
		}
		data, readErr := os.ReadFile(abs)
		if readErr != nil {
			continue
		}
		mime := http.DetectContentType(data)
		if !strings.HasPrefix(mime, "image/") {
			return "", errf("image.type", "", "不是图片文件：%s", shown)
		}
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
	}
	return "", errf("image.read", "", "找不到图片：%s", shown)
}

// TestUpload uploads a 1x1 pixel PNG to the configured HTTP endpoint to
// check that it works. For the local provider it verifies the folder can be
// created.
func (s *ImageService) TestUpload() (image.Stored, error) {
	target, err := s.target()
	if err != nil {
		return image.Stored{}, err
	}
	if !target.HTTP {
		if target.SiteRoot == "" {
			return image.Stored{}, errf("site.none", "", "还没有打开站点")
		}
		return image.Stored{}, errf("image.local_test", "本地图片目录无需测试上传，直接粘贴图片即可", "本地方案不需要上传测试")
	}
	stored, err := image.Save(tinyPNG, "inkdesk-test.png", target, time.Now())
	if err != nil {
		return image.Stored{}, errf("image.test", "检查图床地址与请求头", "上传测试失败：%v", err)
	}
	return stored, nil
}

// tinyPNG is a 1x1 transparent PNG.
var tinyPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}
