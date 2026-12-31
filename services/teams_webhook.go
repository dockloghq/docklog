package services

import (
	"net/url"
	"strings"
)

type teamsFact struct{ name, value string }

func isTeamsConnectorHost(host string) bool {
	return host == "outlook.office.com" || strings.HasSuffix(host, ".webhook.office.com")
}

// isTeamsWorkflowHost matches the Power Automate addresses that Teams Workflows
// hands out, which replaced Office 365 connectors.
func isTeamsWorkflowHost(host string) bool {
	for _, domain := range []string{"logic.azure.com", "api.powerplatform.com", "api.powerautomate.com", "flow.microsoft.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func isTeamsWorkflowURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && isTeamsWorkflowHost(strings.ToLower(u.Hostname()))
}

// teamsPayload picks the format for the endpoint: Workflows need an Adaptive
// Card, old connectors a MessageCard.
func teamsPayload(webhookURL, heading, title, themeColor string, facts []teamsFact) map[string]interface{} {
	if isTeamsWorkflowURL(webhookURL) {
		return teamsAdaptiveCard(heading, title, facts)
	}
	rows := make([]map[string]string, 0, len(facts))
	for _, f := range facts {
		rows = append(rows, map[string]string{"name": f.name, "value": f.value})
	}
	return map[string]interface{}{
		"@type": "MessageCard", "@context": "https://schema.org/extensions",
		"summary": title, "themeColor": themeColor, "title": heading,
		"sections": []map[string]interface{}{{"activityTitle": title, "facts": rows}},
	}
}

func teamsAdaptiveCard(heading, title string, facts []teamsFact) map[string]interface{} {
	rows := make([]map[string]string, 0, len(facts))
	for _, f := range facts {
		if strings.TrimSpace(f.value) != "" {
			rows = append(rows, map[string]string{"title": f.name, "value": f.value})
		}
	}
	return map[string]interface{}{
		"type": "message",
		"attachments": []map[string]interface{}{{
			"contentType": "application/vnd.microsoft.card.adaptive",
			"contentUrl":  nil,
			"content": map[string]interface{}{
				"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
				"type":    "AdaptiveCard",
				"version": "1.2",
				"body": []map[string]interface{}{
					{"type": "TextBlock", "text": heading, "size": "Small", "isSubtle": true},
					{"type": "TextBlock", "text": title, "size": "Medium", "weight": "Bolder", "wrap": true},
					{"type": "FactSet", "facts": rows},
				},
			},
		}},
	}
}
