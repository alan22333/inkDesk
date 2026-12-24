import { useEffect } from "react";
import { Events } from "@wailsio/runtime";
import * as AppService from "../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import { bootstrap } from "./actions";
import { flushAll } from "./lib/closeGuard";
import { applyPlatform } from "./lib/platform";
import { Sidebar } from "./components/Sidebar";
import { Toasts } from "./components/Toasts";
import ConfigPage from "./pages/ConfigPage";
import DeployPage from "./pages/DeployPage";
import EditorPage from "./pages/EditorPage";
import PostsPage from "./pages/PostsPage";
import PreviewPage from "./pages/PreviewPage";
import SettingsPage from "./pages/SettingsPage";
import Welcome from "./pages/Welcome";
import { useApp } from "./store";

applyPlatform();

export default function App() {
  const booted = useApp((s) => s.booted);
  const site = useApp((s) => s.site);
  const editing = useApp((s) => s.editing);
  const view = useApp((s) => s.view);

  useEffect(() => {
    void bootstrap();
  }, []);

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

  return (
    <>
      {screen}
      <Toasts />
    </>
  );
}
