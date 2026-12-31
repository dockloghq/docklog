import { describe, expect, it } from "vitest";
import { emptyFilter, lineMatcher, logLevel, searchParams } from "./logFilter";

const now = Date.parse("2026-12-31T12:00:00Z");
const line = (message, timestamp = "2026-12-31T11:59:00Z") => ({ message, timestamp: new Date(timestamp) });
const matches = (filter, value) => lineMatcher({ ...emptyFilter(), ...filter }, now)(value);

describe("log filter", () => {
  it("treats text literally unless regex is on", () => {
    expect(matches({ text: "a.c" }, line("abc"))).toBe(false);
    expect(matches({ text: "a.c", regex: true }, line("ABC"))).toBe(true);
    expect(matches({ text: "abc", caseSensitive: true }, line("ABC"))).toBe(false);
  });

  it("matches nothing for an unfinished expression", () => {
    expect(matches({ text: "(", regex: true }, line("("))).toBe(false);
  });

  it("reads levels from whole words, through terminal colours", () => {
    expect(logLevel("java.lang.NullPointerException: x")).toBe("error");
    expect(logLevel("terrain loaded")).toBe("info");
    expect(matches({ level: "error" }, line("\u001b[31mERROR\u001b[0m boom"))).toBe(true);
  });

  it("applies the time range and sends it to the server", () => {
    expect(matches({ range: "15m" }, line("x", "2026-12-31T11:00:00Z"))).toBe(false);
    expect(searchParams({ ...emptyFilter(), text: "a b", range: "1h" }, now).toString()).toBe(
      "q=a+b&since=2026-12-31T11%3A00%3A00.000Z",
    );
  });
});
