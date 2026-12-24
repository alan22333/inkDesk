import { describe, expect, it } from "vitest";
import { renderMarkdown } from "./markdown";

describe("markdown extensions", () => {
  it("renders task list checkboxes", () => {
    const html = renderMarkdown("- [x] done\n- [ ] todo\n");
    expect(html).toContain("type=\"checkbox\"");
    expect(html).toContain("checked");
    expect(html).toContain("task-list-item");
  });

  it("renders footnotes", () => {
    const html = renderMarkdown("Text[^1]\n\n[^1]: The note\n");
    expect(html).toContain("footnote-ref");
    expect(html).toContain("The note");
  });

  it("renders attrs classes", () => {
    const html = renderMarkdown("# Heading {.promo}\n");
    expect(html).toContain("promo");
  });

  it("keeps mermaid fences identifiable", () => {
    const html = renderMarkdown("```mermaid\ngraph TD; A-->B;\n```\n");
    expect(html).toContain("language-mermaid");
  });
});
