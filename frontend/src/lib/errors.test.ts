import { describe, expect, it } from "vitest";
import { en } from "../locales/en";
import { zh } from "../locales/zh";
import { localizeError } from "./errors";

const dict = { en, zh } as Record<string, Record<string, string>>;
function makeT(lang: string) {
  return (key: string) => dict[lang]?.[key] ?? key;
}

describe("localizeError", () => {
  it("translates known error codes and keyed hints in English", () => {
    const info = { code: "git.auth", message: "git push: exit status 1", hint: "git.auth" };
    const out = localizeError(info, makeT("en"), "en");
    expect(out.message).toBe("Remote authentication failed.");
    expect(out.hint).toContain("SSH key");
  });

  it("falls back to the original message for unknown codes", () => {
    const info = { code: "unknown.code", message: "原始错误", hint: "原始提示" };
    const out = localizeError(info, makeT("en"), "en");
    expect(out.message).toBe("原始错误");
    expect(out.hint).toBe("");
  });

  it("keeps Chinese messages in Chinese and still translates keyed hints", () => {
    const info = { code: "preview.start", message: "预览没有启动", hint: "preview.start" };
    const out = localizeError(info, makeT("zh"), "zh");
    expect(out.message).toBe("预览没有启动");
    expect(out.hint).toContain("依赖");
  });
});
