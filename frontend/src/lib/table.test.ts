import { describe, expect, it } from "vitest";
import { findTableAround, serializeTable } from "./table";

describe("markdown table helpers", () => {
  it("serializes a grid and parses it back", () => {
    const md = serializeTable([
      ["Name", "Value"],
      ["a|b", "1"],
      ["c", ""],
    ]);
    const lines = md.split("\n");
    expect(lines[0]).toBe("| Name | Value |");
    expect(lines[1]).toBe("| --- | --- |");
    const block = findTableAround(["intro", ...lines, "outro"], 2);
    expect(block).not.toBeNull();
    expect(block?.startLine).toBe(1);
    expect(block?.endLine).toBe(4);
    expect(block?.rows).toEqual([
      ["Name", "Value"],
      ["a|b", "1"],
      ["c", ""],
    ]);
  });

  it("returns null outside tables", () => {
    expect(findTableAround(["hello", "world"], 0)).toBeNull();
  });
});
