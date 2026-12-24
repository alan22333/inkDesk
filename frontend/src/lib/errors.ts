export interface ErrorInfo {
  code: string;
  message: string;
  hint: string;
}

/**
 * Wails rejects failed binding calls with a RuntimeError whose `cause` is the
 * JSON form of the Go error value. Our service errors carry {code, message,
 * hint}; plain errors only carry a message.
 */
export function errorInfo(e: unknown): ErrorInfo {
  const anyE = e as { message?: unknown; cause?: unknown } | null | undefined;
  const cause = anyE?.cause;
  if (cause && typeof cause === "object") {
    const c = cause as Record<string, unknown>;
    const code = typeof c.code === "string" ? c.code : "";
    const message = typeof c.message === "string" ? c.message : "";
    const hint = typeof c.hint === "string" ? c.hint : "";
    if (code || message || hint) {
      return {
        code,
        message: message || (typeof anyE?.message === "string" ? anyE.message : String(e)),
        hint,
      };
    }
  }
  if (typeof anyE?.message === "string" && anyE.message) {
    return { code: "", message: anyE.message, hint: "" };
  }
  return { code: "", message: String(e), hint: "" };
}

/** Translate `key`, falling back to `fallback` when no translation exists. */
export function translateOr(t: (key: string) => string, key: string, fallback?: string): string {
  const text = t(key);
  if (text !== key) return text;
  return fallback ?? key;
}

/** Translate a hint that names a known message key; otherwise pass it through. */
export function hintText(hint: string | undefined, t: (key: string) => string): string {
  if (!hint) return "";
  const key = `hint.${hint}`;
  const text = t(key);
  return text === key ? hint : text;
}

/**
 * Localise a service error for the current UI language. The backend messages
 * are Chinese; English UI translates by error code when a key exists and
 * falls back to the original text otherwise.
 */
export function localizeError(
  info: ErrorInfo,
  t: (key: string) => string,
  language: string
): ErrorInfo {
  const en = language.toLowerCase().startsWith("en");
  let message = info.message;
  let hint = info.hint;
  if (hint) {
    const hintKey = `hint.${hint}`;
    const hintTranslated = t(hintKey);
    if (hintTranslated !== hintKey) hint = hintTranslated;
  }
  if (!en || !info.code) return { code: info.code, message, hint };
  const key = `error.${info.code}`;
  const translated = t(key);
  if (translated !== key) message = translated;
  if (hint) {
    const codeHintKey = `error.hint.${info.code}`;
    const codeHint = t(codeHintKey);
    if (codeHint !== codeHintKey) {
      hint = codeHint;
    } else if (/[\u4e00-\u9fff]/.test(hint)) {
      hint = "";
    }
  }
  return { code: info.code, message, hint };
}
