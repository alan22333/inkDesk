/** Parse "Key: Value" lines (one per line) into a header map. Blank lines and # comments are skipped. */
export function headersToMap(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.trim();
    if (!line || line.startsWith("#")) continue;
    const i = line.indexOf(":");
    if (i <= 0) continue;
    const key = line.slice(0, i).trim();
    const value = line.slice(i + 1).trim();
    if (key) out[key] = value;
  }
  return out;
}

export function mapToHeaders(map: Record<string, string | undefined> | undefined): string {
  if (!map) return "";
  return Object.entries(map)
    .filter(([, v]) => v !== undefined)
    .map(([k, v]) => `${k}: ${v}`)
    .join("\n");
}
