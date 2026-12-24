import { useTranslation } from "react-i18next";
import { localizeError, type ErrorInfo } from "../lib/errors";

export function ErrorBox({ info, className }: { info: ErrorInfo; className?: string }) {
  const { t, i18n } = useTranslation();
  const local = localizeError(info, t, i18n.language || "zh");
  return (
    <div
      className={`rounded-lg border border-danger/40 bg-danger-soft px-3 py-2 text-[12px] leading-relaxed ${
        className ?? ""
      }`}
    >
      <div className="break-words font-medium text-danger">{local.message}</div>
      {info.hint && (
        <div className="mt-0.5 whitespace-pre-wrap break-words text-muted">
          {local.hint}
        </div>
      )}
    </div>
  );
}
