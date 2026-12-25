# Changelog

本文件记录 InkDesk（墨案）的主要版本变更。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [Semantic Versioning](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added
- 欢迎页「试用示例站点」：在应用设置目录生成带 3 篇演示文章、1 篇草稿与 1 张图片的 Hexo 示例站点并直接打开（中文 / 英文内容随界面语言选择），可反复打开且不会覆盖已有修改。
- GitHub Release 自动构建工作流（`.github/workflows/release.yml`）：标签 `v*` 触发 macOS arm64 / Intel、Windows x64、Linux x64 打包并生成校验和；也支持手动触发只构建不上传。
- 完整英文 README（`README.en.md`）、`CONTRIBUTING.md`、`ROADMAP.md`、`SECURITY.md`、Issue / PR 模板、Social Preview 图与界面导览 GIF。
- Homebrew / Scoop / winget 分发模板（`packaging/`）。

### Changed
- 应用描述、设置与打包元数据更新为「7 种静态博客引擎的本地工作台」，Linux 打包配置版本同步为 0.2.0。
- README 增加适用人群、与其它工具的对比和界面预览。

## [0.2.0] - 2026-12-25

### Added
- 写作分析页：KPI 卡片、月度趋势、一年写作热力图、标签与分类排行、内容日历与待发布日程。
- 定时发布：为未来日期的草稿 / 未发布文章设置定时发布，应用打开时每 30 秒检查并补发到期项。
- 发布前体检与发布后验证；站内链接助手（`[[` 搜索与预览跳转）；全局片段与文章模板。
- 公众号 / 知乎 / 掘金富文本导出（三套主题、本地图片 Base64 内嵌）。
- 自绘下拉组件替换原生 select；命令面板（`⌘/Ctrl+K`）；网页剪藏、Obsidian / Markdown 批量导入与剪贴板存草稿。
- 可视化表格编辑器、预览图片题注 / 宽度编辑与拖拽缩放、Markdown 检查与一键格式化、代码块复制 / 折叠、分栏滚动同步。
- 远程同步（`pull --ff-only`）、可视化冲突解决面板、分支切换与提交历史详情、备份中心预览与恢复。

### Changed
- Hexo / Hugo / Jekyll 配置按文件 mtime + size 缓存；前端页面按需加载；Mermaid 渲染结果缓存；列表复用目录项信息。
- Clip 本地服务补充超时与头部限制；损坏的定时 / 片段文件自动备份为 `.bak` 后面回退。

## [0.1.2] - 2026-12-24

### Added
- 新增 VitePress、Astro、Eleventy (11ty) 适配器，共支持 7 种静态博客引擎；JS/TS 配置与 Hugo 主题配置只读展示并可外部打开。
- 写作工具栏与快捷键、多标签页、新建文章 slug / 日期预览；任务列表、脚注、属性语法、Mermaid、代码复制折叠。
- 图片粘贴确认、大于 2MB 自动压缩、图片库与未引用图片清理、Hexo `post_asset_folder`。
- 标签与分类全局重命名 / 合并 / 删除；文章多选批量操作；备份与恢复；分支切换与提交历史恢复单个文件；更新检查；快捷键帮助。
- 欢迎页拖入文件夹、手动选择引擎、站点问题提示条一键安装依赖。

### Changed
- 英文界面常见错误按错误码本地化；Modal 焦点陷阱与对比度优化；macOS 标题栏布局修复。

## [0.1.1] - 2026-12-24

### Fixed
- macOS 隐藏标题栏留白与侧栏顶部偏移未生效，品牌图标与窗口交通灯重叠的问题。
- 侧栏品牌图标可点击回到文章列表；文章列表标题计数徽标、键盘选中行与徽标可读性优化。

## [0.1.0] - 2026-12-24

### Added
- 首次发布：支持 Hexo、Hugo、Jekyll、Docusaurus 四种静态博客引擎。
- 全宽写作视图、Markdown / KaTeX / 代码高亮实时预览、摘要条行内编辑、自动保存与关闭前保存。
- 保注释的 YAML（`yamlio`）/ TOML（`tomlio`）配置编辑与原始编辑器兜底；本地预览与构建日志流式显示。
- Git 暂存 / 提交 / 推送与提交信息建议；写入前备份、原子替换、回收站与撤销、历史版本恢复。
- 中文优先与英文界面、浅色 / 深色 / 跟随系统外观。

[Unreleased]: https://github.com/alan22333/inkDesk/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/alan22333/inkDesk/releases/tag/v0.2.0
[0.1.2]: https://github.com/alan22333/inkDesk/releases/tag/v0.1.2
[0.1.1]: https://github.com/alan22333/inkDesk/releases/tag/v0.1.1
[0.1.0]: https://github.com/alan22333/inkDesk/releases/tag/v0.1.0
