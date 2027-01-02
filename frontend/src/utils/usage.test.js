import { describe, expect, it } from "vitest";
import { usageLevel, usedOfTotal } from "./usage";

describe("usageLevel", () => {
  it("warns from 75% and is a danger from 90%", () => {
    expect([0, 74.9, 75, 89.9, 90, 100].map(usageLevel)).toEqual([
      "normal", "normal", "warning", "warning", "danger", "danger",
    ]);
  });
});

describe("usedOfTotal", () => {
  const GB = 1024 ** 3;
  it("names a shared unit once", () => {
    expect(usedOfTotal(5.17 * GB, 11.56 * GB)).toBe("5.17 of 11.56 GB");
  });
  it("names both units when they differ", () => {
    expect(usedOfTotal(0.5 * GB, 11.56 * GB)).toBe("512 MB of 11.56 GB");
  });
});
