---
title: Markdown Cheat Sheet
date: 2026-12-18 10:30:00
categories:
  - Guides
tags:
  - Markdown
  - Writing
description: A quick reference for everyday Markdown, also showing how InkDesk previews it.
toc: true
---

Keep this cheat sheet open while writing. InkDesk's preview is built on markdown-it and adds footnotes, task lists, attribute syntax, math and Mermaid diagrams.

<!-- more -->

## Headings and emphasis

Use `#` through `######` for headings. Text can be **bold**, *italic*, ~~struck through~~ or `inline code`, and [links](https://hexo.io) work too.

## Lists

- Unordered list
- Nested items
  - Second level
- Another item

1. Ordered list
2. Second step
3. Third step

- [x] Finished task
- [ ] Open task

## Quotes and code

> Writing is how ideas become clear.
>
> — Anonymous

```bash
npx hexo new post "My new post"
npx hexo server
```

## Tables

| Engine | Default post folder | Drafts |
| --- | --- | --- |
| Hexo | `source/_posts` | `_drafts` |
| Hugo | `content/posts` | `draft: true` |
| Jekyll | `_posts` | `_drafts` |

## Math and diagrams

InkDesk previews inline math such as $E = mc^2$ and display blocks:

$$
\text{reading time} \approx \frac{\text{words}}{300}
$$

```mermaid
flowchart LR
  A[Write Markdown] --> B[Live preview]
  B --> C[Health check]
  C --> D[Git commit and push]
```
