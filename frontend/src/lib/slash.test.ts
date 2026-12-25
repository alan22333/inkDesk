import { describe, expect, it } from "vitest";
import { matchesSlashQuery } from "./slash";

describe("matchesSlashQuery", () => {
  it("shows every command for an empty query", () => {
    expect(matchesSlashQuery("表格", ["table"], "")).toBe(true);
    expect(matchesSlashQuery("表格", ["table"], "   ")).toBe(true);
  });

  it("matches localized labels and English aliases case-insensitively", () => {
    expect(matchesSlashQuery("表格", ["table"], "表")).toBe(true);
    expect(matchesSlashQuery("表格", ["table"], "TAB")).toBe(true);
    expect(matchesSlashQuery("标题 2", ["h2", "heading", "title"], "h2")).toBe(true);
    expect(matchesSlashQuery("标题 2", ["h2", "heading", "title"], "head")).toBe(true);
    expect(matchesSlashQuery("Heading 2", ["h2", "heading", "title"], "标题")).toBe(false);
  });

  it("rejects text that matches neither label nor aliases", () => {
    expect(matchesSlashQuery("表格", ["table"], "zzz")).toBe(false);
    expect(matchesSlashQuery("图片", ["image", "img"], "images/cover.png")).toBe(false);
  });
});
