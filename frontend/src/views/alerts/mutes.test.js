import { describe, expect, it } from "vitest";
import { describeMute, muteTimes } from "./mutes";

const now = Date.UTC(2027, 0, 1, 10);

describe("mutes", () => {
  it("turns a length or two dates into times", () => {
    expect(muteTimes(60, "", "", now)).toEqual({ starts_at: 0, ends_at: now / 1000 + 3600 });
    expect(muteTimes(0, "", "", now)).toEqual({ starts_at: 0, ends_at: 0 });
    const custom = muteTimes("custom", "2027-01-02T10:00", "2027-01-02T12:00");
    expect(custom.ends_at - custom.starts_at).toBe(7200);
  });

  it("says when a mute starts only if that is still to come", () => {
    expect(describeMute({ starts_at: now / 1000 - 5, ends_at: 0 }, now)).toBe("Muted until you unmute it");
    expect(describeMute({ starts_at: now / 1000 + 60, ends_at: 0 }, now)).toMatch(/^Muted from .+ until you unmute it$/);
  });
});
