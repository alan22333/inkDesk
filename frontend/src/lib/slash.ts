/**
 * Whether a slash command matches the text typed after `/`.
 * Matches the localized label or any English alias, case-insensitively.
 */
export function matchesSlashQuery(
  label: string,
  aliases: readonly string[],
  query: string
): boolean {
  const q = query.trim().toLowerCase();
  if (!q) return true;
  if (label.toLowerCase().includes(q)) return true;
  return aliases.some((a) => a.toLowerCase().includes(q));
}
