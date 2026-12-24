# 跨平台说明与 Windows 试用指南

InkDesk 的核心（`internal/service`、`internal/engine`、`internal/post`、`internal/yamlio`、`internal/git`、`internal/runner`）是纯 Go，不依赖 Wails，也不含 macOS 专属逻辑。和操作系统相关的代码集中在 `internal/platform` 与 `main.go` 的窗口配置里。

## 各平台现状

| 平台 | 状态 | 说明 |
|---|---|---|
| macOS | 主要开发与验证平台 | `bin/inkdesk.app`（ad-hoc 签名） |
| Windows 10/11 (x64) | **可试用**（未在真机回归） | `bin/inkdesk-windows-amd64.exe`（或打包发送用的 `bin/inkdesk-windows-amd64.zip`），单文件、无需安装；需要系统已安装 WebView2 Runtime（Windows 11 自带，Windows 10 多数已随 Edge 安装，缺失时请从微软官网安装 Evergreen Runtime） |
| Linux | 未验证 | 需要 GTK4 + WebKitGTK 6.0（Ubuntu 24.04+ / Debian 13+），`wails3 build GOOS=linux`；回收站走 FreeDesktop 规范 |

### 平台差异如何收口

- `internal/platform/find_*.go`：按系统查找 `node`（Homebrew / nvm / fnm / Volta / asdf / mise / Windows 安装器 / nvm-windows / Scoop / fnm 等）。
- `internal/platform/trash_*.go`：
  - macOS：`~/.Trash`；
  - Linux：FreeDesktop 回收站（`$XDG_DATA_HOME/Trash` 或 `~/.local/share/Trash`，同时写 `info/*.trashinfo`）；
  - Windows：通过 `SHFileOperationW` 移入系统回收站。由于回收站里的文件没有可用的原路径，删除前 InkDesk 会在自己的备份回收站（`%AppData%\InkDesk\backups\<站点哈希>\trash`）留一份副本作为「撤销」来源，所以撤销后回收站里可能仍有一份原文件副本，可手动清空。
  - 任何平台回收站不可用时，都会退回应用自己的备份回收站。
- `internal/runner/proc_windows.go`：子进程带 `CREATE_NO_WINDOW`，不会闪出黑色控制台窗口；停止时用 `taskkill /T /F` 结束进程树。
- `main.go`：仅 macOS 使用 `MacTitleBarHiddenInset`（隐藏标题栏 + 40px 拖拽区）；Windows / Linux 保留系统原生标题栏。
- 前端 `lib/platform.ts` 把平台写进 `<html data-platform="...">`，CSS 变量 `--titlebar-inset` / `--sidebar-top` 据此在 macOS 上预留标题栏高度，在 Windows / Linux 上不留空白。
- 字体栈已包含 `Segoe UI`、`Microsoft YaHei`、`Cascadia Mono`、`Noto Sans CJK SC` 等跨平台字体；快捷键统一用 `Cmd/Ctrl`（`metaKey || ctrlKey`）。
- 设置目录：`os.UserConfigDir()` → macOS `~/Library/Application Support/InkDesk`，Windows `%AppData%\InkDesk`，Linux `~/.config/InkDesk`。

## Windows 构建（在 macOS 上交叉编译）

Wails v3 的 Windows 实现使用纯 Go 的 WebView2 加载器（`CGO_ENABLED=0` 即可），所以可以在 macOS 上直接交叉编译：

```sh
GOARCH=amd64 PATH="$(go env GOPATH)/bin:$PATH" wails3 build GOOS=windows
# 产物：bin/inkdesk.exe（生成 .syso 时会写入图标、清单与版本信息）
```

或者不使用 Wails 任务、手动生成资源并编译：

```sh
(cd frontend && npm install && npm run build)
(cd build && wails3 generate syso -arch amd64 -icon windows/icon.ico \
  -manifest windows/wails.exe.manifest -info windows/info.json \
  -out ../wails_windows_amd64.syso)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -trimpath \
  -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin/inkdesk-windows-amd64.exe .
rm -f wails_windows_amd64.syso
```

Windows 打包元数据在 `build/windows/info.json`（产品名、描述、版权）与 `build/windows/wails.exe.manifest`；NSIS/MSIX 安装包任务在 `build/windows/Taskfile.yml`，正式发布前还需要代码签名证书（未签名的 exe 会被 SmartScreen 提示“更多信息 → 仍要运行”）。

## 给 Windows 测试朋友的最小清单

前置条件：

1. Windows 10（1809+）或 Windows 11，x64。
2. 已安装 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)（大多数电脑已自带；若应用启动后白屏/报缺少 WebView2，请安装 Evergreen Runtime）。
3. 已安装 [Node.js](https://nodejs.org)（LTS 即可，需在 PATH 中，或通过 nvm-windows / Volta / Scoop 安装，InkDesk 会自动探测）与 [Git for Windows](https://git-scm.com/download/win)。
4. 一个 Hexo 博客的**副本**（不要直接拿正在用的博客目录测试；先在副本目录运行过 `npm install`，确保 `node_modules/hexo` 存在）。把博客放在不含中文/空格的短路径下更稳妥（例如 `D:\blog-test`）。

测试步骤建议：

- [ ] 双击 `inkdesk-windows-amd64.exe`，SmartScreen 提示时选择「更多信息 → 仍要运行」。窗口顶部不应出现额外空白条；界面中文字体正常。
- [ ] 「选择博客目录」选中博客副本 → 文章列表出现（搜索可用中文/英文，正文搜索有「正文匹配」徽标，方向键 + 回车可打开文章）。
- [ ] 打开一篇文章：标题/正文修改后等待约 1 秒显示「已保存」；`Ctrl+S` 也能保存；关闭窗口或退出立即重新打开，修改仍在。
- [ ] 写作视图右侧预览：斜杠绝对路径图片 `/images/...` 和相对图片 `./pic.png` 能显示；粘贴截图能保存到 `source/images/YYYY/MM/` 并插入 Markdown。
- [ ] 新建文章 / 草稿 / 独立页面；新建独立页面后点 Toast 的「加入导航菜单」，检查主题配置 `menu` 多了一行且原注释未变。
- [ ] 历史版本：打开有 Git 提交的文章，点时钟图标可查看并恢复历史版本（只改工作区，不改 Git 历史）。
- [ ] 删除一篇文章：确认后文件进入 Windows 回收站，Toast 可点「撤销」恢复（回收站里可能留有一份副本，属预期）。
- [ ] 预览页：勾选「包含草稿」启动预览，浏览器能打开 `http://127.0.0.1:.../`；停止后进程应退出（任务管理器里没有残留 node）。
- [ ] 部署页：暂存、提交；推进远程后点「检查远程」「拉取合并」能快进；本地与远程分叉时给出终端处理的提示。
- [ ] 设置页：切换浅色 / 深色 / 跟随系统、中英文，重启后仍生效；关闭窗口和 Cmd 等无控制台黑窗闪现。

反馈时请附上：Windows 版本、复现步骤、界面截图，以及 `%AppData%\InkDesk\settings.json`（不含图床请求头时可发）。

## CI 与后续

- `.github/workflows/ci.yml` 在 macOS / Windows / Ubuntu 三平台跑 `go test ./internal/...`、前端类型检查、Vitest 与前端构建。平台专属行为（回收站、控制台窗口、标题栏）仍需真机冒烟。
- 已知待办：Windows 真机验证回收站 API 与关闭窗口钩子、Windows 代码签名 / 安装包、Linux WebKitGTK 版本兼容与 AppImage/deb 实测。
