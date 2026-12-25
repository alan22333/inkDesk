import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  ArrowUpDown,
  Copy,
  ExternalLink,
  FileText,
  Folder,
  FolderOpen,
  Import,
  FolderTree,
  LoaderCircle,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  ShieldCheck,
  Tags,
  Trash2,
  TriangleAlert,
  X,
} from "lucide-react";
import { Browser, Clipboard } from "@wailsio/runtime";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as ConfigService from "../../bindings/github.com/alan22333/inkdesk/internal/service/configservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import * as PreviewService from "../../bindings/github.com/alan22333/inkdesk/internal/service/previewservice";
import type {
  PostDetail,
  PostSummary,
  RenamePreview,
  Snippet,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { ErrorBox } from "../components/ErrorBox";
import { HealthDialog } from "../components/HealthDialog";
import { Modal } from "../components/Modal";
import { Select, type SelectOption } from "../components/Select";
import { SnippetsDialog } from "../components/SnippetsDialog";
import { ImportDialog } from "../components/ImportDialog";
import { TaxonomyDialog } from "../components/TaxonomyDialog";
import { errorInfo, translateOr, type ErrorInfo } from "../lib/errors";
import {
  allCategories,
  allTags,
  categoryCounts,
  categoryPath,
  filterPosts,
  postStatus,
  sortPosts,
  tagCounts,
  type SortKey,
  type StatusFilter,
} from "../lib/posts";
import { fromInputDate, nowDate, toInputDate } from "../lib/frontmatter";
import { renderSnippet, snippetVars } from "../lib/snippets";
import { badge, btn, btnDanger, btnPrimary, iconBtn, input, inputBase } from "../lib/ui";
import { useApp } from "../store";

const GRID = "grid-cols-[20px_minmax(0,1fr)_132px_72px_84px_128px]";

const PAGE_SIZE = 50;

const STATUSES: StatusFilter[] = ["all", "published", "draft", "unpublished"];

const SORTS: SortKey[] = ["date_desc", "date_asc", "title", "modTime"];

function statusBadgeClass(st: ReturnType<typeof postStatus>): string {
  if (st === "published") return "bg-ok-soft text-ok";
  if (st === "draft") return "bg-accent-soft text-accent";
  return "bg-warn-soft text-warn";
}

function PostRow({
  post,
  index,
  active,
  bodyHit,
  selected,
  onOpen,
  onRename,
  onDelete,
  onToggleSelect,
  onCopy,
  onReveal,
}: {
  post: PostSummary;
  index: number;
  active: boolean;
  bodyHit: boolean;
  selected: boolean;
  onOpen: (path: string) => void;
  onRename: (post: PostSummary) => void;
  onDelete: (post: PostSummary) => void;
  onToggleSelect: (path: string) => void;
  onCopy: (post: PostSummary) => void;
  onReveal: (post: PostSummary) => void;
}) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const st = postStatus(post);
  const cats = categoryPath(post);
  const tags = post.tags ?? [];
  const warnings = post.warnings ?? [];

  const open = () => {
    if (post.broken) {
      toast("error", t("posts.brokenTitle", { path: post.path }), post.broken);
      return;
    }
    onOpen(post.path);
  };

  return (
    <div
      id={`post-row-${index}`}
      className={`group grid ${GRID} cursor-pointer items-center gap-4 border-b border-line px-6 py-2.5 transition-colors hover:bg-hover ${
        active ? "bg-hover shadow-[inset_2px_0_0_var(--accent)]" : ""
      }`}
      onClick={open}
    >
      <input
        type="checkbox"
        checked={selected}
        aria-label={post.title || post.path}
        onClick={(e) => e.stopPropagation()}
        onChange={() => onToggleSelect(post.path)}
        className={`h-4 w-4 cursor-pointer transition-opacity ${
          selected ? "opacity-100" : "opacity-60 group-hover:opacity-100"
        }`}
      />
      <div className="min-w-0">
        <div className="flex items-center gap-2">
          <span
            className={`truncate text-[14px] font-medium ${
              post.broken ? "text-danger" : ""
            }`}
          >
            {post.broken
              ? t("posts.brokenTitle", { path: post.path })
              : post.title || t("posts.untitled")}
          </span>
          {warnings.length > 0 && (
            <span title={warnings.map((w) => w.message).join("\n")}>
              <TriangleAlert size={13} className="shrink-0 text-warn" />
            </span>
          )}
          {bodyHit && (
            <span className={`${badge} shrink-0 border border-line bg-raised text-muted`}>
              {t("posts.bodyMatch")}
            </span>
          )}
        </div>
        <div className="mt-0.5 flex items-center gap-2 overflow-hidden text-[11px] text-faint">
          {cats && (
            <span className="inline-flex min-w-0 items-center gap-1">
              <FolderTree size={11} className="shrink-0" />
              <span className="truncate">{cats}</span>
            </span>
          )}
          {tags.slice(0, 4).map((tag) => (
            <span
              key={tag}
              className="shrink-0 rounded-full bg-code px-1.5 py-0.5 text-[10.5px] text-muted"
            >
              {tag}
            </span>
          ))}
          {tags.length > 4 && <span className="shrink-0">+{tags.length - 4}</span>}
        </div>
      </div>

      <span className="truncate text-[12px] tabular-nums text-muted">
        {post.date ? post.date.slice(0, 16) : "—"}
      </span>
      <span className="text-[12px] tabular-nums text-muted">
        {t("posts.words", { n: post.words })}
      </span>
      <span>
        {post.page ? (
          <span className={`${badge} border border-line bg-raised text-muted`}>
            {t("posts.pageBadge")}
          </span>
        ) : (
          <span className={`${badge} ${statusBadgeClass(st)}`}>{t(`posts.status.${st}`)}</span>
        )}
      </span>
      <div
        className={`flex items-center justify-end gap-0.5 transition-opacity ${
          active ? "opacity-100" : "opacity-0 group-hover:opacity-100"
        }`}
        onClick={(e) => e.stopPropagation()}
      >
        <button
          type="button"
          className={iconBtn}
          title={t("posts.copyUrl")}
          onClick={() => onCopy(post)}
        >
          <Copy size={14} />
        </button>
        <button
          type="button"
          className={iconBtn}
          title={t("posts.reveal")}
          onClick={() => onReveal(post)}
        >
          <FolderOpen size={14} />
        </button>
        <button
          type="button"
          className={iconBtn}
          title={t("posts.rename")}
          onClick={() => onRename(post)}
        >
          <Pencil size={14} />
        </button>
        <button
          type="button"
          className={`${iconBtn} hover:text-danger`}
          title={t("posts.delete")}
          onClick={() => onDelete(post)}
        >
          <Trash2 size={14} />
        </button>
      </div>
    </div>
  );
}

function CreateDialog({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated: (d: PostDetail) => void;
}) {
  const { t } = useTranslation();
  const engine = useApp((s) => s.site?.engine);
  const [title, setTitle] = useState("");
  const [slug, setSlug] = useState("");
  const [layout, setLayout] = useState("post");
  const [date, setDate] = useState(() => nowDate());
  const [preview, setPreview] = useState("");
  const [previewErr, setPreviewErr] = useState<ErrorInfo | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [templates, setTemplates] = useState<Snippet[]>([]);
  const [templateId, setTemplateId] = useState("");

  useEffect(() => {
    let alive = true;
    AppService.Snippets()
      .then((list) => {
        if (alive) setTemplates((list ?? []).filter((s) => s.kind === "template"));
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  useEffect(() => {
    const value = title.trim();
    if (!value) {
      setPreview("");
      setPreviewErr(null);
      return;
    }
    let alive = true;
    const timer = window.setTimeout(() => {
      PostService.PreviewCreate({
        title: value,
        slug: slug.trim() || undefined,
        layout,
        date,
      })
        .then((path) => {
          if (alive) {
            setPreview(path);
            setPreviewErr(null);
          }
        })
        .catch((e) => {
          if (alive) {
            setPreview("");
            setPreviewErr(errorInfo(e));
          }
        });
    }, 220);
    return () => {
      alive = false;
      window.clearTimeout(timer);
    };
  }, [title, slug, layout, date]);

  const submit = async () => {
    const value = title.trim();
    if (!value || busy) return;
    setBusy(true);
    setErr(null);
    try {
      const d = await PostService.Create({
        title: value,
        slug: slug.trim() || undefined,
        layout,
        date,
      });
      let created = d;
      const template = templates.find((s) => s.id === templateId);
      if (template) {
        const vars = snippetVars({ title: d.title || value, date: d.date, path: d.path });
        const block = renderSnippet(template.content, vars).text.trim();
        if (block) {
          const base = (d.body ?? "").replace(/\s+$/, "");
          try {
            created = await PostService.Save({
              path: d.path,
              contentHash: d.contentHash,
              title: d.title,
              description: d.description,
              date: d.date,
              tags: d.tags ?? [],
              categories: d.categories ?? [],
              toc: d.toc,
              published: d.published,
              extra: d.extra ?? [],
              body: base ? `${base}\n\n${block}\n` : `${block}\n`,
            });
          } catch (e) {
            // The post itself exists; surface template-apply failure without losing it.
            showError(e);
          }
        }
      }
      onCreated(created);
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={t("create.title")} onClose={onClose} width={520}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void submit();
        }}
        className="space-y-4"
      >
        <label className="block">
          <span className="mb-1 block text-[12px] text-muted">{t("create.postTitle")}</span>
          <input
            autoFocus
            value={title}
            onChange={(e) => {
              setTitle(e.target.value);
              setErr(null);
            }}
            placeholder={t("create.titlePlaceholder")}
            className={input}
          />
        </label>
        <div className="grid grid-cols-2 gap-3">
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("create.slug")}</span>
            <input
              value={slug}
              onChange={(e) => {
                setSlug(e.target.value);
                setErr(null);
              }}
              placeholder={t("create.slugPlaceholder")}
              className={`${input} font-mono text-[12px]`}
            />
          </label>
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("create.date")}</span>
            <input
              type="datetime-local"
              step={1}
              value={toInputDate(date)}
              onChange={(e) => setDate(e.target.value ? fromInputDate(e.target.value) : "")}
              className={input}
            />
          </label>
        </div>
        <label className="block">
          <span className="mb-1 block text-[12px] text-muted">{t("create.layout")}</span>
          <Select
            value={layout}
            onChange={setLayout}
            ariaLabel={t("create.layout")}
            className="w-full"
            options={[
              { value: "post", label: t("create.layoutPost") },
              { value: "draft", label: t("create.layoutDraft") },
              ...(engine !== "docusaurus"
                ? [{ value: "page", label: t("create.layoutPage") }]
                : []),
            ]}
          />
          <span className="mt-1 block text-[11px] text-faint">{t("create.layoutHint")}</span>
        </label>
        {templates.length > 0 && (
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("create.template")}</span>
            <Select
              value={templateId}
              onChange={setTemplateId}
              ariaLabel={t("create.template")}
              className="w-full"
              options={[
                { value: "", label: t("create.noTemplate") },
                ...templates.map((s) => ({ value: s.id, label: s.name })),
              ]}
            />
            <span className="mt-1 block text-[11px] text-faint">{t("create.templateHint")}</span>
          </label>
        )}
        {preview && (
          <div className="rounded-lg border border-line bg-paper px-3 py-2 text-[11.5px]">
            <span className="text-muted">{t("create.pathPreview")} </span>
            <code className="break-all font-mono text-ink">{preview}</code>
          </div>
        )}
        {previewErr && (
          <div className="rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            {previewErr.message}
          </div>
        )}
        {err && <ErrorBox info={err} />}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={btn} onClick={onClose}>
            {t("common.cancel")}
          </button>
          <button type="submit" className={btnPrimary} disabled={busy || !title.trim()}>
            {busy ? t("create.creating") : t("create.submit")}
          </button>
        </div>
      </form>
    </Modal>
  );
}

function RenameDialog({
  post,
  onClose,
  onDone,
}: {
  post: PostSummary;
  onClose: () => void;
  onDone: (d: PostDetail) => void;
}) {
  const { t } = useTranslation();
  const parts = post.path.split("/");
  const base = parts[parts.length - 1] ?? post.path;
  const dirPage = !!post.page && /^index\.(md|markdown)$/i.test(base) && parts.length > 2;
  const [name, setName] = useState(() => {
    if (dirPage) return parts[parts.length - 2];
    return base.replace(/\.(md|markdown)$/i, "");
  });
  const [preview, setPreview] = useState<RenamePreview | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const n = name.trim();
    if (!n) {
      setPreview(null);
      return;
    }
    let alive = true;
    const timer = window.setTimeout(() => {
      PostService.PreviewRename({ path: post.path, newName: n })
        .then((r) => {
          if (alive) {
            setPreview(r);
            setErr(null);
          }
        })
        .catch((e) => {
          if (alive) {
            setPreview(null);
            setErr(errorInfo(e));
          }
        });
    }, 250);
    return () => {
      alive = false;
      window.clearTimeout(timer);
    };
  }, [name, post.path]);

  const submit = async () => {
    if (busy || !name.trim()) return;
    setBusy(true);
    setErr(null);
    try {
      const d = await PostService.Rename({ path: post.path, newName: name.trim() });
      onDone(d);
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  };

  const unchanged = !!preview && preview.newPath === preview.oldPath;
  const canSubmit =
    !!preview && !unchanged && !preview.exists && !preview.problem && name.trim() !== "" && !busy;

  return (
    <Modal title={t(dirPage ? "rename.titlePage" : "rename.title")} onClose={onClose} width={540}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void submit();
        }}
        className="space-y-4"
      >
        <label className="block">
          <span className="mb-1 block text-[12px] text-muted">
            {t(dirPage ? "rename.dirName" : "rename.fileName")}
          </span>
          <input
            autoFocus
            value={name}
            onChange={(e) => {
              setName(e.target.value);
              setErr(null);
            }}
            className={`${input} font-mono`}
          />
          <span className="mt-1 block text-[11px] text-faint">
            {t(dirPage ? "rename.pageNameHint" : "rename.fileNameHint")}
          </span>
        </label>

        {preview && (
          <div className="space-y-2 rounded-lg border border-line bg-paper px-3 py-2.5 text-[12px]">
            <div className="break-all font-mono text-[11.5px] text-muted">
              {preview.oldPath} → {preview.newPath}
            </div>
            {preview.urlChanged && preview.urlKnown && (
              <div className="rounded-md border border-warn/40 bg-warn-soft px-2.5 py-2 text-warn">
                <div className="flex items-center gap-1.5 font-medium">
                  <TriangleAlert size={13} />
                  {t(dirPage ? "rename.pageUrlWarning" : "rename.urlWarning")}
                </div>
                <div className="mt-1.5 space-y-0.5 font-mono text-[11.5px]">
                  <div className="truncate line-through opacity-70">{preview.oldURL}</div>
                  <div className="truncate">{preview.newURL}</div>
                </div>
                <div className="mt-1 text-[11px]">
                  {t(dirPage ? "rename.pageUrlDetail" : "rename.urlWarnDetail")}
                </div>
              </div>
            )}
            {!unchanged && !preview.urlChanged && preview.urlKnown && (
              <div className="text-ok">{t("rename.urlSame")}</div>
            )}
            {unchanged && <div className="text-muted">{t("rename.unchanged")}</div>}
            {!unchanged && preview.exists && (
              <div className="text-danger">{t("rename.exists")}</div>
            )}
            {preview.problem && <div className="text-danger">{preview.problem}</div>}
          </div>
        )}

        {err && <ErrorBox info={err} />}

        <div className="flex justify-end gap-2">
          <button type="button" className={btn} onClick={onClose}>
            {t("common.cancel")}
          </button>
          <button type="submit" className={btnPrimary} disabled={!canSubmit}>
            {busy ? t("rename.renaming") : t("rename.submit")}
          </button>
        </div>
      </form>
    </Modal>
  );
}

function DeleteDialog({
  post,
  onClose,
  onDone,
}: {
  post: PostSummary;
  onClose: () => void;
  onDone: (trash: string) => void;
}) {
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ErrorInfo | null>(null);

  const submit = async () => {
    if (busy) return;
    setBusy(true);
    setErr(null);
    try {
      const trash = await PostService.Delete(post.path);
      onDone(trash);
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={t("delete.title")} onClose={onClose}>
      <p className="text-[13px] leading-relaxed">
        {t("delete.confirm", { title: post.title || post.path })}
      </p>
      <p className="mt-2 break-all font-mono text-[11.5px] text-faint">{post.path}</p>
      <p className="mt-2 text-[12px] text-muted">{t("delete.recoverable")}</p>
      {err && <ErrorBox info={err} className="mt-3" />}
      <div className="mt-4 flex justify-end gap-2">
        <button type="button" className={btn} onClick={onClose}>
          {t("common.cancel")}
        </button>
        <button
          type="button"
          className={btnDanger}
          disabled={busy}
          onClick={() => void submit()}
        >
          {busy ? t("delete.deleting") : t("delete.submit")}
        </button>
      </div>
    </Modal>
  );
}

const ISSUE_COMMANDS: Record<string, string> = {
  "node-missing": "brew install node",
  "hexo-deps-missing": "npm install",
  "docusaurus-deps-missing": "npm install",
  "vitepress-deps-missing": "npm install",
  "astro-deps-missing": "npm install",
  "eleventy-deps-missing": "npm install",
  "hugo-missing": "brew install hugo",
  "jekyll-missing": "gem install jekyll bundler",
  "git-not-repo": "git init",
};

const ISSUE_DOCS: Record<string, string> = {
  "node-missing": "https://nodejs.org/en/download",
  "hexo-deps-missing": "https://hexo.io/docs/",
  "docusaurus-deps-missing": "https://docusaurus.io/docs/installation",
  "vitepress-deps-missing": "https://vitepress.dev/guide/getting-started",
  "astro-deps-missing": "https://docs.astro.build/en/install-and-setup/",
  "eleventy-deps-missing": "https://www.11ty.dev/docs/getting-started/",
  "hugo-missing": "https://gohugo.io/installation/",
  "jekyll-missing": "https://jekyllrb.com/docs/installation/",
  "git-not-repo": "https://git-scm.com/downloads",
};

function IssuesBanner({ issues, onInstalled }: { issues: string[]; onInstalled: () => void }) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [installing, setInstalling] = useState(false);
  if (issues.length === 0) return null;

  const copy = async (command: string) => {
    try {
      await Clipboard.SetText(command);
      toast("info", t("common.copied", { text: command }));
    } catch (e) {
      showError(e);
    }
  };

  const install = async () => {
    if (installing) return;
    setInstalling(true);
    try {
      const res = await PreviewService.InstallDeps();
      if (res.ok) {
        toast("info", t("issues.installOk"));
      } else {
        toast("error", t("issues.installFailed"), res.hint || res.output);
      }
      await onInstalled();
    } catch (e) {
      showError(e);
    } finally {
      setInstalling(false);
    }
  };

  return (
    <div className="mx-6 mb-3 space-y-2 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
      {issues.map((code) => {
        const cmd = ISSUE_COMMANDS[code];
        const docs = ISSUE_DOCS[code];
        const deps = code.endsWith("-deps-missing") && !code.startsWith("jekyll");
        return (
          <div key={code} className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
            <div className="flex min-w-0 flex-1 items-start gap-2">
              <TriangleAlert size={14} className="mt-0.5 shrink-0" />
              <span>{translateOr(t, `issue.${code}`, code)}</span>
            </div>
            <div className="flex shrink-0 items-center gap-1.5">
              {deps && (
                <button
                  type="button"
                  className="rounded-md border border-warn/40 bg-raised px-2 py-1 text-[11.5px] font-medium text-ink transition-colors hover:bg-hover disabled:opacity-50"
                  disabled={installing}
                  onClick={() => void install()}
                >
                  {installing ? (
                    <LoaderCircle size={12} className="mr-1 inline animate-spin" />
                  ) : null}
                  {t("issues.installDeps")}
                </button>
              )}
              {cmd && (
                <button
                  type="button"
                  className="inline-flex items-center gap-1 rounded-md border border-warn/40 bg-raised px-2 py-1 text-[11.5px] text-ink transition-colors hover:bg-hover"
                  onClick={() => void copy(cmd)}
                  title={cmd}
                >
                  <Copy size={11} />
                  {t("issues.copyCmd")}
                </button>
              )}
              {docs && (
                <button
                  type="button"
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11.5px] text-warn transition-colors hover:bg-warn/10"
                  onClick={() => void Browser.OpenURL(docs)}
                >
                  <ExternalLink size={11} />
                  {t("issues.docs")}
                </button>
              )}
            </div>
          </div>
        );
      })}
    </div>
  );
}

function pageURLFromPath(p: string): string {
  const parts = p.split("/");
  const base = parts[parts.length - 1] ?? "";
  if (/^index\.(md|markdown)$/i.test(base) && parts.length > 2) {
    return `/${parts[parts.length - 2]}/`;
  }
  return `/${base.replace(/\.(md|markdown)$/i, "")}.html`;
}

export default function PostsPage() {
  const { t } = useTranslation();
  const site = useApp((s) => s.site);
  const openPost = useApp((s) => s.openPost);
  const toast = useApp((s) => s.toast);
  const actionRequest = useApp((s) => s.actionRequest);
  const consumeAction = useApp((s) => s.consumeAction);

  const [posts, setPosts] = useState<PostSummary[] | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [category, setCategory] = useState("");
  const [tag, setTag] = useState("");
  const [sort, setSort] = useState<SortKey>("date_desc");
  const [creating, setCreating] = useState(false);
  const [renaming, setRenaming] = useState<PostSummary | null>(null);
  const [deleting, setDeleting] = useState<PostSummary | null>(null);
  const [bodyMatches, setBodyMatches] = useState<Set<string>>(new Set());
  const [visibleCount, setVisibleCount] = useState(PAGE_SIZE);
  const [activeIndex, setActiveIndex] = useState(-1);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [taxonomyOpen, setTaxonomyOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);
  const [healthOpen, setHealthOpen] = useState(false);
  const [snippetsOpen, setSnippetsOpen] = useState(false);
  const [bulkTag, setBulkTag] = useState("");
  const [bulkBusy, setBulkBusy] = useState(false);
  const [confirmBulkDelete, setConfirmBulkDelete] = useState(false);
  const searchRef = useRef<HTMLInputElement>(null);
  const allRef = useRef<HTMLInputElement>(null);

  const reload = useCallback(async () => {
    try {
      const list = (await PostService.List()) ?? [];
      setPosts(list);
      setErr(null);
      const paths = new Set(list.map((p) => p.path));
      setSelected((prev) => new Set([...prev].filter((p) => paths.has(p))));
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

  useEffect(() => {
    if (!actionRequest) return;
    if (actionRequest === "new") setCreating(true);
    else if (actionRequest === "import") setImportOpen(true);
    else if (actionRequest === "taxonomy") setTaxonomyOpen(true);
    else if (actionRequest === "health") setHealthOpen(true);
    else if (actionRequest === "snippets") setSnippetsOpen(true);
    consumeAction();
  }, [actionRequest, consumeAction]);

  useEffect(() => {
    const q = query.trim();
    if (!q) {
      setBodyMatches(new Set());
      return;
    }
    let alive = true;
    const timer = window.setTimeout(() => {
      PostService.SearchBodies(q)
        .then((paths) => {
          if (alive) setBodyMatches(new Set(paths ?? []));
        })
        .catch(() => {});
    }, 250);
    return () => {
      alive = false;
      window.clearTimeout(timer);
    };
  }, [query]);

  useEffect(() => {
    setVisibleCount(PAGE_SIZE);
    setActiveIndex(-1);
  }, [query, status, category, tag, sort]);

  const allPosts = useMemo(() => posts ?? [], [posts]);
  const cats = useMemo(() => allCategories(allPosts), [allPosts]);
  const tags = useMemo(() => allTags(allPosts), [allPosts]);
  // Facet counts keep every other active filter but ignore the filter they belong to,
  // so the number next to an option matches the rows you get after choosing it.
  const catFacetPosts = useMemo(
    () => filterPosts(allPosts, { query, status, tag, bodyMatches }),
    [allPosts, query, status, tag, bodyMatches]
  );
  const tagFacetPosts = useMemo(
    () => filterPosts(allPosts, { query, status, category, bodyMatches }),
    [allPosts, query, status, category, bodyMatches]
  );
  const catCounts = useMemo(() => categoryCounts(catFacetPosts), [catFacetPosts]);
  const tagCount = useMemo(() => tagCounts(tagFacetPosts), [tagFacetPosts]);
  const catOptions = useMemo<SelectOption[]>(
    () => [
      { value: "", label: t("posts.allCategories"), count: catFacetPosts.length },
      ...cats.map((c) => ({ value: c, label: c, count: catCounts[c] ?? 0 })),
    ],
    [cats, catCounts, catFacetPosts.length, t]
  );
  const tagOptions = useMemo<SelectOption[]>(
    () => [
      { value: "", label: t("posts.allTags"), count: tagFacetPosts.length },
      ...tags.map((tg) => ({ value: tg, label: tg, count: tagCount[tg] ?? 0 })),
    ],
    [tags, tagCount, tagFacetPosts.length, t]
  );
  const sortOptions = useMemo<SelectOption[]>(
    () => SORTS.map((s) => ({ value: s, label: t(`posts.sort.${s}`) })),
    [t]
  );
  const filtered = useMemo(
    () =>
      sortPosts(
        filterPosts(posts ?? [], { query, status, category, tag, bodyMatches }),
        sort
      ),
    [posts, query, status, category, tag, bodyMatches, sort]
  );
  const visible = useMemo(() => filtered.slice(0, visibleCount), [filtered, visibleCount]);

  useEffect(() => {
    if (activeIndex < 0) return;
    document.getElementById(`post-row-${activeIndex}`)?.scrollIntoView({ block: "nearest" });
  }, [activeIndex]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented) return;
      if (creating || renaming || deleting || confirmBulkDelete) return;
      if (e.metaKey || e.ctrlKey) {
        if (e.altKey) return;
        const key = e.key.toLowerCase();
        if (key === "n") {
          e.preventDefault();
          setCreating(true);
        } else if (key === "f") {
          e.preventDefault();
          searchRef.current?.focus();
          searchRef.current?.select();
        }
        return;
      }
      const target = e.target as HTMLElement | null;
      const tag = target?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target?.isContentEditable) return;
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        if (filtered.length === 0) return;
        e.preventDefault();
        let next: number;
        if (e.key === "ArrowDown") {
          next = activeIndex < 0 ? 0 : Math.min(activeIndex + 1, filtered.length - 1);
        } else {
          next = activeIndex < 0 ? filtered.length - 1 : Math.max(activeIndex - 1, 0);
        }
        if (next >= visibleCount) setVisibleCount(next + 1);
        setActiveIndex(next);
      } else if (e.key === "Enter" && activeIndex >= 0 && activeIndex < filtered.length) {
        e.preventDefault();
        const p = filtered[activeIndex];
        if (p.broken) {
          toast("error", t("posts.brokenTitle", { path: p.path }), p.broken);
        } else {
          openPost(p.path);
        }
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [creating, renaming, deleting, confirmBulkDelete, filtered, activeIndex, visibleCount, openPost, toast, t]);

  const clearFilters = () => {
    setQuery("");
    setStatus("all");
    setCategory("");
    setTag("");
  };

  const allFilteredSelected = filtered.length > 0 && filtered.every((p) => selected.has(p.path));
  useEffect(() => {
    if (allRef.current) {
      allRef.current.indeterminate = selected.size > 0 && !allFilteredSelected;
    }
  }, [selected, allFilteredSelected]);

  const toggleSelect = useCallback((path: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(path)) next.delete(path);
      else next.add(path);
      return next;
    });
  }, []);

  const toggleAll = () => {
    if (allFilteredSelected) setSelected(new Set());
    else setSelected(new Set(filtered.map((p) => p.path)));
  };

  const selectedPosts = useMemo(
    () => (posts ?? []).filter((p) => selected.has(p.path)),
    [posts, selected]
  );
  const selectedDrafts = selectedPosts.filter((p) => p.draft);
  const selectedPublished = selectedPosts.filter(
    (p) => !p.draft && !p.page && !!site?.paths?.drafts
  );

  const copyURL = useCallback(
    async (post: PostSummary) => {
      if (!post.url) {
        toast("info", t("posts.noUrl"));
        return;
      }
      const base = (site?.siteUrl ?? "").replace(/\/$/, "");
      const full = base ? base + post.url : post.url;
      try {
        await Clipboard.SetText(full);
        toast("info", t("common.copied", { text: full }));
      } catch (e) {
        showError(e);
      }
    },
    [site?.siteUrl, toast, t]
  );

  const reveal = useCallback(
    (post: PostSummary) => {
      void AppService.RevealPath(post.path).catch(showError);
    },
    []
  );

  const bulkRun = async (fn: () => Promise<number>, message: string) => {
    if (bulkBusy) return;
    setBulkBusy(true);
    try {
      const n = await fn();
      toast("info", t(message, { n }));
      await reload();
      setSelected(new Set());
    } catch (e) {
      showError(e);
    } finally {
      setBulkBusy(false);
    }
  };

  const publishSelected = () =>
    bulkRun(async () => {
      let n = 0;
      for (const p of selectedDrafts) {
        await PostService.Publish(p.path);
        n++;
      }
      return n;
    }, "posts.bulkPublished");

  const unpublishSelected = () =>
    bulkRun(async () => {
      let n = 0;
      for (const p of selectedPublished) {
        await PostService.Unpublish(p.path);
        n++;
      }
      return n;
    }, "posts.bulkUnpublished");

  const addTagSelected = () => {
    const tag = bulkTag.trim();
    if (!tag || selected.size === 0) return;
    void bulkRun(async () => {
      const n = await PostService.AddTagToPosts([...selected], tag);
      setBulkTag("");
      return n;
    }, "posts.bulkTagged");
  };

  const deleteSelected = async () => {
    if (bulkBusy) return;
    setBulkBusy(true);
    setConfirmBulkDelete(false);
    try {
      const trashed: { trash: string; path: string }[] = [];
      for (const p of selectedPosts) {
        const trash = await PostService.Delete(p.path);
        trashed.push({ trash, path: p.path });
      }
      setSelected(new Set());
      toast(
        "info",
        t("posts.bulkDeleted", { n: trashed.length }),
        undefined,
        trashed.length > 0
          ? {
              label: t("common.undo"),
              run: async () => {
                try {
                  for (const item of trashed) {
                    await PostService.Restore(item.trash, item.path);
                  }
                  toast("info", t("posts.bulkRestored", { n: trashed.length }));
                  await reload();
                } catch (e) {
                  showError(e);
                }
              },
            }
          : undefined
      );
      await reload();
    } catch (e) {
      showError(e);
    } finally {
      setBulkBusy(false);
    }
  };

  const issues = site?.issues ?? [];

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex items-center gap-3 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">{t("posts.title")}</h1>
        {posts !== null && (
          <span className="rounded-full bg-code px-2 py-0.5 text-[11.5px] tabular-nums text-muted">
            {filtered.length === posts.length
              ? t("posts.count", { n: posts.length })
              : t("posts.countFiltered", { n: filtered.length, total: posts.length })}
          </span>
        )}
        <div className="ml-auto flex items-center gap-2">
          <div className="relative">
            <Search
              size={14}
              className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-faint"
            />
            <input
              ref={searchRef}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t("posts.searchPlaceholder")}
              className={`${inputBase} w-[220px] pl-8 pr-7`}
            />
            {query && (
              <button
                type="button"
                className="absolute right-1.5 top-1/2 -translate-y-1/2 rounded p-0.5 text-faint transition-colors hover:text-ink"
                onClick={() => setQuery("")}
                aria-label={t("posts.clearFilters")}
              >
                <X size={13} />
              </button>
            )}
          </div>
          <button
            type="button"
            className={iconBtn}
            title={t("health.button")}
            aria-label={t("health.button")}
            onClick={() => setHealthOpen(true)}
          >
            <ShieldCheck size={16} />
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("import.title")}
            onClick={() => setImportOpen(true)}
          >
            <Import size={16} />
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("taxonomy.title")}
            onClick={() => setTaxonomyOpen(true)}
          >
            <Tags size={16} />
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("posts.refresh")}
            onClick={() => void reload()}
          >
            <RefreshCw size={16} />
          </button>
          <button type="button" className={btnPrimary} onClick={() => setCreating(true)}>
            <Plus size={15} />
            {t("posts.new")}
          </button>
        </div>
      </header>

      <IssuesBanner
        issues={issues}
        onInstalled={async () => {
          try {
            const info = await AppService.CurrentSite();
            if (info) useApp.getState().setSite(info);
          } catch {
            // refreshed on next open
          }
          void reload();
        }}
      />

      <div className="flex flex-wrap items-center gap-2 px-6 pb-3">
        <div className="flex items-center gap-0.5 rounded-lg border border-line bg-raised p-0.5">
          {STATUSES.map((s) => (
            <button
              key={s}
              type="button"
              onClick={() => setStatus(s)}
              className={`rounded-md px-2.5 py-1 text-[12px] transition-colors ${
                status === s
                  ? "bg-accent-soft font-medium text-accent"
                  : "text-muted hover:text-ink"
              }`}
            >
              {t(`posts.status.${s}`)}
            </button>
          ))}
        </div>
        <Select
          value={category}
          onChange={setCategory}
          options={catOptions}
          icon={Folder}
          size="sm"
          clearable
          clearLabel={t("select.clear")}
          ariaLabel={t("select.filterCategory")}
          searchPlaceholder={t("select.searchCategory")}
          emptyText={t("select.empty")}
        />
        <Select
          value={tag}
          onChange={setTag}
          options={tagOptions}
          icon={Tags}
          size="sm"
          clearable
          clearLabel={t("select.clear")}
          ariaLabel={t("select.filterTag")}
          searchPlaceholder={t("select.searchTag")}
          emptyText={t("select.empty")}
        />
        <Select
          value={sort}
          onChange={(v) => setSort(v as SortKey)}
          options={sortOptions}
          icon={ArrowUpDown}
          size="sm"
          ariaLabel={t("select.sort")}
          popoverWidth={200}
          className="ml-auto"
        />
      </div>

      {selected.size > 0 && (
        <div className="mx-6 mb-3 flex flex-wrap items-center gap-2 rounded-xl border border-accent/30 bg-accent-soft/40 px-3 py-2 text-[12px]">
          <span className="font-medium text-accent">
            {t("posts.selected", { n: selected.size })}
          </span>
          {selectedDrafts.length > 0 && (
            <button
              type="button"
              className={`${btn} px-2 py-1 text-[12px]`}
              disabled={bulkBusy}
              onClick={() => void publishSelected()}
            >
              {t("editor.publishDraft")}
            </button>
          )}
          {selectedPublished.length > 0 && (
            <button
              type="button"
              className={`${btn} px-2 py-1 text-[12px]`}
              disabled={bulkBusy}
              onClick={() => void unpublishSelected()}
            >
              {t("editor.unpublish")}
            </button>
          )}
          <div className="flex items-center gap-1">
            <input
              value={bulkTag}
              onChange={(e) => setBulkTag(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") addTagSelected();
              }}
              placeholder={t("posts.bulkTagPlaceholder")}
              className={`${inputBase} w-[140px] py-1 text-[12px]`}
            />
            <button
              type="button"
              className={`${btn} px-2 py-1 text-[12px]`}
              disabled={bulkBusy || !bulkTag.trim()}
              onClick={addTagSelected}
            >
              {t("posts.bulkTag")}
            </button>
          </div>
          <button
            type="button"
            className={`${btn} border-danger/40 px-2 py-1 text-[12px] text-danger`}
            disabled={bulkBusy}
            onClick={() => setConfirmBulkDelete(true)}
          >
            <Trash2 size={13} />
            {t("posts.bulkDelete")}
          </button>
          <button
            type="button"
            className={`${btn} ml-auto px-2 py-1 text-[12px]`}
            onClick={() => setSelected(new Set())}
          >
            {t("posts.clearSelection")}
          </button>
        </div>
      )}

      <div
        className={`grid ${GRID} shrink-0 items-center gap-4 border-y border-line bg-raised/60 px-6 py-1.5 text-[11px] text-faint`}
      >
        <input
          ref={allRef}
          type="checkbox"
          checked={allFilteredSelected}
          onChange={toggleAll}
          disabled={filtered.length === 0}
          aria-label={t("posts.selectAll")}
          className="h-4 w-4 cursor-pointer"
        />
        <span>{t("posts.colTitle")}</span>
        <span>{t("posts.colDate")}</span>
        <span>{t("posts.colWords")}</span>
        <span>{t("posts.colStatus")}</span>
        <span />
      </div>

      <div className="min-h-0 flex-1 overflow-auto">
        {err ? (
          <div className="m-6 rounded-xl border border-danger/40 bg-danger-soft p-4 text-[13px]">
            <div className="font-medium text-danger">{t("posts.loadFailed")}</div>
            <div className="mt-1 break-words text-muted">{err.message}</div>
            <button type="button" className={`${btn} mt-3`} onClick={() => void reload()}>
              {t("common.retry")}
            </button>
          </div>
        ) : posts === null ? (
          <div className="flex h-40 items-center justify-center text-[13px] text-faint">
            {t("posts.loading")}
          </div>
        ) : filtered.length === 0 ? (
          <div className="flex h-56 flex-col items-center justify-center gap-3 px-6 text-center text-[13px] text-faint">
            {posts.length === 0 ? (
              <>
                <FileText size={32} strokeWidth={1.5} className="text-faint/80" />
                <div>{t("posts.empty")}</div>
                <button type="button" className={btnPrimary} onClick={() => setCreating(true)}>
                  <Plus size={15} />
                  {t("posts.new")}
                </button>
              </>
            ) : (
              <>
                <Search size={30} strokeWidth={1.5} className="text-faint/80" />
                <div>{t("posts.noMatch")}</div>
                <button type="button" className={btn} onClick={clearFilters}>
                  {t("posts.clearFilters")}
                </button>
              </>
            )}
          </div>
        ) : (
          <>
            {visible.map((p, i) => (
              <PostRow
                key={p.path}
                post={p}
                index={i}
                active={i === activeIndex}
                bodyHit={bodyMatches.has(p.path)}
                selected={selected.has(p.path)}
                onOpen={openPost}
                onRename={setRenaming}
                onDelete={setDeleting}
                onToggleSelect={toggleSelect}
                onCopy={(post) => void copyURL(post)}
                onReveal={reveal}
              />
            ))}
            {visible.length < filtered.length && (
              <div className="flex justify-center py-4">
                <button
                  type="button"
                  className={btn}
                  onClick={() => setVisibleCount((v) => v + PAGE_SIZE)}
                >
                  {t("posts.showMore", { n: filtered.length - visible.length })}
                </button>
              </div>
            )}
          </>
        )}
      </div>

      {creating && (
        <CreateDialog
          onClose={() => setCreating(false)}
          onCreated={(d) => {
            setCreating(false);
            if (d.page && site?.engine === "hexo") {
              const url = d.url || pageURLFromPath(d.path);
              const name = (d.title || t("posts.pageBadge")).trim();
              toast("info", t("create.pageHint"), undefined, {
                label: t("create.addToMenu"),
                run: async () => {
                  try {
                    await ConfigService.AddMenuItem(name, `${url} || fa fa-file`);
                    toast("info", t("create.menuAdded", { name }));
                  } catch (e) {
                    showError(e);
                  }
                },
              });
            }
            openPost(d.path);
          }}
        />
      )}
      {renaming && (
        <RenameDialog
          post={renaming}
          onClose={() => setRenaming(null)}
          onDone={(d) => {
            setRenaming(null);
            toast("info", t("rename.done", { path: d.path }));
            void reload();
          }}
        />
      )}
      {importOpen && (
        <ImportDialog
          onClose={() => setImportOpen(false)}
          onDone={(detail) => {
            void reload();
            if (detail) {
              // keep the dialog open so the user can see the result; list refreshes behind it
            }
          }}
          onOpen={(p) => openPost(p)}
        />
      )}
      {taxonomyOpen && (
        <TaxonomyDialog
          posts={posts ?? []}
          onClose={() => setTaxonomyOpen(false)}
          onChanged={async () => {
            await reload();
          }}
        />
      )}
      {healthOpen && <HealthDialog onClose={() => setHealthOpen(false)} />}
      {snippetsOpen && <SnippetsDialog onClose={() => setSnippetsOpen(false)} />}
      {confirmBulkDelete && (
        <Modal title={t("posts.bulkDeleteTitle")} onClose={() => setConfirmBulkDelete(false)}>
          <p className="text-[13px] leading-relaxed">
            {t("posts.bulkDeleteConfirm", { n: selectedPosts.length })}
          </p>
          <p className="mt-2 text-[12px] text-muted">{t("delete.recoverable")}</p>
          <div className="mt-4 flex justify-end gap-2">
            <button type="button" className={btn} onClick={() => setConfirmBulkDelete(false)}>
              {t("common.cancel")}
            </button>
            <button
              type="button"
              className={btnDanger}
              disabled={bulkBusy}
              onClick={() => void deleteSelected()}
            >
              {bulkBusy ? t("delete.deleting") : t("delete.submit")}
            </button>
          </div>
        </Modal>
      )}
      {deleting && (
        <DeleteDialog
          post={deleting}
          onClose={() => setDeleting(null)}
          onDone={(trash) => {
            const target = deleting;
            setDeleting(null);
            toast("info", t("delete.done"), trash, {
              label: t("common.undo"),
              run: async () => {
                try {
                  await PostService.Restore(trash, target.path);
                  toast("info", t("delete.restored"));
                  await reload();
                } catch (e) {
                  showError(e);
                }
              },
            });
            void reload();
          }}
        />
      )}
    </div>
  );
}
