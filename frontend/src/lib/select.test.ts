import { describe, expect, it } from "vitest";
import {
  filterSelectOptions,
  findByPrefix,
  initialActiveIndex,
  moveActiveIndex,
} from "./select";

const options = [
  { value: "", label: "全部分类" },
  { value: "tech", label: "技术" },
  { value: "go", label: "技术 / Go" },
  { value: "essay", label: "随笔" },
];

describe("select helpers", () => {
  it("pins the all option and filters by case-insensitive substring", () => {
    expect(filterSelectOptions(options, "").map((o) => o.value)).toEqual([
      "",
      "tech",
      "go",
      "essay",
    ]);
    expect(filterSelectOptions(options, "技术").map((o) => o.value)).toEqual(["", "tech", "go"]);
    expect(filterSelectOptions(options, "  GO ").map((o) => o.value)).toEqual(["", "go"]);
    expect(filterSelectOptions(options, "missing").map((o) => o.value)).toEqual([""]);
  });

  it("wraps keyboard movement and handles an empty list", () => {
    expect(moveActiveIndex(0, 4, "down")).toBe(1);
    expect(moveActiveIndex(3, 4, "down")).toBe(0);
    expect(moveActiveIndex(0, 4, "up")).toBe(3);
    expect(moveActiveIndex(-1, 4, "down")).toBe(0);
    expect(moveActiveIndex(-1, 4, "up")).toBe(3);
    expect(moveActiveIndex(2, 4, "home")).toBe(0);
    expect(moveActiveIndex(2, 4, "end")).toBe(3);
    expect(moveActiveIndex(0, 0, "down")).toBe(-1);
  });

  it("finds the next label starting with the typed prefix", () => {
    expect(findByPrefix(options, "技", 0)).toBe(1);
    expect(findByPrefix(options, "全", 2)).toBe(0);
    expect(findByPrefix(options, "no", 0)).toBe(-1);
    expect(findByPrefix(options, "", 0)).toBe(-1);
    expect(findByPrefix(options, "随", 0)).toBe(3);
    expect(findByPrefix([], "a", 0)).toBe(-1);
  });

  it("highlights the current value when idle and the first match while searching", () => {
    const visible = filterSelectOptions(options, "");
    expect(initialActiveIndex(visible, "", "")).toBe(0);
    expect(initialActiveIndex(visible, "", "go")).toBe(2);
    expect(initialActiveIndex(visible, "", "missing")).toBe(0);

    const matches = filterSelectOptions(options, "技术");
    expect(initialActiveIndex(matches, "技术", "")).toBe(1);
    expect(initialActiveIndex(matches, "  技术 ", "essay")).toBe(1);

    const noMatch = filterSelectOptions(options, "zzz");
    expect(noMatch.map((o) => o.value)).toEqual([""]);
    expect(initialActiveIndex(noMatch, "zzz", "")).toBe(-1);
    expect(initialActiveIndex([], "", "")).toBe(-1);
  });
});
