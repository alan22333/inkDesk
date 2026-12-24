package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/platform"
	"github.com/alan22333/inkdesk/internal/runner"
)

// previewState is the shared preview/build job state, guarded by mu.
type previewState struct {
	mu         sync.Mutex
	proc       *runner.Process
	port       int
	url        string
	drafts     bool
	building   bool
	buildJob   string // "build" or "deploy"
	buildAbort context.CancelFunc
}

// PreviewInfo describes the preview server and build state.
type PreviewInfo struct {
	Running  bool   `json:"running"`
	URL      string `json:"url"`
	Port     int    `json:"port"`
	Drafts   bool   `json:"drafts"`
	Building bool   `json:"building"`
}

// JobResult is the outcome of a build or deploy job.
type JobResult struct {
	OK         bool   `json:"ok"`
	ExitCode   int    `json:"exitCode"`
	Output     string `json:"output"`
	Hint       string `json:"hint,omitempty"`
	DurationMs int64  `json:"durationMs"`
}

// PreviewService starts the preview server and runs build/clean/deploy jobs.
type PreviewService struct {
	core *Core
}

func NewPreviewService(core *Core) *PreviewService { return &PreviewService{core: core} }

// PreviewStatus reports the current state.
func (s *PreviewService) PreviewStatus() PreviewInfo {
	st := &s.core.preview
	st.mu.Lock()
	defer st.mu.Unlock()
	return PreviewInfo{Running: st.proc != nil, URL: st.url, Port: st.port, Drafts: st.drafts, Building: st.building}
}

// StartPreview starts the engine's preview server on the loopback interface
// and waits until it answers on the port. port 0 picks a free port. drafts
// asks the engine to render posts from _drafts as well.
func (s *PreviewService) StartPreview(port int, drafts bool) (PreviewInfo, error) {
	site, err := s.core.open()
	if err != nil {
		return PreviewInfo{}, err
	}
	s.core.stopPreview()
	if port == 0 {
		port, err = runner.FreePort()
		if err != nil {
			return PreviewInfo{}, errf("preview.port", "", "无法找到空闲端口：%v", err)
		}
	}
	cmd, err := site.eng.PreviewCommand(site.root, port, drafts)
	if err != nil {
		return PreviewInfo{}, errf("preview.start", "在站点目录运行 npm install 安装依赖后再试", "无法启动预览：%v", err)
	}
	lines := &lineRing{}
	proc, err := runner.Start(cmd, func(l runner.Line) {
		lines.add(l.Text)
		s.core.emit(EventJobLine, JobLine{Job: "preview", Stream: l.Stream, Text: l.Text})
	})
	if err != nil {
		return PreviewInfo{}, errf("preview.start", "确认已安装 Node.js 与站点依赖（npm install）", "无法启动预览：%v", err)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	st := &s.core.preview
	st.mu.Lock()
	st.proc, st.port, st.url, st.drafts = proc, port, url, drafts
	st.mu.Unlock()

	go func() {
		res, waitErr := proc.Wait()
		st.mu.Lock()
		ours := st.proc == proc
		if ours {
			st.proc, st.port, st.url, st.drafts = nil, 0, "", false
		}
		st.mu.Unlock()
		if ours {
			hint := guessHint(lines.raw())
			msg := ""
			if waitErr != nil {
				msg = waitErr.Error()
			}
			s.core.emit(EventJobDone, JobDone{Job: "preview", OK: res.ExitCode == 0, ExitCode: res.ExitCode, Message: msg, Hint: hint})
		}
	}()

	if err := waitForHTTP(url, proc, 30*time.Second); err != nil {
		_ = proc.Stop()
		msg := lines.tail(2000)
		if msg != "" {
			return PreviewInfo{}, errf("preview.start", guessHint(msg), "预览服务没有启动成功：%v\n%s", err, msg)
		}
		return PreviewInfo{}, errf("preview.start", guessHint(msg), "预览服务没有启动成功：%v", err)
	}
	return PreviewInfo{Running: true, URL: url, Port: port, Drafts: drafts}, nil
}

// StopPreview stops the preview server if it is running.
func (s *PreviewService) StopPreview() error { return s.core.stopPreview() }

func (s *Core) stopPreview() error {
	st := &s.preview
	st.mu.Lock()
	proc := st.proc
	st.mu.Unlock()
	if proc == nil {
		return nil
	}
	if err := proc.Stop(); err != nil {
		return wrap(err)
	}
	return nil
}

// OpenPreviewWindow opens the running preview in an app window.
func (s *PreviewService) OpenPreviewWindow() error {
	return s.openPreview(true)
}

// OpenPreviewInBrowser opens the running preview in the default browser.
func (s *PreviewService) OpenPreviewInBrowser() error {
	return s.openPreview(false)
}

func (s *PreviewService) openPreview(inApp bool) error {
	st := &s.core.preview
	st.mu.Lock()
	url := st.url
	st.mu.Unlock()
	if url == "" {
		return errf("preview.not_running", "先点击「启动预览」", "预览还没有开始")
	}
	s.core.mu.Lock()
	windowFn := s.core.openWindowFn
	s.core.mu.Unlock()
	if windowFn == nil {
		return errf("preview.window", "", "当前环境无法打开窗口")
	}
	if inApp {
		if err := windowFn("预览", url); err != nil {
			return wrap(err)
		}
		return nil
	}
	if err := windowFn("", url); err != nil {
		return wrap(err)
	}
	return nil
}

func waitForHTTP(url string, proc *runner.Process, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 800 * time.Millisecond}
	for time.Now().Before(deadline) {
		if proc.Exited() {
			res, _ := proc.Wait()
			return fmt.Errorf("服务进程已退出（代码 %d）", res.ExitCode)
		}
		resp, err := client.Get(url)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("等待 %s 超时", timeout)
}

// Build runs clean (optional) and then generate, streaming output.
func (s *PreviewService) Build(clean bool) (JobResult, error) {
	site, err := s.core.open()
	if err != nil {
		return JobResult{}, err
	}
	st := &s.core.preview
	st.mu.Lock()
	if st.building {
		st.mu.Unlock()
		return JobResult{}, errf("build.busy", "等待当前任务结束或点击「取消」", "已有构建在进行中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.building, st.buildJob, st.buildAbort = true, "build", cancel
	st.mu.Unlock()
	defer func() {
		cancel()
		st.mu.Lock()
		st.building, st.buildAbort = false, nil
		st.mu.Unlock()
	}()

	onLine := func(l runner.Line) {
		s.core.emit(EventJobLine, JobLine{Job: "build", Stream: l.Stream, Text: l.Text})
	}
	start := time.Now()
	var out strings.Builder
	exit := 0
	if clean {
		if cl, ok := site.eng.(engine.Cleaner); ok {
			if err := cl.Clean(site.root); err != nil {
				return JobResult{}, errf("build.clean", "", "清理生成结果失败：%v", err)
			}
		} else {
			cmd, err := site.eng.CleanCommand(site.root)
			if err != nil {
				return JobResult{}, errf("build.clean", "在站点目录运行 npm install 安装依赖", "无法清理：%v", err)
			}
			res, err := runner.Run(ctx, cmd, onLine)
			if err != nil {
				return JobResult{}, s.jobErr(ctx, "build", err)
			}
			out.WriteString(res.Output)
			exit = res.ExitCode
			if exit != 0 {
				return finishJob(s, "build", out.String(), exit, start), nil
			}
		}
	}
	cmd, err := site.eng.BuildCommand(site.root)
	if err != nil {
		return JobResult{}, errf("build.start", "在站点目录运行 npm install 安装依赖", "无法构建：%v", err)
	}
	res, err := runner.Run(ctx, cmd, onLine)
	if err != nil {
		return JobResult{}, s.jobErr(ctx, "build", err)
	}
	out.WriteString(res.Output)
	exit = res.ExitCode
	return finishJob(s, "build", out.String(), exit, start), nil
}

func (s *PreviewService) jobErr(ctx context.Context, job string, err error) error {
	if ctx.Err() != nil {
		return errf("job.cancelled", "", "任务已取消")
	}
	return errf("job.start", "在站点目录运行 npm install 安装依赖", "无法运行 %s：%v", job, err)
}

func finishJob(s *PreviewService, job, output string, exit int, start time.Time) JobResult {
	res := JobResult{
		OK:         exit == 0,
		ExitCode:   exit,
		Output:     tailString(output, 6000),
		DurationMs: time.Since(start).Milliseconds(),
	}
	if exit != 0 {
		res.Hint = guessHint(output)
	}
	s.core.emit(EventJobDone, JobDone{Job: job, OK: res.OK, ExitCode: exit, Hint: res.Hint})
	return res
}

// InstallDeps runs `npm install` in the site folder, streaming output. It is
// used by the onboarding hints when a node-based engine's dependencies are
// missing.
func (s *PreviewService) InstallDeps() (JobResult, error) {
	site, err := s.core.open()
	if err != nil {
		return JobResult{}, err
	}
	st := &s.core.preview
	st.mu.Lock()
	if st.building {
		st.mu.Unlock()
		return JobResult{}, errf("build.busy", "等待当前任务结束或点击「取消」", "已有任务在进行中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.building, st.buildJob, st.buildAbort = true, "install", cancel
	st.mu.Unlock()
	defer func() {
		cancel()
		st.mu.Lock()
		st.building, st.buildAbort = false, nil
		st.mu.Unlock()
	}()
	npm, err := findNPM()
	if err != nil {
		return JobResult{}, errf("deps.npm", "安装 Node.js 后再试（https://nodejs.org）", "找不到 npm：%v", err)
	}
	cmd := runner.Cmd{Path: npm, Args: []string{"install"}, Dir: site.root}
	onLine := func(l runner.Line) {
		s.core.emit(EventJobLine, JobLine{Job: "install", Stream: l.Stream, Text: l.Text})
	}
	start := time.Now()
	res, err := runner.Run(ctx, cmd, onLine)
	if err != nil {
		return JobResult{}, s.jobErr(ctx, "install", err)
	}
	return finishJob(s, "install", res.Output, res.ExitCode, start), nil
}

func findNPM() (string, error) {
	node, err := platform.FindNode()
	if err == nil {
		dir := filepath.Dir(node)
		if p, ferr := platform.FindBinary("npm", filepath.Join(dir, "npm"), filepath.Join(dir, "npm.cmd")); ferr == nil {
			return p, nil
		}
	}
	var cands []string
	for _, d := range platform.CommonBinDirs() {
		cands = append(cands, filepath.Join(d, "npm"), filepath.Join(d, "npm.cmd"))
	}
	if home, herr := os.UserHomeDir(); herr == nil && home != "" {
		cands = append(cands, filepath.Join(home, ".nvm", "current", "bin", "npm"), filepath.Join(home, ".volta", "bin", "npm"))
	}
	return platform.FindBinary("npm", cands...)
}

// CancelBuild aborts the running build or deploy job.
func (s *PreviewService) CancelBuild() error {
	st := &s.core.preview
	st.mu.Lock()
	abort := st.buildAbort
	st.mu.Unlock()
	if abort == nil {
		return nil
	}
	abort()
	return nil
}

// Deploy runs the engine's own deploy step (hexo deploy).
func (s *PreviewService) Deploy() (JobResult, error) {
	site, err := s.core.open()
	if err != nil {
		return JobResult{}, err
	}
	st := &s.core.preview
	st.mu.Lock()
	if st.building {
		st.mu.Unlock()
		return JobResult{}, errf("build.busy", "等待当前任务结束或点击「取消」", "已有任务在进行中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.building, st.buildJob, st.buildAbort = true, "deploy", cancel
	st.mu.Unlock()
	defer func() {
		cancel()
		st.mu.Lock()
		st.building, st.buildAbort = false, nil
		st.mu.Unlock()
	}()
	cmd, err := site.eng.DeployCommand(site.root)
	if err != nil {
		return JobResult{}, errf("deploy.config", "当前引擎没有内置部署命令时，请使用部署页的 Git 提交并推送", "无法运行引擎自带的部署命令：%v", err)
	}
	onLine := func(l runner.Line) {
		s.core.emit(EventJobLine, JobLine{Job: "deploy", Stream: l.Stream, Text: l.Text})
	}
	start := time.Now()
	res, err := runner.Run(ctx, cmd, onLine)
	if err != nil {
		return JobResult{}, s.jobErr(ctx, "deploy", err)
	}
	return finishJob(s, "deploy", res.Output, res.ExitCode, start), nil
}

// guessHint maps common command failures to hint codes the UI translates.
func guessHint(output string) string {
	l := strings.ToLower(output)
	switch {
	case strings.Contains(l, "cannot find module") ||
		strings.Contains(l, "not found in package.json") ||
		strings.Contains(l, "command not found") ||
		strings.Contains(l, "node: no such file"):
		return "deps-missing"
	case strings.Contains(l, "has been used") || strings.Contains(l, "eaddrinuse"):
		return "port-in-use"
	case strings.Contains(l, "yaml") && (strings.Contains(l, "error") || strings.Contains(l, "exception")):
		return "yaml-error"
	}
	return ""
}

func tailString(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := len(s) - n
	for cut < len(s) && s[cut] != '\n' {
		cut++
	}
	return s[cut:]
}

// lineRing keeps the last lines of a streamed command for error reporting.
type lineRing struct {
	mu    sync.Mutex
	lines []string
}

func (r *lineRing) add(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, s)
	if len(r.lines) > 400 {
		r.lines = r.lines[len(r.lines)-400:]
	}
}

func (r *lineRing) raw() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.lines, "\n")
}

func (r *lineRing) tail(n int) string { return tailString(r.raw(), n) }
