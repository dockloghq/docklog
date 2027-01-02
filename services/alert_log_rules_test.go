package services

import (
	"testing"

	"docklog/models"
)

func TestLogRuleReaderNoticesEdits(t *testing.T) {
	reader := &logRuleReader{name: "web-1", image: "nginx"}
	rule := models.AlertRule{
		ScopeJSON:  `{"type":"patterns","patterns":["web-*"]}`,
		ConfigJSON: `{"patterns":[{"pattern":"boom"}]}`,
	}
	for range 2 { // the second time from memory
		read := reader.read(rule)
		if !read.applies || read.config.MatchCount != 1 || !logLineMatches(read.config, "a BOOM") {
			t.Fatalf("the rule should match: %+v", read)
		}
	}

	edited := rule
	edited.ConfigJSON = `{"patterns":[{"pattern":"other"}]}`
	if logLineMatches(reader.read(edited).config, "a boom") {
		t.Error("the old text still matches after an edit")
	}
	elsewhere := rule
	elsewhere.ScopeJSON = `{"type":"patterns","patterns":["db-*"]}`
	broken := rule
	broken.ConfigJSON = `{`
	if reader.read(elsewhere).applies || reader.read(broken).applies {
		t.Error("a rule for other containers or a broken rule applies")
	}
}

func BenchmarkProcessLogLine(b *testing.B) {
	engine := &AlertEngine{rules: []models.AlertRule{{
		Enabled: true, SourceType: models.AlertSourceLogs, RuleKey: "a",
		ScopeJSON: `{"type":"patterns","patterns":["web-*"]}`, ConfigJSON: `{"patterns":[{"pattern":"fatal"}],"match_count":3,"window_seconds":60}`,
	}}}
	reader, tracker := &logRuleReader{name: "web-1"}, newOccurrenceTracker()
	for b.Loop() {
		processLogLine(engine, tracker, "id", reader, "info request number 12 handled by worker path=/api/v1/items")
	}
}
