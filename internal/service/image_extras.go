package service

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/image"
	"gopkg.in/yaml.v3"
)

// LocalImage is one image found in the site's local image folder.
type LocalImage struct {
	Path    string `json:"path"` // site-relative
	URL     string `json:"url"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"` // unix milliseconds
	Unused  bool   `json:"unused"`
}

var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".svg": true, ".avif": true, ".bmp": true,
}

func isImageName(name string) bool {
	return imageExts[strings.ToLower(path.Ext(name))]
}

func (s *ImageService) localImageBase(site *openSite) (dirRel, urlPrefix string) {
	layout := imageLayoutFor(site, s.core.st.Get().Image.LocalDir)
	return layout.Dir, strings.TrimRight(layout.URLPrefix, "/")
}

// LocalImages lists the images in the local image folder and marks which of
// them are not referenced by any Markdown file in the site.
func (s *ImageService) LocalImages() ([]LocalImage, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	dirRel, urlPrefix := s.localImageBase(site)
	root := site.abs(dirRel)
	out := []LocalImage{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") || !isImageName(d.Name()) {
			return nil
		}
		relOS, err := filepath.Rel(site.root, p)
		if err != nil {
			return nil
		}
		rel := filepath.ToSlash(relOS)
		sub := strings.TrimPrefix(rel, dirRel+"/")
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		out = append(out, LocalImage{
			Path:    rel,
			URL:     urlPrefix + "/" + sub,
			Name:    d.Name(),
			Size:    fi.Size(),
			ModTime: fi.ModTime().UnixMilli(),
		})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ModTime > out[j].ModTime })

	if len(out) > 0 {
		used := s.markdownText(site)
		for i := range out {
			im := &out[i]
			sub := strings.TrimPrefix(im.URL, urlPrefix+"/")
			if !strings.Contains(used, im.URL) && !strings.Contains(used, sub) && !strings.Contains(used, im.Name) {
				im.Unused = true
			}
		}
	}
	return out, nil
}

// markdownText concatenates the text of Markdown files in the site so image
// references can be found without reading them once per image.
func (s *ImageService) markdownText(site *openSite) string {
	paths := site.paths()
	skipDirs := map[string]bool{
		".git": true, "node_modules": true, "public": true, "build": true, "_site": true,
		"dist": true, ".vitepress": true, ".docusaurus": true, ".astro": true, ".next": true,
	}
	if paths.PublicDir != "" {
		skipDirs[filepath.ToSlash(paths.PublicDir)] = true
	}
	var b strings.Builder
	_ = filepath.WalkDir(site.root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if p == site.root {
				return nil
			}
			name := d.Name()
			if skipDirs[name] || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if relOS, err := filepath.Rel(site.root, p); err == nil {
				rel := filepath.ToSlash(relOS)
				if rel == paths.PublicDir || rel == "build" || rel == "_site" || rel == "dist" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		lower := strings.ToLower(d.Name())
		if !strings.HasSuffix(lower, ".md") && !strings.HasSuffix(lower, ".markdown") {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil && len(data) <= 4<<20 {
			b.Write(data)
			b.WriteByte('\n')
		}
		return nil
	})
	return b.String()
}

// DeleteLocalImages moves the given site-relative image files to the trash.
func (s *ImageService) DeleteLocalImages(paths []string) (int, error) {
	site, err := s.core.open()
	if err != nil {
		return 0, err
	}
	dirRel, _ := s.localImageBase(site)
	dirAbs := filepath.Clean(site.abs(dirRel))
	count := 0
	for _, rel := range paths {
		clean, err := cleanRel(rel)
		if err != nil {
			continue
		}
		abs := filepath.Clean(site.abs(clean))
		if !strings.HasPrefix(abs, dirAbs+string(filepath.Separator)) || !isImageName(abs) {
			continue
		}
		if _, err := s.core.trash(site, abs, filepath.Base(abs)); err != nil {
			return count, errf("image.delete", "", "无法移除图片 %s：%v", clean, err)
		}
		count++
	}
	return count, nil
}

// SaveImageForPost saves an image for a post. For Hexo sites with
// post_asset_folder enabled the file goes into the post's own asset folder
// and the returned URL is the bare file name, matching Hexo's convention.
func (s *ImageService) SaveImageForPost(dataURL string, filename string, postRel string) (image.Stored, error) {
	site, err := s.core.open()
	if err != nil {
		return image.Stored{}, err
	}
	if site.eng.ID() == "hexo" && postRel != "" && hexoPostAssetFolder(site.root) {
		if clean, cerr := cleanRel(postRel); cerr == nil {
			data, derr := decodeDataURL(dataURL)
			if derr != nil {
				return image.Stored{}, errf("image.decode", "", "无法读取图片数据：%v", derr)
			}
			base := strings.TrimSuffix(path.Base(clean), path.Ext(clean))
			dir := path.Join(path.Dir(clean), base)
			target := image.Target{
				SiteRoot:  site.root,
				Dir:       dir,
				URLPrefix: "/" + dir,
				Flat:      true,
			}
			stored, serr := image.Save(data, filename, target, time.Now())
			if serr != nil {
				return image.Stored{}, errf("image.save", "", "保存图片失败：%v", serr)
			}
			stored.URL = path.Base(stored.Path)
			return stored, nil
		}
	}
	return s.SaveImage(dataURL, filename)
}

func hexoPostAssetFolder(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "_config.yml"))
	if err != nil {
		return false
	}
	var cfg struct {
		PostAssetFolder bool `yaml:"post_asset_folder"`
	}
	if yaml.Unmarshal(b, &cfg) != nil {
		return false
	}
	return cfg.PostAssetFolder
}
