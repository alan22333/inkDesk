---
title: 欢迎使用 InkDesk 墨案
date: 2026-12-20 09:00:00
categories:
  - 开始
tags:
  - InkDesk
  - Hexo
description: 这是一个可以直接打开的 Hexo 示例站点，用来体验写作、实时预览、发布体检与写作分析。
toc: true
---

欢迎来到 **InkDesk 墨案** 的示例站点。这个站点由应用自动生成，放在 InkDesk 的设置目录里，你可以随意修改，也可以随时删除它。

<!-- more -->

## 这张书案能做什么

InkDesk 是一个本地优先的静态博客工作台，原生支持 **Hexo、Hugo、Jekyll、Docusaurus、VitePress、Astro、Eleventy** 七种引擎。它直接读写你的站点文件，不依赖任何在线服务。

- 左侧是文章、站点配置、主题配置、预览、部署、分析与设置
- 写作视图左边写 Markdown，右边实时预览，支持公式、Mermaid 图表、代码高亮与任务列表
- 编辑器输入 `/` 可以唤出斜杠命令，输入 `[[` 可以搜索并插入站内文章链接
- 工具栏的「片段」可以保存常用 Markdown 片段与文章模板

![InkDesk 写作视图](/images/inkdesk-demo.png)

## 先试一试

1. 打开左侧的 **预览** 页，点击「安装依赖」（首次使用需要下载 Hexo 依赖），再启动预览
2. 在 **文章** 页打开一篇文章，修改正文并观察自动保存与实时预览
3. 打开 **分析** 页，查看写作统计、写作热力图与内容日历
4. 打开 **部署** 页，运行一次「发布前体检」

> 提示：示例站点只是一个普通的 Hexo 目录。如果你想把它变成自己的博客，可以直接修改 `_config.yml`，或者回到欢迎页打开已有的博客目录。

## 写作小贴士

| 操作 | 快捷键 |
| --- | --- |
| 保存 | `Cmd/Ctrl + S` |
| 新建文章 | `Cmd/Ctrl + N` |
| 命令面板 | `Cmd/Ctrl + K` |
| 插入链接 | `Cmd/Ctrl + Shift + K` |

```js
// 代码块支持高亮与一键复制
const engines = ["hexo", "hugo", "jekyll", "docusaurus", "vitepress", "astro", "eleventy"];
console.log(`InkDesk 支持 ${engines.length} 种静态博客引擎`);
```

祝写作愉快。
