import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Clock3, FolderOpen, LoaderCircle, SlidersHorizontal, Sparkles, X } from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import type { RecentSite } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { openSampleSite, openSiteAs, openSitePath, pickAndOpenSite, showError } from "../actions";
import { BrandMark } from "../components/BrandMark";
import { Modal } from "../components/Modal";
import { Select } from "../components/Select";
import { translateOr } from "../lib/errors";
import { btn, btnPrimary } from "../lib/ui";

export default function Welcome() {
  const { t, i18n } = useTranslation();
  const [recent, setRecent] = useState<RecentSite[]>([]);
  const [version, setVersion] = useState("");
  const [engines, setEngines] = useState<string[]>([]);
  const [manual, setManual] = useState(false);
  const [engine, setEngine] = useState("hexo");
  const [sampleBusy, setSampleBusy] = useState(false);

  useEffect(() => {
    let alive = true;
    AppService.RecentSites()
      .then((list) => {
        if (alive) setRecent(list ?? []);
      })
      .catch(() => {});
    AppService.Version()
      .then((v) => {
        if (alive) setVersion(v);
      })
      .catch(() => {});
    AppService.SupportedEngines()
      .then((list) => {
        if (alive) setEngines(list ?? []);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  const removeRecent = async (path: string) => {
    try {
      await AppService.RemoveRecent(path);
      setRecent((r) => r.filter((x) => x.path !== path));
    } catch (e) {
      showError(e);
    }
  };

  const trySample = async () => {
    if (sampleBusy) return;
    setSampleBusy(true);
    try {
      await openSampleSite(i18n.language || "zh");
    } finally {
      setSampleBusy(false);
    }
  };

  return (
    <div className="flex h-screen flex-col bg-paper text-ink" data-file-drop-target="true">
      <div className="h-[var(--titlebar-inset)] shrink-0" />
      <div className="flex flex-1 items-center justify-center overflow-auto p-8">
        <div className="w-full max-w-[440px] pb-10">
          <div className="mb-10 text-center">
            <BrandMark size={64} className="mx-auto mb-4 drop-shadow-md" />
            <h1 className="text-[24px] font-semibold tracking-wide">
              InkDesk <span className="text-[18px] font-normal text-muted">墨案</span>
            </h1>
            <p className="mt-2 text-[14px] text-muted">{t("welcome.tagline")}</p>
            <p className="mt-1.5 text-[12px] leading-relaxed text-faint">
              {t("welcome.description")}
            </p>
          </div>

          <button
            type="button"
            className={`${btnPrimary} w-full py-2.5 text-[14px]`}
            onClick={() => void pickAndOpenSite()}
          >
            <FolderOpen size={16} />
            {t("welcome.pick")}
          </button>
          <p className="mt-2 text-center text-[11.5px] text-faint">{t("welcome.dropHint")}</p>
          <button
            type="button"
            className={`${btn} mt-2 w-full py-2 text-[13px]`}
            disabled={sampleBusy}
            onClick={() => void trySample()}
          >
            {sampleBusy ? (
              <LoaderCircle size={15} className="animate-spin" />
            ) : (
              <Sparkles size={15} />
            )}
            {sampleBusy ? t("welcome.sampleBusy") : t("welcome.sample")}
          </button>
          <p className="mt-2 text-center text-[11.5px] text-faint">{t("welcome.sampleHint")}</p>
          <button
            type="button"
            className="mx-auto mt-3 flex items-center gap-1.5 text-[12px] text-muted transition-colors hover:text-accent"
            onClick={() => setManual(true)}
          >
            <SlidersHorizontal size={13} />
            {t("welcome.manual")}
          </button>

          {recent.length > 0 && (
            <div className="mt-8">
              <h2 className="mb-2 text-[12px] font-medium text-muted">
                {t("welcome.recent")}
              </h2>
              <div className="overflow-hidden rounded-xl border border-line bg-raised">
                {recent.map((s) => (
                  <div
                    key={s.path}
                    role={s.exists ? "button" : undefined}
                    tabIndex={s.exists ? 0 : undefined}
                    aria-disabled={s.exists ? undefined : true}
                    className={`group flex items-center gap-3 border-b border-line px-4 py-2.5 last:border-b-0 ${
                      s.exists
                        ? "cursor-pointer hover:bg-hover focus-visible:bg-hover focus-visible:outline-none"
                        : "opacity-60"
                    }`}
                    onClick={() => {
                      if (s.exists) void openSitePath(s.path);
                    }}
                    onKeyDown={(e) => {
                      if (!s.exists) return;
                      if (e.key === "Enter" || e.key === " ") {
                        e.preventDefault();
                        void openSitePath(s.path);
                      }
                    }}
                  >
                    <Clock3 size={15} className="shrink-0 text-faint" />
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-[13px] font-medium">{s.name}</div>
                      <div className="truncate text-[11px] text-faint">{s.path}</div>
                    </div>
                    {!s.exists && (
                      <span className="text-[11px] text-warn">{t("welcome.missing")}</span>
                    )}
                    <button
                      type="button"
                      className="rounded p-1 text-faint opacity-0 transition hover:bg-hover hover:text-ink group-hover:opacity-100"
                      onClick={(e) => {
                        e.stopPropagation();
                        void removeRecent(s.path);
                      }}
                      aria-label={t("welcome.removeRecent")}
                    >
                      <X size={14} />
                    </button>
                  </div>
                ))}
              </div>
            </div>
          )}

          <p className="mt-8 text-center text-[11px] text-faint">
            {t("welcome.footer", { version: version || "0.2.0" })}
          </p>
        </div>
      </div>
      {manual && (
        <Modal title={t("welcome.manualTitle")} onClose={() => setManual(false)}>
          <p className="text-[12.5px] leading-relaxed text-muted">{t("welcome.manualDesc")}</p>
          <label className="mt-3 block">
            <span className="mb-1 block text-[12px] text-muted">{t("welcome.engine")}</span>
            <Select
              value={engine}
              onChange={setEngine}
              ariaLabel={t("welcome.engine")}
              className="w-full"
              options={engines.map((id) => ({
                value: id,
                label: translateOr(t, `engine.${id}`, id),
              }))}
            />
          </label>
          <div className="mt-4 flex justify-end gap-2">
            <button type="button" className={btn} onClick={() => setManual(false)}>
              {t("common.cancel")}
            </button>
            <button
              type="button"
              className={btnPrimary}
              onClick={() => {
                setManual(false);
                void openSiteAs(engine);
              }}
            >
              {t("welcome.pickAndOpen")}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}
