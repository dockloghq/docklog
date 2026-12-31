import { expect, it } from "vitest";
import { containerItem, deploymentItem, pickItems, podItem, serviceItem } from "./dashboardItems";

const container = (state, status, more) => containerItem({ id: "1", name: "/web", state, status, ...more });
const said = ({ level, title, text }) => [level, title, text];

it("says what is wrong with a container, and leaves deliberate stops alone", () => {
  expect(said(container("running", "Up 2 days (healthy)", { health: "healthy" }))).toEqual(["ok", "Running", "Up 2 days"]);
  expect(said(container("running", "Up 2 days (unhealthy)", { health: "unhealthy" }))).toEqual(["warn", "Unhealthy", "Unhealthy"]);
  expect(said(container("exited", "Exited (1) 3 hours ago"))).toEqual(["bad", "Stopped", "Exit code 1, 3 hours ago"]);
  expect(said(container("exited", "Exited (1) About a minute ago"))).toEqual(["bad", "Stopped", "Exit code 1, about a minute ago"]);
  expect(said(container("exited", "Exited (137) 1 second ago"))).toEqual(["bad", "Stopped", "Exit code 137, 1 second ago"]);
  expect(said(container("exited", "Exited (0) 3 hours ago"))).toEqual(["off", "Stopped", "3 hours ago"]);
  expect(said(container("exited", "Exited (143) 3 hours ago"))).toEqual(["off", "Stopped", "3 hours ago"]);
  expect(said(container("restarting", "Restarting (2) 5 seconds ago"))).toEqual(["bad", "Restarting", "Exit code 2"]);
  expect(said(container("created", "Created"))).toEqual(["off", "Created", ""]);
  expect(container("exited", "Exited (1) 3 hours ago", { cpu: 5 })).toMatchObject({ name: "web", usage: false, cpu: null, action: "start" });
});

it("compares running with wanted replicas", () => {
  expect(said(serviceItem({ id: "s", name: "api", running: 1, replicas: 3 }))).toEqual(["warn", "1 of 3", "replicas running"]);
  expect(said(serviceItem({ id: "s", name: "api", running: 0, replicas: 3 }))).toEqual(["bad", "0 of 3", "replicas running"]);
  expect(said(serviceItem({ id: "s", name: "api", running: 0, replicas: 0 }))).toEqual(["off", "Stopped", "Scaled to 0"]);
  expect(said(deploymentItem({ namespace: "a", name: "b", ready: 2, replicas: 2 }))).toEqual(["ok", "2 of 2", "replicas running"]);
});

it("reads the state of a pod", () => {
  const pod = (more) => said(podItem({ namespace: "a", name: "b", ...more }));
  expect(pod({ phase: "Running", ready: "1/1", status: "Running" })).toEqual(["ok", "Running", "1 of 1 ready"]);
  expect(pod({ phase: "Running", ready: "0/1", status: "CrashLoopBackOff" })).toEqual(["bad", "CrashLoopBackOff", "0 of 1 ready"]);
  expect(pod({ phase: "Running", ready: "1/2", status: "Running" })).toEqual(["warn", "Not ready", "1 of 2 ready"]);
  expect(pod({ phase: "Pending", ready: "0/1", status: "ContainerCreating" })).toEqual(["warn", "ContainerCreating", "0 of 1 ready"]);
  expect(pod({ phase: "Succeeded", ready: "0/1", status: "Succeeded" })).toEqual(["off", "Completed", ""]);
});

it("shows ten at most, problems first, then the busiest", () => {
  const rows = Array.from({ length: 12 }, (_, i) => ({ name: `c${i}`, level: "ok", cpu: i }));
  const items = [{ name: "off", level: "off" }, ...rows, { name: "slow", level: "warn" }, { name: "down", level: "bad" }];
  const names = (filter) => pickItems(items, filter).shown.map((item) => item.name);

  expect(names("all")).toEqual(["down", "slow", "c11", "c10", "c9", "c8", "c7", "c6", "c5", "c4"]);
  expect(names("running")).toHaveLength(10);
  expect(names("degraded")).toEqual(["slow"]);
  expect(names("stopped")).toEqual(["down", "off"]);
  expect(pickItems(items).total).toBe(15);
  expect(pickItems(items, "running").total).toBe(12);
});
