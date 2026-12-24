import { useEffect } from "react";
import { bootstrap } from "./actions";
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

export default function App() {
  const booted = useApp((s) => s.booted);
  const site = useApp((s) => s.site);
  const editing = useApp((s) => s.editing);
  const view = useApp((s) => s.view);

  useEffect(() => {
    void bootstrap();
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
        <main className="flex min-h-0 min-w-0 flex-1 flex-col pt-10">{page}</main>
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
