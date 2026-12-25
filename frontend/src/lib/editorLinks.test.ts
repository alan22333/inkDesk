import { describe, expect, it } from "vitest";
import {
  formatPostLink,
  matchWikiLinkQuery,
  normalizeSegments,
  resolvePostLink,
  siteUrlPath,
} from "./editorLinks";

const posts = [
  { path: "source/_posts/hello.md", title: "Hello", url: "/2025/01/02/hello/" },
  { path: "source/_posts/go-intro.md", title: "Go 入门", url: "/2024/05/06/go-intro/" },
  { path: "source/_posts/agent面经1.md", title: "agent面经1", url: "/2026/03/22/agent面经1/" },
  { path: "source/about/index.md", title: "About", url: "/about/" },
];

describe("editor link helpers", () => {
  it("escapes titles and wraps paths in Markdown links", () => {
    expect(formatPostLink("Go 入门", "/2024/05/06/go-intro/")).toBe("[Go 入门](/2024/05/06/go-intro/)");
    expect(formatPostLink("A [b] c", "x.md")).toBe("[A \\[b\\] c](x.md)");
    expect(formatPostLink("line\nbreak", "x.md")).toBe("[line break](x.md)");
  });

  it("normalises paths and site URLs", () => {
    expect(normalizeSegments("source/_posts/../_drafts/a.md")).toBe("source/_drafts/a.md");
    expect(normalizeSegments("./a/./b")).toBe("a/b");
    expect(siteUrlPath("https://blog.example/2025/01/02/hello/#top")).toBe("/2025/01/02/hello");
    expect(siteUrlPath("/")).toBe("/");
  });

  it("resolves file-relative and URL-based internal links", () => {
    expect(resolvePostLink("./go-intro.md", "source/_posts/hello.md", posts)?.path).toBe(
      "source/_posts/go-intro.md"
    );
    expect(resolvePostLink("../_drafts/x.md", "source/_posts/hello.md", posts)).toBeNull();
    expect(resolvePostLink("/2025/01/02/hello/", "source/_posts/go-intro.md", posts)?.path).toBe(
      "source/_posts/hello.md"
    );
    expect(
      resolvePostLink("https://blog.example/2024/05/06/go-intro/", "source/about/index.md", posts)
    ).toBeNull(); // absolute URLs are treated as external
    expect(resolvePostLink("/about/", "source/_posts/hello.md", posts)?.path).toBe(
      "source/about/index.md"
    );
    expect(
      resolvePostLink("/2026/03/22/agent%E9%9D%A2%E7%BB%8F1/", "source/_posts/hello.md", posts)
        ?.path
    ).toBe("source/_posts/agent面经1.md");
    expect(
      resolvePostLink("./agent%E9%9D%A2%E7%BB%8F1.md", "source/_posts/hello.md", posts)?.path
    ).toBe("source/_posts/agent面经1.md");
    expect(resolvePostLink("#section", "source/_posts/hello.md", posts)).toBeNull();
    expect(resolvePostLink("/missing/", "source/_posts/hello.md", posts)).toBeNull();
  });

  it("finds a wiki link being typed", () => {
    expect(matchWikiLinkQuery("hello [[Go")).toEqual({ query: "Go", start: 6 });
    expect(matchWikiLinkQuery("[[")).toEqual({ query: "", start: 0 });
    expect(matchWikiLinkQuery("plain text")).toBeNull();
    expect(matchWikiLinkQuery("[[done]] ")).toBeNull();
    expect(matchWikiLinkQuery("a [[one\n[[two")).toEqual({ query: "two", start: 8 });
  });
});
