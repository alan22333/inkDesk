import type { ImageSettings } from "../../bindings/github.com/alan22333/inkdesk/internal/settings/models";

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

/** Site-relative folder the engine stores local images in for a given folder name. */
export function imageDirFor(
  engine: string | undefined,
  sourceDir: string | undefined,
  localDir: string
): string {
  const dir = localDir.trim().replace(/^\/+|\/+$/g, "") || "images";
  switch (engine) {
    case "hugo":
    case "docusaurus":
      return `static/${dir}`;
    case "astro":
      return `public/${dir}`;
    case "vitepress": {
      const src = (sourceDir ?? "").replace(/^\.\/?$|^\/+|\/+$/g, "");
      return src ? `${src}/public/${dir}` : `public/${dir}`;
    }
    case "eleventy":
      return dir;
    case "jekyll": {
      const src = (sourceDir ?? "").replace(/^\.\/?$|^\/+|\/+$/g, "");
      return src ? `${src}/${dir}` : dir;
    }
    default: {
      const src = (sourceDir || "source").replace(/^\/+|\/+$/g, "");
      return `${src}/${dir}`;
    }
  }
}

/** Stable signature of the image settings so unsaved form edits can be detected. */
export function imageSettingsKey(img: ImageSettings): string {
  const headers = Object.entries(img.http?.headers ?? {})
    .filter(([, v]) => v !== undefined)
    .sort(([a], [b]) => a.localeCompare(b));
  return JSON.stringify([
    img.provider || "local",
    (img.localDir || "images").trim(),
    (img.http?.endpoint ?? "").trim(),
    (img.http?.field || "file").trim(),
    (img.http?.urlPath || "url").trim(),
    headers,
  ]);
}
