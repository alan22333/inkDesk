export interface SnippetVars {
  title?: string;
  date?: string;
  time?: string;
  filename?: string;
}

function pad(n: number): string {
  return String(n).padStart(2, "0");
}

export function dateStamp(d: Date = new Date()): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function timeStamp(d: Date = new Date()): string {
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** Strip the directory and extension from a post path. */
export function filenameOf(path?: string): string {
  if (!path) return "";
  const base = path.split("/").pop() ?? path;
  return base.replace(/\.(md|markdown)$/i, "");
}

/** Build snippet variables from the current post and date text. */
export function snippetVars(opts: {
  title?: string;
  date?: string;
  path?: string;
  now?: Date;
}): SnippetVars {
  const now = opts.now ?? new Date();
  const rawDate = (opts.date ?? "").trim();
  const dateMatch = /^(\d{4}-\d{2}-\d{2})/.exec(rawDate);
  const timeMatch = /[T ](\d{2}:\d{2})/.exec(rawDate);
  return {
    title: opts.title ?? "",
    date: dateMatch ? dateMatch[1] : dateStamp(now),
    time: timeMatch ? timeMatch[1] : timeStamp(now),
    filename: filenameOf(opts.path),
  };
}

/**
 * Expand {{title}}, {{date}}, {{time}}, {{datetime}}, {{year}}, {{filename}}
 * and {{cursor}} in snippet/template content. Unknown placeholders are kept.
 */
export function renderSnippet(
  content: string,
  vars: SnippetVars = {}
): { text: string; cursor: number | null } {
  const now = new Date();
  const date = vars.date || dateStamp(now);
  const time = vars.time || timeStamp(now);
  let text = content
    .replace(/\{\{\s*title\s*\}\}/g, vars.title ?? "")
    .replace(/\{\{\s*datetime\s*\}\}/g, `${date} ${time}`)
    .replace(/\{\{\s*date\s*\}\}/g, date)
    .replace(/\{\{\s*time\s*\}\}/g, time)
    .replace(/\{\{\s*year\s*\}\}/g, date.slice(0, 4))
    .replace(/\{\{\s*filename\s*\}\}/g, vars.filename ?? "");

  let cursor: number | null = null;
  const cursorRe = /\{\{\s*cursor\s*\}\}/;
  const m = cursorRe.exec(text);
  if (m) {
    cursor = m.index;
    text = text.replace(/\{\{\s*cursor\s*\}\}/g, "");
  }
  return { text, cursor };
}
