export interface AxisScale {
  /** Distance between grid lines. */
  step: number;
  /** Rounded axis maximum (a whole multiple of `step`). */
  max: number;
  /** Number of grid lines/value labels from `step` up to `max`. */
  ticks: number;
}

/**
 * Round an axis maximum up to a nice 1/2/5 × 10ⁿ step with roughly four intervals.
 * Integer scales (post or word counts) never use fractional steps, so the rendered
 * rounded labels stay distinct even when the data max is 1 or 2.
 */
export function niceAxis(maxValue: number, integer = true): AxisScale {
  const max = Math.max(1, maxValue);
  const rawStep = max / 4;
  const magnitude = Math.pow(10, Math.floor(Math.log10(rawStep)));
  const frac = rawStep / magnitude;
  const niceStep = (frac <= 1 ? 1 : frac <= 2 ? 2 : frac <= 5 ? 5 : 10) * magnitude;
  const step = integer ? Math.max(1, niceStep) : niceStep;
  const axisMax = Math.ceil(max / step) * step;
  const ticks = Math.max(1, Math.round(axisMax / step));
  return { step, max: axisMax, ticks };
}
