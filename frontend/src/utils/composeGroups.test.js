import { expect, it } from "vitest";
import { groupByProject } from "./composeGroups";

it("groups by project, with containers outside Compose last", () => {
  const groups = groupByProject([
    { id: "1", state: "running", cpu: 5, memory: 10 },
    { id: "2", compose_project: "shop", state: "running", cpu: 1, memory: 10 },
    { id: "3", compose_project: "blog", state: "exited", cpu: 9, memory: 9 },
    { id: "4", compose_project: "shop", state: "exited" },
  ]);
  expect(groups.map((g) => [g.project, g.containers.length, g.running, g.memory])).toEqual([
    ["blog", 1, 0, 0],
    ["shop", 2, 1, 10],
    ["", 1, 1, 10],
  ]);
});
