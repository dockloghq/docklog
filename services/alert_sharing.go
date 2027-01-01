package services

import (
	"net/url"
	"strings"
	"time"

	"docklog/models"
)

const (
	// sharedRuleTTL ends the rules of a main DockLog that no longer calls.
	sharedRuleTTL = 24 * time.Hour
	// sharedAlertMaxAge is how old an alert from another host may be to still
	// notify someone. Older ones only go into the history.
	sharedAlertMaxAge = time.Hour
	sharedAlertBatch  = 100
	// sharedPrefix keeps the rules apart from those of the host itself.
	sharedPrefix = "main:"
)

// RulesForAllHosts returns the enabled rules that the other hosts should apply.
func (e *AlertEngine) RulesForAllHosts() []models.SharedAlertRule {
	e.mu.RLock()
	defer e.mu.RUnlock()
	list := []models.SharedAlertRule{}
	for _, rule := range e.rules {
		if rule.Enabled && rule.AllHosts {
			list = append(list, models.SharedAlertRule{AlertRule: rule, ConfigText: rule.ConfigJSON, ScopeText: rule.ScopeJSON})
		}
	}
	return list
}

// ApplyShared takes over the rules of the main DockLog and returns the alerts
// that it has not received yet.
func (e *AlertEngine) ApplyShared(sync models.SharedAlertSync) ([]models.SharedAlert, error) {
	rules := make([]models.AlertRule, 0, len(sync.Rules))
	for _, item := range sync.Rules {
		rule := item.AlertRule
		rule.ID, rule.RuleKey, rule.Shared = 0, sharedPrefix+rule.RuleKey, true
		rule.ConfigJSON, rule.ScopeJSON, rule.ChannelIDsJSON = item.ConfigText, item.ScopeText, "[]"
		rules = append(rules, rule)
	}
	now := time.Now()
	e.mu.Lock()
	e.shared, e.sharedUntil = rules, now.Add(sharedRuleTTL)
	e.mu.Unlock()
	return e.repo.TakeSharedAlerts(sync.After, now.Add(-sharedRuleTTL).UnixNano(), sharedAlertBatch)
}

// SharedRules returns the names of the rules that the main DockLog applies here.
func (e *AlertEngine) SharedRules() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	names := []string{}
	if time.Now().Before(e.sharedUntil) {
		for _, rule := range e.shared {
			names = append(names, rule.Name)
		}
	}
	return names
}

func (e *AlertEngine) SharedCursor(host string) (int64, error) { return e.repo.SharedAlertCursor(host) }

// ReceiveShared delivers the alerts that another host has sent.
func (e *AlertEngine) ReceiveShared(host string, alerts []models.SharedAlert) error {
	if len(alerts) == 0 {
		return nil
	}
	// Saved first: losing an alert in a crash is better than sending a batch twice
	// after every restart.
	if err := e.repo.SetSharedAlertCursor(host, alerts[len(alerts)-1].ID); err != nil {
		return err
	}
	e.mu.RLock()
	rules := map[string]models.AlertRule{}
	for _, rule := range e.rules {
		rules[rule.RuleKey] = rule
	}
	e.mu.RUnlock()
	for _, item := range alerts {
		alert := item.Alert
		alert.RuleID = strings.TrimPrefix(alert.RuleID, sharedPrefix)
		alert.Host = host
		rule, found := rules[alert.RuleID]
		if !found || !rule.Enabled || !rule.AllHosts {
			continue
		}
		if link, err := url.Parse(alert.URL); err == nil && alert.URL != "" {
			query := link.Query()
			query.Set("host", host)
			link.RawQuery = query.Encode()
			alert.URL = link.String()
		}
		if time.Since(alert.Timestamp) > sharedAlertMaxAge {
			rule.ChannelIDsJSON = "[]"
		}
		// Waiting is fine here; the host keeps what comes later.
		e.queue <- queuedAlert{rule: rule, notification: alert, fromHost: true}
	}
	return nil
}
