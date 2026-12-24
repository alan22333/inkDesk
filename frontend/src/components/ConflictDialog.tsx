import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Check, ExternalLink, LoaderCircle } from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as DeployService from "../../bindings/github.com/alan22333/inkdesk/internal/service/deployservice";
import type { ConflictFile } from "../../bindings/github.com/alan22333/inkdesk/internal/git/models";
import type { DeployStatus } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { btn } from "../lib/ui";
import { useApp } from "../store";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";

export function ConflictDialog({
  paths,
  onClose,
  onResolved,
}: {
  paths: string[];
  onClose: () => void;
  onResolved: (status: DeployStatus) => void;
}) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [path, setPath] = useState(paths[0] ?? "");
  const [data, setData] = useState<ConflictFile | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async (p: string) => {
    setData(null);
    setErr(null);
    if (!p) return;
    try {
      setData(await DeployService.ConflictContent(p));
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, []);

  useEffect(() => {
    void load(path);
  }, [path, load]);

  const resolve = async (content: string) => {
    if (busy || !path) return;
    setBusy(true);
    setErr(null);
    try {
      const st = await DeployService.ResolveConflict(path, content);
      toast("info", t("conflict.resolved", { path }));
      onResolved(st);
      const idx = paths.indexOf(path);
      const next = paths[idx + 1] ?? paths[idx - 1];
      if (next && next !== path) {
        setPath(next);
      } else {
        onClose();
      }
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={t("conflict.title")} onClose={onClose} width={900}>
      <p className="text-[12px] leading-relaxed text-muted">{t("conflict.desc")}</p>
      {paths.length > 1 && (
        <div className="mt-3 flex flex-wrap gap-1.5">
          {paths.map((p) => (
            <button
              key={p}
              type="button"
              onClick={() => setPath(p)}
              className={`rounded-md border px-2 py-1 font-mono text-[11px] transition-colors ${
                p === path
                  ? "border-accent/40 bg-accent-soft text-accent"
                  : "border-line bg-raised text-muted hover:bg-hover"
              }`}
            >
              {p}
            </button>
          ))}
        </div>
      )}
      {err && <ErrorBox info={err} className="mt-3" />}
      {!data && !err ? (
        <div className="mt-4 flex h-40 items-center justify-center gap-2 text-[12px] text-faint">
          <LoaderCircle size={14} className="animate-spin" />
          {t("conflict.loading")}
        </div>
      ) : data ? (
        <>
          <div className="mt-3 grid grid-cols-2 gap-3">
            <div>
              <div className="mb-1 flex items-center justify-between">
                <span className="text-[11.5px] font-medium text-muted">{t("conflict.ours")}</span>
                <button
                  type="button"
                  className={`${btn} px-2 py-0.5 text-[11.5px]`}
                  disabled={busy}
                  onClick={() => void resolve(data.ours)}
                >
                  {t("conflict.useOurs")}
                </button>
              </div>
              <pre className="h-[300px] overflow-auto rounded-lg border border-line bg-paper p-3 font-mono text-[11.5px] leading-relaxed whitespace-pre-wrap">
                {data.ours || t("conflict.deletedSide")}
              </pre>
            </div>
            <div>
              <div className="mb-1 flex items-center justify-between">
                <span className="text-[11.5px] font-medium text-muted">{t("conflict.theirs")}</span>
                <button
                  type="button"
                  className={`${btn} px-2 py-0.5 text-[11.5px]`}
                  disabled={busy}
                  onClick={() => void resolve(data.theirs)}
                >
                  {t("conflict.useTheirs")}
                </button>
              </div>
              <pre className="h-[300px] overflow-auto rounded-lg border border-line bg-paper p-3 font-mono text-[11.5px] leading-relaxed whitespace-pre-wrap">
                {data.theirs || t("conflict.deletedSide")}
              </pre>
            </div>
          </div>
          <div className="mt-4 flex flex-wrap items-center gap-2">
            <button
              type="button"
              className={btn}
              disabled={busy}
              onClick={() => void resolve([data.ours, data.theirs].filter(Boolean).join("\n"))}
            >
              {t("conflict.both")}
            </button>
            <button
              type="button"
              className={btn}
              onClick={() => void AppService.OpenExternalFile(path).catch(showError)}
            >
              <ExternalLink size={13} />
              {t("conflict.editExternal")}
            </button>
            <button
              type="button"
              className={btn}
              disabled={busy}
              title={t("conflict.markResolvedHint")}
              onClick={() => void resolve("")}
            >
              <Check size={14} />
              {t("conflict.markResolved")}
            </button>
            <button type="button" className={`${btn} ml-auto`} onClick={onClose}>
              {t("common.close")}
            </button>
          </div>
        </>
      ) : null}
    </Modal>
  );
}
