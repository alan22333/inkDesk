import MarkdownIt from "markdown-it";
import katexPlugin from "@renbaoshuo/markdown-it-katex";
import hljs from "highlight.js/lib/common";

/**
 * Mirrors the blog's hexo-renderer-markdown-it setup: raw HTML, line breaks,
 * linkify and typographer enabled, KaTeX for math.
 */
export const md = new MarkdownIt({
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

md.use(katexPlugin, { skipDelimitersCheck: true });

export function renderMarkdown(src: string): string {
  return md.render(src);
}
