import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Clock3, FolderOpen, LoaderCircle, RefreshCw, Upload, X } from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as ImageService from "../../bindings/github.com/alan22333/inkdesk/internal/service/imageservice";
import type { RecentSite } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import type { ImageSettings } from "../../bindings/github.com/alan22333/inkdesk/internal/settings/models";
import type { Stored } from "../../bindings/github.com/alan22333/inkdesk/internal/image/models";
import { openSitePath, showError, updateSettings } from "../actions";
import { ErrorBox } from "../components/ErrorBox";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { headersToMap, mapToHeaders } from "../lib/settings";
import { btn, btnPrimary, card, iconBtn, input, inputBase, select } from "../lib/ui";
import { useApp } from "../store";

export default function SettingsPage() {
  const { t } = useTranslation();
  const settings = useApp((s) => s.settings);
  const site = useApp((s) => s.site);
  const toast = useApp((s) => s.toast);

  const [language, setLanguage] = useState("zh");
  const [provider, setProvider] = useState("local");
  const [localDir, setLocalDir] = useState("images");
  const [endpoint, setEndpoint] = useState("");
  const [field, setField] = useState("file");
  const [urlPath, setUrlPath] = useState("url");
  const [headersText, setHeadersText] = useState("");

  const [busy, setBusy] = useState<string | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [testResult, setTestResult] = useState<Stored | null>(null);
  const [testErr, setTestErr] = useState<ErrorInfo | null>(null);

  const [recent, setRecent] = useState<RecentSite[]>([]);
  const [version, setVersion] = useState("");
  // Only re-fill the image form when the stored image settings actually
  // changed, so a language-only update never wipes unsaved edits.
  const imageSigRef = useRef("");

  useEffect(() => {
    if (!settings) return;
    setLanguage(settings.language || "zh");
    const sig = JSON.stringify([
      settings.image.provider,
      settings.image.localDir,
      settings.image.http,
    ]);
    if (imageSigRef.current === sig) return;
    imageSigRef.current = sig;
    setProvider(settings.image.provider || "local");
    setLocalDir(settings.image.localDir || "images");
    setEndpoint(settings.image.http.endpoint);
    setField(settings.image.http.field || "file");
    setUrlPath(settings.image.http.urlPath || "url");
    setHeadersText(mapToHeaders(settings.image.http.headers ?? undefined));
  }, [settings]);

  const changeLanguage = async (next: string) => {
    setLanguage(next);
    if (!settings) return;
    setErr(null);
    try {
      // Persist the saved image settings with the new language right away.
      await updateSettings(settings.image, next);
    } catch (e) {
      setErr(errorInfo(e));
    }
  };

  const loadRecent = useCallback(async () => {
    try {
      setRecent((await AppService.RecentSites()) ?? []);
    } catch {
      // The recent list is informational only.
    }
  }, []);

  useEffect(() => {
    void loadRecent();
    AppService.Version()
      .then(setVersion)
      .catch(() => {});
  }, [loadRecent]);

  const persist = async (notify: boolean) => {
    const img: ImageSettings = {
      provider,
      localDir: localDir.trim() || "images",
      http: {
        endpoint: endpoint.trim(),
        field: field.trim() || "file",
        headers: headersToMap(headersText),
        urlPath: urlPath.trim() || "url",
      },
    };
    await updateSettings(img, language);
    if (notify) toast("info", t("settings.saved"));
  };

  const save = async () => {
    if (busy || !settings) return;
    setBusy("save");
    setErr(null);
    try {
      await persist(true);
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const testUpload = async () => {
    if (busy || !settings) return;
    setBusy("test");
    setErr(null);
    setTestResult(null);
    setTestErr(null);
    try {
      await persist(false);
      const stored = await ImageService.TestUpload();
      setTestResult(stored);
    } catch (e) {
      setTestErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const removeRecent = async (path: string) => {
    try {
      await AppService.RemoveRecent(path);
      setRecent((r) => r.filter((x) => x.path !== path));
    } catch (e) {
      showError(e);
    }
  };

  const providerCard = (value: "local" | "http", title: string, desc: string) => (
    <label
      className={`flex cursor-pointer items-start gap-2.5 rounded-lg border p-3 transition-colors ${
        provider === value ? "border-accent bg-accent-soft/40" : "border-line hover:bg-hover"
      }`}
    >
      <input
        type="radio"
        name="image-provider"
        checked={provider === value}
        onChange={() => setProvider(value)}
        style={{ accentColor: "var(--accent)" }}
        className="mt-1"
      />
      <div className="min-w-0">
        <div className="text-[13px] font-medium">{title}</div>
        <div className="mt-0.5 text-[11.5px] leading-relaxed text-muted">{desc}</div>
      </div>
    </label>
  );

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex items-center gap-3 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">{t("settings.title")}</h1>
        <div className="ml-auto flex items-center gap-2">
          <button
            type="button"
            className={btnPrimary}
            onClick={() => void save()}
            disabled={busy !== null || !settings}
          >
            {busy === "save" && <LoaderCircle size={14} className="animate-spin" />}
            {t("settings.save")}
          </button>
        </div>
      </header>

      <div className="min-h-0 flex-1 overflow-auto px-6 pb-8">
        {err && <ErrorBox info={err} className="mb-4" />}

        <section className={`${card} mb-4 p-4`}>
          <div className="flex items-start gap-4">
            <div className="w-[240px] shrink-0">
              <div className="text-[13px] font-medium">{t("settings.language")}</div>
              <p className="mt-1 text-[11.5px] leading-relaxed text-muted">
                {t("settings.languageDesc")}
              </p>
            </div>
            <select
              value={language}
              onChange={(e) => void changeLanguage(e.target.value)}
              className={`${select} min-w-[180px]`}
            >
              <option value="zh">简体中文</option>
              <option value="en">English</option>
            </select>
          </div>
        </section>

        <section className={`${card} mb-4 p-4`}>
          <div className="mb-3 text-[13px] font-semibold">{t("settings.imageTitle")}</div>
          <div className="mb-4 grid grid-cols-2 gap-3">
            {providerCard("local", t("settings.provider.local"), t("settings.provider.localDesc"))}
            {providerCard("http", t("settings.provider.http"), t("settings.provider.httpDesc"))}
          </div>

          {provider === "local" ? (
            <div className="space-y-2">
              <label className="flex items-center gap-3">
                <span className="w-[110px] shrink-0 text-[12px] text-muted">
                  {t("settings.localDir")}
                </span>
                <input
                  value={localDir}
                  onChange={(e) => setLocalDir(e.target.value)}
                  placeholder="images"
                  className={`${inputBase} w-[220px] font-mono`}
                />
              </label>
              <p className="text-[11.5px] leading-relaxed text-faint">
                {t("settings.localDirHint", {
                  dir: localDir.trim() || "images",
                  source: site?.paths.sourceDir || "source",
                })}
              </p>
            </div>
          ) : (
            <div className="space-y-2.5">
              <label className="flex items-center gap-3">
                <span className="w-[110px] shrink-0 text-[12px] text-muted">
                  {t("settings.endpoint")}
                </span>
                <input
                  value={endpoint}
                  onChange={(e) => setEndpoint(e.target.value)}
                  placeholder="https://example.com/upload"
                  className={`${input} font-mono`}
                />
              </label>
              <label className="flex items-center gap-3">
                <span className="w-[110px] shrink-0 text-[12px] text-muted">
                  {t("settings.field")}
                </span>
                <input
                  value={field}
                  onChange={(e) => setField(e.target.value)}
                  placeholder="file"
                  className={`${inputBase} w-[220px] font-mono`}
                />
              </label>
              <label className="flex items-center gap-3">
                <span className="w-[110px] shrink-0 text-[12px] text-muted">
                  {t("settings.urlPath")}
                </span>
                <input
                  value={urlPath}
                  onChange={(e) => setUrlPath(e.target.value)}
                  placeholder="url"
                  className={`${inputBase} w-[220px] font-mono`}
                />
              </label>
              <label className="flex items-start gap-3">
                <span className="w-[110px] shrink-0 pt-1.5 text-[12px] text-muted">
                  {t("settings.headers")}
                </span>
                <textarea
                  rows={3}
                  value={headersText}
                  onChange={(e) => setHeadersText(e.target.value)}
                  placeholder={t("settings.headersPlaceholder")}
                  spellCheck={false}
                  className={`${input} resize-y font-mono text-[12px] leading-relaxed`}
                />
              </label>
              <p className="text-[11.5px] leading-relaxed text-faint">
                {t("settings.httpHint")}
              </p>
              <div className="flex flex-wrap items-center gap-3 pt-1">
                <button
                  type="button"
                  className={btn}
                  onClick={() => void testUpload()}
                  disabled={busy !== null || !endpoint.trim()}
                >
                  {busy === "test" ? (
                    <LoaderCircle size={14} className="animate-spin" />
                  ) : (
                    <Upload size={14} />
                  )}
                  {t("settings.testUpload")}
                </button>
                {testResult && (
                  <span className="min-w-0 select-text truncate text-[12px] text-ok">
                    {t("settings.testOk", { url: testResult.url })}
                  </span>
                )}
              </div>
              {testErr && <ErrorBox info={testErr} className="mt-2" />}
            </div>
          )}
        </section>

        {site && (
          <section className={`${card} mb-4 p-4`}>
            <div className="mb-3 text-[13px] font-semibold">{t("settings.siteTitle")}</div>
            <div className="grid grid-cols-[140px_minmax(0,1fr)] gap-y-1.5 text-[12px]">
              <span className="text-muted">{t("settings.siteRoot")}</span>
              <span className="select-text break-all font-mono">{site.root}</span>
              <span className="text-muted">{t("settings.siteEngine")}</span>
              <span className="font-mono">{site.engine}</span>
              <span className="text-muted">{t("settings.sitePosts")}</span>
              <span className="font-mono">{site.paths.posts}</span>
              <span className="text-muted">{t("settings.siteDrafts")}</span>
              <span className="font-mono">{site.paths.drafts}</span>
              <span className="text-muted">{t("settings.siteThemeConfig")}</span>
              <span className="select-text break-all font-mono">{site.paths.themeConfig || "—"}</span>
              <span className="text-muted">{t("settings.siteUrl")}</span>
              <span className="select-text break-all font-mono">{site.siteUrl || "—"}</span>
            </div>
          </section>
        )}

        <section className={`${card} mb-4`}>
          <div className="flex items-center gap-2 border-b border-line px-4 py-2">
            <span className="text-[12px] font-medium text-muted">
              {t("settings.recentTitle")}
            </span>
            <button
              type="button"
              className={`${iconBtn} ml-auto`}
              title={t("settings.recentRefresh")}
              onClick={() => void loadRecent()}
            >
              <RefreshCw size={14} />
            </button>
          </div>
          {recent.length === 0 ? (
            <div className="px-4 py-4 text-[12px] text-faint">{t("settings.recentEmpty")}</div>
          ) : (
            recent.map((s) => (
              <div
                key={s.path}
                className="group flex items-center gap-3 border-b border-line px-4 py-2.5 last:border-b-0"
              >
                <Clock3 size={14} className="shrink-0 text-faint" />
                <div className="min-w-0 flex-1">
                  <div className="truncate text-[13px] font-medium">{s.name}</div>
                  <div className="truncate text-[11px] text-faint">{s.path}</div>
                </div>
                {!s.exists && (
                  <span className="text-[11px] text-warn">{t("welcome.missing")}</span>
                )}
                <button
                  type="button"
                  className={btn}
                  disabled={!s.exists}
                  onClick={() => void openSitePath(s.path)}
                >
                  <FolderOpen size={14} />
                  {t("settings.recentOpen")}
                </button>
                <button
                  type="button"
                  className={iconBtn}
                  title={t("welcome.removeRecent")}
                  onClick={() => void removeRecent(s.path)}
                >
                  <X size={14} />
                </button>
              </div>
            ))
          )}
        </section>

        <p className="text-center text-[11px] text-faint">
          {t("settings.about", { version: version || "0.1.0" })}
        </p>
      </div>
    </div>
  );
}
