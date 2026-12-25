<p align="center">
  <img src="build/appicon.png" width="112" alt="InkDesk icon" />
</p>
<h1 align="center">InkDesk</h1>
<p align="center">
  <strong>English</strong> · <a href="README.md">简体中文</a>
</p>
<p align="center">
  <strong>Write calmly, publish with ease.</strong><br/>
  A local-first desktop studio that brings writing, configuration, local preview and Git deployment for static blogs into one quiet desk.
</p>
<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go 1.26"></a>
  <a href="https://v3.wails.io/"><img src="https://img.shields.io/badge/Wails-v3.1-DF0000" alt="Wails v3"></a>
  <a href="https://react.dev"><img src="https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=161616" alt="React 18"></a>
  <a href="#cross-platform"><img src="https://img.shields.io/badge/Platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey" alt="macOS, Windows, Linux"></a>
  <a href="#-supported-blog-engines"><img src="https://img.shields.io/badge/Engines-7%20static%20blog%20generators-b4432f" alt="Hexo, Hugo, Jekyll, Docusaurus, VitePress, Astro, Eleventy"></a>
  <a href="https://github.com/alan22333/inkDesk/releases/latest"><img src="https://img.shields.io/badge/Release-v0.2.0-b4432f?logo=github" alt="Latest release"></a>
</p>

<p align="center">Every file stays on your computer. No account, no telemetry, no online service required.</p>

<p align="center">
  <img src="docs/screenshots/demo.gif" width="720" alt="InkDesk tour: posts, editor, analytics and local preview" />
</p>

<p align="center"><sub>Tour · posts → editor → writing analytics → local preview (screenshot slideshow)</sub></p>

---

## ✨ Why InkDesk

- **One desk, no window hopping** — posts, a full-width writing view, site/theme config, local preview, build logs, analytics and Git commit/push live in one desktop app.
- **Seven static blog engines, one workflow** — native adapters for **Hexo, Hugo, Jekyll, Docusaurus, VitePress, Astro and Eleventy**. New posts, draft publishing, URL previews, image folders and build commands follow each generator's real conventions instead of forcing Hexo's rules on everything.
- **Edit config without losing comments** — custom `yamlio` / `tomlio` rewrite only the node you changed, preserving comments, key order, indentation and untouched fields; a validated raw YAML/TOML editor is available as a fallback.
- **Safety first on writes** — backup, temp file, atomic rename; deleted posts go to the system Trash with one-click undo; history versions are recoverable; no destructive Git operations.
- **Offline, quiet, unobtrusive** — no account, no telemetry, no web fonts; Chinese-first UI with an English option; light / dark / system appearance; Go core + React frontend.

## 🎯 Who it is for

- **Owners of an existing Hexo / Hugo / Jekyll blog** who would rather not memorise commands and file conventions for every typo fix or new post.
- **Markdown note-takers** who want a static blog without spending a weekend wiring themes and toolchains first.
- **Technical writers publishing to blogs, WeChat or Zhihu** who want to write Markdown once and export styled rich text for pasting.
- **People who care about data ownership**: your site stays a normal local folder, works with Git and your usual editor, and never needs an account.

## ⚖️ Compared with other tools

| Capability | InkDesk | Publii | VS Code + Front Matter | Typora / Obsidian |
|---|---|---|---|---|
| Work directly on an existing Hexo / Hugo / Jekyll repo | ✅ 7 engines natively | ⚠️ Own generator and themes | ✅ needs extensions and setup | ❌ plain editor |
| Visual config editing that keeps comments | ✅ node-level rewrite + raw editor | ⚠️ partial | ⚠️ mostly manual | ❌ |
| Live preview, math, Mermaid, tables, internal links, snippets | ✅ built in | ✅ basic preview | ✅ via several extensions | ✅ editor-first |
| Pre-publish health check, live verification, scheduled publishing | ✅ built in | ❌ | ❌ | ❌ |
| Rich-text export for WeChat / Zhihu | ✅ three themes, inline images | ❌ | ❌ | ⚠️ limited clipboard |
| Git commit / push / sync and conflict handling | ✅ built in, non-destructive | ✅ configurable | ✅ via terminal or extension | ❌ |
| Local-first, no account, open source | ✅ MIT | ✅ open source | ✅ | ⚠️ licenses vary |

> Feature overview based on each project's public information (Dec 2026); check their latest versions for current details.

## 🖼️ Screenshots

<p align="center">
  <img src="docs/screenshots/posts-light.png" width="48%" alt="Post list (light)" />
  <img src="docs/screenshots/editor-light.png" width="48%" alt="Editor with live preview" />
</p>
<p align="center">
  <img src="docs/screenshots/settings-dark.png" width="48%" alt="Settings in dark mode" />
  <img src="docs/screenshots/preview-dark.png" width="48%" alt="Local preview and build log" />
</p>

## 🚀 Quick start

### Download

Get the latest **v0.2.0** from **[GitHub Releases](https://github.com/alan22333/inkDesk/releases/latest)**:

| Platform | File | Notes |
|---|---|---|
| macOS (Apple Silicon / arm64) | [`InkDesk-0.2.0-macOS-arm64.zip`](https://github.com/alan22333/inkDesk/releases/download/v0.2.0/InkDesk-0.2.0-macOS-arm64.zip) | Unzip to get `inkdesk.app`. Ad-hoc signed and not notarised: right-click → Open, or allow it in System Settings → Privacy & Security on first launch. |
| Windows 10/11 (x64) | [`InkDesk-0.2.0-Windows-x64.zip`](https://github.com/alan22333/inkDesk/releases/download/v0.2.0/InkDesk-0.2.0-Windows-x64.zip) | Unzip for the exe and `README-Windows.txt`. Unsigned: choose "More info → Run anyway" in SmartScreen. Requires WebView2 Runtime, Node.js and Git for Windows. |
| Checksums | [`SHA256SUMS.txt`](https://github.com/alan22333/inkDesk/releases/download/v0.2.0/SHA256SUMS.txt) | SHA-256 of the release archives |

> Only macOS arm64 is published for v0.2.0; Intel Mac and Linux builds can be produced from source as below (Linux needs GTK4 + WebKitGTK 6.0). Releases tagged `v*` trigger `.github/workflows/release.yml`, which builds macOS arm64 and Intel, Windows x64 and Linux x64 packages automatically. See [docs/platform.md](docs/platform.md) and [packaging/README.md](packaging/README.md).

You can also open a blog folder directly from a terminal:

```sh
/Applications/inkdesk.app/Contents/MacOS/inkdesk /path/to/your-blog
```

### First run

1. Launch InkDesk and click **Choose blog folder**. **Try the sample blog** creates a bundled Hexo sample site (3 demo posts, a draft and an image) inside InkDesk's settings folder and opens it; click "Install dependencies" once on the Preview page to get it running.
2. Use the left rail to switch between **Posts / Site config / Theme config / Preview / Deploy / Analytics / Settings**.
3. Open a post for the full-width editor: Markdown on the left, live preview on the right.
4. On Deploy, tick changes → stage → commit → push. Connected Netlify sites rebuild after the push.

## 🧩 Supported blog engines

| Engine | Status | Conventions and coverage |
|---|---|---|
| **Hexo** | ✅ | Site config + NexT theme forms; matches `hexo new`, slugize and permalinks; `_posts` / `_drafts`; one-click NexT menu entry for new pages; images in `source/images`; `hexo server` / `generate` / `clean` / `deploy`. |
| **Hugo** | ✅ | `hugo.toml` / `hugo.yaml` forms; comment-preserving YAML (`---`) and TOML (`+++`) front matter; `draft: true`; archetype-based creation; `content/posts` (also `content/blog`, `content/post`); permalink / `uglyURLs` URL calculation; images in `static/images`; `hugo server --buildDrafts` / `hugo`. |
| **Jekyll** | ✅ | `_config.yml` form; `_posts/YYYY-MM-DD-title.md` and `_drafts`; publishing a draft adds the date prefix; date / pretty / none / ordinal / weekdate / custom permalinks; `bundle exec jekyll` or `jekyll`; cleans `_site` and `.jekyll-cache`; images in root `images/`. |
| **Docusaurus** | ✅ | Posts under `blog/`; `draft: true`; images in `static/images`; preview and build via local `node_modules/@docusaurus/core`; cleans `build/` and `.docusaurus/`. |
| **VitePress** | ✅ | Finds `.vitepress/config.*` (root or `docs/`, `src/`); content folder is its parent, default post folders `posts` / `blog`; JS/TS config shown read-only and opens in an external editor; images in `<content>/public/`; `vitepress dev/build`. |
| **Astro** | ✅ | Detects `astro.config.*`; posts default to `src/content/blog` (or `src/pages/blog`); `draft: true`; JS/TS config read-only; images in `public/`; `astro dev/build`. |
| **Eleventy (11ty)** | ✅ | Detects `.eleventy.js` / `eleventy.config.*`; recognises common post folders such as `src/posts`, `posts`, `content/posts`; JS config read-only; images in the site root; `eleventy --serve` and build. |
| VuePress / Gatsby | 🧭 Planned | Extend through `engine.Engine`, see [docs/adapters.md](docs/adapters.md). |

> Engines are adapters: post I/O, search, history, preview, deploy, Git and UI share one kernel. A new engine mostly implements `internal/engine/engine.go` and optionally capability interfaces for front matter dialects, image folders, cleaners or draft renaming. New adapters are welcome.

## 🛠 Feature highlights

### Writing

- **Post list**: search title, excerpt, tags, categories or **body** (body hits carry a badge); filter by published / draft / unpublished; filter by category hierarchy and tags; sort by date / title / modified time; pages of 50 posts, arrow keys to move, Enter to open.
- **Live preview**: CodeMirror 6 editor with markdown-it / KaTeX / highlight.js preview; task lists, footnotes, attribute syntax, Mermaid diagrams, copy and collapse for code blocks; split, source-only and preview-only modes; local site images (including Hexo post asset folders) load directly in preview.
- **Toolbar and shortcuts**: headings, bold/italic, code, quote, lists, links, tables, image library; `/` for slash commands; `⌘/Ctrl+K` command palette (search posts, switch pages, run actions), `⌘/Ctrl+S` save, `⌘/Ctrl+N` new post, `⌘/Ctrl+F` search, `⌘/Ctrl+B/I/Shift+K` formatting, `?` for the shortcut sheet.
- **Closer to WYSIWYG**: visual table editor (headers, cells, add/remove rows and columns, replaces the table under the cursor); click an image in preview to edit alt, caption and width and drag to resize; synchronised split scrolling; built-in Markdown lint and one-click formatting.
- **Internal links and snippet templates**: type `[[` to search and insert a Markdown link to another post or page; click internal links in preview to open the target post. Save reusable Markdown snippets and post templates with variables like `{{title}}`, `{{date}}` and `{{cursor}}`; choose a template when creating a post.
- **Rich-text export**: share button in the editor produces inline-styled rich text with three themes (Ink / Minimal / Ocean); local images are embedded as Base64; copy rich text or HTML source for WeChat, Zhihu or Juejin editors.
- **Tabs and status**: multiple open posts in tabs; word count and reading time; new-post dialog lets you adjust slug and date with a live preview of the final path.
- **Summary bar**: inline title, categories, tags, date, excerpt and TOC switch; "Other fields" expands on demand and all remaining front matter is preserved byte-for-byte.
- **Auto-save**: saves about one second after typing stops; `Cmd/Ctrl+S` saves immediately; pending edits are flushed before closing the window or quitting.
- **Conflicts and history**: external file changes offer "Save a copy" or "Reload"; history dialog shows past Git revisions and restores one after backing up the current file, without rewriting Git history.
- **Drafts and bulk actions**: publish a draft in one click or move a published post back to drafts; multi-select to publish/unpublish/tag/delete with undo; globally rename, merge or delete tags and categories across posts; rename warns when the URL changes; deletions go to the Trash and can be undone.
- **Images**: confirm filename and alt after pasting or dragging; screenshots over 2 MB are compressed automatically; image library browses and inserts local images and cleans unreferenced ones; preview lets you click an image to edit its caption and width, and drag a corner handle to resize; Hexo `post_asset_folder` is respected.
- **Import and capture**: import a web page as a draft, batch-import Markdown / Obsidian folders (converting `[[wikilinks]]` and `![[embeds]]`), or save clipboard text as a draft. The `extensions/chrome-clip` browser extension clips the current page into the drafts folder through a local 127.0.0.1 endpoint.

### Writing analytics and content calendar

- **Analytics page**: KPI cards (published posts, total words, writing streak, drafts), monthly post/word trend area chart (hover values, metric switch), one-year writing heatmap (Git commit activity, current/longest streak and active days) and top tags and categories.
- Content calendar: browse published, draft, unpublished and scheduled (future-dated) posts by month and click to edit; the side column lists drafts (by modified time and age) and upcoming schedules.
- **Scheduled publishing**: schedule a future-dated draft or unpublished post from Upcoming schedule; when the date arrives it becomes published (drafts move into the post folder; Hugo-style hidden fields flip public). The app checks every 30 seconds while open, catches up due items when a site is opened, and offers a "Go to Deploy" toast.

<p align="center">
  <img src="docs/screenshots/analytics-light.png" width="48%" alt="Analytics overview (light)" />
  <img src="docs/screenshots/analytics-dark.png" width="48%" alt="Analytics overview (dark)" />
</p>
<p align="center">
  <img src="docs/screenshots/analytics-light-calendar.png" width="48%" alt="Heatmap and content calendar (light)" />
  <img src="docs/screenshots/analytics-calendar-dark.png" width="48%" alt="Heatmap and content calendar (dark)" />
</p>

### Configuration

- **Visual forms**: Hexo site + NexT theme, Hugo (`hugo.toml` / `hugo.yaml`), Jekyll `_config.yml`; fields include explanations and original comments, changed fields are highlighted and can be reverted individually.
- **Comment-preserving rewrites**: `internal/yamlio` and `internal/tomlio` edit only the target node, preserving comments, order and formatting.
- **Raw editor**: validates YAML/TOML syntax and locates errors; JS/TS configs for Docusaurus / VitePress / Astro / Eleventy are shown read-only and can be opened in an external editor; Hugo theme config is read-only.

### Local preview and build

- Starts the engine's local server on a free loopback port and opens it in an app window or the system browser; stops on quit.
- **Include drafts** toggle maps to Hexo `--draft`, Hugo `--buildDrafts`, Jekyll `--drafts` and restarts a running server automatically.
- **Dependency install**: when a Node-based engine is missing dependencies, run `npm install` in place and stream the log; the site issue bar offers "Install dependencies / Copy command / Open docs".
- Build, clean + build and the engine's own deploy command with streaming logs and cancel; failures explain missing dependencies, busy ports and YAML errors.

### Git deployment

- Shows branch, upstream, ahead/behind counts; per-file changed list with added/removed line counts and full diff.
- Stage/unstage with checkboxes; generated commit messages such as "Add post: …" or "Update theme config".
- Commit and push; "Check remote" refreshes status; "Pull merge" fast-forwards only; clear next steps for remote ahead, diverged branches and auth failures.
- Shows site and Netlify links after a successful push.
- **Pre-publish health check** scans the whole site for missing images and internal links, duplicate URLs, missing title/date/description, future dates, oversized images, missing alt text and inconsistent tag spellings, ranked as errors / warnings / notices, and jumps to the post or reveals the file. Also available from the command palette.
- **Post-publish verification** automatically (or manually) requests the site home page and the live URLs of pushed posts, checking HTTP status, title match and redirects; prompts when no site URL is configured.
- **Sync and conflicts**: "Sync remote" fetches first and fast-forwards when strictly behind; diverged branches are reported without touching files. A visual conflict resolver compares local and remote sides and lets you take one side, keep both, or mark resolved after an external edit.
- **Branches and history**: list and safely switch local branches (`git switch`; Git refuses unsafe ones); expand recent commits to inspect files and diffs and restore a single file to an older revision.
- **Only** `add / commit / push / fetch / pull --ff-only / switch`; **never** force-push, reset or discard work.

### Images

- **Local folder (default)**: follows each engine's convention (`source/images`, `static/images`, `images`, `<content>/public/images`, `public/images`, …), archives by `YYYY/MM` and inserts `/images/YYYY/MM/file`.
- **Image host**: PicGo-compatible HTTP upload endpoint with custom field name, headers and JSON URL path, testable from Settings.

### Appearance and language

- Chinese-first with an English option; switching applies immediately and is remembered.
- Light / dark / system appearance; no web fonts, works offline.

### Cross-platform

macOS, Windows and Linux share one core; Node discovery, Trash, hidden console windows and title bar insets adapt per platform. CI runs Go tests, type checks, Vitest and the frontend build on all three platforms. Pushing a `v*` tag makes [release.yml](.github/workflows/release.yml) build macOS arm64 and Intel, Windows x64 and Linux x64 packages with `SHA256SUMS.txt`. Windows checklist and caveats live in [docs/platform.md](docs/platform.md); Homebrew, Scoop and winget templates are in [packaging/README.md](packaging/README.md).

## 🔒 Data safety

- Every write is "backup → temp file → atomic rename". Previous files live under `~/Library/Application Support/InkDesk/backups/<site hash>/…` (up to 40 copies per folder).
- Deletions go to the system Trash (macOS, FreeDesktop, Windows) with undo, falling back to the app's backup trash when needed.
- Commands run directly, never through a shell; frontend paths are confined to the site root.
- Git supports only status / diff / stage / unstage / commit / push / fetch / pull / fast-forward merge.
- Preview servers stop when the app exits.

## 🏗 Build from source

Requirements:

- Go 1.26+ (Wails v3.1.0 requirement; if your Go is older, run `go env -w GOTOOLCHAIN=auto`)
- Node.js 20+ and npm
- Wails v3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`
- Make sure `wails3` resolves to v3.1.0 (`wails3 version`), e.g. put `$(go env GOPATH)/bin` first in `PATH`; older alpha versions use incompatible binding generation and task flags.
- Optional: `go-task` (`brew install go-task`)

```sh
npm --prefix frontend install
wails3 generate bindings -ts -i   # generates frontend/bindings (gitignored)
wails3 dev                        # dev mode with hot reload
wails3 build                      # output: bin/inkdesk
wails3 package                    # output: bin/inkdesk.app

# Cross-compile the Windows x64 build on macOS:
GOARCH=amd64 wails3 build GOOS=windows   # output: bin/inkdesk.exe
```

## 🧪 Tests

```sh
go test ./...                                   # engine + service unit tests (no Node needed)
cd frontend && npx tsc --noEmit && npx vitest run  # frontend type check + pure-logic tests

# Optional: run service-layer end-to-end checks on a COPY of a real blog
INKDESK_E2E_DIR=~/dev/inkdesk-e2e/verify go test ./internal/service -run TestE2ECopy -v
```

`TestE2ECopy` expects a copy prepared as described at the top of `internal/service/e2e_test.go`. It never touches a real blog.

## 📁 Project layout

```
inkdesk/
├── main.go                  # Wails app entry, window, service registration, events
├── internal/
│   ├── engine/              # engine interface + registry
│   │   ├── hexo/            # Hexo adapter (incl. NexT theme schema)
│   │   ├── hugo/            # Hugo adapter (TOML/YAML config and front matter)
│   │   ├── jekyll/          # Jekyll adapter
│   │   ├── docusaurus/      # Docusaurus adapter
│   │   ├── vitepress/       # VitePress adapter
│   │   ├── astro/           # Astro adapter
│   │   └── eleventy/        # Eleventy adapter
│   ├── service/             # services exposed to the frontend (posts, config, preview, deploy, images, analytics, health, verify, schedule, snippets, sample)
│   ├── post/                # front matter dialects, parsing, lint, formatting
│   ├── yamlio/ tomlio/      # comment-preserving YAML / TOML node edits
│   ├── git/                 # safe Git command wrapper
│   ├── runner/              # direct process execution, streaming output
│   ├── platform/            # OS-specific helpers (Trash, Node lookup, open/reveal)
│   └── settings/            # preferences store
├── frontend/                # React 18 + TypeScript + Vite + Tailwind
│   ├── src/pages/           # posts, editor, config, preview, deploy, analytics, settings
│   ├── src/components/      # summary bar, CodeMirror, toolbar, Markdown preview, dialogs…
│   ├── src/lib/             # pure helpers (filters, front matter, commit suggestions, appearance)
│   └── src/locales/         # Chinese / English strings
├── build/                   # Wails packaging assets
├── packaging/               # Homebrew / Scoop / winget distribution templates
└── docs/                    # design docs, adapter guide, platform notes, screenshots
```

## ⚠️ Known limitations

- Visual forms cover Hexo site + NexT, Hugo site and Jekyll site configs; JS/TS configs for Docusaurus / VitePress / Astro / Eleventy and Hugo theme config are read-only and need an external editor.
- Hugo's TOML form covers top-level common fields only (edit nested tables or complex structures in the raw TOML editor).
- Jekyll draft publishing renames `_drafts/title.md` to `_posts/YYYY-MM-DD-title.md` (date from front matter, today if missing); custom collections are out of scope.
- Docusaurus draft visibility in dev preview depends on Docusaurus itself; `docs/` and React pages are not in the post list.
- VitePress / Astro / Eleventy have no fixed blog folder convention; post folders and permalinks are inferred from common structures.
- Image host HTTP headers (which may contain secrets) are stored in plain text in the local settings file; keychain integration is not implemented yet.
- Pull merge is fast-forward only; for diverged branches run `git pull --rebase` (or merge) in a terminal, then push.
- Linux builds are not yet verified on desktop; release workflow builds Linux x64 artifacts on Ubuntu but they are experimental.

## 👥 Contributors

- [@alan22333](https://github.com/alan22333) — author and maintainer
- [Claude Code](https://claude.com/claude-code) — AI pair-programming assistant (implementation, tests and docs)

## 🤝 Contributing

- New engine adapters: see [docs/adapters.md](docs/adapters.md); use the Hugo / Jekyll / Docusaurus / VitePress / Astro / Eleventy implementations as references.
- Development conventions, tests and PR steps: [CONTRIBUTING.md](CONTRIBUTING.md).
- Roadmap and next steps: [ROADMAP.md](ROADMAP.md); release history: [CHANGELOG.md](CHANGELOG.md).
- Questions and ideas: [Issues](https://github.com/alan22333/inkDesk/issues) and [Discussions](https://github.com/alan22333/inkDesk/discussions). Security reports: follow [SECURITY.md](SECURITY.md).
- A small favour: share the blog you maintain with InkDesk in Discussions Showcase, or give the repository a Star so more writers find it.

## 📄 License

[MIT](LICENSE)

---

<p align="center"><sub>中文 README：<a href="README.md">README.md</a></sub></p>
