import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  CheckCircle2,
  CircleAlert,
  FolderOpen,
  Info,
  LoaderCircle,
  RefreshCw,
  ShieldCheck,
  TriangleAlert,
} from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type { HealthIssue, HealthReport } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { btn, iconBtn } from "../lib/ui";
import { useApp } from "../store";

type Filter = "all" | "error" | "warning" | "info";

function formatSize(bytes: number | undefined): string {
  const n = bytes ?? 0;
  if (n >= 1 << 20) return `${(n / (1 << 20)).toFixed(1)} MB`;
  if (n >= 1 << 10) return `${Math.round(n / 1024)} KB`;
  return `${n} B`;
}

function severityIcon(severity: string) {
  if (severity === "error") return <CircleAlert size={15} className="mt-0.5 shrink-0 text-danger" />;
  if (severity === "warning") return <TriangleAlert size={15} className="mt-0.5 shrink-0 text-warn" />;
  return <Info size={15} className="mt-0.5 shrink-0 text-muted" />;
}

export function HealthDialog({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const openPost = useApp((s) => s.openPost);
  const [report, setReport] = useState<HealthReport | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [busy, setBusy] = useState(false);
  const [filter, setFilter] = useState<Filter>("all");

  const run = useCallback(async () => {
    setBusy(true);
    setErr(null);
    try {
      setReport(await PostService.HealthCheck());
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    void run();
  }, [run]);

  const issues = report?.issues ?? [];
  const counts: Record<Filter, number> = {
    all: issues.length,
    error: report?.errors ?? 0,
    warning: report?.warnings ?? 0,
    info: report?.infos ?? 0,
  };
  const tabs: { id: Filter; label: string; cls: string }[] = [
    { id: "all", label: t("health.all"), cls: "text-ink" },
    { id: "error", label: t("health.errors"), cls: "text-danger" },
    { id: "warning", label: t("health.warnings"), cls: "text-warn" },
    { id: "info", label: t("health.infos"), cls: "text-muted" },
  ];
  const shown = filter === "all" ? issues : issues.filter((i) => i.severity === filter);

  const describe = (issue: HealthIssue): string => {
    const key = `health.code.${issue.code}`;
    const params = {
      target: issue.target ?? "",
      detail: issue.detail ?? "",
      size: formatSize(issue.size),
      line: issue.line ?? 0,
    };
    const text = t(key, params);
    return text === key ? t("health.code.unknown", { code: issue.code }) : text;
  };

  const openIssue = (issue: HealthIssue) => {
    if (issue.postPath) {
      onClose();
      openPost(issue.postPath);
    } else if (issue.file) {
      void AppService.RevealPath(issue.file).catch(showError);
    }
  };

  return (
    <Modal title={t("health.title")} onClose={onClose} width={660}>
      <div className="space-y-3">
        <div className="flex items-center gap-2 text-[12.5px] text-muted">
          <ShieldCheck size={15} className="shrink-0 text-accent" />
          {busy && !report ? (
            <span className="inline-flex items-center gap-1.5">
              <LoaderCircle size={13} className="animate-spin" />
              {t("health.running")}
            </span>
          ) : (
            <span>
              {report
                ? t("health.scanned", {
                    posts: report.posts,
                    links: report.links,
                    images: report.images,
                  })
                : t("health.running")}
            </span>
          )}
          <button
            type="button"
            className={`${iconBtn} ml-auto h-7 w-7`}
            title={t("health.refresh")}
            aria-label={t("health.refresh")}
            disabled={busy}
            onClick={() => void run()}
          >
            {busy ? <LoaderCircle size={14} className="animate-spin" /> : <RefreshCw size={14} />}
          </button>
        </div>

        {err && <ErrorBox info={err} />}

        <div className="flex flex-wrap items-center gap-1.5">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => setFilter(tab.id)}
              className={`inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-[12px] transition-colors ${
                filter === tab.id
                  ? "border-accent/40 bg-accent-soft font-medium text-accent"
                  : "border-line bg-raised text-muted hover:text-ink"
              }`}
            >
              <span className={filter === tab.id ? "text-accent" : tab.cls}>{tab.label}</span>
              <span className="rounded-full bg-code px-1.5 text-[10.5px] tabular-nums text-muted">
                {counts[tab.id]}
              </span>
            </button>
          ))}
        </div>

        {report && issues.length === 0 && (
          <div className="flex items-center gap-2 rounded-xl border border-ok/40 bg-ok-soft px-4 py-5 text-[13px] text-ok">
            <CheckCircle2 size={17} />
            {t("health.empty")}
          </div>
        )}

        {issues.length > 0 && (
          <div className="max-h-[420px] overflow-auto rounded-xl border border-line">
            {shown.length === 0 ? (
              <div className="px-4 py-6 text-center text-[12px] text-faint">{t("health.noneInFilter")}</div>
            ) : (
              <ul className="divide-y divide-line">
                {shown.map((issue, i) => (
                  <li key={`${issue.code}-${issue.postPath}-${issue.target}-${i}`} className="flex gap-2.5 px-3.5 py-2.5">
                    {severityIcon(issue.severity)}
                    <div className="min-w-0 flex-1">
                      <div className="text-[12.5px] leading-relaxed text-ink">{describe(issue)}</div>
                      <div className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-faint">
                        {issue.postPath && (
                          <button
                            type="button"
                            onClick={() => openIssue(issue)}
                            className="truncate font-mono text-[11px] text-muted hover:text-accent hover:underline"
                            title={issue.postPath}
                          >
                            {issue.postPath}
                          </button>
                        )}
                        {issue.line ? <span>{t("health.line", { n: issue.line })}</span> : null}
                      </div>
                    </div>
                    <div className="flex shrink-0 items-start gap-1">
                      {issue.postPath && (
                        <button
                          type="button"
                          className={`${btn} h-7 px-2 py-1 text-[11.5px]`}
                          onClick={() => openIssue(issue)}
                        >
                          {t("health.openPost")}
                        </button>
                      )}
                      {issue.file && issue.file !== issue.postPath && (
                        <button
                          type="button"
                          className={`${iconBtn} h-7 w-7`}
                          title={t("health.reveal")}
                          aria-label={t("health.reveal")}
                          onClick={() => void AppService.RevealPath(issue.file ?? "").catch(showError)}
                        >
                          <FolderOpen size={13} />
                        </button>
                      )}
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </div>
    </Modal>
  );
}
