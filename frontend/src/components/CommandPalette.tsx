import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  Blocks,
  ChartColumn,
  Clipboard as ClipboardIcon,
  CloudDownload,
  Command,
  Download,
  FilePlus2,
  FileText,
  FolderOpen,
  Import,
  Keyboard,
  Languages,
  LayoutGrid,
  Monitor,
  Moon,
  Palette,
  Rocket,
  Search,
  Settings,
  ShieldCheck,
  SlidersHorizontal,
  Sun,
  Tags,
  type LucideIcon,
} from "lucide-react";
import { Clipboard } from "@wailsio/runtime";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type { PostSummary } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError, updateSettings } from "../actions";
import { flushAll } from "../lib/closeGuard";
import { applyAppearance } from "../lib/appearance";
import { openSitePath } from "../actions";
import { useApp } from "../store";

interface Item {
  id: string;
  group: string;
  label: string;
  hint?: string;
  keywords?: string;
  icon: LucideIcon;
  run: () => void | Promise<void>;
}

export function CommandPalette({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const site = useApp((s) => s.site);
  const settings = useApp((s) => s.settings);
  const toast = useApp((s) => s.toast);
  const go = useApp((s) => s.go);
  const openPost = useApp((s) => s.openPost);
  const requestAction = useApp((s) => s.requestAction);
  const setHelpOpen = useApp((s) => s.setHelpOpen);
  const [query, setQuery] = useState("");
  const [posts, setPosts] = useState<PostSummary[]>([]);
  const [active, setActive] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    inputRef.current?.focus();
    if (!site) return;
    let alive = true;
    PostService.List()
      .then((list) => {
        if (alive) setPosts(list ?? []);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [site]);

  const safeNav = async (fn: () => void) => {
    if (!(await flushAll())) return;
    fn();
  };
  const items = useMemo<Item[]>(() => {
    const nav: Item[] = [
      { id: "nav-posts", group: "palette.pages", label: t("nav.posts"), icon: FileText, run: () => void safeNav(() => go("posts")) },
      { id: "nav-site", group: "palette.pages", label: t("nav.siteConfig"), icon: SlidersHorizontal, run: () => void safeNav(() => go("siteConfig")) },
      { id: "nav-theme", group: "palette.pages", label: t("nav.themeConfig"), icon: Palette, run: () => void safeNav(() => go("themeConfig")) },
      { id: "nav-preview", group: "palette.pages", label: t("nav.preview"), icon: LayoutGrid, run: () => void safeNav(() => go("preview")) },
      { id: "nav-deploy", group: "palette.pages", label: t("nav.deploy"), icon: Rocket, run: () => void safeNav(() => go("deploy")) },
      { id: "nav-analytics", group: "palette.pages", label: t("nav.analytics"), icon: ChartColumn, run: () => void safeNav(() => go("analytics")) },
      { id: "nav-settings", group: "palette.pages", label: t("nav.settings"), icon: Settings, run: () => void safeNav(() => go("settings")) },
    ];
    const actions: Item[] = [
      {
        id: "act-new",
        group: "palette.actions",
        label: t("palette.newPost"),
        keywords: "new post draft 新建",
        icon: FilePlus2,
        run: () => void safeNav(() => { go("posts"); requestAction("new"); }),
      },
      {
        id: "act-import",
        group: "palette.actions",
        label: t("palette.import"),
        keywords: "import clip obsidian clipboard 导入 剪藏",
        icon: Import,
        run: () => void safeNav(() => { go("posts"); requestAction("import"); }),
      },
      {
        id: "act-taxonomy",
        group: "palette.actions",
        label: t("palette.taxonomy"),
        keywords: "tags categories 标签 分类",
        icon: Tags,
        run: () => void safeNav(() => { go("posts"); requestAction("taxonomy"); }),
      },
      {
        id: "act-health",
        group: "palette.actions",
        label: t("palette.health"),
        keywords: "health check preflight broken links images 体检 检查 断链 图片",
        icon: ShieldCheck,
        run: () => void safeNav(() => { go("posts"); requestAction("health"); }),
      },
      {
        id: "act-snippets",
        group: "palette.actions",
        label: t("palette.snippets"),
        keywords: "snippets templates 片段 模板",
        icon: Blocks,
        run: () => void safeNav(() => { go("posts"); requestAction("snippets"); }),
      },
    ];
    if (site) {
      actions.push(
        {
          id: "act-backup",
          group: "palette.actions",
          label: t("palette.backup"),
          keywords: "backup 备份",
          icon: CloudDownload,
          run: () => void AppService.OpenBackupDir().catch(showError),
        },
        {
          id: "act-update",
          group: "palette.actions",
          label: t("palette.update"),
          keywords: "update release 更新",
          icon: Download,
          run: async () => {
            try {
              const rel = await AppService.LatestRelease();
              toast(
                "info",
                rel.newer
                  ? t("update.available", { version: rel.version })
                  : t("settings.updateLatest")
              );
            } catch (e) {
              showError(e);
            }
          },
        }
      );
      if (site.siteUrl) {
        actions.push({
          id: "act-copy-site",
          group: "palette.actions",
          label: t("palette.copySiteUrl"),
          keywords: site.siteUrl,
          icon: ClipboardIcon,
          run: async () => {
            await Clipboard.SetText(site.siteUrl);
            toast("info", t("common.copied", { text: site.siteUrl }));
          },
        });
      }
    }
    if (settings) {
      const setAppearance = async (mode: string) => {
        applyAppearance(mode);
        try {
          await updateSettings(settings.image, settings.language || "zh", mode);
          toast("info", t(`settings.appearance.${mode}`));
        } catch (e) {
          showError(e);
        }
      };
      actions.push(
        { id: "app-light", group: "palette.appearance", label: t("settings.appearance.light"), icon: Sun, run: () => setAppearance("light") },
        { id: "app-dark", group: "palette.appearance", label: t("settings.appearance.dark"), icon: Moon, run: () => setAppearance("dark") },
        { id: "app-system", group: "palette.appearance", label: t("settings.appearance.system"), icon: Monitor, run: () => setAppearance("system") }
      );
      const nextLang = (settings.language || "zh") === "zh" ? "en" : "zh";
      actions.push({
        id: "act-lang",
        group: "palette.actions",
        label: t("palette.language", { lang: nextLang === "zh" ? "简体中文" : "English" }),
        icon: Languages,
        run: async () => {
          try {
            await updateSettings(settings.image, nextLang, settings.appearance || "system");
          } catch (e) {
            showError(e);
          }
        },
      });
    }
    actions.push({
      id: "act-help",
      group: "palette.actions",
      label: t("shortcuts.open"),
      icon: Keyboard,
      run: () => setHelpOpen(true),
    });
    if (!site) {
      actions.unshift({
        id: "act-open",
        group: "palette.actions",
        label: t("welcome.pick"),
        icon: FolderOpen,
        run: () => void AppService.PickFolder().then((dir) => (dir ? openSitePath(dir) : undefined)).catch(showError),
      });
    }
    const postItems: Item[] = posts.map((p) => ({
      id: `post:${p.path}`,
      group: "palette.posts",
      label: p.title || p.path,
      hint: p.path,
      keywords: [...(p.tags ?? []), ...(p.categories ?? []), p.title, p.path].join(" "),
      icon: FileText,
      run: () => void safeNav(() => openPost(p.path)),
    }));
    return [...actions, ...nav, ...postItems];
  }, [t, site, settings, go, openPost, requestAction, setHelpOpen, posts, toast]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    const terms = q.split(/\s+/).filter(Boolean);
    let list = items;
    if (terms.length > 0) {
      list = items.filter((it) => {
        const hay = `${it.label} ${it.hint ?? ""} ${it.keywords ?? ""}`.toLowerCase();
        return terms.every((term) => hay.includes(term));
      });
      const postsPart = list.filter((it) => it.id.startsWith("post:"));
      const rest = list.filter((it) => !it.id.startsWith("post:"));
      list = [...rest, ...postsPart.slice(0, 12)];
    } else {
      const postItems = items.filter((it) => it.id.startsWith("post:")).slice(0, 5);
      list = [...items.filter((it) => !it.id.startsWith("post:")), ...postItems];
    }
    return list;
  }, [items, query]);

  useEffect(() => {
    setActive(0);
  }, [query]);

  useEffect(() => {
    listRef.current
      ?.querySelector<HTMLElement>(`[data-index="${active}"]`)
      ?.scrollIntoView({ block: "nearest" });
  }, [active]);

  const run = (item: Item | undefined) => {
    if (!item) return;
    onClose();
    void item.run();
  };

  return (
    <div
      className="fixed inset-0 z-[70] flex items-start justify-center bg-black/35 p-6 pt-[12vh] backdrop-blur-[2px]"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        className="fade-in w-full max-w-[620px] overflow-hidden rounded-2xl border border-line bg-raised shadow-2xl"
        role="dialog"
        aria-modal="true"
        aria-label={t("palette.title")}
      >
        <div className="flex items-center gap-2.5 border-b border-line px-4 py-3">
          <Search size={16} className="shrink-0 text-faint" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                e.preventDefault();
                onClose();
              } else if (e.key === "ArrowDown") {
                e.preventDefault();
                setActive((a) => Math.min(a + 1, filtered.length - 1));
              } else if (e.key === "ArrowUp") {
                e.preventDefault();
                setActive((a) => Math.max(a - 1, 0));
              } else if (e.key === "Enter") {
                e.preventDefault();
                run(filtered[active]);
              }
            }}
            placeholder={t("palette.placeholder")}
            autoCorrect="off"
            autoCapitalize="off"
            spellCheck={false}
            className="min-w-0 flex-1 bg-transparent text-[14px] text-ink outline-none placeholder:text-faint"
          />
          <kbd className="rounded border border-line bg-paper px-1.5 py-0.5 font-mono text-[10.5px] text-faint">
            Esc
          </kbd>
        </div>
        <div ref={listRef} className="max-h-[52vh] overflow-auto p-1.5">
          {filtered.length === 0 ? (
            <div className="px-4 py-10 text-center text-[13px] text-faint">{t("palette.empty")}</div>
          ) : (
            filtered.map((it, i) => {
              const Icon = it.icon;
              const prev = filtered[i - 1];
              const showGroup = !prev || prev.group !== it.group;
              return (
                <div key={it.id}>
                  {showGroup && (
                    <div className="px-2.5 pb-1 pt-2 text-[10.5px] font-semibold uppercase tracking-wider text-faint">
                      {t(it.group)}
                    </div>
                  )}
                  <button
                    type="button"
                    data-index={i}
                    onMouseEnter={() => setActive(i)}
                    onClick={() => run(it)}
                    className={`flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-[13px] transition-colors ${
                      i === active ? "bg-accent-soft text-accent" : "text-ink hover:bg-hover"
                    }`}
                  >
                    <Icon size={15} strokeWidth={1.9} className={i === active ? "text-accent" : "text-muted"} />
                    <span className="min-w-0 flex-1 truncate">{it.label}</span>
                    {it.hint && (
                      <span className="max-w-[240px] truncate font-mono text-[10.5px] text-faint">{it.hint}</span>
                    )}
                  </button>
                </div>
              );
            })
          )}
        </div>
        <div className="flex items-center gap-3 border-t border-line px-4 py-2 text-[11px] text-faint">
          <span className="inline-flex items-center gap-1">
            <Command size={12} />
            {t("palette.footer")}
          </span>
        </div>
      </div>
    </div>
  );
}
