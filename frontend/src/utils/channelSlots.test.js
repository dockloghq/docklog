import { expect, it } from "vitest";
import { buildChannelSlots } from "./channelSlots";

it("shows every stored channel and one blank slot for unused types", () => {
  const slots = buildChannelSlots(
    [{ type: "slack", label: "Slack" }, { type: "teams", label: "Teams" }],
    [{ id: 3, type: "slack", name: "Production" }, { id: 8, type: "slack", name: "Staging" }],
  );
  expect(slots.map((s) => [s.type, s.kind, s.label, s.stored?.id])).toEqual([
    ["slack", "slack", "Production", 3],
    ["slack-8", "slack", "Staging", 8],
    ["teams", "teams", "Teams", undefined],
  ]);
});
