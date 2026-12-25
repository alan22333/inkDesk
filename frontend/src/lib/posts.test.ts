import { describe, expect, it } from "vitest";
import type { PostSummary } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import {
  allCategories,
  allTags,
  categoryCounts,
  categoryPath,
  filterPosts,
  postStatus,
  sortPosts,
  tagCounts,
} from "./posts";

function p(partial: Partial<PostSummary>): PostSummary {
  return {
    path: "source/_posts/x.md",
    title: "",
    date: "",
    tags: [],
    categories: [],
    draft: false,
    published: null,
    toc: null,
    words: 0,
    excerpt: "",
    size: 0,
    modTime: 0,
    url: "",
    warnings: [],
    broken: "",
    ...partial,
  } as PostSummary;
}

const posts: PostSummary[] = [
  p({
    path: "source/_posts/a.md",
    title: "Go 语言入门",
    date: "2025-01-02 10:00:00",
    tags: ["Go", "入门"],
    categories: ["技术", "Go"],
    excerpt: "讲讲 goroutine",
    modTime: 100,
  }),
  p({
    path: "source/_posts/b.md",
    title: "年终总结",
    date: "2025-12-31 23:00:00",
    tags: ["生活"],
    categories: ["随笔"],
    modTime: 300,
  }),
  p({
    path: "source/_drafts/c.md",
    title: "草稿：TypeScript 笔记",
    date: "2025-06-01 08:00:00",
    tags: ["Go", "TS"],
    categories: ["技术", "Go", "面试"],
    draft: true,
    modTime: 200,
  }),
  p({
    path: "source/_posts/d.md",
    title: "隐藏的文章",
    date: "",
    tags: [],
    categories: ["技术"],
    published: false,
    modTime: 50,
  }),
];

describe("postStatus", () => {
  it("classifies draft, unpublished and published", () => {
    expect(postStatus(posts[0])).toBe("published");
    expect(postStatus(posts[2])).toBe("draft");
    expect(postStatus(posts[3])).toBe("unpublished");
  });
});

describe("filterPosts", () => {
  it("returns everything by default", () => {
    expect(filterPosts(posts, {})).toHaveLength(4);
    expect(filterPosts(posts, { status: "all" })).toHaveLength(4);
  });

  it("filters by status", () => {
    expect(filterPosts(posts, { status: "draft" }).map((x) => x.path)).toEqual([
      "source/_drafts/c.md",
    ]);
    expect(filterPosts(posts, { status: "unpublished" }).map((x) => x.path)).toEqual([
      "source/_posts/d.md",
    ]);
    expect(filterPosts(posts, { status: "published" })).toHaveLength(2);
  });

  it("filters categories including sub-paths", () => {
    expect(filterPosts(posts, { category: "技术" })).toHaveLength(3);
    expect(filterPosts(posts, { category: "技术 / Go" }).map((x) => x.path)).toEqual([
      "source/_posts/a.md",
      "source/_drafts/c.md",
    ]);
    expect(filterPosts(posts, { category: "技术 / Go / 面试" })).toHaveLength(1);
    expect(filterPosts(posts, { category: "不存在" })).toHaveLength(0);
  });

  it("filters tags", () => {
    expect(filterPosts(posts, { tag: "Go" })).toHaveLength(2);
    expect(filterPosts(posts, { tag: "TS" })).toHaveLength(1);
  });

  it("searches title, excerpt, tags and categories with multiple words", () => {
    expect(filterPosts(posts, { query: "go" }).map((x) => x.path)).toEqual([
      "source/_posts/a.md",
      "source/_drafts/c.md",
    ]);
    expect(filterPosts(posts, { query: "goroutine" })).toHaveLength(1);
    expect(filterPosts(posts, { query: "go 入门" })).toHaveLength(1);
    expect(filterPosts(posts, { query: "随笔" })).toHaveLength(1);
    expect(filterPosts(posts, { query: "不存在" })).toHaveLength(0);
  });

  it("includes posts whose body matched the query", () => {
    expect(filterPosts(posts, { query: "xylophone" })).toHaveLength(0);
    const bodyMatches = new Set(["source/_posts/b.md"]);
    expect(filterPosts(posts, { query: "xylophone", bodyMatches }).map((x) => x.path)).toEqual([
      "source/_posts/b.md",
    ]);
    // Metadata matches still count alongside body matches.
    expect(
      filterPosts(posts, { query: "go", bodyMatches }).map((x) => x.path)
    ).toEqual(["source/_posts/a.md", "source/_posts/b.md", "source/_drafts/c.md"]);
    // Status filters still apply to body matches.
    expect(
      filterPosts(posts, { query: "xylophone", status: "draft", bodyMatches }).length
    ).toBe(0);
  });

  it("combines filters", () => {
    expect(filterPosts(posts, { status: "published", tag: "Go" })).toHaveLength(1);
    expect(filterPosts(posts, { category: "技术", query: "总结" })).toHaveLength(0);
  });
});

describe("sortPosts", () => {
  it("sorts by date descending with undated posts last", () => {
    expect(sortPosts(posts, "date_desc").map((x) => x.path)).toEqual([
      "source/_posts/b.md",
      "source/_drafts/c.md",
      "source/_posts/a.md",
      "source/_posts/d.md",
    ]);
  });

  it("sorts by date ascending with undated posts last", () => {
    expect(sortPosts(posts, "date_asc").map((x) => x.path)).toEqual([
      "source/_posts/a.md",
      "source/_drafts/c.md",
      "source/_posts/b.md",
      "source/_posts/d.md",
    ]);
  });

  it("sorts by title and modification time without mutating input", () => {
    const byMod = sortPosts(posts, "modTime").map((x) => x.path);
    expect(byMod[0]).toBe("source/_posts/b.md");
    expect(byMod[3]).toBe("source/_posts/d.md");
    const byTitle = sortPosts(posts, "title");
    expect(byTitle.map((x) => x.title)).toEqual([
      "草稿：TypeScript 笔记",
      "年终总结",
      "隐藏的文章",
      "Go 语言入门",
    ]);
    expect(posts[0].path).toBe("source/_posts/a.md");
  });
});

describe("categories and tags", () => {
  it("lists category chains with prefixes", () => {
    expect(allCategories(posts)).toEqual(["技术", "技术 / Go", "技术 / Go / 面试", "随笔"]);
  });

  it("lists distinct tags", () => {
    expect(allTags(posts)).toEqual(["入门", "生活", "Go", "TS"]);
  });

  it("formats a category path", () => {
    expect(categoryPath(posts[2])).toBe("技术 / Go / 面试");
    expect(categoryPath(posts[3])).toBe("技术");
  });

  it("counts posts per category chain and per tag", () => {
    expect(categoryCounts(posts)).toEqual({
      技术: 3,
      "技术 / Go": 2,
      "技术 / Go / 面试": 1,
      随笔: 1,
    });
    expect(tagCounts(posts)).toEqual({ Go: 2, 入门: 1, 生活: 1, TS: 1 });
  });

  it("derives facet counts that stay consistent with other active filters", () => {
    const drafts = filterPosts(posts, { status: "draft" });
    expect(categoryCounts(drafts)).toEqual({
      技术: 1,
      "技术 / Go": 1,
      "技术 / Go / 面试": 1,
    });
    expect(tagCounts(drafts)).toEqual({ Go: 1, TS: 1 });

    const inGo = filterPosts(posts, { category: "技术 / Go" });
    expect(tagCounts(inGo)).toEqual({ Go: 2, 入门: 1, TS: 1 });
    expect(categoryCounts(inGo)).toEqual({ 技术: 2, "技术 / Go": 2, "技术 / Go / 面试": 1 });
  });
});
