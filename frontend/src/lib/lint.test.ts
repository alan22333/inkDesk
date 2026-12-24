import { describe, expect, it } from "vitest";
import { formatMarkdown, lintMarkdown } from "./lint";

describe("markdown lint and format", () => {
  it("detects common issues", () => {
    const text = "# Title\n### Skipped\ntrailing   \n\n\n\n```js\nconst a = 1;\n";
    const codes = lintMarkdown(text).map((i) => i.code);
    expect(codes).toContain("headingSpace");
    expect(codes).toContain("headingSkip");
    expect(codes).toContain("trailingSpace");
    expect(codes).toContain("blankLines");
    expect(codes).toContain("unclosedFence");
  });

  it("formats headings, trailing spaces, blank lines and final newline", () => {
    const input = "#Title  \n\n\n\ntext  \n";
    expect(formatMarkdown(input)).toBe("# Title\n\ntext\n");
  });

  it("leaves code fences content alone except trailing spaces", () => {
    const input = "```\n#not heading\n```\n";
    expect(formatMarkdown(input)).toBe("```\n#not heading\n```\n");
  });
});
