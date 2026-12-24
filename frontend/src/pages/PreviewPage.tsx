import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Clipboard, Events } from "@wailsio/runtime";
import {
  CircleCheck,
  Copy,
  Download,
  ExternalLink,
  Hammer,
  LoaderCircle,
  MonitorPlay,
  Play,
  Rocket,
  RotateCcw,
  Square,
  Trash2,
  TriangleAlert,
} from "lucide-react";
import * as PreviewService from "../../bindings/github.com/alan22333/inkdesk/internal/service/previewservice";
import type {
  JobResult,
  PreviewInfo,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { ErrorBox } from "../components/ErrorBox";
import { errorInfo, hintText, type ErrorInfo } from "../lib/errors";
import { badge, btn, btnPrimary, iconBtn } from "../lib/ui";
import { useApp } from "../store";

interface LogLine {
  job: string;
  stream: string;
  text: string;
}

type JobKind = "build" | "clean" | "deploy" | "install";

const MAX_LOGS = 1500;

export default function PreviewPage() {
  const { t } = useTranslation();
  const engine = useApp((s) => s.site?.engine);
  const toast = useApp((s) => s.toast);
  const [info, setInfo] = useState<PreviewInfo | null>(null);
  const [logs, setLogs] = useState<LogLine[]>([]);
  const [busy, setBusy] = useState<string | null>(null);
  const [drafts, setDrafts] = useState(false);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [result, setResult] = useState<{ kind: JobKind; res: JobResult } | null>(null);
  const logRef = useRef<HTMLDivElement | null>(null);

  const refresh = useCallback(async () => {
    try {
      setInfo(await PreviewService.PreviewStatus());
    } catch {
      // Polling is best-effort.
    }
  }, []);

  useEffect(() => {
    void refresh();
    const id = window.setInterval(() => {
      void refresh();
    }, 1500);
    return () => window.clearInterval(id);
  }, [refresh]);

  useEffect(() => {
    const offLine = Events.On("job:line", (ev) => {
      const d = ev.data;
      setLogs((prev) => [...prev.slice(-(MAX_LOGS - 1)), d]);
    });
    const offDone = Events.On("job:done", () => {
      void refresh();
    });
    return () => {
      offLine();
      offDone();
    };
  }, [refresh]);

  useEffect(() => {
    const el = logRef.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [logs]);

  useEffect(() => {
    if (info?.running) setDrafts(info.drafts);
  }, [info?.running, info?.drafts]);

  const start = async () => {
    if (busy) return;
    setBusy("start");
    setErr(null);
    try {
      const s = await PreviewService.StartPreview(0, drafts);
      setInfo(s);
    } catch (e) {
      setErr(errorInfo(e));
      void refresh();
    } finally {
      setBusy(null);
    }
  };

  const changeDrafts = async (next: boolean) => {
    setDrafts(next);
    if (!running || busy) return;
    setBusy("start");
    setErr(null);
    try {
      const s = await PreviewService.StartPreview(0, next);
      setInfo(s);
    } catch (e) {
      setDrafts(!next);
      setErr(errorInfo(e));
      void refresh();
    } finally {
      setBusy(null);
    }
  };

  const stop = async () => {
    if (busy) return;
    setBusy("stop");
    try {
      await PreviewService.StopPreview();
    } catch (e) {
      showError(e);
    } finally {
      setBusy(null);
      void refresh();
    }
  };

  const openWindow = async () => {
    try {
      await PreviewService.OpenPreviewWindow();
    } catch (e) {
      showError(e);
    }
  };

  const openBrowser = async () => {
    try {
      await PreviewService.OpenPreviewInBrowser();
    } catch (e) {
      showError(e);
    }
  };

  const runJob = async (kind: JobKind) => {
    if (busy) return;
    setBusy(kind);
    setErr(null);
    setResult(null);
    setLogs([]);
    try {
      let res: JobResult;
      if (kind === "deploy") res = await PreviewService.Deploy();
      else if (kind === "install") res = await PreviewService.InstallDeps();
      else res = await PreviewService.Build(kind === "clean");
      setResult({ kind, res });
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(null);
      void refresh();
    }
  };

  const cancelJob = async () => {
    try {
      await PreviewService.CancelBuild();
    } catch (e) {
      showError(e);
    }
  };

  const running = !!info?.running;
  const jobBusy =
    busy === "build" || busy === "clean" || busy === "deploy" || busy === "install";
  const nodeEngine = ["hexo", "docusaurus", "vitepress", "astro", "eleventy"].includes(engine ?? "");

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex items-center gap-3 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">{t("preview.title")}</h1>
        <span className="text-[12px] text-faint">{t("preview.subtitle")}</span>
      </header>

      <div className="shrink-0 px-6">
        <div className="mb-4 grid grid-cols-2 gap-4">
          <section className="rounded-xl border border-line bg-raised p-4">
            <div className="mb-2 flex items-center gap-2">
              <h2 className="flex items-center gap-1.5 text-[13px] font-semibold">
                <MonitorPlay size={14} className="text-accent" strokeWidth={1.9} />
                {t("preview.localTitle")}
              </h2>
              {running ? (
                <span className={`${badge} bg-ok-soft text-ok`}>
                  <span className="h-1.5 w-1.5 rounded-full bg-ok" />
                  {t("preview.running")}
                </span>
              ) : (
                <span className={`${badge} bg-code text-muted`}>{t("preview.stopped")}</span>
              )}
              {running && info?.drafts && (
                <span className={`${badge} bg-accent-soft text-accent`}>{t("preview.draftsBadge")}</span>
              )}
            </div>
            <p className="mb-3 min-h-[36px] text-[12px] leading-relaxed text-muted">
              {running && info?.url ? (
                <span className="inline-flex items-center gap-1.5">
                  <a
                    href={info.url}
                    onClick={(e) => {
                      e.preventDefault();
                      void PreviewService.OpenPreviewInBrowser().catch(showError);
                    }}
                    className="select-text font-mono text-[12px] text-accent hover:underline"
                  >
                    {info.url}
                  </a>
                  <button
                    type="button"
                    className={iconBtn}
                    title={t("posts.copyUrl")}
                    onClick={() => {
                      if (!info.url) return;
                      void Clipboard.SetText(info.url)
                        .then(() => toast("info", t("common.copied", { text: info.url })))
                        .catch(showError);
                    }}
                  >
                    <Copy size={13} />
                  </button>
                </span>
              ) : (
                t("preview.localDesc")
              )}
            </p>
            <label
              className="mb-3 flex cursor-pointer select-none items-start gap-2 text-[12px] text-muted"
              title={t("preview.includeDraftsHint")}
            >
              <input
                type="checkbox"
                checked={drafts}
                disabled={busy !== null}
                onChange={(e) => void changeDrafts(e.target.checked)}
                className="mt-0.5 h-4 w-4 cursor-pointer"
              />
              <span>
                <span className="text-ink">{t("preview.includeDrafts")}</span>
                <span className="text-faint"> · {t("preview.includeDraftsHint")}</span>
              </span>
            </label>
            <div className="flex flex-wrap items-center gap-2">
              {running ? (
                <>
                  <button type="button" className={btnPrimary} onClick={() => void openWindow()}>
                    <MonitorPlay size={15} />
                    {t("preview.openWindow")}
                  </button>
                  <button type="button" className={btn} onClick={() => void openBrowser()}>
                    <ExternalLink size={14} />
                    {t("preview.openBrowser")}
                  </button>
                  <button
                    type="button"
                    className={btn}
                    onClick={() => void stop()}
                    disabled={busy !== null}
                  >
                    {busy === "stop" ? (
                      <LoaderCircle size={14} className="animate-spin" />
                    ) : (
                      <Square size={13} />
                    )}
                    {t("preview.stop")}
                  </button>
                </>
              ) : (
                <button
                  type="button"
                  className={btnPrimary}
                  onClick={() => void start()}
                  disabled={busy !== null}
                >
                  {busy === "start" ? (
                    <LoaderCircle size={15} className="animate-spin" />
                  ) : (
                    <Play size={15} />
                  )}
                  {busy === "start"
                    ? running
                      ? t("preview.restarting")
                      : t("preview.starting")
                    : t("preview.start")}
                </button>
              )}
            </div>
          </section>

          <section className="rounded-xl border border-line bg-raised p-4">
            <div className="mb-2 flex items-center gap-2">
              <h2 className="flex items-center gap-1.5 text-[13px] font-semibold">
                <Hammer size={14} className="text-accent" strokeWidth={1.9} />
                {t("preview.buildTitle")}
              </h2>
              {jobBusy && (
                <span className={`${badge} bg-accent-soft text-accent`}>
                  <LoaderCircle size={11} className="animate-spin" />
                  {t("preview.working")}
                </span>
              )}
            </div>
            <p className="mb-3 min-h-[36px] text-[12px] leading-relaxed text-muted">
              {t("preview.buildDesc")}
            </p>
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                className={btnPrimary}
                onClick={() => void runJob("build")}
                disabled={busy !== null}
              >
                {busy === "build" ? (
                  <LoaderCircle size={15} className="animate-spin" />
                ) : (
                  <Play size={15} />
                )}
                {t("preview.generate")}
              </button>
              <button
                type="button"
                className={btn}
                onClick={() => void runJob("clean")}
                disabled={busy !== null}
              >
                {busy === "clean" ? (
                  <LoaderCircle size={15} className="animate-spin" />
                ) : (
                  <RotateCcw size={14} />
                )}
                {t("preview.cleanGenerate")}
              </button>
              {nodeEngine && (
                <button
                  type="button"
                  className={btn}
                  title={t("preview.installDepsHint")}
                  onClick={() => void runJob("install")}
                  disabled={busy !== null}
                >
                  {busy === "install" ? (
                    <LoaderCircle size={15} className="animate-spin" />
                  ) : (
                    <Download size={14} />
                  )}
                  {t("preview.installDeps")}
                </button>
              )}
              {engine === "hexo" && (
                <button
                  type="button"
                  className={btn}
                  title={t("preview.hexoDeployHint")}
                  onClick={() => void runJob("deploy")}
                  disabled={busy !== null}
                >
                  {busy === "deploy" ? (
                    <LoaderCircle size={15} className="animate-spin" />
                  ) : (
                    <Rocket size={14} />
                  )}
                  {t("preview.hexoDeploy")}
                </button>
              )}
              {jobBusy && (
                <button type="button" className={btn} onClick={() => void cancelJob()}>
                  <Square size={13} />
                  {t("preview.cancel")}
                </button>
              )}
            </div>
          </section>
        </div>

        {result && (
          <div
            className={`mb-4 flex items-start gap-2 rounded-xl border px-4 py-3 text-[13px] ${
              result.res.ok ? "border-ok/40 bg-ok-soft" : "border-danger/40 bg-danger-soft"
            }`}
          >
            {result.res.ok ? (
              <CircleCheck size={16} className="mt-0.5 shrink-0 text-ok" />
            ) : (
              <TriangleAlert size={16} className="mt-0.5 shrink-0 text-danger" />
            )}
            <div className="min-w-0">
              <div className="font-medium">
                {result.res.ok
                  ? t(`preview.result.ok.${result.kind}`, {
                      seconds: (result.res.durationMs / 1000).toFixed(1),
                    })
                  : t(`preview.result.fail.${result.kind}`, {
                      code: result.res.exitCode,
                      seconds: (result.res.durationMs / 1000).toFixed(1),
                    })}
              </div>
              {!result.res.ok && result.res.hint && (
                <div className="mt-0.5 text-[12px] text-muted">
                  {hintText(result.res.hint, t)}
                </div>
              )}
            </div>
          </div>
        )}

        {err && <ErrorBox info={err} className="mb-4" />}
      </div>

      <div className="mx-6 mb-5 flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-line bg-raised">
        <div className="flex items-center gap-2 border-b border-line px-4 py-2">
          <span className="text-[12px] font-medium text-muted">{t("preview.logs")}</span>
          <span className="text-[11px] text-faint">
            {t("preview.logCount", { n: logs.length })}
          </span>
          <button
            type="button"
            className={`${iconBtn} ml-auto`}
            title={t("preview.clearLogs")}
            onClick={() => {
              setLogs([]);
              setResult(null);
              setErr(null);
            }}
          >
            <Trash2 size={14} />
          </button>
        </div>
        <div
          ref={logRef}
          className="min-h-0 flex-1 select-text overflow-auto bg-paper px-4 py-2 font-mono text-[12px] leading-relaxed"
        >
          {logs.length === 0 ? (
            <div className="text-faint">{t("preview.noLogs")}</div>
          ) : (
            logs.map((l, i) => (
              <div
                key={i}
                className={`whitespace-pre-wrap break-words ${
                  l.stream === "stderr" ? "text-danger" : "text-ink"
                }`}
              >
                <span className="mr-2 select-none text-faint">[{l.job}]</span>
                {l.text}
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
