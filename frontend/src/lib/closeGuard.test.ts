import { describe, expect, it, vi } from "vitest";
import { flushAll, registerFlush } from "./closeGuard";

describe("flushAll", () => {
  it("runs registered flushes and stops on failure", async () => {
    const ok = vi.fn(async () => true);
    const offOk = registerFlush(ok);
    expect(await flushAll()).toBe(true);
    expect(ok).toHaveBeenCalledTimes(1);

    const bad = vi.fn(async () => false);
    const offBad = registerFlush(bad);
    expect(await flushAll()).toBe(false);

    offBad();
    offOk();
    expect(await flushAll()).toBe(true);
  });

  it("treats a thrown error as a failed flush", async () => {
    const off = registerFlush(async () => {
      throw new Error("boom");
    });
    expect(await flushAll()).toBe(false);
    off();
  });
});
