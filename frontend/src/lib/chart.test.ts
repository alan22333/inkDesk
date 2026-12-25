import { describe, expect, it } from "vitest";
import { niceAxis } from "./chart";

describe("niceAxis", () => {
  it("never uses fractional steps for small integer maxima", () => {
    expect(niceAxis(1)).toEqual({ step: 1, max: 1, ticks: 1 });
    expect(niceAxis(2)).toEqual({ step: 1, max: 2, ticks: 2 });
    expect(niceAxis(3)).toEqual({ step: 1, max: 3, ticks: 3 });
    expect(niceAxis(0)).toEqual({ step: 1, max: 1, ticks: 1 });
  });

  it("rounds larger maxima up to 1/2/5 steps", () => {
    expect(niceAxis(63)).toEqual({ step: 20, max: 80, ticks: 4 });
    expect(niceAxis(86)).toEqual({ step: 50, max: 100, ticks: 2 });
    expect(niceAxis(1234)).toEqual({ step: 500, max: 1500, ticks: 3 });
  });

  it("renders unique integer labels for every count from 1 to 500", () => {
    for (let max = 1; max <= 500; max++) {
      const axis = niceAxis(max);
      expect(axis.step).toBeGreaterThanOrEqual(1);
      expect(Number.isInteger(axis.step)).toBe(true);
      expect(axis.max).toBeGreaterThanOrEqual(max);
      expect(axis.ticks * axis.step).toBe(axis.max);
      const labels = Array.from({ length: axis.ticks }, (_, i) =>
        Math.round((axis.max * (i + 1)) / axis.ticks)
      );
      expect(new Set(labels).size).toBe(axis.ticks);
    }
  });

  it("can still produce fractional steps when integer scale is not requested", () => {
    expect(niceAxis(2, false)).toEqual({ step: 0.5, max: 2, ticks: 4 });
  });
});
