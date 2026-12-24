import { describe, expect, it } from "vitest";
import { platformFromUA } from "./platform";

describe("platformFromUA", () => {
  it("recognises Windows, macOS and Linux user agents", () => {
    expect(platformFromUA("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Edg/130")).toBe("windows");
    expect(platformFromUA("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)")).toBe("mac");
    expect(platformFromUA("Mozilla/5.0 (X11; Linux x86_64)")).toBe("linux");
    expect(platformFromUA("")).toBe("other");
  });
});
