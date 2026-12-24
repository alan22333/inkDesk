import { describe, expect, it } from "vitest";
import { headersToMap, imageDirFor, imageSettingsKey, mapToHeaders } from "./settings";

describe("header helpers", () => {
  it("parses Key: Value lines", () => {
    expect(
      headersToMap("Authorization: Bearer abc\nX-Custom: a:b\n\n# comment\nbad-line\n: novalue")
    ).toEqual({
      Authorization: "Bearer abc",
      "X-Custom": "a:b",
    });
  });

  it("ignores blank input", () => {
    expect(headersToMap("")).toEqual({});
    expect(headersToMap("  \n\n")).toEqual({});
  });

  it("formats a map back to lines and parses it again", () => {
    const map = { Authorization: "Bearer abc", "X-Token": "123" };
    const text = mapToHeaders(map);
    expect(text).toBe("Authorization: Bearer abc\nX-Token: 123");
    expect(headersToMap(text)).toEqual(map);
    expect(mapToHeaders(undefined)).toBe("");
  });
});

describe("image settings helpers", () => {
  it("computes the image folder per engine", () => {
    expect(imageDirFor("hexo", "source", "images")).toBe("source/images");
    expect(imageDirFor("hexo", "blog", "uploads")).toBe("blog/uploads");
    expect(imageDirFor("hugo", "content", "images")).toBe("static/images");
    expect(imageDirFor("docusaurus", "", "images")).toBe("static/images");
    expect(imageDirFor("jekyll", ".", "images")).toBe("images");
    expect(imageDirFor("jekyll", "src", "images")).toBe("src/images");
    expect(imageDirFor("vitepress", "docs", "images")).toBe("docs/public/images");
    expect(imageDirFor("vitepress", ".", "images")).toBe("public/images");
    expect(imageDirFor("astro", "src", "images")).toBe("public/images");
    expect(imageDirFor("eleventy", "src", "images")).toBe("images");
    expect(imageDirFor(undefined, "", "")).toBe("source/images");
  });

  it("compares image settings regardless of header order and defaults", () => {
    const base = {
      provider: "local",
      localDir: "images",
      http: { endpoint: "", field: "file", headers: {}, urlPath: "url" },
    };
    const edited = {
      provider: "http",
      localDir: "images",
      http: {
        endpoint: " https://x/upload ",
        field: "",
        headers: { B: "2", A: "1" },
        urlPath: "",
      },
    };
    const reordered = {
      provider: "http",
      localDir: "images",
      http: {
        endpoint: "https://x/upload",
        field: "file",
        headers: { A: "1", B: "2" },
        urlPath: "url",
      },
    };
    expect(imageSettingsKey(edited)).toBe(imageSettingsKey(reordered));
    expect(imageSettingsKey(base)).not.toBe(imageSettingsKey(edited));
  });
});
