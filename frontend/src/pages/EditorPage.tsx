import {
  useCallback,
  useDeferredValue,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ClipboardEvent,
  type DragEvent,
  type ReactNode,
} from "react";
import { useTranslation } from "react-i18next";
import { Browser, Clipboard } from "@wailsio/runtime";
import {
  ArchiveRestore,
  ArrowLeft,
  Check,
  CircleArrowUp,
  Code,
  Columns2,
  Copy,
  ExternalLink,
  Eye,
  FolderOpen,
  History,
  LoaderCircle,
  Rocket,
  TriangleAlert,
  X,
  type LucideIcon,
} from "lucide-react";
import type { EditorView } from "@codemirror/view";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as ImageService from "../../bindings/github.com/alan22333/inkdesk/internal/service/imageservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type {
  PostDetail,
  PostSummary,
  SavePostRequest,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { CodeEditor } from "../components/CodeEditor";
import { EditorToolbar, applyMarkdownAction } from "../components/EditorToolbar";
import { ErrorBox } from "../components/ErrorBox";
import { HistoryDialog } from "../components/HistoryDialog";
import { ImageInsertDialog } from "../components/ImageInsertDialog";
import { ImageLibraryDialog } from "../components/ImageLibraryDialog";
import { MarkdownPreview } from "../components/MarkdownPreview";
import { SummaryBar } from "../components/SummaryBar";
import { errorInfo, localizeError, type ErrorInfo } from "../lib/errors";
import { registerFlush } from "../lib/closeGuard";
import { fieldsOf, isDirty, type PostFields } from "../lib/frontmatter";
import { prepareImageFile, type PreparedImage } from "../lib/images";
import { countWords, readingMinutes } from "../lib/words";
import { btn, btnGhost, iconBtn } from "../lib/ui";
import { useApp } from "../store";

type Mode = "split" | "source" | "preview";

const MODES: { id: Mode; icon: LucideIcon; key: string }[] = [
  { id: "split", icon: Columns2, key: "editor.mode.split" },
  { id: "source", icon: Code, key: "editor.mode.source" },
  { id: "preview", icon: Eye, key: "editor.mode.preview" },
];

export default function EditorPage({ path }: { path: string }) {
  const { t, i18n } = useTranslation();
  const closePost = useApp((s) => s.closePost);
  const site = useApp((s) => s.site);
  const go = useApp((s) => s.go);
  const openPost = useApp((s) => s.openPost);
  const toast = useApp((s) => s.toast);
  const tabs = useApp((s) => s.tabs);
  const switchTab = useApp((s) => s.switchTab);
  const closeTab = useApp((s) => s.closeTab);
  const setTabTitle = useApp((s) => s.setTabTitle);

  const [detail, setDetail] = useState<PostDetail | null>(null);
  const [draft, setDraft] = useState<PostFields | null>(null);
  const [loadErr, setLoadErr] = useState<ErrorInfo | null>(null);
  const [saving, setSaving] = useState(false);
  const [saveErr, setSaveErr] = useState<ErrorInfo | null>(null);
  const [savedAt, setSavedAt] = useState<number | null>(null);
  const [mode, setMode] = useState<Mode>("split");
  const [allPosts, setAllPosts] = useState<PostSummary[]>([]);
  const [rev, setRev] = useState(0);
  const [publishing, setPublishing] = useState(false);
  const [unpublishing, setUnpublishing] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  const [imageQueue, setImageQueue] = useState<PreparedImage[]>([]);
  const [imageBusy, setImageBusy] = useState(false);
  const [imageLibOpen, setImageLibOpen] = useState(false);

  const viewRef = useRef<EditorView | null>(null);
  const draftRef = useRef<PostFields | null>(draft);
  draftRef.current = draft;
  const detailRef = useRef<PostDetail | null>(detail);
  detailRef.current = detail;
  const chainRef = useRef<Promise<boolean>>(Promise.resolve(true));

  useEffect(() => {
    let alive = true;
    PostService.Get(path)
      .then((d) => {
        if (!alive) return;
        setDetail(d);
        setDraft(fieldsOf(d));
        setSavedAt(Date.now());
      })
      .catch((e) => {
        if (alive) setLoadErr(errorInfo(e));
      });
    PostService.List()
      .then((l) => {
        if (alive) setAllPosts(l ?? []);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [path]);

  const update = useCallback((patch: Partial<PostFields>) => {
    setDraft((prev) => (prev ? { ...prev, ...patch } : prev));
    setSaveErr((prev) => (prev && prev.code === "post.conflict" ? prev : null));
  }, []);

  const currentReq = useCallback((): SavePostRequest | null => {
    const d = draftRef.current;
    const det = detailRef.current;
    if (!d || !det) return null;
    return {
      path: det.path,
      contentHash: det.contentHash,
      title: d.title,
      description: d.description,
      date: d.date,
      tags: d.tags,
      categories: d.categories,
      toc: d.toc,
      published: d.published,
      extra: d.extra,
      body: d.body,
    };
  }, []);

  const runSave = useCallback(async (): Promise<boolean> => {
    const d = draftRef.current;
    const det = detailRef.current;
    if (!d || !det) return true;
    if (!isDirty(d, det)) return true;
    setSaving(true);
    const req = currentReq();
    if (!req) return true;
    try {
      const updated = await PostService.Save(req);
      const fresh = fieldsOf(updated);
      // Update the refs synchronously so callers that loop until clean
      // (Back, Publish, window close) see the saved state right away.
      detailRef.current = updated;
      if (draftRef.current === d) draftRef.current = fresh;
      setDetail(updated);
      setDraft((prev) => (prev === d ? fresh : prev));
      setSavedAt(Date.now());
      setSaveErr(null);
      return true;
    } catch (e) {
      setSaveErr(errorInfo(e));
      return false;
    } finally {
      setSaving(false);
    }
  }, [currentReq]);

  // Saves are serialized: a manual Cmd+S during autosave queues behind it.
  const save = useCallback((): Promise<boolean> => {
    const next = chainRef.current.catch(() => false).then(runSave);
    chainRef.current = next;
    return next;
  }, [runSave]);

  const dirty = !!(draft && detail && isDirty(draft, detail));

  useEffect(() => {
    if (!draft || !detail) return;
    if (!dirty) return;
    if (saveErr) return;
    const timer = window.setTimeout(() => {
      void save();
    }, 800);
    return () => window.clearTimeout(timer);
  }, [draft, detail, dirty, saveErr, save]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === "s") {
        e.preventDefault();
        void save();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [save]);

  const flushDirty = useCallback(async (): Promise<boolean> => {
    while (
      draftRef.current &&
      detailRef.current &&
      isDirty(draftRef.current, detailRef.current)
    ) {
      const ok = await save();
      if (!ok) return false;
    }
    return true;
  }, [save]);

  useEffect(() => {
    return registerFlush(flushDirty);
  }, [flushDirty]);

  const back = useCallback(async () => {
    if (!(await flushDirty())) return;
    closeTab(path);
  }, [flushDirty, closeTab, path]);

  const switchToTab = useCallback(
    async (next: string) => {
      if (next === path) return;
      if (!(await flushDirty())) return;
      switchTab(next);
    },
    [path, flushDirty, switchTab]
  );

  const closeTabRequest = useCallback(
    async (target: string) => {
      if (target === path) {
        if (!(await flushDirty())) return;
      }
      closeTab(target);
    },
    [path, flushDirty, closeTab]
  );

  const reload = useCallback(async () => {
    try {
      const d = await PostService.Get(path);
      setDetail(d);
      setDraft(fieldsOf(d));
      setSaveErr(null);
      setSavedAt(Date.now());
      setRev((r) => r + 1);
    } catch (e) {
      showError(e);
    }
  }, [path]);

  const publish = useCallback(async () => {
    if (!(await flushDirty())) return;
    const det = detailRef.current;
    if (!det) return;
    setPublishing(true);
    try {
      const d = await PostService.Publish(det.path);
      toast("info", t("editor.publishedDraft"));
      closeTab(det.path);
      openPost(d.path);
    } catch (e) {
      showError(e);
    } finally {
      setPublishing(false);
    }
  }, [flushDirty, toast, t, openPost, closeTab]);

  const saveCopy = useCallback(async () => {
    const req = currentReq();
    if (!req) return;
    try {
      const copyPath = await PostService.SaveConflictCopy(req);
      toast("info", t("editor.conflictCopySaved", { path: copyPath }));
    } catch (e) {
      showError(e);
    }
  }, [currentReq, toast, t]);

  const unpublish = useCallback(async () => {
    if (!(await flushDirty())) return;
    const det = detailRef.current;
    if (!det) return;
    setUnpublishing(true);
    try {
      const d = await PostService.Unpublish(det.path);
      toast("info", t("editor.unpublished"));
      closeTab(det.path);
      openPost(d.path);
    } catch (e) {
      showError(e);
    } finally {
      setUnpublishing(false);
    }
  }, [flushDirty, toast, t, openPost, closeTab]);

  const restoreVersion = useCallback(
    async (rev: string) => {
      const det = detailRef.current;
      if (!det) return;
      if (!(await flushDirty())) throw new Error(t("editor.saveFailed"));
      const d = await PostService.RestoreVersion(path, rev);
      const fresh = fieldsOf(d);
      detailRef.current = d;
      draftRef.current = fresh;
      setDetail(d);
      setDraft(fresh);
      setSaveErr(null);
      setSavedAt(Date.now());
      setRev((r) => r + 1);
      setHistoryOpen(false);
      toast("info", t("editor.history.restored"));
    },
    [path, flushDirty, toast, t]
  );

  const goDeploy = useCallback(async () => {
    if (!(await flushDirty())) return;
    closePost();
    go("deploy");
  }, [flushDirty, closePost, go]);

  const onBodyChange = useCallback(
    (value: string) => {
      update({ body: value });
    },
    [update]
  );

  const insertSnippet = useCallback(
    (snippet: string) => {
      const view = viewRef.current;
      if (view) {
        const sel = view.state.selection.main;
        view.dispatch({
          changes: { from: sel.from, to: sel.to, insert: snippet },
          selection: { anchor: sel.from + snippet.length },
        });
        view.focus();
      } else {
        update({ body: `${draftRef.current?.body ?? ""}\n${snippet}` });
      }
    },
    [update]
  );

  const queueImages = useCallback(async (files: File[]) => {
    try {
      const prepared: PreparedImage[] = [];
      for (const f of files) prepared.push(await prepareImageFile(f));
      setImageQueue((q) => [...q, ...prepared]);
    } catch (e) {
      showError(e);
    }
  }, []);

  const confirmInsertImage = useCallback(
    async (filename: string, alt: string) => {
      const current = imageQueue[0];
      if (!current || imageBusy) return;
      setImageBusy(true);
      try {
        const stored = await ImageService.SaveImageForPost(current.dataURL, filename, path);
        const label = alt || filename.replace(/\.[^.]+$/, "");
        insertSnippet(`![${label}](${stored.url})`);
        setImageQueue((q) => q.slice(1));
        toast("info", t("editor.imageInserted"));
      } catch (e) {
        showError(e);
      } finally {
        setImageBusy(false);
      }
    },
    [imageQueue, imageBusy, path, insertSnippet, toast, t]
  );

  const onPasteCapture = useCallback(
    (e: ClipboardEvent<HTMLDivElement>) => {
      const items = e.clipboardData?.items;
      if (!items) return;
      for (let i = 0; i < items.length; i++) {
        const it = items[i];
        if (it.kind === "file" && it.type.startsWith("image/")) {
          const f = it.getAsFile();
          if (f) {
            e.preventDefault();
            e.stopPropagation();
            void queueImages([f]);
          }
          return;
        }
      }
    },
    [queueImages]
  );

  const onDropCapture = useCallback(
    (e: DragEvent<HTMLDivElement>) => {
      const files = Array.from(e.dataTransfer?.files ?? []);
      const imgs = files.filter((f) => f.type.startsWith("image/"));
      if (imgs.length === 0) return;
      e.preventDefault();
      e.stopPropagation();
      void queueImages(imgs);
    },
    [queueImages]
  );

  const deferredBody = useDeferredValue(draft?.body ?? "");

  const stats = useMemo(() => {
    const words = countWords(draft?.body ?? "");
    return { words, minutes: readingMinutes(words) };
  }, [draft?.body]);

  const detailUrl = detail?.url
    ? (site?.siteUrl ?? "").replace(/\/$/, "") + detail.url
    : "";

  useEffect(() => {
    if (!detail) return;
    const title =
      (draft?.title ?? "").trim() ||
      detail.title ||
      path.split("/").pop()?.replace(/\.(md|markdown)$/i, "") ||
      path;
    setTabTitle(path, title);
  }, [draft?.title, detail, path, setTabTitle]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey) || e.altKey) return;
      const target = e.target as HTMLElement | null;
      if (!target?.closest?.(".cm-editor")) return;
      const view = viewRef.current;
      if (!view) return;
      const key = e.key.toLowerCase();
      if (key === "b") {
        e.preventDefault();
        applyMarkdownAction(view, "bold");
      } else if (key === "i") {
        e.preventDefault();
        applyMarkdownAction(view, "italic");
      } else if (key === "k") {
        e.preventDefault();
        applyMarkdownAction(view, "link");
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const copyDetailURL = useCallback(async () => {
    if (!detailUrl) return;
    try {
      await Clipboard.SetText(detailUrl);
      toast("info", t("common.copied", { text: detailUrl }));
    } catch (e) {
      showError(e);
    }
  }, [detailUrl, toast, t]);

  if (loadErr) {
    return (
      <div className="flex h-screen flex-col bg-paper">
        <div className="h-[var(--titlebar-inset)] shrink-0 bg-raised" />
        <div className="flex flex-1 flex-col items-center justify-center gap-4 p-8">
          <ErrorBox info={loadErr} className="w-full max-w-md" />
          <button type="button" className={btn} onClick={() => closeTab(path)}>
            {t("editor.back")}
          </button>
        </div>
      </div>
    );
  }

  if (!detail || !draft) {
    return (
      <div className="flex h-screen flex-col bg-paper">
        <div className="h-[var(--titlebar-inset)] shrink-0 bg-raised" />
        <div className="flex flex-1 items-center justify-center text-[13px] text-faint">
          {t("editor.loading")}
        </div>
      </div>
    );
  }

  const saveLocal = saveErr ? localizeError(saveErr, t, i18n.language || "zh") : null;

  let saveState: ReactNode;
  if (saving) {
    saveState = (
      <span className="inline-flex items-center gap-1.5 text-muted">
        <LoaderCircle size={13} className="animate-spin" />
        {t("editor.saving")}
      </span>
    );
  } else if (saveErr) {
    saveState = (
      <span className="inline-flex items-center gap-1.5 text-danger">
        <TriangleAlert size={13} />
        {t("editor.saveFailed")}
      </span>
    );
  } else if (dirty) {
    saveState = <span className="text-warn">{t("editor.unsaved")}</span>;
  } else {
    saveState = (
      <span className="inline-flex items-center gap-1.5 text-ok">
        <Check size={14} />
        {t("editor.saved")}
        {savedAt
          ? ` ${new Date(savedAt).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`
          : ""}
      </span>
    );
  }

  return (
    <div className="flex h-screen flex-col bg-paper text-ink">
      <div className="h-[var(--titlebar-inset)] shrink-0 bg-raised" />
      {tabs.length > 1 && (
        <div className="flex h-8 shrink-0 items-center gap-1 overflow-x-auto border-b border-line bg-paper px-2">
          {tabs.map((tab) => {
            const active = tab.path === path;
            return (
              <div
                key={tab.path}
                className={`group flex h-6 max-w-[190px] shrink-0 items-center rounded-md border text-[11.5px] transition-colors ${
                  active
                    ? "border-line bg-raised text-ink shadow-sm"
                    : "border-transparent text-muted hover:bg-hover hover:text-ink"
                }`}
              >
                <button
                  type="button"
                  className="min-w-0 flex-1 truncate px-2 py-1 text-left"
                  title={tab.path}
                  onClick={() => void switchToTab(tab.path)}
                >
                  {tab.title}
                </button>
                <button
                  type="button"
                  className="mr-0.5 rounded p-0.5 text-faint transition-colors hover:bg-hover hover:text-ink"
                  aria-label={t("common.close")}
                  onClick={() => void closeTabRequest(tab.path)}
                >
                  <X size={11} />
                </button>
              </div>
            );
          })}
        </div>
      )}
      <header className="flex h-[52px] shrink-0 items-center gap-3 border-b border-line bg-raised px-4">
        <button
          type="button"
          className={iconBtn}
          title={t("editor.back")}
          onClick={() => void back()}
        >
          <ArrowLeft size={18} />
        </button>
        <div className="min-w-0">
          <div className="truncate text-[13px] font-medium leading-tight">
            {draft.title || t("editor.untitled")}
          </div>
          <div className="truncate font-mono text-[11px] leading-tight text-faint">
            {detail.path}
          </div>
        </div>
        <div className="ml-1 shrink-0 text-[12px]">{saveState}</div>
        <div className="ml-1 hidden shrink-0 text-[12px] tabular-nums text-muted lg:block">
          {t("editor.stats", { words: stats.words, minutes: stats.minutes })}
        </div>
        <div className="ml-auto flex items-center gap-1">
          <button
            type="button"
            className={`${iconBtn} ml-1`}
            title={t("posts.copyUrl")}
            disabled={!detailUrl}
            onClick={() => void copyDetailURL()}
          >
            <Copy size={15} />
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("posts.openBrowser")}
            disabled={!detailUrl}
            onClick={() => {
              if (detailUrl) void Browser.OpenURL(detailUrl);
            }}
          >
            <ExternalLink size={15} />
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("posts.reveal")}
            onClick={() => void AppService.RevealPath(detail.path).catch(showError)}
          >
            <FolderOpen size={15} />
          </button>
          <button
            type="button"
            className={`${iconBtn} mr-1`}
            title={t("editor.history")}
            aria-label={t("editor.history")}
            onClick={() => setHistoryOpen(true)}
          >
            <History size={16} />
          </button>
          <div className="mr-1 flex items-center gap-0.5 rounded-lg border border-line p-0.5">
            {MODES.map((m) => {
              const Icon = m.icon;
              return (
                <button
                  key={m.id}
                  type="button"
                  title={t(m.key)}
                  onClick={() => setMode(m.id)}
                  className={`inline-flex h-7 w-8 items-center justify-center rounded-md transition-colors ${
                    mode === m.id ? "bg-accent-soft text-accent" : "text-muted hover:text-ink"
                  }`}
                >
                  <Icon size={15} />
                </button>
              );
            })}
          </div>
          {detail.draft && (
            <button
              type="button"
              className={btn}
              disabled={publishing}
              onClick={() => void publish()}
            >
              {publishing ? (
                <LoaderCircle size={14} className="animate-spin" />
              ) : (
                <CircleArrowUp size={15} />
              )}
              {t("editor.publishDraft")}
            </button>
          )}
          {!detail.draft && !detail.page && !!site?.paths?.drafts && (
            <button
              type="button"
              className={btn}
              disabled={unpublishing}
              onClick={() => void unpublish()}
            >
              {unpublishing ? (
                <LoaderCircle size={14} className="animate-spin" />
              ) : (
                <ArchiveRestore size={15} />
              )}
              {t("editor.unpublish")}
            </button>
          )}
          <button
            type="button"
            className={btnGhost}
            title={t("editor.goDeploy")}
            onClick={() => void goDeploy()}
          >
            <Rocket size={14} />
            {t("editor.deploy")}
          </button>
        </div>
      </header>

      <SummaryBar fields={draft} allPosts={allPosts} onChange={update} />

      {saveErr && (
        <div className="flex shrink-0 items-start gap-3 border-b border-danger/30 bg-danger-soft px-6 py-2.5 text-[13px]">
          <TriangleAlert size={16} className="mt-0.5 shrink-0 text-danger" />
          <div className="min-w-0 flex-1">
            <div className="font-medium text-danger">{saveLocal?.message}</div>
            {saveLocal?.hint && (
              <div className="mt-0.5 text-[12px] text-muted">{saveLocal.hint}</div>
            )}
            {saveErr.code === "post.conflict" && (
              <div className="mt-0.5 text-[12px] text-muted">
                {t("editor.conflictCopyHint")}
              </div>
            )}
          </div>
          <div className="flex shrink-0 items-center gap-2">
            {saveErr.code === "post.conflict" ? (
              <>
                <button type="button" className={btn} onClick={() => void saveCopy()}>
                  {t("editor.conflictSaveCopy")}
                </button>
                <button type="button" className={btn} onClick={() => void reload()}>
                  {t("editor.reload")}
                </button>
              </>
            ) : (
              <button
                type="button"
                className={btn}
                onClick={() => {
                  setSaveErr(null);
                  void save();
                }}
              >
                {t("editor.retrySave")}
              </button>
            )}
          </div>
        </div>
      )}

      <div className="flex min-h-0 flex-1">
        {mode !== "preview" && (
          <div
            className={`flex min-h-0 min-w-0 flex-col ${
              mode === "split" ? "w-1/2 border-r border-line" : "flex-1"
            }`}
            onPasteCapture={onPasteCapture}
            onDropCapture={onDropCapture}
          >
            <div className="flex shrink-0 items-center border-b border-line bg-raised/60 px-2 py-1">
              <EditorToolbar
                getView={() => viewRef.current}
                onImageLibrary={() => setImageLibOpen(true)}
              />
            </div>
            <CodeEditor
              key={rev}
              doc={draft.body}
              lang="markdown"
              placeholder={t("editor.bodyPlaceholder")}
              onChange={onBodyChange}
              onReady={(v) => {
                viewRef.current = v;
              }}
              className="flex-1"
            />
          </div>
        )}
        {mode !== "source" && (
          <div
            className={`min-h-0 min-w-0 overflow-auto ${
              mode === "split" ? "w-1/2" : "flex-1"
            }`}
          >
            <MarkdownPreview source={deferredBody} postPath={detail.path} />
          </div>
        )}
      </div>
      {historyOpen && (
        <HistoryDialog
          path={path}
          onClose={() => setHistoryOpen(false)}
          onRestore={restoreVersion}
        />
      )}
      {imageQueue.length > 0 && (
        <ImageInsertDialog
          image={imageQueue[0]}
          busy={imageBusy}
          onCancel={() => {
            if (!imageBusy) setImageQueue((q) => q.slice(1));
          }}
          onConfirm={(filename, alt) => void confirmInsertImage(filename, alt)}
        />
      )}
      {imageLibOpen && (
        <ImageLibraryDialog
          onClose={() => setImageLibOpen(false)}
          onPick={(image) => {
            setImageLibOpen(false);
            insertSnippet(`![${image.name.replace(/\.[^.]+$/, "")}](${image.url})`);
            toast("info", t("editor.imageInserted"));
          }}
        />
      )}
    </div>
  );
}
