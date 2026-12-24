import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { LoaderCircle } from "lucide-react";
import type { Commit } from "../../bindings/github.com/alan22333/inkdesk/internal/git/models";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import { formatCommitDate, shortHash } from "../lib/deploy";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { btn, btnPrimary } from "../lib/ui";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";

export function HistoryDialog({
  path,
  onClose,
  onRestore,
}: {
  path: string;
  onClose: () => void;
  onRestore: (rev: string) => Promise<void>;
}) {
  const { t } = useTranslation();
  const [commits, setCommits] = useState<Commit[] | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [selected, setSelected] = useState<string | null>(null);
  const [content, setContent] = useState<string | null>(null);
  const [contentErr, setContentErr] = useState<ErrorInfo | null>(null);
  const [loadingContent, setLoadingContent] = useState(false);
  const [restoring, setRestoring] = useState(false);
  const [restoreErr, setRestoreErr] = useState<ErrorInfo | null>(null);
  const seq = useRef(0);

  useEffect(() => {
    let alive = true;
    PostService.History(path)
      .then((list) => {
        if (alive) setCommits(list ?? []);
      })
      .catch((e) => {
        if (alive) setErr(errorInfo(e));
      });
    return () => {
      alive = false;
    };
  }, [path]);

  const pick = async (c: Commit) => {
    const my = ++seq.current;
    setSelected(c.hash);
    setContent(null);
    setContentErr(null);
    setRestoreErr(null);
    setLoadingContent(true);
    try {
      const text = await PostService.VersionContent(path, c.hash);
      if (seq.current === my) setContent(text);
    } catch (e) {
      if (seq.current === my) setContentErr(errorInfo(e));
    } finally {
      if (seq.current === my) setLoadingContent(false);
    }
  };

  const restore = async () => {
    if (!selected || restoring) return;
    setRestoring(true);
    setRestoreErr(null);
    try {
      await onRestore(selected);
    } catch (e) {
      setRestoreErr(errorInfo(e));
    } finally {
      setRestoring(false);
    }
  };

  return (
    <Modal title={t("editor.history.title")} onClose={onClose} width={700}>
      {err ? (
        <ErrorBox info={{ ...err, message: t("editor.history.loadFailed") }} />
      ) : commits === null ? (
        <div className="flex h-32 items-center justify-center gap-2 text-[13px] text-faint">
          <LoaderCircle size={14} className="animate-spin" />
          {t("editor.history.loading")}
        </div>
      ) : commits.length === 0 ? (
        <div className="px-2 py-6 text-center text-[13px] leading-relaxed text-muted">
          {t("editor.history.empty")}
        </div>
      ) : (
        <div className="flex gap-3">
          <div className="w-[220px] shrink-0 overflow-auto rounded-lg border border-line" style={{ maxHeight: 330 }}>
            {commits.map((c) => (
              <button
                key={c.hash}
                type="button"
                onClick={() => void pick(c)}
                className={`block w-full border-b border-line px-2.5 py-2 text-left transition-colors last:border-b-0 hover:bg-hover ${
                  selected === c.hash ? "bg-accent-soft" : ""
                }`}
              >
                <div className={`truncate text-[12px] font-medium ${selected === c.hash ? "text-accent" : ""}`}>
                  {c.subject}
                </div>
                <div className="mt-0.5 flex items-center gap-1.5 text-[10.5px] text-faint">
                  <span className="font-mono">{shortHash(c.hash)}</span>
                  <span className="truncate">{formatCommitDate(c.date)}</span>
                </div>
              </button>
            ))}
          </div>
          <div
            className="min-w-0 flex-1 overflow-auto rounded-lg border border-line bg-paper p-3 font-mono text-[11.5px] leading-relaxed"
            style={{ maxHeight: 330 }}
          >
            {loadingContent ? (
              <div className="flex h-full min-h-[240px] items-center justify-center gap-2 font-sans text-[12px] text-faint">
                <LoaderCircle size={14} className="animate-spin" />
                {t("editor.history.contentLoading")}
              </div>
            ) : contentErr ? (
              <div className="font-sans text-[12px] text-danger">{contentErr.message}</div>
            ) : content !== null ? (
              <pre className="whitespace-pre-wrap break-words">{content}</pre>
            ) : (
              <div className="flex h-full min-h-[240px] items-center justify-center font-sans text-[12px] text-faint">
                {t("editor.history.pick")}
              </div>
            )}
          </div>
        </div>
      )}
      {restoreErr && <ErrorBox info={restoreErr} className="mt-3" />}
      <div className="mt-4 flex items-end gap-3">
        <p className="min-w-0 flex-1 text-[11.5px] leading-relaxed text-faint">{t("editor.history.note")}</p>
        <div className="flex shrink-0 gap-2">
          <button type="button" className={btn} onClick={onClose}>
            {t("common.close")}
          </button>
          <button
            type="button"
            className={btnPrimary}
            disabled={!selected || loadingContent || restoring || !!err || (commits !== null && commits.length === 0)}
            onClick={() => void restore()}
          >
            {restoring ? t("editor.history.restoring") : t("editor.history.restore")}
          </button>
        </div>
      </div>
    </Modal>
  );
}
