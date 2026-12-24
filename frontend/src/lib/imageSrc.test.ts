import { describe, expect, it } from "vitest";
import { shouldResolveImageSrc } from "./imageSrc";

describe("shouldResolveImageSrc", () => {
  it("resolves site- and post-relative paths", () => {
    expect(shouldResolveImageSrc("/images/2026/12/pic.png")).toBe(true);
    expect(shouldResolveImageSrc("/assets/logo.png?v=1")).toBe(true);
    expect(shouldResolveImageSrc("./pic.png")).toBe(true);
    expect(shouldResolveImageSrc("pic.png")).toBe(true);
    expect(shouldResolveImageSrc("../shared/pic.png")).toBe(true);
  });

  it("leaves URLs the WebView can fetch itself", () => {
    expect(shouldResolveImageSrc("//cdn.example.com/pic.png")).toBe(false);
    expect(shouldResolveImageSrc("https://example.com/pic.png")).toBe(false);
    expect(shouldResolveImageSrc("data:image/png;base64,AAAA")).toBe(false);
    expect(shouldResolveImageSrc("#fragment")).toBe(false);
    expect(shouldResolveImageSrc("")).toBe(false);
  });
});
