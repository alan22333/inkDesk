import { useTranslation } from "react-i18next";
import { CircleCheck, TriangleAlert, X } from "lucide-react";
import { hintText } from "../lib/errors";
import { useApp } from "../store";

export function Toasts() {
  const { t } = useTranslation();
  const toasts = useApp((s) => s.toasts);
  const dismiss = useApp((s) => s.dismiss);

  return (
    <div className="pointer-events-none fixed bottom-5 right-5 z-[60] flex w-[360px] max-w-[calc(100vw-40px)] flex-col gap-2">
      {toasts.map((tm) => (
        <div
          key={tm.id}
          className={`fade-in pointer-events-auto flex items-start gap-2.5 rounded-xl border bg-raised px-4 py-3 shadow-lg ${
            tm.kind === "error" ? "border-danger/40" : "border-line"
          }`}
        >
          {tm.kind === "error" ? (
            <TriangleAlert size={16} className="mt-0.5 shrink-0 text-danger" />
          ) : (
            <CircleCheck size={16} className="mt-0.5 shrink-0 text-ok" />
          )}
          <div className="min-w-0 flex-1">
            <div className="whitespace-pre-wrap break-words text-[13px] leading-snug">
              {tm.text}
            </div>
            {tm.hint && (
              <div className="mt-1 whitespace-pre-wrap break-words text-[12px] leading-snug text-muted">
                {hintText(tm.hint, t)}
              </div>
            )}
            {tm.action && (
              <button
                type="button"
                className="mt-2 rounded-md border border-accent/30 px-2 py-0.5 text-[12px] font-medium text-accent transition-colors hover:bg-accent-soft"
                onClick={() => {
                  const action = tm.action;
                  dismiss(tm.id);
                  if (action) void action.run();
                }}
              >
                {tm.action.label}
              </button>
            )}
          </div>
          <button
            type="button"
            className="shrink-0 rounded p-0.5 text-faint transition-colors hover:text-ink"
            onClick={() => dismiss(tm.id)}
            aria-label={t("common.close")}
          >
            <X size={14} />
          </button>
        </div>
      ))}
    </div>
  );
}
