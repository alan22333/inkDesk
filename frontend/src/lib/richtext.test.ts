import { describe, expect, it } from "vitest";
import {
  RICH_THEMES,
  htmlToPlainText,
  renderRichHtml,
  renderRichText,
} from "./richtext";

const theme = RICH_THEMES[0];

describe("rich text rendering", () => {
  const md = [
    "## 标题",
    "",
    "普通段落，**加粗**和[链接](https://example.com)。",
    "",
    "> 引用内容",
    "",
    "行内 `code` 与任务：",
    "",
    "- [x] 已完成",
    "- [ ] 待办",
    "",
    "```js",
    "const answer = 42; // 注释",
    "```",
    "",
    "| 名称 | 值 |",
    "| --- | --- |",
    "| A | 1 |",
    "",
    "![封面](./cover.png)",
    "",
    "---",
  ].join("\n");

  it("inlines theme styles on every block element", () => {
    const html = renderRichHtml(md, theme);
    expect(html).toContain(`<h2 style="margin:1.4em 0 0.6em;font-size:19px;`);
    expect(html).toContain(`border-left:3px solid ${theme.accent}`);
    expect(html).toContain(`<p style="margin:0 0 1em;line-height:1.75;font-size:15px;color:${theme.text}`);
    expect(html).toContain(`<strong style="font-weight:700;color:${theme.text};"`);
    expect(html).toContain(`<a href="https://example.com" style="color:${theme.link}`);
    expect(html).toContain(`<blockquote style="margin:0 0 1em;padding:8px 12px;border-left:3px solid ${theme.accent}`);
    expect(html).toContain(`<table style="width:100%;border-collapse:collapse`);
    expect(html).toContain(`<th style="border:1px solid ${theme.border}`);
    expect(html).toContain(`<td style="border:1px solid ${theme.border}`);
    expect(html).toContain(`<img style="max-width:100%;height:auto`);
    expect(html).toContain(`<hr style="border:none;border-top:1px solid ${theme.border}`);
    expect(html).toContain(`background:${theme.codeBg}`);
    expect(html).not.toContain("hljs-");
    expect(html).toContain(`color:${theme.codeKeyword}`);
    expect(html).toContain("☑");
    expect(html).toContain("☐");
  });

  it("keeps inline code distinct from fenced blocks", () => {
    const html = renderRichHtml("text `x`\n\n```html\n<div class=\"x\">hi</div>\n```", theme);
    expect(html).toMatch(/<code style="font-family:[^"]*font-size:13px;background:/);
    expect(html).toMatch(/<pre style="[^"]*"><code style="font-family:[^"]*white-space:pre;display:block;background:transparent;">/);
    expect(html).toContain("&lt;");
    expect(html).toContain("&quot;x&quot;");
    expect(html).not.toContain('<div class="x">');
  });

  it("resolves image sources asynchronously", async () => {
    const data = "data:image/png;base64,AAAA";
    const html = await renderRichText("![a](./local.png)\n\n![b](https://example.com/x.png)", theme, {
      resolveImage: async (src) => (src === "./local.png" ? data : null),
    });
    expect(html).toContain(`src="${data}"`);
    expect(html).toContain(`src="https://example.com/x.png"`);
  });

  it("handles HTML images and leaves missing resolutions untouched", async () => {
    const plain = renderRichHtml('<img src="raw.png" alt="raw">', theme);
    expect(plain).toContain('src="raw.png"');
    expect(plain).toContain('alt="raw"');
    expect(plain).toContain("max-width:100%");
    const withStyle = renderRichHtml('<img src="a.png" style="border:0" alt="s">', theme);
    expect(withStyle).toContain('style="border:0"');
    expect(withStyle).not.toContain("max-width:100%");
    const html = await renderRichText("![a](./missing.png)", theme, {
      resolveImage: async () => null,
    });
    expect(html).toContain('src="./missing.png"');
  });

  it("produces readable plain text for the clipboard", () => {
    const html = renderRichHtml("第一段\n\n第二段 **重点**\n\n- 列表项", theme);
    const text = htmlToPlainText(html);
    expect(text).toContain("第一段");
    expect(text).toContain("第二段 重点");
    expect(text).toContain("列表项");
    expect(text).not.toContain("<");
  });
});
