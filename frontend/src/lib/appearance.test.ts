import { describe, expect, it } from "vitest";
import { normalizeAppearance } from "./appearance";

describe("normalizeAppearance", () => {
  it("keeps the explicit modes and falls back to system", () => {
    expect(normalizeAppearance("light")).toBe("light");
    expect(normalizeAppearance("dark")).toBe("dark");
    expect(normalizeAppearance("system")).toBe("system");
    expect(normalizeAppearance("")).toBe("system");
    expect(normalizeAppearance(undefined)).toBe("system");
    expect(normalizeAppearance("sepia")).toBe("system");
  });
});
