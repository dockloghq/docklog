import { expect, test } from "vitest";
import { agentPort, agentSetup, newSecret } from "./agentSetup.js";

test("the agent setup follows the form", () => {
  const { compose, command } = agentSetup({ address: "http://10.0.0.5:9000", secret: "s3cret", version: "1.2.0", allowed: ["shell", "start"] });
  for (const text of [compose, command]) {
    expect(text).toContain("aimldev/docklog:latest-agent");
    expect(text).toContain("DOCKLOG_AGENT_SECRET=s3cret");
    expect(text).toContain("9000:8000");
    expect(text).toContain("ALLOW_SHELL=true");
    expect(text).not.toContain("ALLOW_STOP");
  }
  expect(agentSetup({ secret: "x", version: "beta1.3.0" }).command).toContain("aimldev/docklog:beta-agent docklog agent-only");
});

test("the port comes from the address", () => {
  expect(agentPort("http://nas:8080")).toEqual("8080");
  expect(agentPort("http://nas")).toEqual("80");
  expect(agentPort("https://docklog.example.com")).toEqual("8000");
  expect(agentPort("nas")).toEqual("8000");
});

test("secrets are long and never the same", () => {
  expect(newSecret()).toMatch(/^[0-9a-f]{64}$/);
  expect(newSecret()).not.toEqual(newSecret());
});
