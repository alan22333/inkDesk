# InkDesk（墨案）设计说明

日期：2026-12-23 · 状态：v1 已实现（Hexo）

## 目标

给 Hexo 这类静态博客一个通用、开源、离线的桌面工作台：文章管理 + 写作、配置可视化编辑、本地预览/构建、Git 提交与部署，四件事集中在一个应用里。数据全部留在本地文件系统上；不引入在线服务依赖（不依赖 Decap/Netlify Identity 之类的在线 CMS）。

**引擎范围**：内置 Hexo、Hugo、Jekyll、Docusaurus、VitePress、Astro、Eleventy 七个适配器；内核按「适配器」设计，可继续扩展 VuePress / Gatsby 等（见 `docs/adapters.md`）。

## 技术选型

| 层 | 选择 | 理由 |
|---|---|---|
| 桌面框架 | Wails v3.1.0（Go + WebView） | Go 后端；绑定自动生成 TS；单二进制 + `.app` |
| 前端 | React 18 + TypeScript + Vite | 生态成熟；CodeMirror 6 / markdown-it / KaTeX 对齐博客栈 |
| 状态 / 样式 / i18n | zustand / Tailwind CSS v4 / react-i18next | 轻量；CSS `light-dark()` 变量做纸墨主题，浅色 / 深色 / 跟随系统可切换 |
| YAML | gopkg.in/yaml.v3（Node API） | 保注释的节点级编辑 |
| 引擎 | Hexo / Hugo / Jekyll / Docusaurus 适配器 | 统一 `engine.Engine`；配置/ Front Matter 支持 YAML 与 TOML（`yamlio` / `tomlio`） |
| Git | 调用系统 `git` | 与用户现有凭证、SSH、配置完全兼容；`go-git` 认证场景问题多 |
| 密钥 | 暂存于应用设置文件（钥匙串留待后续） | v1 简化 |

## 架构

```
frontend (React)
   │  Wails 绑定（service.* 的 38 个方法）+ 事件 job:line / job:done
   ▼
service 层：AppService / PostService / ConfigService / PreviewService / DeployService / ImageService（共享 Core）
   │
内核：post（Front Matter）· yamlio（保注释 YAML）· runner（进程）· git · image · settings
   │
engine.Engine 接口 ── hexo（v1） / hugo（规划） / jekyll（规划）
```

- **Core** 持有当前打开的站点 `{root, engine}`、设置存储、事件发射器、对话框钩子与预览状态。所有服务方法返回 `(值, error)`；Go 错误统一包成 `service.Error{Code, Message, Hint}`，Wails 把 `cause` 以 JSON 传给前端，前端 `errorInfo()` 解析后分别展示消息与「下一步」提示。
- **绑定**：`wails3 generate bindings -ts -i` 生成 interface 风格的 TS 模型（数组/映射字段为 `| null`，前端就地归一化）。事件名 `job:line` / `job:done` 从 `main.init()` 用 `application.RegisterEvent[T]` 常量注册，绑定生成器据此生成类型化 `CustomEvents`。

## 关键设计决策

### 1. Front Matter 只改变化（`internal/post`）

- 解析对齐 `hexo-front-matter` 的分割规则（`^(-{3,}\n([\s\S]+?)\n\1\n?([\s\S]*))`）：CRLF、空 Front Matter、未闭合围栏、非映射 YAML、`;;;` JSON 形式都按 Hexo 的行为降级为正文并带 `Warning`。
- 已知字段（`title/description/date/tags/categories/toc/published`）结构化；未知/结构特殊的字段原样保存在 `Extra{Key, Raw}`，保存时按原顺序写回。
- 只有与打开时快照不同的字段才会被重写；日期只有 `NormalizeDate` 后不同才替换原文（无时区的日期以 `YYYY-MM-DD HH:mm:ss` 非引号形式写出，js-yaml 才会解析为 Date）。
- 无 Front Matter 的文件只有在用户显式改动元数据时才新建（`EnableFrontMatter` 是显式开关）。
- 真实语料验证：105 篇真实文章 `Parse→Bytes` 逐字节往返一致。

### 2. 保注释 YAML（`internal/yamlio`）

用 yaml.v3 的 Node 解析出每个节点的行列位置，对原始文本做「手术式」替换（只改动目标值的字节区间），每次编辑后重新解析校验，失败则回滚到工作副本。支持块/流风格、块标量、多行 plain 标量、空值、嵌套新建、删除键、CRLF。真实 158 行 `_config.yml` 与 943 行 NexT 配置编辑单个字段只改一行，注释与缩进逐字节保留。

### 3. 命令执行（`internal/runner`）

不用 shell：`runner.Cmd{Path, Args, Dir, Env, Stdin, MaxOutput}`。`Run` 流式回调每行输出，输出尾部封顶（1MB），非零退出不算 error；`Start` 返回可 `Stop()` 的 `Process`（独立进程组，SIGTERM→宽限→SIGKILL；Windows 用 `taskkill /T`）。环境变量覆盖函数 `mergeEnv` 保证后者生效。`FreePort()` 选空闲端口。

### 4. Git（`internal/git`）

- `status` 用 `porcelain=v2 -z --branch --untracked-files=all`；`diff` 对未跟踪文件走 `--no-index /dev/null`；`log` 用 NUL 分隔。
- 所有调用带 `LC_ALL=C`、`GIT_TERMINAL_PROMPT=0`、`--literal-pathspecs`；路径参数验证在仓库内（拒绝绝对路径、`..`、反斜杠）。
- `commit` 通过 `--file=- --cleanup=verbatim` 从 stdin 收消息，并先检查暂存区与身份（`KindNothingToCommit` / `KindNoIdentity`）。
- `push` 只做普通推送：无上游时 `-u <remote> <branch>`；拒绝时先 `fetch` 再判断是否落后（`KindNonFastForward` / `KindRejected`），永不 force。错误分类带 `Hint()`（认证、非快进、找不到远程等）。
- 只暴露 add/commit/push/fetch，不存在 reset / force / checkout 等破坏性入口。

### 5. 引擎适配（`internal/engine/hexo`）

复刻了真实 Hexo 7 的行为并用真实博客校验：

- `Detect`：`package.json` 的 `hexo` 依赖或 `hexo.version` + `_config.yml`。
- `Paths`：从 `_config.yml` 读 `source_dir` / `public_dir` / `theme`，主题目录找 `themes/<theme>` 或 `node_modules/hexo-theme-<theme>`，主题配置为其中的 `_config.*`。
- 命令：`node <root>/node_modules/hexo/bin/hexo …`，`node` 查找 PATH 及 Homebrew / volta / nvm / fnm 等常见位置（GUI 应用 PATH 往往不全）。
- `NewPost`：复刻 `hexo new`——slugize（内置由 hexo-util 生成的重音字符映射表）、`new_post_name` token（`:year :month :day :i_month :i_day :title :hash` 等）、`filename_case`、scaffold 占位符替换（标题做 YAML 安全引用）、draft→`_drafts/<slug>.md`、page→`<source>/<slug>/index.md`。
- `PostURL`：复刻 permalink 规则（`:year/:month/:day/:title/:i_month/:i_day/:hour/:minute/:second/:post_title/:name/:category/:hash`、`permalink_defaults`、`timezone` 用 `time.LoadLocation` + 内嵌 tzdata、站点根前缀）。真实博客 105 篇文章计算值与 `public/` 输出逐一吻合。
- `ConfigSchemas`：站点配置 + NexT 主题（12 个分组）；主题配置 29KB 原文的原始 YAML 兜底。
- `Health`：`node-missing` / `hexo-deps-missing`。

### 6. 图片（`internal/image`）

`image.Save(data, filename, Target, now)`：本地模式保存到 `<source>/<localDir>/YYYY/MM/<清洗后的文件名>`（重名加 `-1/-2`，扩展名按内容嗅探），URL 为 `/<localDir>/YYYY/MM/name`；HTTP 模式 POST multipart（字段名、额外 header 可配），从 JSON 用点路径（如 `data.url`）取 URL。设置页的 `TestUpload` 用 1×1 PNG 验证连通性。`ImageService.ReadImage` 把站内绝对路径（先去 `source/` 再找 `public/`，大小上限 20MB，按内容嗅探 MIME）读成 data URL；`ReadImageFrom(postPath, src)` 处理文章内的相对引用（文章同目录、Hexo 文章同名资源目录，最后回退到 `source/`、`public/`），供写作视图预览本地图片。

### 6.5 文章、草稿与独立页面

- `PostService` 把三类 Markdown 统一成同一种「文章」：`_posts` 下的文章、`_drafts` 下的草稿（`draft: true`）、以及 `source/` 下不属于 `_posts`/`_drafts`/`_`/`.` 目录的独立页面（`page: true`，例如 `source/about/index.md` 与 `source/guestbook.md`）。列表按三类合并返回，路径校验 `checkPostPath` 只放行这三类路径。
- 独立页面 URL 不走 permalink：`<目录>/index.md` → `/目录/`，`<name>.md` → `/name.html`（Hexo 的默认行为）；因此重命名「目录页面」时改的是它所在的目录（`source/旧目录/index.md` → `source/新目录/index.md`），删除时一并移除空的旧目录，回收站中的文件名用目录名而非 `index.md`。真实博客的 4 个页面 URL 与 `public/` 输出全部吻合。

### 7. 服务层行为约定

- 所有路径入参 `cleanRel`：拒绝绝对路径、`..`、控制字符、盘符样式；文章只允许 `posts/` 与 `drafts/` 前缀。
- 所有写入：备份旧文件（`<支持目录>/backups/<站点哈希>/<相对目录>/<时间戳>-<文件名>`，同目录最多 40 份）→ 写临时文件 → rename 原子替换。
- 文章保存带 `contentHash` 乐观锁：文件被外部改动时返回 `post.conflict`，前端提示另存副本（`SaveConflictCopy` 写入备份目录 `conflicts/`）或重新加载，而不是静默覆盖。
- 历史版本：`History` / `VersionContent` / `RestoreVersion` 基于 `git log -- <path>`、`git show <rev>:<path>`；恢复只原子写入工作区并先备份当前文件，不改写 Git 历史。
- 正文搜索：`SearchBodies` 读正文做全词匹配（不区分大小写），与列表元数据筛选在纯函数 `filterPosts` 里取并集。
- 关闭保护：窗口关闭走 Wails `RegisterHook(WindowClosing)` 取消关闭并触发 `app:flush` 事件；Cmd+Q 由 `application.Options.ShouldQuit` 拦截；前端 `flushAll` 保存后调用 `AppService.FinishClose`，失败则 `AbortClose`，超时（4 秒）兜底放行。
- 删除走系统回收站：`internal/platform/trash_*.go` 分别实现 macOS `~/.Trash`、Linux FreeDesktop 回收站（含 `.trashinfo`）与 Windows `SHFileOperationW` 回收站；`INKDESK_NO_TRASH=1` 可禁用系统回收站。删除前总会在备份目录 `trash/` 留一份副本——它既是回退目标，也是 Windows 上「撤销」的来源（Windows 回收站不可寻址）；`Restore(trash, rel)` 只接受系统回收站目录与备份 `trash/` 里的文件，且拒绝覆盖已存在的原位置文件，恢复 Linux 文件时清理对应 `.trashinfo`。
- 重命名：`PreviewRename` 先算新旧 URL，`urlChanged` 时前端弹出警告对比；只允许同目录改文件名。
- 配置：`SetValue` 按 schema 校验字段存在与类型并走 yamlio；`SaveRaw` 先 `yaml.Unmarshal` 验证根为映射。
- 预览/构建：`StartPreview(port, drafts)` 通过 `PreviewCommand` 透传 `--draft`；预览服务进程退出或应用退出时清理；`Build` 串行（`build.busy`）、可 `CancelBuild`；每个任务以 `job:line` 流式输出、结束时 `job:done`；失败时 `guessHint` 识别依赖缺失 / 端口占用 / YAML 错误。

## 前端

- **布局 B**：左侧 72px 窄导航（文章 / 站点配置 / 主题配置 / 预览 / 部署 / 设置 + 切换站点）；主区撑满；点文章进入全宽写作视图。macOS 顶栏用 `TitleBarHiddenInset` + 40px 不可见标题栏（原生可拖动）；Windows/Linux 保留原生标题栏。`lib/platform.ts` 把 `data-platform` 写到 `<html>`，CSS 变量 `--titlebar-inset` / `--sidebar-top` 只在 macOS 预留 40px。
- **写作视图**：顶部栏（返回、标题/路径、保存状态、历史版本、分栏/源码/预览切换、发布草稿 / 退回草稿、去部署）；摘要条方案 C（标题输入 + 分类/标签/日期/摘要/toc 行内控件 + 「其他字段」面板，含 `published: false` 开关与额外 YAML 字段增删改）；正文 CodeMirror 6 + 右侧 markdown-it 预览（`useDeferredValue` 防打字卡顿）；约 1 秒自动保存 + Cmd/Ctrl+S；保存串行化队列；冲突横幅提供「另存为副本」「重新加载」；`HistoryDialog` 列表 + 内容预览 + 恢复。
- **图片插入**：源码区捕获 paste/drop 中的图片 → `ImageService.SaveImage(dataURL)` → 在光标处插入 `![alt](url)`。
- **列表页**：筛选/排序为纯函数（`src/lib/posts.ts`，有 Vitest 测试）；正文搜索 250ms 防抖调用 `SearchBodies`；每批 50 篇渲染 + 「显示更多」；方向键 / Enter 键盘导航；重命名对话框防抖调用 `PreviewRename`；删除确认，成功 Toast 带「撤销」；新建独立页面后 Toast 带「加入导航菜单」（`ConfigService.AddMenuItem` 保注释写 `menu`）。
- **配置页**：表单（string/text/number/bool/select/list/map 控件；字段注释优先于内置 help；对比基线高亮「已修改」并可还原；数值/空键前端校验）+ 原始 YAML CodeMirror（未保存状态、保存前校验、错误带行号）；主题无 schema 时给出说明。
- **预览页**：两张卡片（本地预览 / 构建站点）+ 结果横幅（含 hint 翻译）+ 日志面板（`[job]` 前缀、stderr 标红、自动滚底）。
- **部署页**：分支/上游/领先落后徽标；检查远程（fetch）、拉取合并（pull --ff-only）与远程领先/分叉提示；文件表（状态字母徽标、已暂存/部分已暂存、+/- 行数、展开 diff 按行着色）；勾选后暂存/取消暂存/全部暂存；提交信息自动建议（`suggestCommitMessage` 纯函数：新增/更新/删除文章、站点/主题配置、其他文件）；推送成功展示 git 输出与站点/Netlify 链接；错误带 hint 横幅。
- **设置页**：语言、图片方案（本地目录名 / HTTP 图床字段与请求头，测试上传前先保存）、当前站点信息、最近站点。
- **错误呈现**：`errorInfo()` 解析 Wails 的 `cause` JSON；`Toast` 显示 `message` + `hint`；`hintText()` 把已知代码（`deps-missing` 等）翻译成提示。
- **主题**：纸墨色板（暖白/墨色/朱砂强调），颜色全部用 `light-dark(浅, 深)` 定义，`color-scheme` 由设置里的外观（跟随系统 / 浅色 / 深色，存于 `settings.appearance`）驱动；正文 15px / 1.75 行高；系统字体栈；KaTeX CSS 本地打包。
- **品牌标记**：墨水瓶图形（`BrandMark` 组件与 `build/appicon.png` 同款：纸色底、墨色瓶身、米色标签、朱砂色笔尖）。

## 测试

- Go 单元测试：yamlio / tomlio（保注释编辑）、post（含 TOML Front Matter、`draft: true` 方言、105 篇真实语料往返）、runner、git、hexo / hugo / jekyll / docusaurus 适配器（Detect、Paths、NewPost、PostURL、命令、Clean、Health）、settings、image、service（四个引擎在 fixture 站点上的完整流程）。
- 前端 Vitest：筛选排序、Front Matter 脏检查与日期/分类/标签辅助、提交信息建议与 diff 行分类、请求头解析、外观归一化、站内图片路径判断。
- 端到端：`TestE2ECopy`（`INKDESK_E2E_DIR` 门控）在真实博客的副本上跑：列表、正文保存只动正文、配置改标题只改一行且注释保留、hexo generate、hexo server + HTTP 200、重命名 URL 警告、新建/删除、图片保存、提交并推送到本地 bare 远程。
- 手工：在 `~/dev/inkdesk-e2e/my-blog` 副本上用打包后的应用验证列表、写作（含摘要条与预览）、配置表单、新建页面、删除到回收站、浅色 / 深色 / 跟随系统外观与实机开关、预览中的站内图片。
- 真实博客 `/Users/alan/blog/my-blog` 全程只读。

## 后续

- VitePress / Astro 适配器；Docusaurus JS/TS 配置编辑。
- 图床请求头接入系统钥匙串；更多图床协议。
- Markdown 预览补齐 `markdown-it-attrs` / 脚注等常用插件。
- 多站点窗口、草稿与已发布文章互转增强、Windows/Linux 打包验证。
