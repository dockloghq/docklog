import { describe, expect, it } from "vitest";
import { validateWebhookUrl } from "./notificationValidation";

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
