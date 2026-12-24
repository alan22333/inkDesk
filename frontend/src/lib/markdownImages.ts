export interface ImageMarkdown {
  start: number;
  end: number;
  alt: string;
  src: string;
  caption: string;
  width: number | null;
}

const IMAGE_RE = /!\[([^\]]*)\]\(([^)\s]+)(?:\s+"([^"]*)")?\)(?:\{([^}]*)\})?/g;

function widthFromAttrs(attrs: string | undefined): number | null {
  if (!attrs) return null;
  const m = /(?:^|\s)width\s*=\s*"?(\d+)"?/.exec(attrs);
  return m ? Number(m[1]) : null;
}

/** Finds the first Markdown image whose src matches target. */
export function findImageMarkdown(markdown: string, target: string): ImageMarkdown | null {
  IMAGE_RE.lastIndex = 0;
  let m: RegExpExecArray | null;
  while ((m = IMAGE_RE.exec(markdown))) {
    if (m[2] === target) {
      return {
        start: m.index,
        end: m.index + m[0].length,
        alt: m[1],
        src: m[2],
        caption: m[3] ?? "",
        width: widthFromAttrs(m[4]),
      };
    }
  }
  return null;
}

export function formatImageMarkdown(alt: string, src: string, caption: string, width: number | null): string {
  const cleanAlt = alt.replace(/[\[\]]/g, "").trim();
  const cleanCaption = caption.replace(/"/g, "'").trim();
  let out = `![${cleanAlt}](${src}`;
  if (cleanCaption) out += ` "${cleanCaption}"`;
  out += ")";
  if (width && width > 0) out += `{width=${Math.round(width)}}`;
  return out;
}
