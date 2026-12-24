import { useTranslation } from "react-i18next";
import { CircleCheck, CircleAlert, Info } from "lucide-react";
import type { LintIssue } from "../lib/lint";
import { btn } from "../lib/ui";
import { Modal } from "./Modal";

export function LintDialog({
  issues,
  onJump,
  onClose,
}: {
  issues: LintIssue[];
  onJump: (line: number) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  return (
    <Modal title={t("lint.title")} onClose={onClose} width={540}>
      {issues.length === 0 ? (
        <div className="flex flex-col items-center gap-2 px-4 py-10 text-center text-[13px] text-muted">
          <CircleCheck size={28} strokeWidth={1.5} className="text-ok" />
          {t("lint.clean")}
        </div>
      ) : (
        <>
          <p className="text-[12px] text-muted">{t("lint.summary", { n: issues.length })}</p>
          <div className="mt-3 max-h-[360px] overflow-auto rounded-lg border border-line">
            {issues.map((it, i) => (
              <button
                key={`${it.line}-${it.code}-${i}`}
                type="button"
                className="flex w-full items-center gap-2.5 border-b border-line px-3 py-2 text-left text-[12.5px] last:border-b-0 hover:bg-hover"
                onClick={() => onJump(it.line)}
              >
                {it.severity === "warn" ? (
                  <CircleAlert size={14} className="shrink-0 text-warn" />
                ) : (
                  <Info size={14} className="shrink-0 text-faint" />
                )}
                <span className="w-12 shrink-0 rounded bg-code px-1.5 py-0.5 text-center font-mono text-[11px] text-muted">
                  {it.line}
                </span>
                <span className="min-w-0 flex-1">{t(`lint.code.${it.code}`)}</span>
              </button>
            ))}
          </div>
        </>
      )}
      <div className="mt-4 flex justify-end">
        <button type="button" className={btn} onClick={onClose}>
          {t("common.close")}
        </button>
      </div>
    </Modal>
  );
}
