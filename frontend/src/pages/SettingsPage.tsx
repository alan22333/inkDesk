import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Browser } from "@wailsio/runtime";
import {
  ArchiveRestore,
  Clock3,
  Download,
  CloudUpload,
  FolderOpen,
  FolderRoot,
  HardDrive,
  Image as ImageIcon,
  Languages,
  ExternalLink,
  LoaderCircle,
  Monitor,
  Moon,
  RefreshCw,
  Sun,
  Upload,
  X,
  type LucideIcon,
} from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as ImageService from "../../bindings/github.com/alan22333/inkdesk/internal/service/imageservice";
import type { RecentSite, ReleaseInfo } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import type { ImageSettings } from "../../bindings/github.com/alan22333/inkdesk/internal/settings/models";
import type { Stored } from "../../bindings/github.com/alan22333/inkdesk/internal/image/models";
import { openSitePath, showError, updateSettings } from "../actions";
import { applyAppearance } from "../lib/appearance";
import { BackupDialog } from "../components/BackupDialog";
import { ErrorBox } from "../components/ErrorBox";
import { Select } from "../components/Select";
import { errorInfo, translateOr, type ErrorInfo } from "../lib/errors";
import { headersToMap, imageDirFor, imageSettingsKey, mapToHeaders } from "../lib/settings";
import { btn, btnPrimary, card, iconBtn, input, inputBase } from "../lib/ui";
import { useApp } from "../store";

const APPEARANCES: { value: string; key: string; icon: LucideIcon }[] = [
  { value: "system", key: "settings.appearance.system", icon: Monitor },
  { value: "light", key: "settings.appearance.light", icon: Sun },
  { value: "dark", key: "settings.appearance.dark", icon: Moon },
];

function SectionTitle({ icon: Icon, children }: { icon: LucideIcon; children: ReactNode }) {
  return (
    <div className="flex items-center gap-2 text-[13px] font-semibold">
      <Icon size={15} className="text-accent" strokeWidth={1.9} />
      {children}
    </div>
  );
}

export default function SettingsPage() {
  const { t } = useTranslation();
  const settings = useApp((s) => s.settings);
  const site = useApp((s) => s.site);
  const toast = useApp((s) => s.toast);

  const [language, setLanguage] = useState("zh");
  const [appearance, setAppearance] = useState("system");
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
  const [backupOpen, setBackupOpen] = useState(false);
  const [checkingUpdate, setCheckingUpdate] = useState(false);
  const [release, setRelease] = useState<ReleaseInfo | null>(null);
  const [releaseErr, setReleaseErr] = useState<ErrorInfo | null>(null);
  // Only re-fill the image form when the stored image settings actually
  // changed, so a language-only update never wipes unsaved edits.
  const imageSigRef = useRef("");
  const currentImage = useMemo<ImageSettings>(
    () => ({
      provider: provider === "http" ? "http" : "local",
      localDir: localDir.trim() || "images",
      http: {
        endpoint: endpoint.trim(),
        field: field.trim() || "file",
        headers: headersToMap(headersText),
        urlPath: urlPath.trim() || "url",
      },
    }),
    [provider, localDir, endpoint, field, urlPath, headersText]
  );
  const imageDirty = useMemo(
    () => !!settings && imageSettingsKey(currentImage) !== imageSettingsKey(settings.image),
    [settings, currentImage]
  );
  const imageDir = imageDirFor(site?.engine, site?.paths.sourceDir, localDir);
  useEffect(() => {
    if (!settings) return;
    setLanguage(settings.language || "zh");
    setAppearance(settings.appearance || "system");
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
      await updateSettings(settings.image, next, appearance);
    } catch (e) {
      setErr(errorInfo(e));
    }
  };

  const changeAppearance = async (next: string) => {
    setAppearance(next);
    applyAppearance(next);
    if (!settings) return;
    setErr(null);
    try {
      await updateSettings(settings.image, language, next);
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
    await updateSettings(currentImage, language, appearance);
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

  const checkUpdate = async () => {
    if (checkingUpdate) return;
    setCheckingUpdate(true);
    setReleaseErr(null);
    try {
      setRelease(await AppService.LatestRelease());
    } catch (e) {
      setRelease(null);
      setReleaseErr(errorInfo(e));
    } finally {
      setCheckingUpdate(false);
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

  const providerCard = (
    value: "local" | "http",
    icon: LucideIcon,
    title: string,
    desc: string
  ) => {
    const Icon = icon;
    return (
      <label
        className={`flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors ${
          provider === value ? "border-accent bg-accent-soft/40" : "border-line hover:bg-hover"
        }`}
      >
        <input
          type="radio"
          name="image-provider"
          checked={provider === value}
          onChange={() => setProvider(value)}
          className="mt-1"
        />
        <Icon
          size={18}
          strokeWidth={1.8}
          className={`mt-0.5 shrink-0 ${provider === value ? "text-accent" : "text-muted"}`}
        />
        <div className="min-w-0">
          <div className="text-[13px] font-medium">{title}</div>
          <div className="mt-0.5 text-[11.5px] leading-relaxed text-muted">{desc}</div>
        </div>
      </label>
    );
  };

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex items-center gap-3 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">{t("settings.title")}</h1>
        <div className="ml-auto flex items-center gap-2">
          {imageDirty && (
            <span className="inline-flex items-center gap-1.5 text-[12px] text-warn">
              <span className="h-1.5 w-1.5 rounded-full bg-warn" />
              {t("settings.unsaved")}
            </span>
          )}
          <button
            type="button"
            className={btnPrimary}
            onClick={() => void save()}
            disabled={busy !== null || !settings || !imageDirty}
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
              <SectionTitle icon={Sun}>{t("settings.appearance")}</SectionTitle>
              <p className="mt-1 text-[11.5px] leading-relaxed text-muted">
                {t("settings.appearanceDesc")}
              </p>
            </div>
            <div
              className="inline-flex items-center gap-0.5 rounded-lg border border-line bg-paper p-0.5"
              role="radiogroup"
              aria-label={t("settings.appearance")}
            >
              {APPEARANCES.map((o) => {
                const Icon = o.icon;
                const active = appearance === o.value;
                return (
                  <button
                    key={o.value}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    onClick={() => void changeAppearance(o.value)}
                    className={`inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-[12px] transition-colors ${
                      active
                        ? "bg-accent-soft font-medium text-accent"
                        : "text-muted hover:text-ink"
                    }`}
                  >
                    <Icon size={14} />
                    {t(o.key)}
                  </button>
                );
              })}
            </div>
          </div>
        </section>

        <section className={`${card} mb-4 p-4`}>
          <div className="flex items-start gap-4">
            <div className="w-[240px] shrink-0">
              <SectionTitle icon={Languages}>{t("settings.language")}</SectionTitle>
              <p className="mt-1 text-[11.5px] leading-relaxed text-muted">
                {t("settings.languageDesc")}
              </p>
            </div>
            <Select
              value={language}
              onChange={(v) => void changeLanguage(v)}
              ariaLabel={t("settings.language")}
              className="min-w-[180px]"
              options={[
                { value: "zh", label: "简体中文" },
                { value: "en", label: "English" },
              ]}
            />
          </div>
        </section>

        <section className={`${card} mb-4 p-4`}>
          <div className="mb-3">
            <SectionTitle icon={ImageIcon}>{t("settings.imageTitle")}</SectionTitle>
          </div>
          <div className="mb-4 grid grid-cols-2 gap-3">
            {providerCard(
              "local",
              HardDrive,
              t("settings.provider.local"),
              t("settings.provider.localDesc")
            )}
            {providerCard(
              "http",
              CloudUpload,
              t("settings.provider.http"),
              t("settings.provider.httpDesc")
            )}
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
              <p className="pl-[122px] text-[11.5px] leading-relaxed text-faint">
                {t("settings.localDirHint", {
                  dir: localDir.trim() || "images",
                  path: imageDir,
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
            <div className="mb-3">
              <SectionTitle icon={FolderRoot}>{t("settings.siteTitle")}</SectionTitle>
            </div>
            <div className="grid grid-cols-[140px_minmax(0,1fr)] gap-y-1.5 text-[12px]">
              <span className="text-muted">{t("settings.siteRoot")}</span>
              <span className="flex min-w-0 items-center gap-1.5">
                <span className="select-text break-all font-mono">{site.root}</span>
                <button
                  type="button"
                  className={iconBtn}
                  title={t("config.revealFile")}
                  onClick={() => void AppService.RevealPath(".").catch(showError)}
                >
                  <FolderOpen size={13} />
                </button>
              </span>
              <span className="text-muted">{t("settings.siteEngine")}</span>
              <span className="font-mono">{translateOr(t, `engine.${site.engine}`, site.engine)}</span>
              <span className="text-muted">{t("settings.siteEngineNote")}</span>
              <span className="leading-relaxed text-muted">
                {translateOr(t, `engine.note.${site.engine}`, "")}
              </span>
              <span className="text-muted">{t("settings.sitePosts")}</span>
              <span className="font-mono">{site.paths.posts || "—"}</span>
              <span className="text-muted">{t("settings.siteDrafts")}</span>
              <span className="font-mono">
                {site.paths.drafts || t("settings.siteDraftsNone")}
              </span>
              <span className="text-muted">{t("settings.siteImages")}</span>
              <span className="select-text break-all font-mono">{imageDir}</span>
              <span className="text-muted">{t("settings.siteThemeConfig")}</span>
              <span className="select-text break-all font-mono">{site.paths.themeConfig || "—"}</span>
              <span className="text-muted">{t("settings.siteUrl")}</span>
              <span className="flex min-w-0 items-center gap-1.5">
                <span className="select-text break-all font-mono">{site.siteUrl || "—"}</span>
                {site.siteUrl && (
                  <button
                    type="button"
                    className={iconBtn}
                    title={t("posts.openBrowser")}
                    onClick={() => void Browser.OpenURL(site.siteUrl)}
                  >
                    <ExternalLink size={13} />
                  </button>
                )}
              </span>
            </div>
          </section>
        )}

        {site && (
          <section className={`${card} mb-4 p-4`}>
            <div className="flex items-start gap-4">
              <div className="w-[240px] shrink-0">
                <SectionTitle icon={ArchiveRestore}>{t("settings.backupTitle")}</SectionTitle>
                <p className="mt-1 text-[11.5px] leading-relaxed text-muted">
                  {t("settings.backupDesc")}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <button type="button" className={btn} onClick={() => setBackupOpen(true)}>
                  <ArchiveRestore size={14} />
                  {t("settings.backupManage")}
                </button>
                <button
                  type="button"
                  className={btn}
                  onClick={() => void AppService.OpenBackupDir().catch(showError)}
                >
                  <FolderOpen size={14} />
                  {t("backup.openDir")}
                </button>
              </div>
            </div>
          </section>
        )}

        <section className={`${card} mb-4 p-4`}>
          <div className="flex items-start gap-4">
            <div className="w-[240px] shrink-0">
              <SectionTitle icon={Download}>{t("settings.updateTitle")}</SectionTitle>
              <p className="mt-1 text-[11.5px] leading-relaxed text-muted">
                {t("settings.updateDesc", { version: version || "0.2.0" })}
              </p>
            </div>
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  className={btn}
                  disabled={checkingUpdate}
                  onClick={() => void checkUpdate()}
                >
                  {checkingUpdate ? (
                    <LoaderCircle size={14} className="animate-spin" />
                  ) : (
                    <Download size={14} />
                  )}
                  {checkingUpdate ? t("settings.updateChecking") : t("settings.updateCheck")}
                </button>
                {release && (
                  <span className="text-[12px] text-muted">
                    {release.newer
                      ? t("settings.updateAvailable", { version: release.version })
                      : t("settings.updateLatest")}
                  </span>
                )}
                {release?.newer && release.url && (
                  <button
                    type="button"
                    className="inline-flex items-center gap-1 text-[12px] text-accent hover:underline"
                    onClick={() => void Browser.OpenURL(release.url)}
                  >
                    <ExternalLink size={12} />
                    {t("update.view")}
                  </button>
                )}
              </div>
              {release?.notes && (
                <details open={release.newer} className="mt-2 text-[12px] text-muted">
                  <summary className="cursor-pointer select-none text-[11.5px] text-faint hover:text-ink">
                    {t("settings.updateNotes")}
                  </summary>
                  <pre className="mt-1.5 max-h-40 overflow-auto whitespace-pre-wrap rounded-lg border border-line bg-paper px-2.5 py-2 font-sans text-[11.5px] leading-relaxed">
                    {release.notes}
                  </pre>
                </details>
              )}
              {releaseErr && <ErrorBox info={releaseErr} className="mt-2" />}
            </div>
          </div>
        </section>

        <section className={`${card} mb-4`}>
          <div className="flex items-center gap-2 border-b border-line px-4 py-2">
            <Clock3 size={14} className="text-accent" strokeWidth={1.9} />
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
                  className={`${iconBtn} opacity-0 transition-opacity focus-visible:opacity-100 group-hover:opacity-100`}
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
          {t("settings.about", { version: version || "0.2.0" })}
        </p>
      </div>
      {backupOpen && (
        <BackupDialog
          onClose={() => setBackupOpen(false)}
          onRestored={() => {
            void loadRecent();
          }}
        />
      )}
    </div>
  );
}
