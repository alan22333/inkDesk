---
title: Welcome to InkDesk
date: 2026-12-20 09:00:00
categories:
  - Getting started
tags:
  - InkDesk
  - Hexo
description: A ready-to-open Hexo sample site for trying out writing, live preview, health checks and writing analytics.
toc: true
---

Welcome to the **InkDesk** sample blog. The app created this Hexo site inside its settings folder. Edit it freely, or delete it whenever you like.

<!-- more -->

## What InkDesk does

InkDesk is a local-first desktop studio for static blogs. It natively supports **Hexo, Hugo, Jekyll, Docusaurus, VitePress, Astro and Eleventy**, and works directly on your site files without any online service.

- The sidebar holds posts, site config, theme config, preview, deploy, analytics and settings
- The editor writes Markdown on the left and previews live on the right, with math, Mermaid diagrams, highlighted code and task lists
- Type `/` for the slash menu or `[[` to search and insert links to other posts
- The Snippets button on the toolbar stores reusable Markdown snippets and post templates

![InkDesk editor](/images/inkdesk-demo.png)

## Try it out

1. Open **Preview**, click "Install dependencies" (the first run downloads Hexo), then start the server
2. Open a post from **Posts**, edit it and watch auto-save and live preview
3. Open **Analytics** to see writing stats, the writing heatmap and the content calendar
4. Open **Deploy** and run the pre-publish health check

> Tip: This is an ordinary Hexo folder. To use it as your own blog, edit `_config.yml`, or go back to the welcome screen and open your existing blog folder.

## Shortcuts

| Action | Shortcut |
| --- | --- |
| Save | `Cmd/Ctrl + S` |
| New post | `Cmd/Ctrl + N` |
| Command palette | `Cmd/Ctrl + K` |
| Insert link | `Cmd/Ctrl + Shift + K` |

```js
// Code blocks come with highlighting and one-click copy
const engines = ["hexo", "hugo", "jekyll", "docusaurus", "vitepress", "astro", "eleventy"];
console.log(`InkDesk supports ${engines.length} static blog engines`);
```

Happy writing.
