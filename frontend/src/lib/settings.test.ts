import { describe, expect, it } from "vitest";
import { headersToMap, mapToHeaders } from "./settings";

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
