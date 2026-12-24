import { describe, expect, it } from "vitest";
import { countWords, readingMinutes } from "./words";

describe("word count", () => {
  it("counts CJK characters and latin words", () => {
    expect(countWords("你好 world hello")).toBe(4);
    expect(countWords("Go 语言 3.0")).toBe(5);
    expect(countWords("")).toBe(0);
  });

  it("gives a reading time of at least one minute", () => {
    expect(readingMinutes(0)).toBe(1);
    expect(readingMinutes(301)).toBe(2);
  });
});
