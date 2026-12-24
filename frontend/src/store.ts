import { create } from "zustand";
import type { SiteInfo } from "../bindings/github.com/alan22333/inkdesk/internal/service/models";
import type { Settings } from "../bindings/github.com/alan22333/inkdesk/internal/settings/models";

export type View = "posts" | "siteConfig" | "themeConfig" | "preview" | "deploy" | "settings";

export interface ToastAction {
  label: string;
  run: () => void | Promise<void>;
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
  toasts: Toast[];

  setBooted(v: boolean): void;
  setSite(site: SiteInfo | null): void;
  setSettings(s: Settings): void;
  go(view: View): void;
  openPost(path: string): void;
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
  toasts: [],

  setBooted: (v) => set({ booted: v }),
  setSite: (site) => set(site ? { site } : { site: null, editing: null, view: "posts" }),
  setSettings: (s) => set({ settings: s }),
  go: (view) => set({ view, editing: null }),
  openPost: (path) => set({ editing: path }),
  closePost: () => set({ editing: null }),

  toast: (kind, text, hint, action) => {
    const id = nextToastId++;
    const item: Toast = { id, kind, text, hint, action };
    set((s) => ({ toasts: [...s.toasts.slice(-3), item] }));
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
