export interface LinkPost {
  path: string;
  title?: string;
  url?: string;
}

/** Escape a post title for use as Markdown link text. */
export function formatPostLink(title: string, href: string): string {
  const safe = (title || href)
    .replace(/\\/g, "\\\\")
    .replace(/\[/g, "\\[")
    .replace(/\]/g, "\\]")
    .replace(/\s+/g, " ");
  return `[${safe}](${href})`;
}

/** Resolve "." and ".." in a slash-separated path without touching the OS. */
export function normalizeSegments(p: string): string {
  const parts: string[] = [];
  for (const seg of p.replace(/\\/g, "/").split("/")) {
    if (!seg || seg === ".") continue;
    if (seg === "..") {
      if (parts.length > 0) parts.pop();
      continue;
    }
    parts.push(seg);
  }
  return parts.join("/");
}

/** Normalise a page URL to a site-relative path without trailing slash. */
export function siteUrlPath(u: string): string {
  let s = u.trim();
  s = s.replace(/^https?:\/\/[^/]+/i, "");
  s = s.split("#")[0].split("?")[0];
  if (!s.startsWith("/")) s = "/" + s;
  s = s.replace(/\/+$/, "");
  return s || "/";
}

/** Decode %-escapes in a URL path, leaving malformed input unchanged. */
export function decodePath(u: string): string {
  try {
    return decodeURIComponent(u);
  } catch {
    return u;
  }
}

/**
 * Resolve an internal link from a post to one of the known posts/pages.
 * Supports links relative to the current file and site-relative URLs that
 * match a post's published URL.
 */
export function resolvePostLink(
  href: string,
  currentPath: string,
  posts: LinkPost[]
): LinkPost | null {
  const raw = href.trim();
  if (!raw || raw.startsWith("#") || raw.startsWith("//")) return null;
  if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(raw)) return null;
  const cut = raw.split("#")[0].split("?")[0];
  // Markdown renderers percent-encode non-ASCII paths (e.g. Chinese slugs).
  const clean = decodePath(cut);
  if (!clean) return null;
  const lowerPosts = posts.map((p) => ({ p, path: p.path.toLowerCase() }));

  if (!clean.startsWith("/")) {
    const dir = currentPath.includes("/")
      ? currentPath.slice(0, currentPath.lastIndexOf("/") + 1)
      : "";
    const candidates = [
      normalizeSegments(dir + clean).toLowerCase(),
      normalizeSegments(clean).toLowerCase(),
    ];
    const exact = lowerPosts.find((x) => candidates.includes(x.path));
    if (exact) return exact.p;
    // A bare relative URL without a file extension may also be a URL path.
    const target = siteUrlPath(clean);
    const byUrl = posts.find((p) => p.url && siteUrlPath(p.url) === target);
    if (byUrl) return byUrl;
  } else {
    const target = siteUrlPath(clean);
    const byUrl = posts.find((p) => p.url && siteUrlPath(p.url) === target);
    if (byUrl) return byUrl;
    const norm = normalizeSegments(clean).toLowerCase();
    const byPath = lowerPosts.find((x) => x.path === norm);
    if (byPath) return byPath.p;
  }
  return null;
}

/**
 * Match a partially typed wiki-style link at the end of `before`, e.g.
 * `hello [[Go 入门`. Returns the query and the offset of the `[[`.
 */
export function matchWikiLinkQuery(
  before: string
): { query: string; start: number } | null {
  const m = /\[\[([^\[\]\n]*)$/.exec(before);
  if (!m) return null;
  return { query: m[1], start: before.length - m[1].length - 2 };
}
