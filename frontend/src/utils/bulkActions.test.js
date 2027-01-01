import { afterEach, describe, expect, it } from "vitest";
import { bulkChoices, runBulk } from "./bulkActions";
import { sharedState } from "./sharedState";

const list = [
  { id: "a", state: "running" },
  { id: "b", state: "exited" },
  { id: "c", state: "running" },
];

afterEach(() => {
  sharedState.envStartPermission = false;
  sharedState.envStopPermission = false;
});

describe("bulkChoices", () => {
  it("offers only what the user and the host allow, for the containers it fits", () => {
    sharedState.envStartPermission = true;
    sharedState.envStopPermission = true;
    const choices = bulkChoices(list, { can_stop: true, can_delete: true });
    expect(choices.map((c) => [c.key, c.containers.map((x) => x.id)])).toEqual([["stop", ["a", "c"]]]);
  });
});

describe("runBulk", () => {
  it("goes on after a failure and reports it", async () => {
    const seen = [];
    const failed = await runBulk(list, "stop", (n) => seen.push(n), async (c) => {
      if (c.id === "b") throw new Error("busy");
    });
    expect(failed.map((f) => [f.container.id, f.reason])).toEqual([["b", "busy"]]);
    expect(seen).toEqual([1, 2, 3]);
  });
});
