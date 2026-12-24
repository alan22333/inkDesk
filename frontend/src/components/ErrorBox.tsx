import { useTranslation } from "react-i18next";
import { hintText, type ErrorInfo } from "../lib/errors";

export function ErrorBox({ info, className }: { info: ErrorInfo; className?: string }) {
  const { t } = useTranslation();
  return (
    <div
      className={`rounded-lg border border-danger/40 bg-danger-soft px-3 py-2 text-[12px] leading-relaxed ${
        className ?? ""
      }`}
    >
      <div className="break-words font-medium text-danger">{info.message}</div>
      {info.hint && (
        <div className="mt-0.5 whitespace-pre-wrap break-words text-muted">
          {hintText(info.hint, t)}
        </div>
      )}
    </div>
  );
}
