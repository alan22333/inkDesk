export interface SelectOptionLike {
  value: string;
  label: string;
}

/**
 * Keep the pinned "all" option (value "") on top and filter the rest by label.
 * The pinned option stays visible while searching so the filter can always be reset.
 */
export function filterSelectOptions<T extends SelectOptionLike>(
  options: T[],
  query: string
): T[] {
  const q = query.trim().toLowerCase();
  const pinned: T[] = [];
  const rest: T[] = [];
  for (const o of options) {
    if (o.value === "") pinned.push(o);
    else rest.push(o);
  }
  const matched = q ? rest.filter((o) => o.label.toLowerCase().includes(q)) : rest;
  return [...pinned, ...matched];
}

/** Move a highlighted index by one (wrapping around) or jump to an edge. */
export function moveActiveIndex(
  current: number,
  length: number,
  move: "up" | "down" | "home" | "end"
): number {
  if (length <= 0) return -1;
  if (move === "home") return 0;
  if (move === "end") return length - 1;
  const base = current < 0 ? (move === "down" ? -1 : 0) : current;
  const next = move === "down" ? base + 1 : base - 1;
  return ((next % length) + length) % length;
}

/** Type-ahead: first option after `from` (wrapping) whose label starts with `prefix`. */
export function findByPrefix<T extends SelectOptionLike>(
  options: T[],
  prefix: string,
  from: number
): number {
  const p = prefix.toLowerCase();
  if (!p || options.length === 0) return -1;
  for (let step = 1; step <= options.length; step++) {
    const i = (((from + step) % options.length) + options.length) % options.length;
    if (options[i].label.toLowerCase().startsWith(p)) return i;
  }
  return -1;
}

/**
 * Initial highlight for an open or filtered list. With no query, highlight the current
 * value (falling back to the first row); while searching, highlight the first real match
 * so pressing Enter picks what the user typed rather than the pinned "all" row.
 */
export function initialActiveIndex<T extends SelectOptionLike>(
  visible: T[],
  query: string,
  value: string
): number {
  if (visible.length === 0) return -1;
  if (!query.trim()) {
    const idx = visible.findIndex((o) => o.value === value);
    return idx >= 0 ? idx : 0;
  }
  return visible.findIndex((o) => o.value !== "");
}
