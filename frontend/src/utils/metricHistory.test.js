import { describe, expect, it } from "vitest";
import { averageOverTime, peakOf } from "./metricHistory";

const at = (minute, cpu) => ({ timestamp: new Date(Date.UTC(2026, 0, 1, 0, minute)).toISOString(), cpu });

describe("metric history", () => {
  it("weights points by time, so many live points do not dominate", () => {
    const points = [at(0, 10), at(60, 10), ...Array.from({ length: 60 }, (_, i) => at(61 + i, 50))];
    expect(averageOverTime(points, "cpu")).toBeCloseTo(30);
  });
  it("handles none and one", () => {
    expect(averageOverTime([], "cpu")).toBe(0);
    expect(averageOverTime([at(0, 7)], "cpu")).toBe(7);
  });
  it("uses the stored peak when there is one", () => {
    expect(peakOf({ cpu: 5, cpu_max: 90 }, "cpu")).toBe(90);
    expect(peakOf({ cpu: 5 }, "cpu")).toBe(5);
  });
});
