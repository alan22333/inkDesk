import { describe, expect, it } from "vitest";
import type { Paths } from "../../bindings/github.com/alan22333/inkdesk/internal/engine/models";
import type { FileChange } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import {
  diffIsStaged,
  diffLineKind,
  fileKind,
  formatCommitDate,
  hasUnstaged,
  postTitleFromPath,
  shortHash,
  suggestCommitMessage,
} from "./deploy";

const paths = {
  siteConfig: "_config.yml",
  sourceDir: "source",
  posts: "source/_posts",
  drafts: "source/_drafts",
  publicDir: "public",
  themeDir: "themes/next",
  themeConfig: "themes/next/_config.yml",
  scaffolds: "scaffolds",
  images: "source/images",
} as Paths;

function fc(partial: Partial<FileChange>): FileChange {
  return {
    path: "source/_posts/a.md",
    index: ".",
    work: "M",
    untracked: false,
    staged: false,
    added: 1,
    deleted: 0,
    ...partial,
  } as FileChange;
}

describe("fileKind", () => {
  it("maps porcelain letters", () => {
    expect(fileKind(fc({ untracked: true, index: "?", work: "?" }))).toBe("untracked");
    expect(fileKind(fc({ work: "M" }))).toBe("modified");
    expect(fileKind(fc({ index: "M", work: "." }))).toBe("modified");
    expect(fileKind(fc({ index: "A", work: "." }))).toBe("new");
    expect(fileKind(fc({ work: "D" }))).toBe("deleted");
    expect(fileKind(fc({ index: "D", work: "." }))).toBe("deleted");
    expect(fileKind(fc({ index: "R", work: "." }))).toBe("renamed");
    expect(fileKind(fc({ index: "U", work: "U" }))).toBe("conflict");
    expect(fileKind(fc({ work: "T" }))).toBe("typechange");
    expect(fileKind(fc({ index: "M", work: "M" }))).toBe("modified");
  });
});

describe("staging helpers", () => {
  it("detects unstaged changes", () => {
    expect(hasUnstaged(fc({ work: "M" }))).toBe(true);
    expect(hasUnstaged(fc({ work: "." }))).toBe(false);
    expect(hasUnstaged(fc({ untracked: true }))).toBe(true);
  });

  it("chooses the patch that matches where the changes are", () => {
    expect(diffIsStaged(fc({ work: "M" }))).toBe(false);
    expect(diffIsStaged(fc({ index: "M", work: "." }))).toBe(true);
    expect(diffIsStaged(fc({ untracked: true }))).toBe(false);
  });
});

describe("suggestCommitMessage", () => {
  it("returns empty for no files", () => {
    expect(suggestCommitMessage([], paths, "zh")).toBe("");
  });

  it("describes a new post", () => {
    expect(
      suggestCommitMessage(
        [fc({ path: "source/_posts/2025-12-28-Go并发.md", untracked: true, index: "?", work: "?" })],
        paths,
        "zh"
      )
    ).toBe("新增文章：2025-12-28-Go并发");
  });

  it("describes updated posts and config", () => {
    expect(
      suggestCommitMessage(
        [fc({ path: "source/_posts/a.md", work: "M" }), fc({ path: "_config.yml", work: "M" })],
        paths,
        "zh"
      )
    ).toBe("更新文章：a；更新站点配置");
  });

  it("distinguishes drafts and deleted posts", () => {
    expect(
      suggestCommitMessage([fc({ path: "source/_drafts/b.md", work: "D" })], paths, "zh")
    ).toBe("删除文章：b");
    expect(
      suggestCommitMessage([fc({ path: "source/_drafts/b.md", work: "M" })], paths, "zh")
    ).toBe("更新文章：b");
  });

  it("summarizes more than three posts", () => {
    const files = ["a", "b", "c", "d", "e"].map((n) =>
      fc({ path: `source/_posts/${n}.md`, untracked: true, index: "?", work: "?" })
    );
    expect(suggestCommitMessage(files, paths, "zh")).toBe("新增文章：a、b、c 等 5 篇");
  });

  it("describes theme and other files", () => {
    expect(
      suggestCommitMessage([fc({ path: "themes/next/_config.yml", work: "M" })], paths, "zh")
    ).toBe("更新主题配置");
    expect(
      suggestCommitMessage([fc({ path: "themes/next/layout/index.njk", work: "M" })], paths, "zh")
    ).toBe("更新主题配置");
    expect(suggestCommitMessage([fc({ path: ".gitignore", work: "M" })], paths, "zh")).toBe(
      "更新其他文件：.gitignore"
    );
    expect(
      suggestCommitMessage(
        [fc({ path: "a.txt", work: "M" }), fc({ path: "b.txt", work: "M" })],
        paths,
        "zh"
      )
    ).toBe("更新其他文件：a.txt、b.txt");
    expect(suggestCommitMessage([fc({ path: "old.txt", work: "D" })], paths, "zh")).toBe(
      "删除文件：old.txt"
    );
    const manyFiles = ["a", "b", "c", "d", "e"].map((n) =>
      fc({ path: `${n}.png`, untracked: true, index: "?", work: "?" })
    );
    expect(suggestCommitMessage(manyFiles, paths, "zh")).toBe(
      "新增文件：a.png、b.png、c.png 等 5 个文件"
    );
  });

  it("describes pages under source/", () => {
    expect(
      suggestCommitMessage(
        [fc({ path: "source/新的页面/index.md", untracked: true, index: "?", work: "?" })],
        paths,
        "zh"
      )
    ).toBe("新增页面：新的页面");
    expect(
      suggestCommitMessage([fc({ path: "source/about/index.md", work: "M" })], paths, "zh")
    ).toBe("更新页面：about");
    expect(
      suggestCommitMessage(
        [
          fc({ path: "source/_posts/a.md", work: "M" }),
          fc({ path: "source/about/index.md", work: "M" }),
          fc({ path: "_config.yml", work: "M" }),
        ],
        paths,
        "zh"
      )
    ).toBe("更新文章：a；更新页面：about；更新站点配置");
  });

  it("keeps non-Markdown assets under source/ out of the page category", () => {
    expect(
      suggestCommitMessage(
        [
          fc({ path: "source/新的页面/index.md", untracked: true, index: "?", work: "?" }),
          fc({ path: "source/images/2026/12/image.png", untracked: true, index: "?", work: "?" }),
        ],
        paths,
        "zh"
      )
    ).toBe("新增页面：新的页面；新增文件：image.png");
  });

  it("speaks English when asked", () => {
    const files = [
      fc({ path: "source/_posts/new-post.md", untracked: true, index: "?", work: "?" }),
      fc({ path: "_config.yml", work: "M" }),
    ];
    expect(suggestCommitMessage(files, paths, "en")).toBe(
      "Add post: new-post; Update site config"
    );
  });
});

describe("diff helpers", () => {
  it("classifies diff lines before header prefixes", () => {
    expect(diffLineKind("@@ -1,2 +1,3 @@")).toBe("hunk");
    expect(diffLineKind("+++ b/a.md")).toBe("meta");
    expect(diffLineKind("--- a/a.md")).toBe("meta");
    expect(diffLineKind("diff --git a/a.md b/a.md")).toBe("meta");
    expect(diffLineKind("+added")).toBe("add");
    expect(diffLineKind("-removed")).toBe("del");
    expect(diffLineKind(" context")).toBe("ctx");
  });

  it("formats hashes and commit dates", () => {
    expect(shortHash("0123456789abcdef")).toBe("0123456");
    expect(formatCommitDate("2025-12-28T14:16:39+08:00")).toBe("2025-12-28 14:16");
    expect(formatCommitDate("")).toBe("");
  });

  it("extracts post titles from paths", () => {
    expect(postTitleFromPath("source/_posts/你好.markdown")).toBe("你好");
    expect(postTitleFromPath("source/_posts/2025-01-01-hello.md")).toBe("2025-01-01-hello");
    expect(postTitleFromPath("source/新的页面/index.md")).toBe("新的页面");
  });
});
