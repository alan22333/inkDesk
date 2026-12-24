# 引擎适配器开发指南

InkDesk 的内核（文章读写、配置编辑、预览、部署）和前端只认识 `internal/engine` 里的通用模型；一个静态博客生成器的全部差异都收在 `engine.Engine` 的实现里。目前已内置 `internal/engine/hexo`、`hugo`、`jekyll`、`docusaurus`、`vitepress`、`astro`、`eleventy`，本文说明接口约定以及如何新增一个。

## 1. 实现 `engine.Engine`

接口定义在 [`internal/engine/engine.go`](../internal/engine/engine.go)：

```go
type Engine interface {
    ID() string                       // "hexo" / "hugo" / "jekyll"
    Detect(root string) bool          // 靠特征文件判断是不是这种站点
    Paths(root string) Paths          // 各目录/文件的相对路径（正斜杠）
    FrontMatter() []FrontMatterField  // 已知的 Front Matter 字段（Quick 字段显示在摘要条）
    ConfigSchemas(root string) []ConfigSchema  // 可视化配置表单的字段描述

    PreviewCommand(root string, port int, drafts bool) (runner.Cmd, error)
    BuildCommand(root string) (runner.Cmd, error)
    CleanCommand(root string) (runner.Cmd, error)

    NewPost(root string, req NewPostRequest) (NewPostResult, error)
    PostURL(root string, relPath string, ref PostRef) (string, error)

    SiteURL(root string) string
    Health(root string) []string
    DeployCommand(root string) (runner.Cmd, error)
}
```

约定：

- **路径**：`Paths` 里所有值都是相对站点根目录、以 `/` 分隔的路径，不存在时为空字符串。`Posts`、`Drafts`、`SiteConfig`、`ThemeConfig` 会被服务层用来校验前端传入的路径、定位配置文件。
- **命令**：`runner.Cmd` 直接 exec，不经过 shell。请自己解析可执行文件（Node 脚本、`hugo` 二进制等），并把路径参数拼成 `Args`；通过 `runner.Cmd.Dir` 设置工作目录。`runner.Run` 会流式回调输出、支持取消、杀掉整个进程组。
- **Detect**：按从强到弱的特征判断，宁可少认也不要在别人的站点上误判（返回 false 由注册表试下一个）。
- **FrontMatter**：列出编辑器有专门控件的字段（如 `title`、`date`、`tags`、`categories`、`toc`、`published`，`Quick: true` 的显示在顶部摘要条）。其余字段由 `internal/post` 原样保留在 `Extra` 里，前端「其他字段」区域按原始 YAML 编辑。
- **ConfigSchemas**：返回 1–2 个 schema，`ID` 固定用 `"site"` 与 `"theme"`（前端按这两个 ID 找表单）。每个 `Field.Path` 是 YAML 键路径（如 `["pretty_urls", "trailing_index"]`）；`FieldType` 决定控件：`string` / `text` / `number` / `bool` / `select`（配 `Options`）/ `list`（字符串列表）/ `map`（字符串到字符串的映射）。只列出希望提供表单的常用字段，其余走「原始 YAML」编辑器。
- **可选能力接口**：`HiddenRuleProvider`（如 Hugo/Docusaurus 用 `draft: true` 表示未发布）、`ImageLayoutProvider`（本地图片目录与 URL 前缀，如 `static/images` → `/images`）、`Cleaner`（直接删除生成目录，不需要外部命令）、`DraftPathResolver`（发布/退回草稿时改文件名，如 Jekyll 的日期前缀）。
- **配置格式**：`ConfigSchema.File` 以 `.toml` 结尾时，服务层用 `internal/tomlio` 读取和改写 TOML（支持顶层键与一层表）；否则走 `internal/yamlio`。Front Matter 同时支持 `---` YAML 与 `+++` TOML。
- **NewPost**：复刻生成器自己 `new` 命令的规则——文件名、slug、日期格式、按 `layout`（`post` / `draft` / `page`）选择模板并替换占位符。返回 `NewPostResult{Path, Content}`，不落盘（服务层负责备份、原子写入、查重）。
- **PostURL**：返回站点相对 URL（以 `/` 开头、`/` 结尾），用来在重命名 / 改日期时提示「旧链接会失效」。无法计算时返回 error，前端会自动隐藏 URL 对比。
- **Health**：返回阻止引擎工作的环境问题代码，UI 会把 `issue.<code>` 翻译成提示。约定：`node-missing`、`hexo-deps-missing`、`git-not-repo`（服务层会补上最后这个）。新增代码请同时给前端 `src/locales/{zh,en}.ts` 加 `issue.<code>` 文案。
- **DeployCommand**：生成的部署命令；如果没有配置部署插件，返回一个带提示的错误即可，服务层会把提示展示给用户。

## 2. 注册

在 `main.go` 的 `main()` 里按尝试顺序注册：

```go
engine.Register(&hexo.Hexo{})
engine.Register(&hugo.Hugo{})       // 后注册的作为备选
engine.Register(&jekyll.Jekyll{})
engine.Register(&docusaurus.Docusaurus{})
```

`service.AppService.OpenSite` 会调用 `engine.Detect`，随后所有服务都通过 `site.eng` 使用适配器。

## 3. 以 Hugo 为例的清单（已实现，可作为参考）

1. 新建包 `internal/engine/hugo`：
   - `Detect`：存在 `hugo.toml` / `config.toml` / `config.yaml` 或 `hugo.yaml`（以及 `content/`）。
   - `Paths`：`SiteConfig` → 找到的配置文件；`SourceDir` → `content`；`Posts` → `content/posts`（或 `/content`）；`Drafts` → 无（空串，草稿在 Hugo 里靠 front matter 的 `draft: true`）；`PublicDir` → 配置里的 `publishDir`（默认 `public`）；`ThemeDir`/`ThemeConfig` 按 `theme` 与 `themes/<theme>/hugo.toml|theme.toml` 解析；`Scaffolds` → `archetypes`。
   - `PreviewCommand`：`hugo server --bind 127.0.0.1 --port <port> --buildDrafts`（注意 `--baseURL`），`BuildCommand`：`hugo --destination <publishDir>`，`CleanCommand`：删除 `public` 或 `hugo` 没有 clean 时返回空操作（例如 `rm -rf` 不允许走 shell，可在适配器内直接删除，或返回 `cmd` 用 `go` 自身实现——`runner.Cmd` 不一定非得是外部程序）。
   - `NewPost`：读取 `archetypes/<layout>.md`，替换 `{{ .Title }}`、`{{ .Date }}`，文件名按 `slug` 规则（Hugo 默认保留标题、转小写、空格换 `-`）。
   - `PostURL`：Hugo URL 由 `permalinks` / `uglyURLs` 决定，选一个与用户配置一致的近似实现，无法确定时返回 error。
2. `FrontMatter()`：`title`、`date`、`description`、`tags`、`categories`、`draft`（Hugo 用 `draft: true`，对应 Hexo 的 `published: false` 语义；可以在 `post` 层做映射，也可以在适配器里说明）。
3. `ConfigSchemas`：先给常用字段（`baseURL`、`title`、`languageCode`、`theme`、`pagination.pagerSize`、`taxonomies`…），字段类型与路径严格对应 TOML/YAML 文档结构。
4. 测试：把一份真实站点的配置与脚手架复制到 `testdata/`；为 `Detect`、`Paths`、`NewPost`、`PostURL`、各个 command 写表驱动测试（参考 `internal/engine/hexo/hexo_test.go`）。

## 4. 前端需要改吗？

通常不需要：文章列表、写作视图、配置表单都按 `FrontMatter()` 与 `ConfigSchemas()` 的数据驱动。只有两种情况需要动前端或内核：

- 配置不是 YAML/TOML（如 Docusaurus 的 JS/TS）：目前 `ConfigSchemas` 返回空，前端显示「暂不支持」；需要为对应语言单独做保格式编辑器。
- Front Matter 也支持 `+++` TOML（`internal/post` 会按需走 `tomlio`）；JSON (`;;;`) Front Matter 仍只给出警告。

## 5. 错误与提示

服务层返回的错误统一为 `service.Error{Code, Message, Hint}`，通过 Wails 绑定以 JSON 形式到达前端；`hint` 是给用户的下一步建议（人话）。适配器返回的错误会被包上 `errf(...)` 形式的 code（如 `hexo.new_post`），建议保持「Message 说发生了什么，Hint 说下一步做什么」。前端 `ErrorBox` / `Toast` 会同时显示两者；`hint` 若是已知代码（如 `deps-missing`）会查 `hint.<code>` 翻译。
