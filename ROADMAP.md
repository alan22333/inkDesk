# Roadmap

这是 InkDesk（墨案）的公开规划，按优先级大致分组。它不是承诺时间表，会随着反馈调整；如果你在意某一项，欢迎在 [Discussions](https://github.com/alan22333/inkDesk/discussions) 里说明你的场景，或在 Issues 里补充细节。

## 当前（v0.2.0）

- 7 种静态博客引擎适配：Hexo、Hugo、Jekyll、Docusaurus、VitePress、Astro、Eleventy。
- 本地优先的写作视图、实时预览、保注释配置编辑、本地预览与构建、Git 部署。
- 发布前体检、发布后验证、站内链接助手、片段与模板、定时发布、公众号 / 知乎富文本导出。
- 写作分析与内容日历；中文优先与英文界面；浅色 / 深色 / 跟随系统。
- 一键试用示例站点；标签触发的自动构建工作流（macOS / Windows / Linux）。

## 接下来（按优先级）

1. **安装与可信度**
   - macOS Developer ID 签名与公证、Windows 代码签名；in-app 下载更新。
   - 发布验证过的 Linux 安装包（AppImage / deb），以及 Homebrew / Scoop / winget 的正式分发。
2. **首次体验**
   - 为更多引擎提供一键生成空白站点；更完整的引导与可重置的示例站点。
3. **发布目标**
   - 本地构建后通过 rsync / SFTP 上传到 VPS；可选上传到对象存储（S3 / OSS / COS / R2）。
4. **内容迁移**
   - 从 Notion、语雀、公众号、CSDN、掘金导出内容并转为 Markdown 草稿。
5. **反馈闭环**
   - 只读接入 Umami / Plausible / GA4 / 百度统计等站点数据；更好的错误反馈与匿名（可选、默认关闭）诊断信息。

## 稍后探索

- 媒体整理：批量转 WebP / AVIF、未使用图片清理增强、图床迁移。
- 多语言文章与系列 / 专题组织。
- 可选 AI 辅助（摘要、SEO、翻译、alt 文本）：默认关闭，使用用户自己的 API key 或本地模型，应用前展示 diff。
- 插件 / 脚本钩子与可复用的 starter 模板。
- 基于同一内核的 CLI / CI 体检工具（例如在 GitHub Actions 中跑断链检查）。

## 明确不做

- 强制账号、遥测或云端托管服务；InkDesk 始终可以完全离线使用。
- 任何会强推、重置或丢弃用户 Git 历史的操作。
- 在用户不知情的情况下改写整份配置文件或丢失注释。
