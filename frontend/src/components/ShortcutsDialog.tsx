import { useTranslation } from "react-i18next";
import { btn } from "../lib/ui";
import { Modal } from "./Modal";

const GROUPS: { title: string; items: { keys: string[]; label: string }[] }[] = [
  {
    title: "shortcuts.groupPosts",
    items: [
      { keys: ["⌘/Ctrl", "N"], label: "shortcuts.newPost" },
      { keys: ["⌘/Ctrl", "F"], label: "shortcuts.search" },
      { keys: ["↑", "↓"], label: "shortcuts.navigate" },
      { keys: ["Enter"], label: "shortcuts.openPost" },
    ],
  },
  {
    title: "shortcuts.groupEditor",
    items: [
      { keys: ["⌘/Ctrl", "S"], label: "shortcuts.save" },
      { keys: ["⌘/Ctrl", "B"], label: "shortcuts.bold" },
      { keys: ["⌘/Ctrl", "I"], label: "shortcuts.italic" },
      { keys: ["⌘/Ctrl", "Shift", "K"], label: "shortcuts.link" },
      { keys: ["[["], label: "shortcuts.internalLink" },
      { keys: ["/"], label: "shortcuts.slash" },
    ],
  },
  {
    title: "shortcuts.groupGeneral",
    items: [
      { keys: ["⌘/Ctrl", "K"], label: "shortcuts.palette" },
      { keys: ["Esc"], label: "shortcuts.close" },
      { keys: ["?"], label: "shortcuts.help" },
    ],
  },
];

export function ShortcutsDialog({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  return (
    <Modal title={t("shortcuts.title")} onClose={onClose} width={560}>
      <div className="grid grid-cols-2 gap-x-6 gap-y-4">
        {GROUPS.map((g) => (
          <section key={g.title}>
            <h3 className="mb-2 text-[11.5px] font-semibold uppercase tracking-wider text-faint">
              {t(g.title)}
            </h3>
            <div className="space-y-1.5">
              {g.items.map((it) => (
                <div key={it.label} className="flex items-center justify-between gap-3 text-[12.5px]">
                  <span className="text-muted">{t(it.label)}</span>
                  <span className="flex shrink-0 items-center gap-1">
                    {it.keys.map((k) => (
                      <kbd
                        key={k}
                        className="rounded border border-line bg-paper px-1.5 py-0.5 font-mono text-[10.5px] text-ink"
                      >
                        {k}
                      </kbd>
                    ))}
                  </span>
                </div>
              ))}
            </div>
          </section>
        ))}
      </div>
      <div className="mt-5 flex justify-end">
        <button type="button" className={btn} onClick={onClose}>
          {t("common.close")}
        </button>
      </div>
    </Modal>
  );
}
