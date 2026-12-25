---
title: Markdown 写作速查
date: 2026-12-18 10:30:00
categories:
  - 使用指南
tags:
  - Markdown
  - 写作
description: 常用 Markdown 语法速查，顺便展示 InkDesk 编辑器与预览的渲染效果。
toc: true
---

这篇速查可以在写作时随时打开对照。InkDesk 的预览基于 markdown-it，并额外支持脚注、任务列表、属性语法、公式与 Mermaid 图表。

<!-- more -->

## 标题与强调

用 `#` 到 `######` 表示一到六级标题。文字可以 **加粗**、*斜体*、~~删除线~~、`行内代码`，也可以使用 [链接](https://hexo.io)。

## 列表

- 无序列表
- 支持嵌套
  - 第二级
- 列表项

1. 有序列表
2. 第二步
3. 第三步

- [x] 已完成的任务
- [ ] 待办的任务

## 引用与代码

> 写作是把想法整理清楚的过程。
>
> — 佚名

```bash
npx hexo new post "我的新文章"
npx hexo server
```

## 表格

| 引擎 | 默认文章目录 | 草稿写法 |
| --- | --- | --- |
| Hexo | `source/_posts` | `_drafts` |
| Hugo | `content/posts` | `draft: true` |
| Jekyll | `_posts` | `_drafts` |

## 公式与图表

InkDesk 预览支持行内公式，例如 $E = mc^2$，也支持独立公式块：

$$
\text{阅读时间} \approx \frac{\text{字数}}{300}
$$

```mermaid
flowchart LR
  A[写 Markdown] --> B[实时预览]
  B --> C[发布前体检]
  C --> D[Git 提交与推送]
```
