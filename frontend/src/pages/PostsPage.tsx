import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  FileText,
  FolderTree,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  TriangleAlert,
} from "lucide-react";
import * as ConfigService from "../../bindings/github.com/alan22333/inkdesk/internal/service/configservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type {
  PostDetail,
  PostSummary,
  RenamePreview,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { ErrorBox } from "../components/ErrorBox";
import { Modal } from "../components/Modal";
import { errorInfo, translateOr, type ErrorInfo } from "../lib/errors";
import {
  allCategories,
  allTags,
  categoryPath,
  filterPosts,
  postStatus,
  sortPosts,
  type SortKey,
  type StatusFilter,
} from "../lib/posts";
import { badge, btn, btnDanger, btnPrimary, iconBtn, input, inputBase, select } from "../lib/ui";
import { useApp } from "../store";

const GRID = "grid-cols-[minmax(0,1fr)_132px_72px_84px_68px]";

const PAGE_SIZE = 50;

const STATUSES: StatusFilter[] = ["all", "published", "draft", "unpublished"];

const SORTS: SortKey[] = ["date_desc", "date_asc", "title", "modTime"];

const selectCls = select;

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
  onOpen,
  onRename,
  onDelete,
}: {
  post: PostSummary;
  index: number;
  active: boolean;
  bodyHit: boolean;
  onOpen: (path: string) => void;
  onRename: (post: PostSummary) => void;
  onDelete: (post: PostSummary) => void;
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
  const [layout, setLayout] = useState("post");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ErrorInfo | null>(null);

  const submit = async () => {
    const value = title.trim();
    if (!value || busy) return;
    setBusy(true);
    setErr(null);
    try {
      const d = await PostService.Create({ title: value, layout });
      onCreated(d);
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={t("create.title")} onClose={onClose}>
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
        <label className="block">
          <span className="mb-1 block text-[12px] text-muted">{t("create.layout")}</span>
          <select
            value={layout}
            onChange={(e) => setLayout(e.target.value)}
            className={input}
          >
            <option value="post">{t("create.layoutPost")}</option>
            <option value="draft">{t("create.layoutDraft")}</option>
            {engine !== "docusaurus" && (
              <option value="page">{t("create.layoutPage")}</option>
            )}
          </select>
          <span className="mt-1 block text-[11px] text-faint">{t("create.layoutHint")}</span>
        </label>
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

  const reload = useCallback(async () => {
    try {
      const list = await PostService.List();
      setPosts(list);
      setErr(null);
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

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

  const cats = useMemo(() => allCategories(posts ?? []), [posts]);
  const tags = useMemo(() => allTags(posts ?? []), [posts]);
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
      if (creating || renaming || deleting) return;
      if (e.metaKey || e.ctrlKey || e.altKey) return;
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
  }, [creating, renaming, deleting, filtered, activeIndex, visibleCount, openPost, toast, t]);

  const clearFilters = () => {
    setQuery("");
    setStatus("all");
    setCategory("");
    setTag("");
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
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t("posts.searchPlaceholder")}
              className={`${inputBase} w-[220px] pl-8`}
            />
          </div>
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

      {issues.length > 0 && (
        <div className="mx-6 mb-3 flex items-start gap-2 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
          <TriangleAlert size={14} className="mt-0.5 shrink-0" />
          <div className="space-y-0.5">
            {issues.map((code) => (
              <div key={code}>{translateOr(t, `issue.${code}`, code)}</div>
            ))}
          </div>
        </div>
      )}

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
        <select
          value={category}
          onChange={(e) => setCategory(e.target.value)}
          className={selectCls}
        >
          <option value="">{t("posts.allCategories")}</option>
          {cats.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </select>
        <select value={tag} onChange={(e) => setTag(e.target.value)} className={selectCls}>
          <option value="">{t("posts.allTags")}</option>
          {tags.map((tg) => (
            <option key={tg} value={tg}>
              {tg}
            </option>
          ))}
        </select>
        <select
          value={sort}
          onChange={(e) => setSort(e.target.value as SortKey)}
          className={`${selectCls} ml-auto`}
        >
          {SORTS.map((s) => (
            <option key={s} value={s}>
              {t(`posts.sort.${s}`)}
            </option>
          ))}
        </select>
      </div>

      <div
        className={`grid ${GRID} shrink-0 items-center gap-4 border-y border-line bg-raised/60 px-6 py-1.5 text-[11px] text-faint`}
      >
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
                onOpen={openPost}
                onRename={setRenaming}
                onDelete={setDeleting}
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
