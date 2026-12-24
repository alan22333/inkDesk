import { describe, expect, it } from "vitest";
import type { PostDetail } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import {
  addTag,
  extraKeyProblem,
  fieldsEqual,
  fieldsOf,
  formatCategories,
  fromInputDate,
  isDirty,
  normalizeDate,
  nowDate,
  parseCategories,
  removeTag,
  toInputDate,
} from "./frontmatter";

function detail(partial: Partial<PostDetail> = {}): PostDetail {
  return {
    path: "source/_posts/hello.md",
    title: "你好",
    date: "2025-12-28 14:16:39",
    tags: ["Go"],
    categories: ["技术", "Go"],
    draft: false,
    published: null,
    toc: true,
    words: 10,
    excerpt: "摘要",
    size: 100,
    modTime: 1,
    url: "/2025/12/28/hello/",
    warnings: [],
    broken: "",
    description: "描述",
    body: "# 正文\n",
    extra: [{ key: "layout", raw: "post" }],
    contentHash: "abc",
    ...partial,
  } as PostDetail;
}

describe("fieldsOf and isDirty", () => {
  it("extracts editable fields and reports clean right after loading", () => {
    const d = detail();
    const f = fieldsOf(d);
    expect(f.title).toBe("你好");
    expect(f.toc).toBe(true);
    expect(f.published).toBeNull();
    expect(f.extra).toEqual([{ key: "layout", raw: "post" }]);
    expect(isDirty(f, d)).toBe(false);
  });

  it("detects edits to every editable field", () => {
    const d = detail();
    const base = fieldsOf(d);
    const changes = [
      { title: "新标题" },
      { description: "新描述" },
      { date: "2025-12-29 14:16:39" },
      { tags: ["Go", "新"] },
      { categories: ["技术"] },
      { toc: false },
      { published: false },
      { extra: [{ key: "layout", raw: "page" }] },
      { body: "新的正文" },
    ];
    for (const patch of changes) {
      const next = { ...base, ...patch } as typeof base;
      expect(isDirty(next, d), JSON.stringify(patch)).toBe(true);
    }
  });

  it("treats equivalent date forms as equal", () => {
    const d = detail({ date: "2025-12-28 14:16" });
    const f = fieldsOf(d);
    expect(isDirty({ ...f, date: "2025-12-28 14:16:00" }, d)).toBe(false);
    expect(isDirty({ ...f, date: "2025-12-28T14:16" }, d)).toBe(false);
    expect(isDirty({ ...f, date: "2025-12-28 14:17" }, d)).toBe(true);
  });

  it("treats a cleared date on an undated post as clean", () => {
    const d = detail({ date: "" });
    const f = fieldsOf(d);
    expect(isDirty({ ...f, date: "" }, d)).toBe(false);
    expect(isDirty({ ...f, date: "2025-01-01 00:00:00" }, d)).toBe(true);
  });

  it("does not mutate the detail when comparing", () => {
    const d = detail();
    const f = fieldsOf(d);
    f.tags.push("x");
    expect(d.tags).toEqual(["Go"]);
    expect(fieldsEqual(f, fieldsOf(d))).toBe(false);
  });
});

describe("date helpers", () => {
  it("normalizes date forms", () => {
    expect(normalizeDate("2025-12-28 14:16:39")).toBe("2025-12-28 14:16:39");
    expect(normalizeDate(" 2025-12-28T14:16:39 ")).toBe("2025-12-28 14:16:39");
    expect(normalizeDate("2025-12-28 14:16")).toBe("2025-12-28 14:16:00");
    expect(normalizeDate("2025-12-28")).toBe("2025-12-28 00:00:00");
    expect(normalizeDate("2025-12-28 14:16:39.123")).toBe("2025-12-28 14:16:39");
    expect(normalizeDate("")).toBe("");
    expect(normalizeDate("2025-12-28T14:16:39+08:00")).toBe("2025-12-28T14:16:39+08:00");
    expect(normalizeDate("not a date")).toBe("not a date");
  });

  it("converts between datetime-local input and the stored format", () => {
    expect(toInputDate("2025-12-28 14:16:39")).toBe("2025-12-28T14:16:39");
    expect(toInputDate("2025-12-28 14:16")).toBe("2025-12-28T14:16:00");
    expect(toInputDate("")).toBe("");
    expect(toInputDate("2025-12-28T14:16:39+08:00")).toBe("");

    expect(fromInputDate("2025-12-28T14:16:39")).toBe("2025-12-28 14:16:39");
    expect(fromInputDate("2025-12-28T14:16")).toBe("2025-12-28 14:16:00");
    expect(fromInputDate("")).toBe("");
  });

  it("round-trips a date through the input format", () => {
    const s = "2025-12-28 14:16:39";
    expect(fromInputDate(toInputDate(s))).toBe(s);
  });

  it("formats now with local time", () => {
    expect(nowDate(new Date(2025, 0, 5, 7, 8, 9))).toBe("2025-01-05 07:08:09");
  });
});

describe("category helpers", () => {
  it("parses and formats category chains", () => {
    expect(parseCategories("技术 / Go / 面试")).toEqual(["技术", "Go", "面试"]);
    expect(parseCategories(" 技术 / / Go ")).toEqual(["技术", "Go"]);
    expect(parseCategories("")).toEqual([]);
    expect(formatCategories(["技术", "Go"])).toBe("技术 / Go");
    expect(formatCategories([])).toBe("");
  });
});

describe("tag helpers", () => {
  it("adds trimmed tags without duplicates", () => {
    expect(addTag(["Go"], "  Rust ")).toEqual(["Go", "Rust"]);
    expect(addTag(["Go"], "Go")).toEqual(["Go"]);
    expect(addTag(["Go"], "   ")).toEqual(["Go"]);
  });

  it("removes only the named tag", () => {
    expect(removeTag(["Go", "Rust", "Go"], "Go")).toEqual(["Rust"]);
  });
});

describe("extraKeyProblem", () => {
  const existing = [{ key: "layout", raw: "post" }] as never[];
  it("accepts a fresh valid key", () => {
    expect(extraKeyProblem("toc_depth", existing)).toBe("");
    expect(extraKeyProblem("  subtitle ", existing)).toBe("");
  });
  it("rejects empty, malformed, known and duplicate keys", () => {
    expect(extraKeyProblem("", existing)).toBe("empty");
    expect(extraKeyProblem("  ", existing)).toBe("empty");
    expect(extraKeyProblem("a b", existing)).toBe("chars");
    expect(extraKeyProblem("a:b", existing)).toBe("chars");
    expect(extraKeyProblem("title", existing)).toBe("known");
    expect(extraKeyProblem("tags", existing)).toBe("known");
    expect(extraKeyProblem("Tags", existing)).toBe("known");
    expect(extraKeyProblem("Published", existing)).toBe("known");
    expect(extraKeyProblem("layout", existing)).toBe("duplicate");
    expect(extraKeyProblem("Layout", existing)).toBe("duplicate");
  });
});
