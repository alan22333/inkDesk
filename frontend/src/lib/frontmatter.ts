import type { Extra } from "../../bindings/github.com/alan22333/inkdesk/internal/post/models";
import type { PostDetail } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";

/** The editable state of an open post (everything except id/hash/derived data). */
export interface PostFields {
  title: string;
  description: string;
  date: string;
  tags: string[];
  categories: string[];
  toc: boolean | null;
  published: boolean | null;
  extra: Extra[];
  body: string;
}

export function fieldsOf(d: PostDetail): PostFields {
  return {
    title: d.title,
    description: d.description,
    date: d.date,
    tags: [...(d.tags ?? [])],
    categories: [...(d.categories ?? [])],
    toc: d.toc ?? null,
    published: d.published ?? null,
    extra: (d.extra ?? []).map((e) => ({ key: e.key, raw: e.raw })),
    body: d.body,
  };
}

const DATE_RE = /^(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2})(?::(\d{2})(?:\.\d+)?)?)?$/;

/** Mirrors the Go side's NormalizeDate so equal dates never look dirty. */
export function normalizeDate(s: string): string {
  const m = DATE_RE.exec(s.trim());
  if (!m) return s.trim();
  return `${m[1]} ${m[2] ?? "00:00"}:${m[3] ?? "00"}`;
}

/** "2025-12-28 14:16:39" -> "2025-12-28T14:16:39" for <input type="datetime-local"> */
export function toInputDate(s: string): string {
  const n = normalizeDate(s);
  const m = /^(\d{4}-\d{2}-\d{2}) (\d{2}:\d{2}:\d{2})$/.exec(n);
  if (!m) return "";
  return `${m[1]}T${m[2]}`;
}

/** <input type="datetime-local"> value -> "YYYY-MM-DD HH:mm:ss" */
export function fromInputDate(v: string): string {
  const m = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})(?::(\d{2}))?/.exec(v.trim());
  if (!m) return "";
  return `${m[1]} ${m[2]}:${m[3] ?? "00"}`;
}

export function nowDate(now: Date = new Date()): string {
  const p = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())} ${p(now.getHours())}:${p(
    now.getMinutes()
  )}:${p(now.getSeconds())}`;
}

export function parseCategories(input: string): string[] {
  return input
    .split("/")
    .map((s) => s.trim())
    .filter(Boolean);
}

export function formatCategories(cats: string[]): string {
  return cats.map((c) => c.trim()).filter(Boolean).join(" / ");
}

export function addTag(tags: string[], raw: string): string[] {
  const tag = raw.trim();
  if (!tag || tags.includes(tag)) return tags;
  return [...tags, tag];
}

export function removeTag(tags: string[], tag: string): string[] {
  return tags.filter((t) => t !== tag);
}

export const KNOWN_FIELD_KEYS = [
  "title",
  "description",
  "date",
  "tags",
  "categories",
  "toc",
  "published",
  "draft",
];

export function extraKeyProblem(key: string, existing: Extra[]): string {
  const k = key.trim();
  if (!k) return "empty";
  if (/[\s:#]/.test(k)) return "chars";
  const lower = k.toLowerCase();
  if (KNOWN_FIELD_KEYS.includes(lower)) return "known";
  if (existing.some((e) => e.key.toLowerCase() === lower)) return "duplicate";
  return "";
}

function fieldsKey(f: PostFields): string {
  return JSON.stringify([
    f.title,
    f.description,
    normalizeDate(f.date),
    f.tags,
    f.categories,
    f.toc,
    f.published,
    f.extra.map((e) => [e.key, e.raw]),
    f.body,
  ]);
}

export function fieldsEqual(a: PostFields, b: PostFields): boolean {
  return fieldsKey(a) === fieldsKey(b);
}

export function isDirty(draft: PostFields, detail: PostDetail): boolean {
  return !fieldsEqual(draft, fieldsOf(detail));
}
