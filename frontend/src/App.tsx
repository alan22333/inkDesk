import { Suspense, lazy, useEffect, useState } from "react";
import { LoaderCircle } from "lucide-react";
import { Events } from "@wailsio/runtime";
import * as AppService from "../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as PostService from "../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import { bootstrap, openSitePath } from "./actions";
import { flushAll } from "./lib/closeGuard";
import { applyPlatform } from "./lib/platform";
import i18n from "./i18n";
import { Sidebar } from "./components/Sidebar";
import { CommandPalette } from "./components/CommandPalette";
import { ShortcutsDialog } from "./components/ShortcutsDialog";
import { Toasts } from "./components/Toasts";
import PostsPage from "./pages/PostsPage";
import { useApp } from "./store";

// Heavy pages (CodeMirror, markdown preview, deploy panels…) are split into
// their own chunks and loaded on first use, keeping initial startup small.
const ConfigPage = lazy(() => import("./pages/ConfigPage"));
const AnalyticsPage = lazy(() => import("./pages/AnalyticsPage"));
const DeployPage = lazy(() => import("./pages/DeployPage"));
const EditorPage = lazy(() => import("./pages/EditorPage"));
const PreviewPage = lazy(() => import("./pages/PreviewPage"));
const SettingsPage = lazy(() => import("./pages/SettingsPage"));
const Welcome = lazy(() => import("./pages/Welcome"));

applyPlatform();

export default function App() {
  const booted = useApp((s) => s.booted);
  const site = useApp((s) => s.site);
  const editing = useApp((s) => s.editing);
  const view = useApp((s) => s.view);
  const helpOpen = useApp((s) => s.helpOpen);
  const setHelpOpen = useApp((s) => s.setHelpOpen);
  const [paletteOpen, setPaletteOpen] = useState(false);

  useEffect(() => {
    void bootstrap();
  }, []);

  // Publish scheduled posts whose time has arrived while the app is open; opening
  // a site runs the same check once, so posts due while InkDesk was closed go out too.
  useEffect(() => {
    if (!site) return;
    let alive = true;
    let inFlight = false;
    const run = async () => {
      if (inFlight) return;
      inFlight = true;
      try {
        const res = await PostService.ProcessScheduled();
        if (!alive || !res) return;
        const published = res.published ?? [];
        const failed = res.failed ?? [];
        if (published.length > 0) {
          const titles = published.map((p) => p.title || p.path).join("、");
          useApp.getState().toast(
            "info",
            i18n.t("schedule.publishedToast", { n: published.length, titles }),
            i18n.t("schedule.publishedHint"),
            {
              label: i18n.t("schedule.goDeploy"),
              run: async () => {
                if (await flushAll()) useApp.getState().go("deploy");
              },
            }
          );
        }
        for (const f of failed) {
          useApp.getState().toast(
            "error",
            i18n.t("schedule.failedToast", { title: f.title || f.path }),
            f.message || i18n.t("schedule.fail.publish")
          );
        }
      } catch {
        // Site closed or transient failure: the next tick tries again.
      } finally {
        inFlight = false;
      }
    };
    void run();
    const id = window.setInterval(() => void run(), 30000);
    return () => {
      alive = false;
      window.clearInterval(id);
    };
  }, [site?.root]);

  // Cmd/Ctrl+K toggles the command palette from anywhere.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPaletteOpen((open) => {
          if (open) return false;
          if (document.querySelector('[role="dialog"]')) return false;
          return true;
        });
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  // "?" opens the keyboard shortcut reference when not typing.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "?" || e.metaKey || e.ctrlKey || e.altKey) return;
      const target = e.target as HTMLElement | null;
      if (target && (/^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName) || target.isContentEditable)) return;
      e.preventDefault();
      setHelpOpen(true);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [setHelpOpen]);

  // Dropping a folder on the welcome screen opens it as a site.
  useEffect(() => {
    if (site) return;
    const off = Events.On("files:dropped", (ev) => {
      const files = (ev.data as string[] | null) ?? [];
      if (files.length > 0) void openSitePath(files[0]);
    });
    return () => {
      off();
    };
  }, [site]);

  // The backend holds window close / quit until pending edits are saved.
  useEffect(() => {
    let busy = false;
    const off = Events.On("app:flush", async () => {
      if (busy) return;
      busy = true;
      try {
        const ok = await flushAll();
        if (ok) await AppService.FinishClose();
        else await AppService.AbortClose();
      } catch {
        await AppService.AbortClose().catch(() => {});
      } finally {
        busy = false;
      }
    });
    return () => {
      off();
    };
  }, []);

  let screen;
  if (!booted) {
    screen = <div className="h-screen bg-paper" />;
  } else if (!site) {
    screen = <Welcome />;
  } else if (editing) {
    screen = <EditorPage key={editing} path={editing} />;
  } else {
    let page;
    switch (view) {
      case "siteConfig":
        page = <ConfigPage key="site" schemaId="site" />;
        break;
      case "themeConfig":
        page = <ConfigPage key="theme" schemaId="theme" />;
        break;
      case "preview":
        page = <PreviewPage />;
        break;
      case "deploy":
        page = <DeployPage />;
        break;
      case "analytics":
        page = <AnalyticsPage />;
        break;
      case "settings":
        page = <SettingsPage />;
        break;
      default:
        page = <PostsPage key={site.root} />;
    }
    screen = (
      <div className="flex h-screen bg-paper text-ink">
        <Sidebar />
        <main className="flex min-h-0 min-w-0 flex-1 flex-col pt-[var(--titlebar-inset)]">{page}</main>
      </div>
    );
  }

  const fallback = (
    <div className="flex h-screen items-center justify-center bg-paper text-faint">
      <LoaderCircle size={18} className="animate-spin" />
    </div>
  );

  return (
    <>
      <Suspense fallback={fallback}>{screen}</Suspense>
      {paletteOpen && <CommandPalette onClose={() => setPaletteOpen(false)} />}
      {helpOpen && <ShortcutsDialog onClose={() => setHelpOpen(false)} />}
      <Toasts />
    </>
  );
}
