import { expect, test } from "vitest";
import { addressOnHost, hostForRoute, hostState, pageOnHost } from "./hosts.js";

test("only host data goes to another host", () => {
  Object.assign(hostState, { local: "local", names: ["local", "nas"], active: "nas" });
  expect(addressOnHost("/api/containers/a%2Fb/logs?tail=5")).toEqual("/api/hosts/nas/containers/a%2Fb/logs?tail=5");
  expect(addressOnHost("/ws/logs/x")).toEqual("/ws/hosts/nas/logs/x");
  expect(addressOnHost("/api/admin/alerts")).toEqual("/api/hosts/nas/admin/alerts");
  for (const address of ["/api/user/me", "/api/token", "/api/admin/users?page=2", "/api/admin/hosts/1", "/api/hosts", "/api/system/general"]) {
    expect(addressOnHost(address)).toEqual(address);
  }
  expect(addressOnHost("/api/containers", "local")).toEqual("/api/containers");
});

test("the address decides the host, and an unknown one is ignored", () => {
  const state = { local: "local", names: ["local", "nas"], active: "nas" };
  expect(hostForRoute({}, state)).toEqual("nas");
  expect(hostForRoute({ host: "local" }, state)).toEqual("local");
  expect(hostForRoute({ host: "gone" }, { ...state, active: "gone" })).toEqual("local");
});

test("a link to another host keeps the rest of its query", () => {
  Object.assign(hostState, { active: "local" });
  expect(pageOnHost({ path: "/logs", query: { c: "1" } }, "nas")).toEqual({ path: "/logs", query: { c: "1", host: "nas" } });
  expect(pageOnHost("/containers/1", "local")).toEqual("/containers/1");
});
