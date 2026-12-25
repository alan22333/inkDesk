import MarkdownIt from "markdown-it";
import attrsPlugin from "markdown-it-attrs";
import footnotePlugin from "markdown-it-footnote";
import taskListsPlugin from "markdown-it-task-lists";
import hljs from "highlight.js/lib/common";

/**
 * Inline-styled HTML rendering for pasting into rich-text editors such as
 * WeChat Official Accounts, Zhihu and Juejin. Those editors strip <style>
 * sheets and classes, so every visual rule is written onto the elements.
 */
export interface RichTheme {
  id: string;
  nameKey: string;
  accent: string;
  link: string;
  text: string;
  muted: string;
  border: string;
  bg: string;
  codeBg: string;
  codeText: string;
  codeKeyword: string;
  codeString: string;
  codeComment: string;
  codeNumber: string;
  codeTitle: string;
  codeAttr: string;
  font: string;
  codeFont: string;
}

export const RICH_THEMES: RichTheme[] = [
  {
    id: "ink",
    nameKey: "richtext.theme.ink",
    accent: "#b4432f",
    link: "#b4432f",
    text: "#26221c",
    muted: "#625b50",
    border: "#e4ddd1",
    bg: "#f7f3ec",
    codeBg: "#f0ebe1",
    codeText: "#26221c",
    codeKeyword: "#a23d2c",
    codeString: "#3f7a4f",
    codeComment: "#857d6f",
    codeNumber: "#946011",
    codeTitle: "#3a5f8a",
    codeAttr: "#75488a",
    font: "-apple-system,BlinkMacSystemFont,'PingFang SC','Hiragino Sans GB','Microsoft YaHei',sans-serif",
    codeFont: "ui-monospace,SFMono-Regular,Menlo,Consolas,'Liberation Mono',monospace",
  },
  {
    id: "minimal",
    nameKey: "richtext.theme.minimal",
    accent: "#1f2328",
    link: "#0969da",
    text: "#1f2328",
    muted: "#59636e",
    border: "#d8dee4",
    bg: "#f6f8fa",
    codeBg: "#f6f8fa",
    codeText: "#1f2328",
    codeKeyword: "#cf222e",
    codeString: "#0a3069",
    codeComment: "#6e7781",
    codeNumber: "#0550ae",
    codeTitle: "#8250df",
    codeAttr: "#953800",
    font: "-apple-system,BlinkMacSystemFont,'PingFang SC','Hiragino Sans GB','Microsoft YaHei',sans-serif",
    codeFont: "ui-monospace,SFMono-Regular,Menlo,Consolas,'Liberation Mono',monospace",
  },
  {
    id: "ocean",
    nameKey: "richtext.theme.ocean",
    accent: "#0f766e",
    link: "#0f766e",
    text: "#1f2933",
    muted: "#52606d",
    border: "#cfe3e1",
    bg: "#eef7f6",
    codeBg: "#f2f7f7",
    codeText: "#1f2933",
    codeKeyword: "#0b6b64",
    codeString: "#2f7d4f",
    codeComment: "#697b83",
    codeNumber: "#946011",
    codeTitle: "#1f5a8c",
    codeAttr: "#6b4d8a",
    font: "-apple-system,BlinkMacSystemFont,'PingFang SC','Hiragino Sans GB','Microsoft YaHei',sans-serif",
    codeFont: "ui-monospace,SFMono-Regular,Menlo,Consolas,'Liberation Mono',monospace",
  },
];

const richMd = new MarkdownIt({
  html: true,
  breaks: true,
  linkify: true,
  typographer: true,
  highlight(code: string, lang: string): string {
    const name = (lang || "").trim().toLowerCase();
    if (name && hljs.getLanguage(name)) {
      try {
        return hljs.highlight(code, { language: name, ignoreIllegals: true }).value;
      } catch {
        return "";
      }
    }
    return "";
  },
});
richMd.use(footnotePlugin);
richMd.use(attrsPlugin);
richMd.use(taskListsPlugin, { enabled: true, label: true, labelAfter: true });

function hljsColor(classes: string, t: RichTheme): string {
  for (const raw of classes.split(/\s+/)) {
    if (!raw.startsWith("hljs-")) continue;
    const name = raw.slice(5);
    if (/keyword|selector-tag|doctag|template-tag|template-variable/.test(name)) return t.codeKeyword;
    if (/string|regexp|char|addition|symbol/.test(name)) return t.codeString;
    if (/comment|quote|meta|deletion/.test(name)) return t.codeComment;
    if (/number|literal|bullet|link/.test(name)) return t.codeNumber;
    if (/title|section|function/.test(name)) return t.codeTitle;
    if (/attr|attribute|variable|property|type|built_in|class|selector-|name|tag/.test(name)) {
      return t.codeAttr;
    }
  }
  return t.codeText;
}

function inlineHighlight(html: string, t: RichTheme): string {
  return html.replace(/<span class="([^"]*)">/g, (match, cls: string) =>
    cls.includes("hljs-") ? `<span style="color:${hljsColor(cls, t)}">` : match
  );
}

function headingStyle(level: number, t: RichTheme): string {
  const sizes = [22, 19, 16, 15, 14, 13];
  const size = sizes[level - 1] ?? 13;
  const border = level === 2 ? `border-left:3px solid ${t.accent};padding-left:8px;` : "";
  return `margin:1.4em 0 0.6em;font-size:${size}px;font-weight:700;line-height:1.4;color:${t.text};${border}`;
}

function inlineTagStyle(tag: string, t: RichTheme): string {
  switch (tag) {
    case "p":
      return `margin:0 0 1em;line-height:1.75;font-size:15px;color:${t.text};word-break:break-word;`;
    case "li":
      return `margin:0.25em 0;line-height:1.75;font-size:15px;color:${t.text};`;
    case "ul":
    case "ol":
      return `margin:0 0 1em;padding-left:1.5em;color:${t.text};`;
    case "blockquote":
      return `margin:0 0 1em;padding:8px 12px;border-left:3px solid ${t.accent};background:${t.bg};color:${t.muted};border-radius:4px;font-size:14px;`;
    case "table":
      return `width:100%;border-collapse:collapse;margin:0 0 1em;font-size:13px;color:${t.text};`;
    case "th":
      return `border:1px solid ${t.border};background:${t.bg};padding:6px 8px;font-weight:600;text-align:left;color:${t.text};`;
    case "td":
      return `border:1px solid ${t.border};padding:6px 8px;color:${t.text};vertical-align:top;`;
    case "strong":
      return `font-weight:700;color:${t.text};`;
    case "em":
      return "font-style:italic;";
    case "del":
      return `text-decoration:line-through;color:${t.muted};`;
    case "a":
      return `color:${t.link};text-decoration:underline;word-break:break-all;`;
    default:
      return "";
  }
}

/** Convert rendered Markdown HTML into self-contained inline-styled HTML. */
export function styleRichHtml(html: string, t: RichTheme): string {
  let out = inlineHighlight(html, t);

  // Fenced code blocks first so their inner <code> is not treated as inline code.
  out = out.replace(/<pre><code([^>]*)>([\s\S]*?)<\/code><\/pre>/g, (_m, _attrs, code: string) =>
    `<pre style="margin:0 0 1em;padding:12px 14px;background:${t.codeBg};border:1px solid ${t.border};border-radius:6px;overflow-x:auto;line-height:1.6;">` +
    `<code style="font-family:${t.codeFont};font-size:13px;color:${t.codeText};white-space:pre;display:block;background:transparent;">${code}</code></pre>`
  );

  // Task list checkboxes cannot be pasted reliably; use plain glyphs.
  out = out.replace(/<input[^>]*type="checkbox"[^>]*>/gi, (tag) => {
    const checked = /\bchecked\b/.test(tag);
    return `<span style="color:${t.accent};font-size:14px;">${checked ? "☑" : "☐"}</span>`;
  });

  // Inline code.
  out = out.replace(/<code>/g, `<code style="font-family:${t.codeFont};font-size:13px;background:${t.codeBg};color:${t.codeText};padding:2px 5px;border-radius:4px;">`);

  // Headings.
  out = out.replace(/<h([1-6])>/g, (_m, lvl: string) => `<h${lvl} style="${headingStyle(Number(lvl), t)}">`);

  // Other block and inline tags: append a style attribute, keeping existing attrs.
  out = out.replace(
    /<(p|li|ul|ol|blockquote|table|th|td|strong|em|del|a)(\s[^>]*)?>/g,
    (match, tag: string, attrs: string | undefined) => {
      if (attrs && /\bstyle\s*=/.test(attrs)) return match;
      const style = inlineTagStyle(tag, t);
      if (!style) return match;
      return `<${tag}${attrs ?? ""} style="${style}">`;
    }
  );

  // Images, horizontal rules and the footnotes section.
  out = out.replace(/<img([^>]*)>/g, (match, attrs: string) => {
    if (/\bstyle\s*=/.test(attrs)) return match;
    return `<img style="max-width:100%;height:auto;display:block;margin:0.8em auto;border-radius:6px;"${attrs}>`;
  });
  out = out.replace(
    /<hr\s*\/?>/g,
    `<hr style="border:none;border-top:1px solid ${t.border};margin:1.6em 0;">`
  );
  out = out.replace(
    /<section class="footnotes">/g,
    `<section style="margin-top:1.6em;padding-top:0.8em;border-top:1px solid ${t.border};font-size:12.5px;color:${t.muted};">`
  );

  return out;
}

/** Render Markdown (without KaTeX) to inline-styled HTML. */
export function renderRichHtml(markdown: string, t: RichTheme): string {
  return styleRichHtml(richMd.render(markdown), t);
}

function extractImgSrcs(html: string): string[] {
  const seen = new Set<string>();
  const re = /<img\b[^>]*\bsrc="([^"]*)"/g;
  let m: RegExpExecArray | null;
  while ((m = re.exec(html))) {
    if (m[1] && !seen.has(m[1])) seen.add(m[1]);
  }
  return Array.from(seen);
}

function escapeAttr(value: string): string {
  return value.replace(/&/g, "&amp;").replace(/"/g, "&quot;");
}

/**
 * Render Markdown and let the caller asynchronously replace image sources
 * (for example local site images resolved to data URLs).
 */
export async function renderRichText(
  markdown: string,
  t: RichTheme,
  opts: { resolveImage?: (src: string) => Promise<string | null> } = {}
): Promise<string> {
  let html = renderRichHtml(markdown, t);
  if (!opts.resolveImage) return html;
  const srcs = extractImgSrcs(html).filter((src) => !/^data:/i.test(src));
  for (const src of srcs) {
    let resolved: string | null = null;
    try {
      resolved = await opts.resolveImage(src);
    } catch {
      resolved = null;
    }
    if (!resolved) continue;
    html = html.split(`src="${src}"`).join(`src="${escapeAttr(resolved)}"`);
  }
  return html;
}

/** Plain-text fallback for the clipboard's text/plain flavour. */
export function htmlToPlainText(html: string): string {
  const text = html
    .replace(/<br\s*\/?>/gi, "\n")
    .replace(/<\/(p|div|h[1-6]|li|blockquote|pre|tr)>/gi, "\n")
    .replace(/<[^>]+>/g, "")
    .replace(/&nbsp;/g, " ")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, "&");
  return text.replace(/[ \t]+\n/g, "\n").replace(/\n{3,}/g, "\n\n").trim();
}

/**
 * Copy inline-styled HTML to the clipboard as rich text. Prefers the async
 * Clipboard API and falls back to a hidden contenteditable selection.
 */
export async function copyRichText(html: string, plain: string): Promise<boolean> {
  try {
    if (typeof ClipboardItem !== "undefined" && navigator.clipboard?.write) {
      await navigator.clipboard.write([
        new ClipboardItem({
          "text/html": new Blob([html], { type: "text/html" }),
          "text/plain": new Blob([plain], { type: "text/plain" }),
        }),
      ]);
      return true;
    }
  } catch {
    // fall through to the selection-based copy
  }
  try {
    const div = document.createElement("div");
    div.contentEditable = "true";
    div.innerHTML = html;
    div.style.position = "fixed";
    div.style.left = "-9999px";
    div.style.top = "0";
    div.style.opacity = "0";
    document.body.appendChild(div);
    const sel = window.getSelection();
    try {
      const range = document.createRange();
      range.selectNodeContents(div);
      sel?.removeAllRanges();
      sel?.addRange(range);
      return document.execCommand("copy");
    } finally {
      sel?.removeAllRanges();
      div.remove();
    }
  } catch {
    return false;
  }
}
