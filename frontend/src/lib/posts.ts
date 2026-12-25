import type { PostSummary } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";

export type PostStatus = "published" | "draft" | "unpublished";
export type StatusFilter = "all" | PostStatus;
export type SortKey = "date_desc" | "date_asc" | "title" | "modTime";

export function postStatus(p: PostSummary): PostStatus {
  if (p.draft) return "draft";
  if (p.published === false) return "unpublished";
  return "published";
}

export function splitCategory(path: string): string[] {
  return path
    .split("/")
    .map((s) => s.trim())
    .filter(Boolean);
}

export function categoryPath(p: PostSummary): string {
  return (p.categories ?? []).map((c) => c.trim()).filter(Boolean).join(" / ");
}

export interface PostFilter {
  query?: string;
  status?: StatusFilter;
  category?: string;
  tag?: string;
  /** Paths whose body contains every query term (from PostService.SearchBodies). */
  bodyMatches?: ReadonlySet<string>;
}

export function filterPosts(posts: PostSummary[], f: PostFilter): PostSummary[] {
  const words = (f.query ?? "")
    .trim()
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean);
  const wantCat = f.category ? splitCategory(f.category) : [];
  return posts.filter((p) => {
    if (f.status && f.status !== "all" && postStatus(p) !== f.status) return false;
    const cats = p.categories ?? [];
    if (wantCat.length > 0) {
      if (cats.length < wantCat.length) return false;
      for (let i = 0; i < wantCat.length; i++) {
        if (cats[i] !== wantCat[i]) return false;
      }
    }
    if (f.tag && !(p.tags ?? []).includes(f.tag)) return false;
    if (words.length > 0) {
      const hay = [p.title, p.excerpt, p.path, ...(p.tags ?? []), ...cats]
        .join("\n")
        .toLowerCase();
      const inMeta = words.every((w) => hay.includes(w));
      if (!inMeta && !f.bodyMatches?.has(p.path)) return false;
    }
    return true;
  });
}

function cmpDate(a: string, b: string): number {
  if (!a && !b) return 0;
  if (!a) return 1;
  if (!b) return -1;
  return a < b ? -1 : a > b ? 1 : 0;
}

export function sortPosts(posts: PostSummary[], key: SortKey): PostSummary[] {
  const out = posts.slice();
  switch (key) {
    case "date_asc":
      out.sort((a, b) => cmpDate(a.date, b.date) || a.title.localeCompare(b.title, "zh-CN"));
      break;
    case "date_desc":
      out.sort((a, b) => {
        if (!a.date && !b.date) return 0;
        if (!a.date) return 1;
        if (!b.date) return -1;
        return b.date.localeCompare(a.date) || a.title.localeCompare(b.title, "zh-CN");
      });
      break;
    case "title":
      out.sort((a, b) => a.title.localeCompare(b.title, "zh-CN"));
      break;
    case "modTime":
      out.sort((a, b) => b.modTime - a.modTime);
      break;
  }
  return out;
}

/** Distinct category chains across all posts, e.g. ["技术", "技术 / Go"]. */
export function allCategories(posts: PostSummary[]): string[] {
  const set = new Set<string>();
  for (const p of posts) {
    const full = categoryPath(p);
    if (!full) continue;
    const parts = p.categories ?? [];
    for (let i = 1; i <= parts.length; i++) {
      set.add(parts.slice(0, i).join(" / "));
    }
  }
  return Array.from(set).sort((a, b) => a.localeCompare(b, "zh-CN"));
}

export function allTags(posts: PostSummary[]): string[] {
  const set = new Set<string>();
  for (const p of posts) for (const tag of p.tags ?? []) if (tag) set.add(tag);
  return Array.from(set).sort((a, b) => a.localeCompare(b, "zh-CN"));
}

/** How many posts fall under each category chain (a post counts once per chain level). */
export function categoryCounts(posts: PostSummary[]): Record<string, number> {
  const counts: Record<string, number> = {};
  for (const p of posts) {
    const parts = p.categories ?? [];
    for (let i = 1; i <= parts.length; i++) {
      const chain = parts.slice(0, i).join(" / ");
      counts[chain] = (counts[chain] ?? 0) + 1;
    }
  }
  return counts;
}

/** How many posts carry each tag (duplicate tags on one post count once). */
export function tagCounts(posts: PostSummary[]): Record<string, number> {
  const counts: Record<string, number> = {};
  for (const p of posts) {
    const seen = new Set<string>();
    for (const tag of p.tags ?? []) {
      if (!tag || seen.has(tag)) continue;
      seen.add(tag);
      counts[tag] = (counts[tag] ?? 0) + 1;
    }
  }
  return counts;
}
