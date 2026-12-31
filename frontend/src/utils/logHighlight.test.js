import { describe, expect, it } from "vitest";
import { highlightLog } from "./logHighlight";

describe("highlightLog", () => {
  it("escapes HTML in log text", () => {
    expect(highlightLog('<img src=x onerror="1">')).not.toContain("<img");
  });

  it("marks a search hit without matching its own tags", () => {
    expect(highlightLog("a span here", /span/gi)).toBe('a <mark class="log-highlight">span</mark> here');
    expect(highlightLog("ERROR here", /class/gi)).toBe('<span class="text-error">ERROR</span> here');
  });

  it("drops terminal colours", () => {
    expect(highlightLog("\u001b[31mred\u001b[0m")).toBe("red");
  });
});
