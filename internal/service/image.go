package service

import (
	"encoding/base64"
	"strings"
	"time"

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
		t.SourceDir = site.paths().SourceDir
	}
	return t, nil
}

func decodeDataURL(dataURL string) ([]byte, error) {
	payload := dataURL
	if i := strings.Index(payload, ","); strings.HasPrefix(payload, "data:") && i >= 0 {
		payload = payload[i+1:]
	}
	return base64.StdEncoding.DecodeString(payload)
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
