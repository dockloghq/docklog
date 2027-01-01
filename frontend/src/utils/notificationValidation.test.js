import { describe, expect, it } from "vitest";
import { missingFields, validateChannelEntry, validateWebhookUrl } from "./notificationValidation";

describe("validateWebhookUrl", () => {
  it("accepts Slack and Teams Workflows addresses", () => {
    expect(validateWebhookUrl("https://hooks.slack.com/services/T0/B0/abc", "slack").valid).toBe(true);
    expect(validateWebhookUrl("https://prod-1.westus.logic.azure.com/workflows/abc", "teams").valid).toBe(true);
  });

  it("refuses plain HTTP and look-alike hosts", () => {
    expect(validateWebhookUrl("http://hooks.slack.com/services/T0/B0/abc", "slack").valid).toBe(false);
    expect(validateWebhookUrl("https://hooks.slack.com.evil.test/services/abc", "slack").valid).toBe(false);
  });
});

describe("channels without a webhook", () => {
  const telegram = {
    type: "telegram",
    label: "Telegram",
    config_fields: [
      { key: "bot_token", label: "Bot token", secret: true, required: true },
      { key: "chat_id", label: "Chat ID", required: true },
    ],
  };
  const entry = { enabled: true, config: { bot_token: "", chat_id: "42" }, events: { notify_alert_events: true } };

  it("asks for the required fields, but not for a saved secret", () => {
    expect(validateChannelEntry(telegram, entry, () => false).map((i) => i.field)).toEqual(["bot_token"]);
    const saved = { ...telegram, stored: { config_masked: { bot_token: "••••" } } };
    expect(missingFields(saved, entry)).toEqual([]);
    expect(validateChannelEntry(saved, entry, () => true)).toEqual([]);
  });
});
