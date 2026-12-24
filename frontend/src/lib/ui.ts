export const btn =
  "inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-lg border border-line bg-raised px-3 py-1.5 text-[13px] font-medium text-ink transition-colors hover:bg-hover disabled:pointer-events-none disabled:opacity-50";

export const btnPrimary =
  "inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-lg bg-accent px-3 py-1.5 text-[13px] font-medium text-on-accent transition-colors hover:bg-accent/90 disabled:pointer-events-none disabled:opacity-50";

export const btnDanger =
  "inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-lg bg-danger px-3 py-1.5 text-[13px] font-medium text-on-danger transition-colors hover:bg-danger/90 disabled:pointer-events-none disabled:opacity-50";

export const btnGhost =
  "inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-[13px] text-muted transition-colors hover:bg-hover hover:text-ink disabled:pointer-events-none disabled:opacity-40";

export const iconBtn =
  "inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted transition-colors hover:bg-hover hover:text-ink disabled:pointer-events-none disabled:opacity-40";

// inputBase carries everything except the width so callers can size controls
// without fighting `w-full` (Tailwind resolves conflicting utilities by
// stylesheet order, not class order).
export const inputBase =
  "rounded-lg border border-line bg-raised px-2.5 py-1.5 text-[13px] text-ink outline-none transition-colors placeholder:text-faint focus:border-accent focus:ring-2 focus:ring-accent/20";

export const input = `${inputBase} w-full`;

export const select = `${inputBase} w-auto py-1 pr-7`;

export const chip =
  "inline-flex items-center gap-1 rounded-full border border-line bg-raised px-2 py-0.5 text-[11px] text-muted";

export const chipAccent =
  "inline-flex items-center gap-1 rounded-full border border-accent/40 bg-accent-soft px-2 py-0.5 text-[11px] text-accent";

export const card =
  "rounded-xl border border-line bg-raised shadow-[0_1px_2px_rgba(31,26,18,0.05)]";

export const badge = "inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] font-medium";

export const linkBtn =
  "inline-flex items-center gap-1 text-accent hover:underline disabled:opacity-50 disabled:pointer-events-none";
