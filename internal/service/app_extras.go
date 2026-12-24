package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/platform"
)

func engineIDs() []string { return engine.IDs() }

func engineByID(id string) (engine.Engine, bool) { return engine.Get(id) }

// BackupEntry is one file InkDesk saved before overwriting or deleting it.
type BackupEntry struct {
	Path    string `json:"path"`
	RelPath string `json:"relPath"`
	Name    string `json:"name"`
	SavedAt int64  `json:"savedAt"` // unix milliseconds
	Size    int64  `json:"size"`
}

// ReleaseInfo describes the newest published GitHub release.
type ReleaseInfo struct {
	Current     string `json:"current"`
	Version     string `json:"version"`
	URL         string `json:"url"`
	Notes       string `json:"notes"`
	PublishedAt string `json:"publishedAt"`
	Newer       bool   `json:"newer"`
}

// SupportedEngines lists the registered engine IDs.
func (s *AppService) SupportedEngines() []string {
	return engineIDs()
}

// OpenSiteAs opens a directory with an explicitly chosen engine, for sites
// whose layout the automatic detection does not recognise.
func (s *AppService) OpenSiteAs(path string, engineID string) (SiteInfo, error) {
	eng, ok := engineByID(strings.TrimSpace(engineID))
	if !ok {
		return SiteInfo{}, errf("site.engine", "选择 InkDesk 支持的引擎", "未知的引擎：%q", engineID)
	}
	return s.openSiteWith(path, eng)
}

// RevealPath shows a site file in Finder / Explorer / the file manager.
// An empty path or "." opens the site root.
func (s *AppService) RevealPath(rel string) error {
	site, err := s.core.open()
	if err != nil {
		return err
	}
	abs := site.root
	if rel != "" && rel != "." {
		clean, cerr := cleanRel(rel)
		if cerr != nil {
			return cerr
		}
		abs = site.abs(clean)
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return errf("path.missing", "", "文件不存在：%s", rel)
	}
	if fi.IsDir() {
		return wrap(platform.OpenPath(abs))
	}
	return wrap(platform.RevealPath(abs))
}

// OpenExternalFile opens a site file with the system default application,
// for example a JavaScript config the app only displays read-only.
func (s *AppService) OpenExternalFile(rel string) error {
	site, err := s.core.open()
	if err != nil {
		return err
	}
	clean, err := cleanRel(rel)
	if err != nil {
		return err
	}
	abs := site.abs(clean)
	if _, err := os.Stat(abs); err != nil {
		return errf("path.missing", "", "文件不存在：%s", rel)
	}
	return wrap(platform.OpenPath(abs))
}

// OpenBackupDir opens InkDesk's backup folder for the current site (or the
// global backups folder when no site is open).
func (s *AppService) OpenBackupDir() error {
	dir := s.core.st.BackupDir()
	if site, err := s.core.open(); err == nil {
		dir = filepath.Join(dir, siteBackupID(site.root))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return wrap(err)
	}
	return wrap(platform.OpenPath(dir))
}

func siteBackupID(root string) string {
	sum := sha256.Sum256([]byte(root))
	return hex.EncodeToString(sum[:4])
}

var backupStampRe = regexp.MustCompile(`^(\d{8}-\d{6}\.\d{3})-(.+)$`)

func parseBackupStamp(s string) (time.Time, bool) {
	t, err := time.ParseInLocation("20060102-150405.000", s, time.Local)
	return t, err == nil
}

// BackupEntries lists the regular file backups of the current site, newest
// first. The trash and conflict-copy folders are not included.
func (s *AppService) BackupEntries() ([]BackupEntry, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	root := filepath.Join(s.core.st.BackupDir(), siteBackupID(site.root))
	out := []BackupEntry{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		relOS, err := filepath.Rel(root, p)
		if err != nil {
			return nil
		}
		rel := filepath.ToSlash(relOS)
		if d.IsDir() {
			if rel == "trash" || rel == "conflicts" {
				return filepath.SkipDir
			}
			return nil
		}
		m := backupStampRe.FindStringSubmatch(d.Name())
		if m == nil {
			return nil
		}
		stamp, ok := parseBackupStamp(m[1])
		if !ok {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		originalRel := path.Join(path.Dir(rel), m[2])
		if path.Dir(rel) == "." {
			originalRel = m[2]
		}
		if _, err := cleanRel(originalRel); err != nil {
			return nil
		}
		out = append(out, BackupEntry{
			Path:    p,
			RelPath: originalRel,
			Name:    m[2],
			SavedAt: stamp.UnixMilli(),
			Size:    fi.Size(),
		})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].SavedAt > out[j].SavedAt })
	if len(out) > 200 {
		out = out[:200]
	}
	return out, nil
}

// RestoreBackup copies one backup file back over its original path in the
// site, backing up the current file first.
func (s *AppService) RestoreBackup(backupPath string) error {
	site, err := s.core.open()
	if err != nil {
		return err
	}
	root := filepath.Join(s.core.st.BackupDir(), siteBackupID(site.root))
	clean := filepath.Clean(backupPath)
	relOS, err := filepath.Rel(root, clean)
	if err != nil || relOS == "." || strings.HasPrefix(relOS, ".."+string(filepath.Separator)) {
		return errf("backup.invalid", "", "备份文件不在当前站点的备份目录内")
	}
	relSlash := filepath.ToSlash(relOS)
	top := strings.SplitN(relSlash, "/", 2)[0]
	if top == "trash" || top == "conflicts" {
		return errf("backup.invalid", "", "只能从常规文件备份中恢复")
	}
	base := path.Base(relSlash)
	m := backupStampRe.FindStringSubmatch(base)
	if m == nil {
		return errf("backup.invalid", "", "无法识别备份文件名：%s", base)
	}
	originalRel := path.Join(path.Dir(relSlash), m[2])
	if path.Dir(relSlash) == "." {
		originalRel = m[2]
	}
	rel, err := cleanRel(originalRel)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return errf("backup.read", "", "无法读取备份：%v", err)
	}
	abs := site.abs(rel)
	if old, rerr := os.ReadFile(abs); rerr == nil {
		_ = s.core.backup(site, rel, old)
	}
	if err := writeFileAtomic(abs, data, 0o644); err != nil {
		return errf("backup.restore", "", "恢复失败：%v", err)
	}
	return nil
}

// compareVersions compares dotted numeric versions; a leading v and any
// pre-release suffix are ignored. It returns -1, 0 or 1.
func compareVersions(a, b string) int {
	parse := func(s string) []int {
		s = strings.TrimPrefix(strings.TrimSpace(s), "v")
		if i := strings.IndexAny(s, "-+"); i >= 0 {
			s = s[:i]
		}
		parts := strings.Split(s, ".")
		out := make([]int, len(parts))
		for i, p := range parts {
			n, _ := strconv.Atoi(p)
			out[i] = n
		}
		return out
	}
	va, vb := parse(a), parse(b)
	for i := 0; i < len(va) || i < len(vb); i++ {
		var x, y int
		if i < len(va) {
			x = va[i]
		}
		if i < len(vb) {
			y = vb[i]
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

// LatestRelease checks GitHub for the newest published release. It is
// best-effort: callers treat network errors as "no update information".
func (s *AppService) LatestRelease() (ReleaseInfo, error) {
	url := os.Getenv("INKDESK_RELEASE_API")
	if url == "" {
		url = "https://api.github.com/repos/alan22333/inkDesk/releases/latest"
	}
	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return ReleaseInfo{}, wrap(err)
	}
	req.Header.Set("User-Agent", "InkDesk/"+s.Version())
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return ReleaseInfo{}, errf("update.network", "", "检查更新失败（网络不可用或 GitHub 无法访问）")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ReleaseInfo{}, errf("update.http", "", "检查更新失败（HTTP %d）", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return ReleaseInfo{}, wrap(err)
	}
	var rel struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		Body        string `json:"body"`
		PublishedAt string `json:"published_at"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return ReleaseInfo{}, errf("update.parse", "", "无法解析更新信息：%v", err)
	}
	info := ReleaseInfo{
		Current:     s.Version(),
		Version:     strings.TrimPrefix(rel.TagName, "v"),
		URL:         rel.HTMLURL,
		Notes:       rel.Body,
		PublishedAt: rel.PublishedAt,
	}
	info.Newer = compareVersions(info.Version, info.Current) > 0
	return info, nil
}

// BackupContent returns the text of one backup file so the UI can preview
// it before restoring.
func (s *AppService) BackupContent(backupPath string) (string, error) {
	site, err := s.core.open()
	if err != nil {
		return "", err
	}
	root := filepath.Join(s.core.st.BackupDir(), siteBackupID(site.root))
	clean := filepath.Clean(backupPath)
	relOS, err := filepath.Rel(root, clean)
	if err != nil || relOS == "." || strings.HasPrefix(relOS, ".."+string(filepath.Separator)) {
		return "", errf("backup.invalid", "", "备份文件不在当前站点的备份目录内")
	}
	top := strings.SplitN(filepath.ToSlash(relOS), "/", 2)[0]
	if top == "trash" || top == "conflicts" {
		return "", errf("backup.invalid", "", "只能预览常规文件备份")
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return "", errf("backup.read", "", "无法读取备份：%v", err)
	}
	if len(data) > 4<<20 {
		data = data[:4<<20]
	}
	return string(data), nil
}
