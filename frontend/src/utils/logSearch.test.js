import { expect, test } from "vitest";
import { mergeResults } from "./logSearch";

const line = (container, second, text) => ({ container, line: `2026-01-01T00:00:0${second}.5Z ${text}` });

test("joins the lines of several hosts by time", () => {
  const result = mergeResults(
    [
      { host: "a", lines: [line("web", 1, "one"), line("web", 3, "three")], matched: 2, scanned: 10, partial: false, counts: { web: 2 }, failed: [] },
      { host: "b", lines: [line("web", 2, "two")], matched: 7, scanned: 5, partial: true, counts: { web: 7 }, failed: ["db"] },
      { host: "c", error: "no answer" },
    ],
    true,
  );
  expect(result.lines.map((l) => [l.host, l.message])).toEqual([["a", "one"], ["b", "two"], ["a", "three"]]);
  expect(result).toMatchObject({ matched: 9, scanned: 15, partial: true, counts: { "a/web": 2, "b/web": 7 }, problems: ["db on b", "c (no answer)"] });
});
