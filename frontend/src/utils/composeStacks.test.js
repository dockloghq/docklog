import { expect, test } from "vitest";
import { buildStacks, searchStacks } from "./composeStacks";

const c = (name, project, host, extra = {}) => ({ id: name + host, name, image: "nginx", state: "running", compose_project: project, host, ...extra });

test("keeps projects of the same name on two hosts apart", () => {
  const stacks = buildStacks([c("a", "shop", "one"), c("b", "shop", "two"), c("solo", "", "one")], { one: ["shop", "new"], two: [] });
  expect(stacks.map((s) => [s.title, s.host, s.own, s.containers.length])).toEqual([
    ["new", "one", true, 0],
    ["shop", "one", true, 1],
    ["shop", "two", false, 1],
    ["Standalone Containers", "one", false, 1],
  ]);
});

test("names the files of the project", () => {
  const [stack] = buildStacks([c("a", "shop", "one", { compose_dir: "/srv/shop", compose_files: "/srv/shop/a.yml,/srv/shop/b.yml" })]);
  expect([stack.workingDir, stack.configFile]).toEqual(["/srv/shop", "a.yml, b.yml"]);
});

test("a search hides rows but not what the buttons act on", () => {
  const [stack] = searchStacks(buildStacks([c("web", "shop", "one"), c("db", "shop", "one", { image: "postgres" })]), "Postgres");
  expect(stack.shown.map((x) => x.name)).toEqual(["db"]);
  expect(stack.containers).toHaveLength(2);
  expect(searchStacks([stack], "nothing")).toEqual([]);
});
