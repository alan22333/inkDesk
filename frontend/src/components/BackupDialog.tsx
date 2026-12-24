import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Clock3, FolderOpen, LoaderCircle, RotateCcw, Search } from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import type { BackupEntry } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { btn, btnPrimary, inputBase } from "../lib/ui";
import { useApp } from "../store";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";
import { errorInfo, type ErrorInfo } from "../lib/errors";

function formatSize(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(2)} MB`;
}

export function BackupDialog({
  onClose,
  onRestored,
}: {
  onClose: () => void;
  onRestored?: () => void;
}) {
  const { t, i18n } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [entries, setEntries] = useState<BackupEntry[] | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [q, setQ] = useState("");
  const [selected, setSelected] = useState<string | null>(null);
  const [preview, setPreview] = useState<{ loading: boolean; text?: string; error?: ErrorInfo } | null>(
    null
  );


  const load = useCallback(async () => {
    try {
      setEntries((await AppService.BackupEntries()) ?? []);
      setErr(null);
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const restore = async (e: BackupEntry) => {
    if (busy) return;
    setBusy(e.path);
    try {
      await AppService.RestoreBackup(e.path);
      toast("info", t("backup.restored", { path: e.relPath }));
      await load();
      onRestored?.();
    } catch (err) {
      showError(err);
    } finally {
      setBusy(null);
    }
  };

  const locale = i18n.language === "en" ? "en-US" : "zh-CN";
  const shown = (entries ?? []).filter((e) => {
    const term = q.trim().toLowerCase();
    if (!term) return true;
    return e.relPath.toLowerCase().includes(term) || e.name.toLowerCase().includes(term);
  });

  const openPreview = async (entry: BackupEntry) => {
    setSelected(entry.path);
    setPreview({ loading: true });
    try {
      const text = await AppService.BackupContent(entry.path);
      setPreview({ loading: false, text });
    } catch (e) {
      setPreview({ loading: false, error: errorInfo(e) });
    }
  };

  return (
    <Modal title={t("backup.title")} onClose={onClose} width={860}>
      <p className="text-[12px] leading-relaxed text-muted">{t("backup.desc")}</p>
      <div className="mt-3 flex flex-wrap items-center gap-2">
        <button
          type="button"
          className={btn}
          onClick={() => void AppService.OpenBackupDir().catch(showError)}
        >
          <FolderOpen size={14} />
          {t("backup.openDir")}
        </button>
        <div className="relative min-w-[220px] flex-1">
          <Search size={13} className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-faint" />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={t("backup.filter")}
            className={`${inputBase} w-full py-1 pl-8 text-[12px]`}
          />
        </div>
        <span className="text-[11.5px] text-faint">
          {entries === null ? "" : t("backup.count", { n: shown.length })}
        </span>
      </div>
      {err && <ErrorBox info={err} className="mt-3" />}
      <div className="mt-3 flex gap-3">
        <div className="max-h-[420px] min-w-0 flex-1 overflow-auto rounded-lg border border-line">
          {entries === null ? (
            <div className="flex h-28 items-center justify-center gap-2 text-[12.5px] text-faint">
              <LoaderCircle size={14} className="animate-spin" />
              {t("backup.loading")}
            </div>
          ) : shown.length === 0 ? (
            <div className="flex h-28 flex-col items-center justify-center gap-1 text-[12.5px] text-faint">
              <Clock3 size={20} strokeWidth={1.5} />
              {t("backup.empty")}
            </div>
          ) : (
            shown.map((e) => (
              <div
                key={e.path}
                className={`flex cursor-pointer items-center gap-3 border-b border-line px-3 py-2.5 last:border-b-0 ${
                  selected === e.path ? "bg-accent-soft/50" : ""
                }`}
                onClick={() => void openPreview(e)}
              >
                <div className="min-w-0 flex-1">
                  <div className="truncate font-mono text-[12px]" title={e.relPath}>
                    {e.relPath}
                  </div>
                  <div className="mt-0.5 flex items-center gap-2 text-[11px] text-faint">
                    <span>{new Date(e.savedAt).toLocaleString(locale)}</span>
                    <span>·</span>
                    <span>{formatSize(e.size)}</span>
                  </div>
                </div>
                <button
                  type="button"
                  className={`${btnPrimary} px-2.5 py-1 text-[12px]`}
                  disabled={busy !== null}
                  onClick={(ev) => {
                    ev.stopPropagation();
                    void restore(e);
                  }}
                >
                  {busy === e.path ? (
                    <LoaderCircle size={13} className="animate-spin" />
                  ) : (
                    <RotateCcw size={13} />
                  )}
                  {t("backup.restore")}
                </button>
              </div>
            ))
          )}
        </div>
        {selected && (
          <div className="flex h-[420px] w-[320px] shrink-0 flex-col overflow-hidden rounded-lg border border-line bg-paper">
            <div className="border-b border-line px-3 py-2 text-[11.5px] font-medium text-muted">
              {t("backup.preview")}
            </div>
            <div className="min-h-0 flex-1 overflow-auto p-3 font-mono text-[11.5px] leading-relaxed">
              {preview?.loading ? (
                <div className="flex h-full items-center justify-center gap-2 text-faint">
                  <LoaderCircle size={14} className="animate-spin" />
                  {t("backup.loading")}
                </div>
              ) : preview?.error ? (
                <ErrorBox info={preview.error} />
              ) : (
                <pre className="whitespace-pre-wrap break-words">{preview?.text}</pre>
              )}
            </div>
          </div>
        )}
      </div>
      <div className="mt-4 flex justify-end">
        <button type="button" className={btn} onClick={onClose}>
          {t("common.close")}
        </button>
      </div>
    </Modal>
  );
}
