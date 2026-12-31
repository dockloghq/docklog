package services

import (
	"testing"

	"docklog/models"
)

func TestTeamsWebhookURLs(t *testing.T) {
	cases := map[string]bool{
		"https://contoso.webhook.office.com/webhookb2/a":                                       true,
		"https://prod-12.westus.logic.azure.com:443/workflows/a/triggers/manual/paths/invoke":  true,
		"https://default1.2.environment.api.powerplatform.com:443/powerautomate/automations/a": true,
		"https://logic.azure.com.evil.example/workflows/a":                                     false,
		"https://evillogic.azure.com/workflows/a":                                              false,
		"https://hooks.slack.com/services/a":                                                   false,
	}
	for raw, want := range cases {
		if err := validateWebhookURLForChannel(models.ChannelTypeTeams, raw); (err == nil) != want {
			t.Errorf("%s: err=%v, want accepted=%v", raw, err, want)
		}
	}
}

func TestTeamsPayloadFormatFollowsEndpoint(t *testing.T) {
	event := models.AuditNotificationEvent{Username: "ana", Action: "restart", Resource: "web", Status: "Success"}

	card := buildTeamsPayload("https://prod-1.westus.logic.azure.com/workflows/a", event)
	attachments, ok := card["attachments"].([]map[string]interface{})
	if card["type"] != "message" || !ok || len(attachments) != 1 {
		t.Fatalf("Workflows need an Adaptive Card message, got %v", card)
	}
	if got := attachments[0]["contentType"]; got != "application/vnd.microsoft.card.adaptive" {
		t.Errorf("contentType = %v", got)
	}

	if got := buildTeamsPayload("https://contoso.webhook.office.com/a", event)["@type"]; got != "MessageCard" {
		t.Errorf("connectors need a MessageCard, got @type=%v", got)
	}
}
