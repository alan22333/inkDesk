import { create } from "zustand";
import type { SiteInfo } from "../bindings/github.com/alan22333/inkdesk/internal/service/models";
import type { Settings } from "../bindings/github.com/alan22333/inkdesk/internal/settings/models";

export type View = "posts" | "siteConfig" | "themeConfig" | "preview" | "deploy" | "analytics" | "settings";

export interface ToastAction {
  label: string;
  run: () => void | Promise<void>;
}

export type ActionRequest = "new" | "import" | "taxonomy" | "health" | "snippets" | null;

export interface EditorTab {
  path: string;
  title: string;
}

export interface Toast {
  id: number;
  kind: "info" | "error";
  text: string;
  hint?: string;
  action?: ToastAction;
}

interface AppState {
  booted: boolean;
  site: SiteInfo | null;
  settings: Settings | null;
  view: View;
  /** Relative path of the post open in the writing view; null = show the main shell. */
  editing: string | null;
  /** Posts opened in the writing view's tab strip. */
  tabs: EditorTab[];
  helpOpen: boolean;
  actionRequest: ActionRequest;
  toasts: Toast[];

  setBooted(v: boolean): void;
  setSite(site: SiteInfo | null): void;
  setSettings(s: Settings): void;
  go(view: View): void;
  openPost(path: string): void;
  switchTab(path: string): void;
  closeTab(path: string): void;
  setTabTitle(path: string, title: string): void;
  setHelpOpen(open: boolean): void;
  requestAction(action: ActionRequest): void;
  consumeAction(): void;
  closePost(): void;
  toast(kind: Toast["kind"], text: string, hint?: string, action?: ToastAction): void;
  dismiss(id: number): void;
}

let nextToastId = 1;
let dismissTimers = new Map<number, number>();

export const useApp = create<AppState>((set, get) => ({
  booted: false,
  site: null,
  settings: null,
  view: "posts",
  editing: null,
  tabs: [],
  helpOpen: false,
  actionRequest: null,
  toasts: [],

  setBooted: (v) => set({ booted: v }),
  setSite: (site) => set(site ? { site } : { site: null, editing: null, tabs: [], view: "posts" }),
  setSettings: (s) => set({ settings: s }),
  go: (view) => set({ view, editing: null, tabs: [] }),
  openPost: (path) => {
    const tabs = get().tabs;
    const name = path.split("/").pop() ?? path;
    const title = name.replace(/\.(md|markdown)$/i, "");
    set({
      editing: path,
      tabs: tabs.some((t) => t.path === path) ? tabs : [...tabs, { path, title }],
    });
  },
  switchTab: (path) => set({ editing: path }),
  closeTab: (path) =>
    set((s) => {
      const tabs = s.tabs.filter((t) => t.path !== path);
      if (s.editing !== path) return { tabs };
      return { tabs, editing: tabs.length > 0 ? tabs[tabs.length - 1].path : null };
    }),
  setTabTitle: (path, title) =>
    set((s) => ({
      tabs: s.tabs.map((t) => (t.path === path ? { ...t, title } : t)),
    })),
  setHelpOpen: (open) => set({ helpOpen: open }),
  requestAction: (actionRequest) => set({ actionRequest }),
  consumeAction: () => set({ actionRequest: null }),
  closePost: () => set({ editing: null }),

  toast: (kind, text, hint, action) => {
    const id = nextToastId++;
    const item: Toast = { id, kind, text, hint, action };
    const prev = get().toasts;
    const next = [...prev.slice(-3), item];
    const kept = new Set(next.map((t) => t.id));
    for (const old of prev) {
      if (kept.has(old.id)) continue;
      const timer = dismissTimers.get(old.id);
      if (timer !== undefined) {
        window.clearTimeout(timer);
        dismissTimers.delete(old.id);
      }
    }
    set({ toasts: next });
    const ms = action ? 12000 : kind === "error" ? 9000 : 4000;
    const timer = window.setTimeout(() => get().dismiss(id), ms);
    dismissTimers.set(id, timer);
  },

  dismiss: (id) => {
    const timer = dismissTimers.get(id);
    if (timer !== undefined) {
      window.clearTimeout(timer);
      dismissTimers.delete(id);
    }
    set((s) => ({ toasts: s.toasts.filter((t) => t.id !== id) }));
  },
}));
