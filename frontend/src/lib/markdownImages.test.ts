import { describe, expect, it } from "vitest";
import { findImageMarkdown, formatImageMarkdown } from "./markdownImages";

describe("image markdown helpers", () => {
  it("finds images with captions and width attrs", () => {
    const md = "before\n![alt](pic.png \"Caption\"){width=320}\n![other](other.png)";
    const found = findImageMarkdown(md, "pic.png");
    expect(found).toEqual({
      start: 7,
      end: 7 + '![alt](pic.png "Caption"){width=320}'.length,
      alt: "alt",
      src: "pic.png",
      caption: "Caption",
      width: 320,
    });
    expect(findImageMarkdown(md, "missing.png")).toBeNull();
  });

  it("formats image markdown with optional caption and width", () => {
    expect(formatImageMarkdown("a", "pic.png", "", null)).toBe("![a](pic.png)");
    expect(formatImageMarkdown("a", "pic.png", "cap", 300)).toBe(
      '![a](pic.png "cap"){width=300}'
    );
  });
});
