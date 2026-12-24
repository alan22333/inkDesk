export type Appearance = "system" | "light" | "dark";

/** Anything the backend does not recognise falls back to following the system. */
export function normalizeAppearance(v: unknown): Appearance {
  return v === "light" || v === "dark" ? v : "system";
}

/**
 * Reflect the appearance preference on <html>. The CSS palette uses
 * light-dark() keyed off color-scheme, so setting `data-appearance` (or
 * removing it for "system") is all it takes.
 */
export function applyAppearance(v: unknown): Appearance {
  const a = normalizeAppearance(v);
  const root = document.documentElement;
  if (a === "system") delete root.dataset.appearance;
  else root.dataset.appearance = a;
  return a;
}
