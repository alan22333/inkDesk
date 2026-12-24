# InkDesk 墨案

> 静心写作，从容发布。

InkDesk 是一个开源的桌面应用，把静态博客的**文章管理、配置编辑、本地预览与 Git 部署**收进同一张「书案」，现支持 Hexo、Hugo、Jekyll 与 Docusaurus。所有文件都留在你自己的电脑上，不依赖任何在线服务。

后端用 Go（[Wails v3](https://v3.wails.io/)），前端用 React + TypeScript；内核按「引擎适配器」设计，已内置 Hexo、Hugo、Jekyll、Docusaurus 四种引擎，后续还可扩展 VitePress、Astro 等。

## 功能

- **文章管理**
  - 列表：搜索标题/摘要/标签/分类或**正文**（正文命中带「正文匹配」徽标），按状态（已发布 / 草稿 / 未发布）筛选，按分类层级与标签筛选，按日期 / 标题 / 修改时间排序；列表分批渲染（每批 50 篇），方向键上下选择、回车打开。
  - 列表同时包含 `source/` 下的独立页面（带「页面」徽标）。
  - 新建：从 `scaffolds` 模板生成（文章 / 草稿 / 独立页面）；文章文件名遵循站点的 `new_post_name`，独立页面生成在 `source/<标题>/index.md`。新建独立页面后会提示「加入导航菜单」，一键把页面写进 NexT 的 `menu`（保注释）。
  - 写作视图（全宽）：顶部摘要条（标题、分类、标签、日期、摘要、toc 开关）+「其他字段」按需展开并直接编辑原始 YAML；其余字段原样保留。
  - 正文用 CodeMirror 6 编辑，右侧实时预览（markdown-it + KaTeX + highlight.js，对齐 `hexo-renderer-markdown-it` 的 `breaks` / `linkify` / `typographer` 配置）。可切换分栏 / 仅源码 / 仅预览；预览中的站内图片（`/images/...` 以及相对文章的 `./pic.png`）会直接读取站点 `source/`、`public/` 或文章同名资源目录显示。
  - 粘贴或拖入图片即按当前图片方案保存并插入 Markdown 引用。
  - `Cmd/Ctrl+S` 保存，停止输入约 1 秒自动保存；关闭窗口或退出应用前会先强制保存未落盘的修改。
  - 冲突处理：文件被外部修改导致保存冲突时，可把本地版本「另存为副本」或「重新加载」磁盘版本。
  - 历史版本：查看该文章在 Git 历史中的历次提交与内容，并一键恢复为任一版本（先备份当前文件，不改写 Git 历史）。
  - 重命名：如果 permalink 含 `:title`，会明确警告旧 URL 将失效并对比新旧链接；独立页面按目录重命名（`source/旧目录/index.md` → `source/新目录/index.md`）并提示页面 URL 变化。
  - 删除：移到系统回收站（或应用备份目录），提示条上可直接「撤销」恢复到原位置。
  - 草稿：`_drafts` 中的文件可一键移动到 `_posts` 发布；已发布文章也可「退回草稿」移回 `_drafts`。
- **配置可视化编辑**
  - 站点配置（Hexo `_config.yml`、Hugo `hugo.toml/yaml`、Jekyll `_config.yml`）与 NexT 主题配置：按分组表单编辑常用字段；YAML 字段附带原始注释作为提示；改过的字段高亮并可单独还原。Hugo 的 TOML 配置同样支持表单分项改写并保留注释与其他键。
  - 表单写入走自研的保注释读写（YAML 用 `internal/yamlio`，TOML 用 `internal/tomlio`）：只改目标节点，注释、顺序与其余格式尽量逐字节保留。文章 Front Matter 同样支持 YAML（`---`）与 Hugo 常用的 TOML（`+++`）。
  - 「原始 YAML」编辑器作为兜底（TOML 配置则按 TOML 校验）：保存前校验语法并定位错误。Docusaurus 的 JS/TS 配置暂不支持编辑，页面会给出说明。
- **本地预览与构建**
  - 一键启动当前引擎的本地服务器（Hexo `hexo server`、Hugo `hugo server`、Jekyll `jekyll serve`、Docusaurus `docusaurus start`，自动选空闲端口），在应用内窗口或系统浏览器打开；退出应用自动停止。「包含草稿」开关让预览同时渲染草稿（Hexo `--draft`、Hugo `--buildDrafts`、Jekyll `--drafts`；运行中切换会自动重启）。
  - 一键构建 / 清理并构建 / 引擎自带部署命令（Hexo `hexo generate`/`hexo deploy`、Hugo `hugo`、Jekyll `jekyll build`、Docusaurus `docusaurus build`），输出日志流式显示，支持取消；失败时根据输出提示常见原因（缺依赖、端口占用、YAML 错误）。清理会直接删除各引擎的输出目录与缓存（Hugo `public/`、Jekyll `_site/` 与 `.jekyll-cache`、Docusaurus `build/` 与 `.docusaurus/`）。
- **Git 提交与部署**
  - 显示分支、上游、领先/落后提交数；文件清单带增删行数，可展开查看完整 diff。
  - 勾选文件暂存 / 取消暂存，输入或自动生成提交信息（如「新增文章：xxx」），提交并推送；「检查远程」刷新远程状态，「拉取合并」以快进（`--ff-only`）方式同步远程新提交，远程领先时给出提示。
  - 推送成功后给出站点与 Netlify 入口链接。
  - 只做 `add / commit / push / fetch / pull --ff-only`，**绝不**强推、重置或丢弃修改；非快进、分支分叉、认证失败等问题只给出处理建议。
- **跨平台**：macOS / Windows / Linux 共用同一套核心；Node 探测、回收站、控制台窗口隐藏、标题栏留白按平台适配。Windows 试用版与验证清单见 [docs/platform.md](docs/platform.md)，CI 在三平台运行内部测试与前端检查。
- **图片方案（可插拔）**
  - 本地目录（默认）：保存到 `source/images/YYYY/MM/`，插入 `/images/YYYY/MM/文件名`。
  - 图床：兼容 PicGo 的 HTTP 上传接口（multipart 表单），可自定义字段名、请求头与返回 JSON 的取值路径，并可在设置页测试连通性。
- **其他**
  - 最近站点、切换博客目录、站点健康检查（Node、依赖、Git）。
  - 中文优先，英文界面可选；浅色 / 深色 / 跟随系统三种外观可在设置里直接切换（默认跟随系统）；无网络字体，离线可用。

## 安装与构建

### 直接使用打包好的应用

`bin/inkdesk.app` 是 macOS 应用包（ad-hoc 签名，首次打开需在「系统设置 → 隐私与安全性」里允许）。

Windows 10/11 (x64) 的试用版单文件是 `bin/inkdesk-windows-amd64.exe`（打包好的发送版：`bin/inkdesk-windows-amd64.zip`，内含 `README-Windows.txt`）（未签名，首次运行需在 SmartScreen 里选「更多信息 → 仍要运行」；需要系统有 WebView2 Runtime 和 Node.js、Git for Windows）。给 Windows 试用者的检查清单与已知差异见 [docs/platform.md](docs/platform.md)。

也可以从终端直接打开某个博客：

```sh
bin/inkdesk /path/to/your-blog
# 或
open -a bin/inkdesk.app --args /path/to/your-blog
```

### 从源码构建

前置要求：

- Go 1.26+（Wails v3.1.0 的要求；若本机 Go 较旧，执行 `go env -w GOTOOLCHAIN=auto` 让 Go 自动获取）
- Node.js 20+ 与 npm
- Wails v3 CLI：`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`
- 确保 `wails3` 解析到 v3.1.0（`wails3 version`），例如把 `$(go env GOPATH)/bin` 放到 `PATH` 前面；旧版 alpha 的生成结果和任务参数不兼容。
- 可选：`go-task`（`brew install go-task`），Taskfile 任务会用到

```sh
npm --prefix frontend install
wails3 generate bindings -ts -i   # 生成 frontend/bindings（不入库）
wails3 dev                        # 开发模式（热重载）
wails3 build                      # 产物：bin/inkdesk
wails3 package                    # 产物：bin/inkdesk.app

# 在 macOS 上交叉编译 Windows x64 试用版（需要 GOARCH=amd64）：
GOARCH=amd64 wails3 build GOOS=windows   # 产物：bin/inkdesk.exe
```

> `frontend/bindings` 由 `wails3 generate bindings -ts -i` 生成并已加入 `.gitignore`；`wails3 build` 也会自动重新生成。

## 使用

1. 启动 InkDesk，点击「选择博客目录」，选中 Hexo 博客根目录（含 `package.json` 里有 `hexo` 依赖、且有 `_config.yml`）。
2. 左侧窄导航切换：**文章 / 站点配置 / 主题配置 / 预览 / 部署 / 设置**。
3. 点击文章进入全宽写作视图，左上角返回列表；顶部「去部署」会先保存再跳到部署页。
4. 部署页：勾选更改 → 暂存 → 提交 → 推送。若仓库连了 Netlify，推送后会自动重新构建。

## 数据安全

- 所有写文件操作都是「先备份 → 写临时文件 → 原子替换」。被覆盖的旧文件保存在
  `~/Library/Application Support/InkDesk/backups/<站点哈希>/<原相对路径目录>/<时间戳>-<文件名>`（同一目录下最多保留最近 40 份）。
- 删除文章优先移到系统回收站（macOS `~/.Trash` / Linux FreeDesktop 回收站 / Windows 回收站）；跨卷、系统回收站不可用或 Windows 需要「撤销」副本时，会在应用备份目录留一份副本。详见 [docs/platform.md](docs/platform.md)。
- 所有命令直接执行，不经过 shell；前端传入的路径都限定在站点根目录内。
- Git 只提供 状态 / diff / 暂存 / 取消暂存 / 提交 / 推送 / 拉取。
- 预览服务随应用退出自动终止。

## 支持的博客引擎

| 引擎 | 状态 | 说明 |
|---|---|---|
| Hexo | 支持 | 站点配置表单 + NexT 主题表单（未覆盖的字段走原始 YAML）；复刻 `hexo new`、slugize、permalink 计算；`_posts` / `_drafts`；图片默认存 `source/images`；`hexo deploy` |
| Hugo | 支持 | `hugo.toml/yaml` 配置表单（常用顶层字段）；YAML / TOML Front Matter 保注释编辑；`draft: true` 草稿语义；按 `archetypes` 新建；`content/posts`（或已有 `content/blog`、`content/post`）；`permalinks` / `uglyURLs` URL 计算；图片存 `static/images`；`hugo server --buildDrafts` / `hugo` |
| Jekyll | 支持 | `_config.yml` 配置表单；YAML Front Matter；`_posts/YYYY-MM-DD-title.md` 与 `_drafts`；发布草稿自动补齐日期前缀；`permalink`（date / pretty / none / ordinal / 自定义模式）URL 计算；`bundle exec jekyll` 或 `jekyll`；图片存站点根目录 `images/`；清理 `_site` 与 `.jekyll-cache` |
| Docusaurus | 支持 | `blog/` 文章管理、`draft: true` 草稿语义、`static/images` 图片；调用本地 `node_modules/@docusaurus/core` CLI 预览与构建；JS/TS 配置（`docusaurus.config.js/ts`）暂不支持可视化编辑；独立 Markdown 页面不支持（Docusaurus 页面是 React 组件） |
| VitePress / Astro / VuePress | 规划中 | 需要实现 `engine.Engine` 接口（可参考 `docs/adapters.md`） |

新增引擎见 [docs/adapters.md](docs/adapters.md)。

## 开发

```
inkdesk/
├── main.go                  # Wails 应用入口、窗口、服务注册、事件注册
├── internal/
│   ├── engine/              # 引擎接口 + 注册表；hexo/ 是 Hexo 适配器
│   ├── post/                # 文章模型与 Front Matter 解析/序列化（只改变化的字段）
│   ├── yamlio/              # 保注释的 YAML 节点级读写
│   ├── runner/              # 命令执行器（流式输出、取消、进程组、输出上限）
│   ├── git/                 # git 状态 / diff / 暂存 / 提交 / 推送 / 拉取
│   ├── image/               # 图片保存：本地目录 / HTTP 图床
│   ├── settings/            # 应用设置（最近站点、图片方案、语言、外观）
│   └── service/             # 暴露给前端的服务（App/Post/Config/Preview/Deploy/Image）
├── frontend/
│   ├── src/pages/           # 文章列表、写作视图、配置、预览、部署、设置
│   ├── src/components/      # 摘要条、CodeMirror 封装、Markdown 预览、Modal、Toast…
│   ├── src/lib/             # 纯函数（筛选排序、Front Matter 辅助、提交信息建议、错误解析）
│   ├── src/locales/         # 中英文文案
│   └── bindings/            # 自动生成，勿手改
├── build/                   # Wails 打包资源（图标、plist、Taskfile）
└── docs/                    # 设计文档与适配器开发指南
```

测试：

```sh
go test ./...                                   # 内核 + 服务层单元测试（不需要 Node）
cd frontend && npm test && npm run typecheck    # 前端纯逻辑测试 + 类型检查

# 可选：对「真实博客的副本」跑服务层端到端（构建、预览、提交、推送）
INKDESK_E2E_DIR=~/dev/inkdesk-e2e/verify go test ./internal/service -run TestE2ECopy -v
```

`TestE2ECopy` 需要按 `internal/service/e2e_test.go` 顶部注释准备副本目录（`my-blog` + `origin.git`，`node_modules` 可用软链接）。测试绝不触碰真实博客。

## 已知限制

- 主题配置表单目前只覆盖 Hexo 的 NexT；Hugo / Jekyll 只提供站点配置表单，主题自身的配置走各自主题目录（或原始文件），Docusaurus 的 JS/TS 配置暂不支持编辑。
- Hugo 的 TOML 配置表单只覆盖顶层常用字段（嵌套表与复杂结构可在原始 TOML 编辑器中修改）；Hugo 若使用 TOML 类型的 archetype 会退回内置 YAML 模板。
- Jekyll 的草稿发布会把 `_drafts/标题.md` 改名为 `_posts/YYYY-MM-DD-标题.md`（日期取 Front Matter 中的 date，缺失时用当天）；已有站点若使用非默认 `collections` 目录或插件不在覆盖范围内。
- Docusaurus 的草稿（`draft: true`）在开发预览中是否显示取决于 Docusaurus 自身行为；其 `blog/` 之外的文档（`docs/`）和 React 页面不在文章列表中。
- 图片的 HTTP 请求头（可能含密钥）目前明文保存在应用设置文件（仅本机），尚未接入系统钥匙串。
- Markdown 预览未内置 `markdown-it-attrs`、脚注等扩展插件；正文渲染以 KaTeX、代码高亮和常用语法为准。
- 拉取合并只做快进（fast-forward）：本地有未推送提交且远程也有新提交（分叉）时不会自动合并或变基，请在终端 `git pull --rebase`（或手动合并）后再推送。

## 许可

[MIT](LICENSE)

---

**English (short):** InkDesk is an open-source desktop app (Wails v3 + Go + React) for managing Hexo blogs: post list and a focused writing view with live Markdown/KaTeX preview, comment-preserving visual editing of `_config.yml` and the NexT theme config, one-click local preview/build, pluggable image storage (local folder or PicGo-compatible HTTP upload), and safe Git commit & push. Your files never leave your computer. See the sections above for build steps (`wails3 build` / `wails3 package`).
