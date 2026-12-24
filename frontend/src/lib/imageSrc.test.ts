import { describe, expect, it } from "vitest";
import { shouldResolveImageSrc } from "./imageSrc";

describe("shouldResolveImageSrc", () => {
  it("resolves site-relative paths only", () => {
    expect(shouldResolveImageSrc("/images/2026/12/pic.png")).toBe(true);
    expect(shouldResolveImageSrc("/assets/logo.png?v=1")).toBe(true);
    expect(shouldResolveImageSrc("//cdn.example.com/pic.png")).toBe(false);
    expect(shouldResolveImageSrc("https://example.com/pic.png")).toBe(false);
    expect(shouldResolveImageSrc("data:image/png;base64,AAAA")).toBe(false);
    expect(shouldResolveImageSrc("images/pic.png")).toBe(false);
    expect(shouldResolveImageSrc("")).toBe(false);
  });
});
