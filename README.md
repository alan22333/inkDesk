<p align="center">
  <img src="build/appicon.png" width="112" alt="InkDesk 墨水瓶图标" />
</p>
<h1 align="center">InkDesk 墨案</h1>
<p align="center">
  <a href="README.en.md">English</a> · <strong>简体中文</strong>
</p>
<p align="center">
  <strong>静心写作，从容发布。</strong><br/>
  把静态博客的写作、配置、本地预览与 Git 部署收进同一张安静的书案。
</p>
<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go 1.26"></a>
  <a href="https://v3.wails.io/"><img src="https://img.shields.io/badge/Wails-v3.1-DF0000" alt="Wails v3"></a>
  <a href="https://react.dev"><img src="https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=161616" alt="React 18"></a>
  <a href="#跨平台"><img src="https://img.shields.io/badge/Platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey" alt="macOS, Windows, Linux"></a>
  <a href="#-支持的博客引擎"><img src="https://img.shields.io/badge/Engines-7%20static%20blog%20generators-b4432f" alt="Hexo, Hugo, Jekyll, Docusaurus, VitePress, Astro, Eleventy"></a>
  <a href="https://github.com/alan22333/inkDesk/releases/latest"><img src="https://img.shields.io/badge/Release-v0.2.0-b4432f?logo=github" alt="Latest release"></a>
</p>

<p align="center">所有文件都留在你自己的电脑上，不依赖任何在线服务。</p>

<p align="center">
  <img src="docs/screenshots/demo.gif" width="720" alt="InkDesk 界面导览：文章列表、写作视图、写作分析与本地预览" />
</p>

<p align="center"><sub>界面导览 · 文章列表 → 写作视图 → 写作分析 → 本地预览（截图轮播）</sub></p>

---

## ✨ 为什么是 InkDesk

- **专注一张书案，不切窗口** — 文章列表、全宽写作视图、站点/主题配置、本地预览、构建日志、Git 提交推送都在同一个桌面应用里完成。
- **七种静态博客，一套工作流** — 原生适配 **Hexo、Hugo、Jekyll、Docusaurus、VitePress、Astro、Eleventy**：新建文章、草稿发布、URL 预览、图片目录、构建命令都按各引擎的真实约定处理，而不是硬套 Hexo。
- **改配置不伤注释** — 自研的 `yamlio` / `tomlio` 做节点级改写：只改你动过的那一项，注释、键顺序、缩进和其他字段尽量原样保留；不确定时还有带校验的原始 YAML / TOML 编辑器兜底。
- **写入安全放在第一位** — 先备份、写临时文件、原子替换；删除进系统回收站并可一键撤销；历史版本可随时找回；不执行任何破坏性 Git 操作。
- **离线、安静、不打扰** — 无账号、无遥测、无网络字体；中英文界面、浅色 / 深色 / 跟随系统外观；轻量 Go 内核 + React 前端。

## 🎯 谁适合用 InkDesk

- **已经有 Hexo / Hugo / Jekyll 等静态博客**，不想为了改一个配置项、发一篇文章去记一堆命令和文件约定的人。
- **手头有一堆 Markdown 笔记**，想整理成自己的静态博客，但不想先花一个周末折腾主题和工具链的人。
- **同时维护公众号 / 知乎专栏的技术作者**：Markdown 写一次，就能导出带内联样式的富文本，直接粘贴排版。
- **在意数据归属的用户**：站点文件始终是本地普通文件，无账号、无遥测、无云端依赖，退出应用后也能照常用 Git 和习惯的编辑器接手。

## ⚖️ 和其他工具相比

| 能力 | InkDesk | Publii | VS Code + Front Matter | Typora / Obsidian |
|---|---|---|---|---|
| 直接接管已有的 Hexo / Hugo / Jekyll 等仓库 | ✅ 7 种引擎原生适配 | ⚠️ 以自有生成器与主题为主 | ✅ 依赖扩展与手工配置 | ❌ 纯编辑器 |
| 可视化修改站点配置并保留注释 | ✅ 节点级改写 + 原始编辑器 | ⚠️ 部分配置 | ⚠️ 多数需手改文件 | ❌ |
| 实时预览、公式、Mermaid、表格、内链、片段 | ✅ 内置 | ✅ 基础预览 | ✅ 需组合多个扩展 | ✅ 以编辑为主 |
| 发布前体检、发布后验证、定时发布 | ✅ 内置 | ❌ | ❌ | ❌ |
| 公众号 / 知乎富文本导出 | ✅ 三套排版主题、图片内嵌 | ❌ | ❌ | ⚠️ 复制受限 |
| Git 提交 / 推送 / 同步与冲突处理 | ✅ 内置，无破坏性操作 | ✅ 可配置 | ✅ 需配合终端或扩展 | ❌ |
| 本地优先、无账号、开源免费 | ✅ MIT | ✅ 开源 | ✅ | ⚠️ 许可与闭源情况不一 |

> 以上为功能概览，基于各工具公开信息（2026-12），具体能力以各项目最新版本为准。

## 🖼️ 界面预览

<p align="center">
  <img src="docs/screenshots/posts-light.png" width="48%" alt="文章列表（浅色）" />
  <img src="docs/screenshots/editor-light.png" width="48%" alt="写作视图与实时预览" />
</p>
<p align="center">
  <img src="docs/screenshots/settings-dark.png" width="48%" alt="设置与深色模式" />
  <img src="docs/screenshots/preview-dark.png" width="48%" alt="本地预览与构建日志" />
</p>

<p align="center"><sub>文章列表 · 写作视图 · 设置与外观 · 本地预览与构建</sub></p>

## 🚀 快速开始

### 下载安装（推荐）

前往 **[GitHub Releases](https://github.com/alan22333/inkDesk/releases/latest)** 直接下载 `v0.2.0`：

| 平台 | 下载文件 | 说明 |
|---|---|---|
| macOS（Apple Silicon / arm64） | [`InkDesk-0.2.0-macOS-arm64.zip`](https://github.com/alan22333/inkDesk/releases/download/v0.2.0/InkDesk-0.2.0-macOS-arm64.zip) | 解压得到 `inkdesk.app`；ad-hoc 签名、未公证，首次打开需右键「打开」或在「系统设置 → 隐私与安全性」允许 |
| Windows 10/11（x64） | [`InkDesk-0.2.0-Windows-x64.zip`](https://github.com/alan22333/inkDesk/releases/download/v0.2.0/InkDesk-0.2.0-Windows-x64.zip) | 解压得到 exe 与 `README-Windows.txt`；未签名，首次运行需在 SmartScreen 里选「更多信息 → 仍要运行」；需要 WebView2 Runtime、Node.js 与 Git for Windows |
| 校验值 | [`SHA256SUMS.txt`](https://github.com/alan22333/inkDesk/releases/download/v0.2.0/SHA256SUMS.txt) | 压缩包 SHA-256 |

> macOS 目前仅提供 arm64（Apple Silicon）构建；Intel Mac 与 Linux 可按下方「从源码构建」自行构建（Linux 需要 GTK4 + WebKitGTK 6.0）。详细平台差异见 [docs/platform.md](docs/platform.md)。

也可以从终端直接打开某个博客目录：

```sh
/Applications/inkdesk.app/Contents/MacOS/inkdesk /path/to/your-blog
# 或（从仓库本地构建时）
open -a bin/inkdesk.app --args /path/to/your-blog
```

### 使用流程

1. 启动 InkDesk，点击 **选择博客目录**，选中博客根目录（自动识别引擎类型）。
   没有现成的博客？点击 **试用示例站点**，应用会在自己的设置目录里生成一个带 3 篇演示文章与 1 篇草稿的 Hexo 示例站点并立即打开；到「预览」页点一次「安装依赖」即可看到效果。
2. 左侧窄导航切换：**文章 / 站点配置 / 主题配置 / 预览 / 部署 / 分析 / 设置**。
3. 点文章进入全宽写作视图：左侧写 Markdown，右侧实时预览；顶部「去部署」会先保存再跳到部署页。
4. 部署页：勾选更改 → 暂存 → 提交 → 推送。若仓库连了 Netlify，推送后会自动重新构建。

## 🧩 支持的博客引擎

| 引擎 | 状态 | 约定与支持范围 |
|---|---|---|
| **Hexo** | ✅ | 站点配置 + NexT 主题表单；复刻 `hexo new`、slugize、permalink；`_posts` / `_drafts`；新建独立页面后可一键加入 NexT 导航菜单；图片存 `source/images`；`hexo server` / `hexo generate` / `hexo clean` / `hexo deploy` |
| **Hugo** | ✅ | `hugo.toml` / `hugo.yaml` 常用字段表单；YAML（`---`）与 TOML（`+++`）Front Matter 保注释编辑；`draft: true` 草稿语义；按 `archetypes` 新建；`content/posts`（或 `content/blog`、`content/post`）；`permalinks` / `uglyURLs` URL 计算；图片存 `static/images`；`hugo server --buildDrafts` / `hugo` |
| **Jekyll** | ✅ | `_config.yml` 表单；`_posts/YYYY-MM-DD-title.md` 与 `_drafts`；发布草稿自动补齐日期前缀；`permalink`（date / pretty / none / ordinal / weekdate / 自定义模式）URL 计算；`bundle exec jekyll` 或 `jekyll`；清理 `_site` 与 `.jekyll-cache`；图片存根目录 `images/` |
| **Docusaurus** | ✅ | `blog/` 文章管理；`draft: true` 草稿语义；`static/images` 图片；调用本地 `node_modules/@docusaurus/core` CLI 预览与构建；清理 `build/` 与 `.docusaurus/` |
| **VitePress** | ✅ | 识别 `.vitepress/config.*`（站点根或 `docs/`、`src/`）；文章与页面位于内容目录，默认文章目录 `posts` / `blog`；JS/TS 配置只读展示并可外部打开；图片存 `<内容>/public/`；`vitepress dev/build` |
| **Astro** | ✅ | 识别 `astro.config.*`；文章默认来自 `src/content/blog`（或 `src/pages/blog`）；`draft: true` 草稿语义；JS/TS 配置只读展示；图片存 `public/`；`astro dev/build` |
| **Eleventy (11ty)** | ✅ | 识别 `.eleventy.js` / `eleventy.config.*`；按 `src/posts`、`posts`、`content/posts` 等常见目录识别文章与来源；JS 配置只读展示；图片存站点根目录；`eleventy --serve` 与构建 |
| VuePress / Gatsby | 🧭 规划中 | 按 `engine.Engine` 接口扩展，详见 [docs/adapters.md](docs/adapters.md) |

> 引擎以「适配器」实现：文章读写、搜索、历史版本、预览、部署、Git 与前端界面共用同一套内核。新引擎主要只需实现 `internal/engine/engine.go` 中的接口，并可选用 Front Matter 方言、图片目录、清理器、草稿改名等可选能力接口。欢迎贡献新的适配器。

## 🛠 功能亮点

### 写作

- **文章列表**：搜索标题、摘要、标签、分类或**正文**（正文命中带「正文匹配」徽标）；按已发布 / 草稿 / 未发布筛选；按分类层级、标签筛选；按日期 / 标题 / 修改时间排序；每批 50 篇分批渲染，方向键上下选择、回车打开。
- **实时预览**：CodeMirror 6 编辑器 + markdown-it / KaTeX / highlight.js 预览，支持任务列表、脚注、属性语法、Mermaid 图表、代码块复制与折叠；支持分栏、仅源码、仅预览；预览中的站内绝对/相对图片会直接读取站点文件（含 Hexo 文章同名资源目录）。
- **快捷工具栏与快捷键**：标题、粗体/斜体、代码、引用、列表、链接、表格、图片库一键插入；输入 `/` 唤出斜杠命令；`⌘/Ctrl+K` 打开全局命令面板（搜索文章、切换页面、执行操作）、`⌘/Ctrl+S` 保存、`⌘/Ctrl+N` 新建文章、`⌘/Ctrl+F` 搜索、`⌘/Ctrl+B/I/Shift+K` 格式化，按 `?` 查看完整快捷键表。
- **更接近 WYSIWYG 的写作**：可视化表格编辑器（表头/单元格/增删行列，自动替换光标所在表格）；Markdown 预览中可点击图片编辑 alt、题注、宽度，拖动图片边角即可缩放；分栏模式同步滚动；内置 Markdown 检查（标题层级、未闭合代码块、空白问题等）与一键格式化。
- **站内链接与片段模板**：编辑器输入 `[[` 搜索并插入指向其他文章或页面的 Markdown 链接，预览中点击站内链接直接打开对应文章；工具栏「片段」可保存常用 Markdown 片段与文章模板（支持 `{{title}}`、`{{date}}`、`{{cursor}}` 等变量），新建文章时可选择模板作为正文骨架。
- **多平台富文本导出**：写作视图右上角分享按钮把当前正文生成为内联样式的富文本，内置「墨案 / 极简 / 海盐」三套排版主题，本地图片自动内嵌 Base64，一键复制富文本或 HTML 源码，可直接粘贴到微信公众号、知乎、掘金编辑器。
- **多标签页与状态**：写作视图可同时打开多篇文章并在标签栏切换；顶部显示字数与预计阅读时间；新建文章时可修改 slug 与日期并实时预览最终文件路径。
- **摘要条**：标题、分类、标签、日期、摘要、TOC 开关行内编辑；「其他字段」按需展开，其余 Front Matter 字段原样保留。
- **自动保存**：停止输入约 1 秒保存，`Cmd/Ctrl+S` 立即保存；关闭窗口或退出应用前强制保存未落盘的修改。
- **冲突与历史**：文件被外部修改时提供「另存为副本」或「重新加载」；历史版本弹窗可查看 Git 中历次提交内容并一键恢复（先备份当前文件，不改写 Git 历史）。
- **草稿流转与批量操作**：草稿一键发布；已发布文章可退回草稿；多选文章后批量发布/退回草稿/加标签/删除（可撤销）；标签与分类可全局重命名、合并、删除并在所有文章中同步；重命名时会对比新旧 URL 并明确警告旧链接失效；删除进回收站并可「撤销」。
- **图片**：粘贴或拖入图片后可确认文件名与 alt 文本；超过 2MB 的截图自动压缩；内置图片库可浏览/插入本地图片并清理未被引用的图片；预览中点击图片可编辑题注（title）与宽度，拖动缩放手柄可调整显示宽度；Hexo 开启 `post_asset_folder` 时自动存入文章资源目录。
- **导入与采集**：文章列表新增「导入」对话框——输入网页地址抓取正文保存为草稿；从本地 Markdown / Obsidian 文件夹批量导入（自动转换 `[[双链]]` 与 `![[嵌入]]`）；把剪贴板文本直接存为草稿。仓库还提供 `extensions/chrome-clip` 浏览器扩展，点击工具栏图标即可把当前网页剪藏进草稿箱（通过本机 127.0.0.1 端点写入）。

### 写作分析与内容日历

- 侧栏「分析」页：KPI 卡片（已发布文章、累计字数、连续写作天数、草稿箱）、月度文章/字数趋势面积图（悬停查看每月数据、可切换指标）、一年写作热力图（Git 提交活动、连续/最长连续/活跃天数）、高频标签与分类排行。
- 内容日历：按月查看已发布、草稿、未发布与待发布（未来日期）文章，点击即可打开编辑；侧栏列出草稿箱（按修改时间与距今天数）和待发布日程。
- **定时发布**：在「待发布日程」里可为未来日期的草稿 / 未发布文章点「定时发布」，到达文章日期时自动转为已发布（草稿会移入文章目录；Hugo 等前台隐藏字段会切为公开）；应用打开期间每 30 秒检查一次，再次打开站点时会补发已到期项，并提示「去部署」。

<p align="center">
  <img src="docs/screenshots/analytics-light.png" width="48%" alt="写作分析总览：KPI 卡片、月度趋势与标签分类排行（浅色）" />
  <img src="docs/screenshots/analytics-dark.png" width="48%" alt="写作分析总览：KPI 卡片、月度趋势与标签分类排行（深色）" />
</p>
<p align="center">
  <img src="docs/screenshots/analytics-light-calendar.png" width="48%" alt="一年写作热力图与内容日历（浅色）" />
  <img src="docs/screenshots/analytics-calendar-dark.png" width="48%" alt="一年写作热力图与内容日历（深色）" />
</p>

<p align="center"><sub>写作分析总览 · 一年写作热力图与内容日历（浅色 / 深色）</sub></p>

### 配置

- **可视化表单**：Hexo 站点配置 + NexT 主题配置、Hugo（`hugo.toml` / `hugo.yaml`）、Jekyll `_config.yml`；字段附带说明与原始注释，改动高亮并可单独还原。
- **保注释改写**：`internal/yamlio`（YAML）与 `internal/tomlio`（TOML）只改目标节点，注释、顺序与格式尽量逐字节保留。
- **原始编辑器**：按 YAML / TOML 校验语法并定位错误；Docusaurus / VitePress / Astro / Eleventy 的 JS/TS 配置以只读方式展示，可一键用外部编辑器打开；Hugo 主题自身配置也可只读查看。

### 本地预览与构建

- 一键启动当前引擎的本地服务器（自动选空闲端口），应用内窗口或系统浏览器打开；退出应用自动停止。
- **包含草稿**开关：Hexo `--draft`、Hugo `--buildDrafts`、Jekyll `--drafts`；运行中切换自动重启预览。
- **依赖安装**：检测到 Node 类引擎缺少依赖时，可就地运行 `npm install` 并流式查看日志；站点问题提示条提供「安装依赖 / 复制命令 / 打开文档」按钮。
- 构建 / 清理并构建 / 引擎自带部署命令，输出日志流式显示、支持取消；失败时给出缺依赖、端口占用、YAML 错误等提示。

### Git 部署

- 显示分支、上游、领先 / 落后提交数；文件清单带增删行数，可展开完整 diff。
- 勾选暂存 / 取消暂存；自动生成提交信息（如「新增文章：xxx」「更新主题配置」）。
- 提交并推送；「检查远程」刷新状态，「拉取合并」以快进（`--ff-only`）同步远程新提交；远程领先、分叉、认证失败时给出下一步提示。
- 推送成功后给出站点与 Netlify 入口链接。
- **发布前体检**：一键扫描全站——失效图片与站内文件链接、重复 URL、缺少标题/日期/摘要、未来日期提醒、过大图片、缺失 alt、疑似重复的标签写法等，按错误 / 警告 / 提示分级并可直接跳到对应文章或在文件夹中定位；也可从命令面板打开。
- **发布后验证**：推送成功后自动（或手动）请求站点首页与本次推送文章的线上 URL，检查 HTTP 状态、标题是否匹配以及是否发生重定向；未配置站点地址时会给出提示。
- **同步与冲突**：一键「同步远程」先 fetch，本地严格落后时自动快进合并；双方都有提交时提示分叉且不改动文件。合并冲突提供可视化解决面板：左右对比本地/远程版本，可一键采用某一侧、两者都保留、外部编辑后标记已解决。
- **分支与历史**：可查看本地分支并安全切换（`git switch`，有未提交冲突会被 Git 拒绝）；最近提交可展开查看文件清单与 diff，并可将单个文件恢复为某次提交的版本。
- **只做** `add / commit / push / fetch / pull --ff-only / switch`，**绝不**强推、重置或丢弃修改。

### 图片方案

- **本地目录（默认）**：按引擎约定存放（Hexo `source/images`、Hugo/Docusaurus `static/images`、Jekyll `images`、VitePress `<内容>/public/images`、Astro `public/images`、Eleventy `images`），按 `YYYY/MM` 归档并插入 `/images/YYYY/MM/文件名`。
- **图床**：兼容 PicGo 的 HTTP 上传接口（multipart 表单），可自定义字段名、请求头与返回 JSON 的取值路径，并可在设置页测试连通性。

### 外观与语言

- 中文优先，英文界面可选，切换即时生效并记住选择。
- 浅色 / 深色 / 跟随系统三种外观，在设置里直接切换；无网络字体，离线可用。

### 跨平台

macOS / Windows / Linux 共用同一套核心：Node 探测、回收站、控制台窗口隐藏、标题栏留白按平台适配；CI 在三平台运行内部测试与前端检查。打上 `v*` 标签后，[release.yml](.github/workflows/release.yml) 会自动在 macOS（arm64 / Intel）、Windows（x64）与 Linux（x64）构建打包并生成 `SHA256SUMS.txt`。Windows 试用版与验证清单见 [docs/platform.md](docs/platform.md)，Homebrew / Scoop / winget 的分发模板与步骤见 [packaging/README.md](packaging/README.md)。

## 🔒 数据安全

- 所有写文件操作都是「先备份 → 写临时文件 → 原子替换」。旧文件保存在
  `~/Library/Application Support/InkDesk/backups/<站点哈希>/<原相对路径目录>/<时间戳>-<文件名>`（同目录最多保留最近 40 份）。
- 删除文章优先移到系统回收站（macOS `~/.Trash` / Linux FreeDesktop 回收站 / Windows 回收站）；跨卷或回收站不可用时在应用备份目录留副本；Toast 上可一键撤销。
- 所有命令直接执行，不经过 shell；前端传入的路径全部限定在站点根目录内。
- Git 只提供状态 / diff / 暂存 / 取消暂存 / 提交 / 推送 / 拉取 / 快进合并。
- 预览服务随应用退出自动终止。

## 🏗 从源码构建

前置要求：

- Go 1.26+（Wails v3.1.0 的要求；若本机 Go 较旧，执行 `go env -w GOTOOLCHAIN=auto`）
- Node.js 20+ 与 npm
- Wails v3 CLI：`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`
- 确保 `wails3` 解析到 v3.1.0（`wails3 version`），例如把 `$(go env GOPATH)/bin` 放到 `PATH` 前面；旧版 alpha 的绑定生成和任务参数不兼容。
- 可选：`go-task`（`brew install go-task`）

```sh
npm --prefix frontend install
wails3 generate bindings -ts -i   # 生成 frontend/bindings（不入库）
wails3 dev                        # 开发模式（热重载）
wails3 build                      # 产物：bin/inkdesk
wails3 package                    # 产物：bin/inkdesk.app

# 在 macOS 上交叉编译 Windows x64 试用版：
GOARCH=amd64 wails3 build GOOS=windows   # 产物：bin/inkdesk.exe
```

> `frontend/bindings` 由 `wails3 generate bindings -ts -i` 生成并已加入 `.gitignore`；`wails3 build` 也会自动重新生成。

## 🧪 测试

```sh
go test ./...                                   # 内核 + 服务层单元测试（不需要 Node）
cd frontend && npm test && npm run typecheck    # 前端纯逻辑测试 + 类型检查

# 可选：对「真实博客的副本」跑服务层端到端（构建、预览、提交、推送）
INKDESK_E2E_DIR=~/dev/inkdesk-e2e/verify go test ./internal/service -run TestE2ECopy -v
```

`TestE2ECopy` 需要按 `internal/service/e2e_test.go` 顶部注释准备副本目录（`my-blog` + `origin.git`，`node_modules` 可用软链接）。测试绝不触碰真实博客。

Go 测试覆盖 `yamlio` / `tomlio` 保注释编辑、`post` 的 YAML/TOML Front Matter 与草稿方言、git、runner、四个引擎适配器以及服务层流程；前端 Vitest 覆盖筛选排序、Front Matter 脏检查、提交信息建议、图片路径判断与外观设置等纯函数。

## 📁 项目结构

```
inkdesk/
├── main.go                  # Wails 应用入口、窗口、服务注册、事件注册
├── internal/
│   ├── engine/              # 引擎接口 + 注册表
│   │   ├── hexo/            # Hexo 适配器（含 NexT 主题 schema）
│   │   ├── hugo/            # Hugo 适配器（TOML/YAML 配置与 Front Matter）
│   │   ├── jekyll/          # Jekyll 适配器
│   │   ├── docusaurus/      # Docusaurus 适配器
│   │   ├── vitepress/       # VitePress 适配器
│   │   ├── astro/           # Astro 适配器
│   │   └── eleventy/        # Eleventy (11ty) 适配器
│   ├── post/                # 文章模型与 Front Matter 解析/序列化
│   ├── yamlio/              # 保注释的 YAML 节点级读写
│   ├── tomlio/              # 保注释的 TOML 节点级读写
│   ├── runner/              # 命令执行器（流式输出、取消、进程组）
│   ├── git/                 # git 状态 / diff / 暂存 / 提交 / 推送 / 拉取
│   ├── image/               # 图片保存：本地目录 / HTTP 图床
│   ├── platform/            # 平台差异（Node/工具探测、回收站、标题栏…）
│   ├── settings/            # 应用设置（最近站点、图片方案、语言、外观）
│   └── service/             # 暴露给前端的服务（App/Post/Config/Preview/Deploy/Image）
├── frontend/
│   ├── src/pages/           # 文章列表、写作视图、配置、预览、部署、设置
│   ├── src/components/      # 摘要条、CodeMirror、工具栏、Markdown 预览、历史版本、图片库、备份/标签弹窗、Toast…
│   ├── src/lib/             # 纯函数（筛选排序、Front Matter 辅助、提交建议、外观）
│   ├── src/locales/         # 中英文文案
│   └── bindings/            # 自动生成，勿手改
├── build/                   # Wails 打包资源（图标、plist、Taskfile）
└── docs/                    # 设计文档、适配器指南、平台说明、界面截图
```

## ⚠️ 已知限制

- 可视化表单覆盖 Hexo 站点 + NexT、Hugo 站点、Jekyll 站点；Docusaurus / VitePress / Astro / Eleventy 的 JS/TS 配置与 Hugo 主题配置以只读方式展示，需要用外部编辑器修改。
- Hugo 的 TOML 配置表单只覆盖顶层常用字段（嵌套表与复杂结构可在原始 TOML 编辑器中修改）；TOML 类型的 archetype 会退回内置 YAML 模板。
- Jekyll 草稿发布会把 `_drafts/标题.md` 改名为 `_posts/YYYY-MM-DD-标题.md`（日期取 Front Matter 的 `date`，缺失时用当天）；非默认 `collections` 或插件不在覆盖范围内。
- Docusaurus 草稿在开发预览中是否显示取决于 Docusaurus 自身行为；`blog/` 之外的 `docs/` 与 React 页面不在文章列表中。
- VitePress / Astro / Eleventy 没有固定的博客目录约定，文章目录与 permalink 是按常见结构近似识别与计算的；遇到特殊配置时可通过文章路径和设置页的引擎说明确认范围。
- 图片的 HTTP 请求头（可能含密钥）目前明文保存在应用设置文件（仅本机），尚未接入系统钥匙串。
- Markdown 预览已内置 KaTeX、代码高亮、任务列表、脚注、`markdown-it-attrs` 与 Mermaid；首次渲染 Mermaid 图表需要按需加载对应模块，离线可用但会略慢。
- 拉取合并只做快进（fast-forward）：本地有未推送提交且远程也有新提交（分叉）时不会自动合并或变基，请在终端 `git pull --rebase`（或手动合并）后再推送。

## 👥 Contributors

- [@alan22333](https://github.com/alan22333) — 作者与维护者
- [Claude Code](https://claude.com/claude-code) — AI 结对编程助手（实现、测试与文档）

## 🤝 参与贡献

- 新的博客引擎适配器：见 [docs/adapters.md](docs/adapters.md)，以 Hugo / Jekyll / Docusaurus / VitePress / Astro / Eleventy 的实现为参考。
- 设计思路与架构：见 [docs/superpowers/specs/2026-12-23-inkdesk-design.md](docs/superpowers/specs/2026-12-23-inkdesk-design.md)。
- 开发与测试约定、提交 PR 的步骤：见 [CONTRIBUTING.md](CONTRIBUTING.md)。
- 功能规划与下一步方向：见 [ROADMAP.md](ROADMAP.md)；版本变更见 [CHANGELOG.md](CHANGELOG.md)。
- 使用中遇到问题或有想法：[Issues](https://github.com/alan22333/inkDesk/issues) 与 [Discussions](https://github.com/alan22333/inkDesk/discussions) 都欢迎；安全问题请按 [SECURITY.md](SECURITY.md) 私密报告。
- 也可以只做一件小事：在 [Discussions 的 Showcase](https://github.com/alan22333/inkDesk/discussions) 里晒晒用 InkDesk 维护的博客，或者给项目点一个 Star，让更多写博客的人看到它。

## 📄 许可

[MIT](LICENSE)

---

<p align="center"><sub>English README: <a href="README.en.md">README.en.md</a></sub></p>

