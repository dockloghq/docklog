import { describe, expect, it } from "vitest";
import { createStreamLabels } from "./logStreams";

describe("createStreamLabels", () => {
  it("takes the mark off a line and remembers its stream", () => {
    const labels = createStreamLabels();
    expect(labels.read("\u0002boom\n")).toBe("boom\n");
    expect(labels.read("\u0001an error was fixed")).toBe("an error was fixed");
    expect(labels.get("boom")).toBe("STDERR");
    expect(labels.get("an error was fixed")).toBe("STDOUT");
  });

  it("gives no label to lines of unknown origin", () => {
    const labels = createStreamLabels();
    expect(labels.read("plain")).toBe("plain");
    expect(labels.get("plain")).toBeUndefined();
  });

  it("forgets lines that are no longer shown", () => {
    const labels = createStreamLabels();
    for (const line of ["a", "b", "c"]) labels.read(`\u0001${line}`);
    labels.keepOnly(["c"]);
    expect(labels.get("a")).toBeUndefined();
    expect(labels.get("c")).toBe("STDOUT");
  });
});
