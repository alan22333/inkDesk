import { useTranslation } from "react-i18next";
import {
  ChartColumn,
  FileText,
  FolderOpen,
  GitBranch,
  Keyboard,
  MonitorPlay,
  Palette,
  Settings,
  SlidersHorizontal,
  type LucideIcon,
} from "lucide-react";
import { pickAndOpenSite } from "../actions";
import { BrandMark } from "./BrandMark";
import { useApp, type View } from "../store";

const NAV: { view: View; icon: LucideIcon; key: string }[] = [
  { view: "posts", icon: FileText, key: "nav.posts" },
  { view: "siteConfig", icon: SlidersHorizontal, key: "nav.siteConfig" },
  { view: "themeConfig", icon: Palette, key: "nav.themeConfig" },
  { view: "preview", icon: MonitorPlay, key: "nav.preview" },
  { view: "deploy", icon: GitBranch, key: "nav.deploy" },
  { view: "analytics", icon: ChartColumn, key: "nav.analytics" },
  { view: "settings", icon: Settings, key: "nav.settings" },
];

export function Sidebar() {
  const { t } = useTranslation();
  const view = useApp((s) => s.view);
  const go = useApp((s) => s.go);
  const site = useApp((s) => s.site);
  const setHelpOpen = useApp((s) => s.setHelpOpen);

  return (
    <aside className="flex w-[72px] shrink-0 flex-col items-center border-r border-line bg-raised pb-3 pt-[var(--sidebar-top)]">
      <button
        type="button"
        title={site?.name ?? "InkDesk"}
        aria-label={site?.name ?? "InkDesk"}
        onClick={() => go("posts")}
        className="rounded-[12px] transition-transform hover:scale-105 active:scale-95"
      >
        <BrandMark size={38} className="drop-shadow-sm" />
      </button>
      <nav className="mt-5 flex flex-1 flex-col items-center gap-1">
        {NAV.map((item) => {
          const Icon = item.icon;
          const active = view === item.view;
          return (
            <button
              key={item.view}
              type="button"
              title={t(item.key)}
              aria-current={active ? "page" : undefined}
              onClick={() => go(item.view)}
              className={`flex w-[60px] flex-col items-center gap-1.5 rounded-xl py-2 text-[11px] leading-none transition-colors ${
                active
                  ? "bg-accent-soft font-medium text-accent"
                  : "text-muted hover:bg-hover hover:text-ink"
              }`}
            >
              <Icon size={20} strokeWidth={1.8} />
              <span>{t(item.key)}</span>
            </button>
          );
        })}
      </nav>
      <div className="mt-2 flex w-full flex-col items-center gap-1 border-t border-line/70 pt-2">
        <button
          type="button"
          title={t("shortcuts.open")}
          aria-label={t("shortcuts.open")}
          onClick={() => setHelpOpen(true)}
          className="flex h-9 w-9 items-center justify-center rounded-lg text-muted transition-colors hover:bg-hover hover:text-ink"
        >
          <Keyboard size={18} strokeWidth={1.8} />
        </button>
        <button
          type="button"
          title={t("nav.switchSite")}
          aria-label={t("nav.switchSite")}
          onClick={() => void pickAndOpenSite()}
          className="flex h-9 w-9 items-center justify-center rounded-lg text-muted transition-colors hover:bg-hover hover:text-ink"
        >
          <FolderOpen size={18} strokeWidth={1.8} />
        </button>
      </div>
    </aside>
  );
}
