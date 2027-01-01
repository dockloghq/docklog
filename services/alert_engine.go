package services

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"docklog/config"
	"docklog/db"
	"docklog/models"
	"docklog/repositories"
)

const alertQueueSize = 256

type queuedAlert struct {
	rule         models.AlertRule
	notification models.AlertNotification
	// fromHost is set if another host has already decided that this is due.
	fromHost bool
}

type AlertEngine struct {
	repo          *repositories.AlertRepository
	notifications *NotificationService

	mu    sync.RWMutex
	rules []models.AlertRule

	suppressor            *alertSuppressor
	queue                 chan queuedAlert
	trackerMu             sync.Mutex
	sharedEventTracker    *occurrenceTracker
	sharedK8sEventTracker *occurrenceTracker
	recoveryMu            sync.Mutex
	recoveryState         map[string]pendingRecovery
	metricTracker         *metricBreachTracker

	host  string
	mutes []models.AlertMute
	// shared holds the rules from the main DockLog until sharedUntil.
	shared      []models.AlertRule
	sharedUntil time.Time
}

func NewAlertEngine(repo *repositories.AlertRepository, notifications *NotificationService) *AlertEngine {
	engine := &AlertEngine{
		repo:                  repo,
		notifications:         notifications,
		suppressor:            newAlertSuppressor(),
		queue:                 make(chan queuedAlert, alertQueueSize),
		sharedEventTracker:    newOccurrenceTracker(),
		sharedK8sEventTracker: newOccurrenceTracker(),
		recoveryState:         make(map[string]pendingRecovery),
		metricTracker:         newMetricBreachTracker(),
		host:                  fallbackHostName(),
	}
	go engine.runDeliveryWorkers(2)
	return engine
}

func (e *AlertEngine) Initialize() error {
	count, err := e.repo.CountRules()
	if err != nil {
		return err
	}
	if count == 0 {
		for _, rule := range defaultTemplateRules() {
			if _, err := e.repo.UpsertRule(rule); err != nil {
				return err
			}
		}
	}
	if first, err := db.Once("host-alert-rules"); err != nil {
		return err
	} else if first {
		// Databases from before these rules get them too.
		for _, rule := range hostTemplateRules() {
			if _, err := e.repo.GetRuleByKey(rule.RuleKey); err == nil {
				continue
			}
			if _, err := e.repo.UpsertRule(rule); err != nil {
				return err
			}
		}
	}
	return e.Reload()
}

func (e *AlertEngine) Reload() error {
	rules, err := e.repo.ListRules()
	if err != nil {
		return err
	}
	mutes, err := e.repo.ListMutes()
	if err != nil {
		return err
	}
	e.mu.Lock()
	e.rules = rules
	e.mutes = mutes
	e.mu.Unlock()
	return nil
}

func (e *AlertEngine) enabledRules() []models.AlertRule {
	e.mu.RLock()
	defer e.mu.RUnlock()
	enabled := make([]models.AlertRule, 0, len(e.rules))
	for _, rule := range e.rules {
		if rule.Enabled {
			enabled = append(enabled, rule)
		}
	}
	if time.Now().Before(e.sharedUntil) {
		enabled = append(enabled, e.shared...)
	}
	return enabled
}

func (e *AlertEngine) rulesBySource(source string) []models.AlertRule {
	enabled := e.enabledRules()
	out := make([]models.AlertRule, 0)
	for _, rule := range enabled {
		if rule.SourceType == source {
			out = append(out, rule)
		}
	}
	return out
}

func (e *AlertEngine) GetRuleByID(id int64) (models.AlertRule, error) {
	return e.repo.GetRule(id)
}

func (e *AlertEngine) GetPublic(limit int) (models.AlertsPublicResponse, error) {
	rules, err := e.repo.ListRules()
	if err != nil {
		return models.AlertsPublicResponse{}, err
	}
	public := make([]models.AlertRulePublic, 0, len(rules))
	for _, rule := range rules {
		public = append(public, ruleToPublic(rule))
	}
	history, err := e.repo.ListHistory(limit)
	if err != nil {
		return models.AlertsPublicResponse{}, err
	}
	return models.AlertsPublicResponse{
		Rules:     public,
		Templates: defaultAlertTemplates,
		History:   history,
	}, nil
}

func (e *AlertEngine) UpsertRule(input models.AlertRuleUpsert, existingID int64) (models.AlertRulePublic, error) {
	if existingID > 0 {
		existing, err := e.repo.GetRule(existingID)
		if err != nil {
			return models.AlertRulePublic{}, fmt.Errorf("alert rule not found")
		}
		input = mergeAlertRuleUpsert(existing, input)
	}
	if input.Enabled && len(input.ChannelIDs) == 0 && e.notifications != nil {
		input.ChannelIDs = e.notifications.ConfiguredChannelIDs()
	}
	if err := validateAlertRuleUpsert(input); err != nil {
		return models.AlertRulePublic{}, err
	}
	configJSON, err := encodeConfig(input.Config)
	if err != nil {
		return models.AlertRulePublic{}, err
	}
	scopeJSON, err := encodeScope(input.Scope)
	if err != nil {
		return models.AlertRulePublic{}, err
	}
	channelJSON, _ := json.Marshal(input.ChannelIDs)

	rule := models.AlertRule{
		ID: existingID, RuleKey: input.RuleKey, Name: input.Name, Description: input.Description,
		Severity: input.Severity, Enabled: input.Enabled, SourceType: input.SourceType,
		ConfigJSON: configJSON, ScopeJSON: scopeJSON, ChannelIDsJSON: string(channelJSON),
		CooldownMinutes:    defaultInt(input.CooldownMinutes, 15),
		MaxPerHour:         defaultInt(input.MaxPerHour, 20),
		GroupWindowMinutes: defaultInt(input.GroupWindowMinutes, 5),
		RecoveryEnabled:    input.RecoveryEnabled,
		// DockLog checks hosts from here anyway.
		AllHosts: input.AllHosts != nil && *input.AllHosts && input.SourceType != models.AlertSourceHost,
	}
	id, err := e.repo.UpsertRule(rule)
	if err != nil {
		return models.AlertRulePublic{}, err
	}
	rule.ID = id
	_ = e.Reload()
	saved, err := e.repo.GetRule(id)
	if err != nil {
		return models.AlertRulePublic{}, err
	}
	return ruleToPublic(saved), nil
}

func (e *AlertEngine) DeleteRule(id int64) error {
	if err := e.repo.DeleteRule(id); err != nil {
		return err
	}
	return e.Reload()
}

func (e *AlertEngine) CreateFromTemplate(ruleKey string, channelIDs []int64) (models.AlertRulePublic, error) {
	for _, template := range append(defaultTemplateRules(), hostTemplateRules()...) {
		if template.RuleKey != ruleKey {
			continue
		}
		existing, err := e.repo.GetRuleByKey(ruleKey)
		if err == nil && existing.ID > 0 {
			var cfg interface{}
			_ = json.Unmarshal([]byte(existing.ConfigJSON), &cfg)
			scope, _ := parseAlertScope(existing.ScopeJSON)
			return e.UpsertRule(models.AlertRuleUpsert{
				RuleKey: existing.RuleKey, Name: existing.Name, Description: existing.Description,
				Severity: existing.Severity, Enabled: true, SourceType: existing.SourceType,
				Config: cfg, Scope: scope, ChannelIDs: channelIDs,
				CooldownMinutes: existing.CooldownMinutes, MaxPerHour: existing.MaxPerHour,
				GroupWindowMinutes: existing.GroupWindowMinutes, RecoveryEnabled: existing.RecoveryEnabled,
			}, existing.ID)
		}
		template.Enabled = true
		template.ChannelIDsJSON = repositories.EncodeChannelIDs(channelIDs)
		id, err := e.repo.UpsertRule(template)
		if err != nil {
			return models.AlertRulePublic{}, err
		}
		_ = e.Reload()
		saved, err := e.repo.GetRule(id)
		if err != nil {
			return models.AlertRulePublic{}, err
		}
		return ruleToPublic(saved), nil
	}
	return models.AlertRulePublic{}, fmt.Errorf("unknown template %q", ruleKey)
}

// HostName is how alerts call the host that this DockLog runs on.
func (e *AlertEngine) HostName() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.host
}

func (e *AlertEngine) SetHostName(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.host = name
}

func (e *AlertEngine) TestRule(ruleID int64) error {
	rule, err := e.repo.GetRule(ruleID)
	if err != nil {
		return err
	}
	channelIDs := parseChannelIDsJSON(rule.ChannelIDsJSON)
	if len(channelIDs) == 0 {
		return fmt.Errorf("rule has no notification destinations")
	}
	alert := models.AlertNotification{
		RuleID: rule.RuleKey, Severity: rule.Severity, Container: "sample-container",
		Host: e.HostName(), Source: rule.SourceType,
		Message:   fmt.Sprintf("Test alert for rule %s", rule.Name),
		Timestamp: time.Now().UTC(), URL: "/containers/sample-container/logs",
		Metadata: map[string]interface{}{"test": true},
	}
	return e.deliverNow(rule, alert, channelIDs)
}

func (e *AlertEngine) Emit(rule models.AlertRule, alert models.AlertNotification) {
	if !rule.Enabled {
		return
	}
	select {
	case e.queue <- queuedAlert{rule: rule, notification: alert}:
	default:
		log.Printf("Alerts: queue full, dropped %s on %s", rule.RuleKey, alert.Container)
	}
}

// suppressionMessage is what the cooldown compares. Metric messages contain the
// current reading, which would make every alert look new.
func suppressionMessage(alert models.AlertNotification) string {
	if alert.Source == models.AlertSourceMetrics || alert.Source == models.AlertSourceHost {
		return ""
	}
	return alert.Message
}

func (e *AlertEngine) tryFire(item queuedAlert) {
	rule, alert := item.rule, item.notification
	if alert.Host == "" {
		alert.Host = e.HostName()
	}
	if alert.Timestamp.IsZero() {
		alert.Timestamp = time.Now().UTC()
	}

	status, allowed, reason := models.AlertStatusMuted, false, "muted"
	// A muted alert must not start a cooldown, or the first one after the mute
	// would be lost too.
	if !e.IsMuted(alert.Container) {
		status, allowed = models.AlertStatusFired, true
	}
	if allowed && !item.fromHost {
		allowed, reason = e.suppressor.allow(
			rule.RuleKey, alert.Container, suppressionMessage(alert),
			rule.CooldownMinutes, rule.MaxPerHour, rule.GroupWindowMinutes, alert.Recovery,
		)
		if !allowed {
			status = models.AlertStatusSuppressed
		}
	}

	metadataJSON, _ := json.Marshal(alert.Metadata)
	historyID, err := e.repo.InsertHistory(models.AlertHistoryEntry{
		RuleKey: rule.RuleKey, RuleName: rule.Name, Severity: alert.Severity,
		Container: alert.Container, Host: alert.Host, Source: alert.Source,
		Message: alert.Message, Status: status, MetadataJSON: string(metadataJSON),
	})
	if err != nil {
		log.Printf("Alerts: history insert failed: %v", err)
		return
	}
	if !allowed {
		config.Debugf("Alerts: suppressed %s (%s) reason=%s", rule.RuleKey, alert.Container, reason)
		return
	}

	if rule.Shared {
		// The main DockLog has the channels and fetches this.
		if err := e.repo.QueueSharedAlert(time.Now().UnixNano(), alert); err != nil {
			log.Printf("Alerts: could not keep %s for the main DockLog: %v", rule.RuleKey, err)
		}
		return
	}
	channelIDs := parseChannelIDsJSON(rule.ChannelIDsJSON)
	if len(channelIDs) == 0 {
		return
	}
	if err := e.deliverWithHistory(historyID, rule, alert, channelIDs); err != nil {
		log.Printf("Alerts: delivery failed for %s: %v", rule.RuleKey, err)
	}
}

func (e *AlertEngine) deliverWithHistory(historyID int64, rule models.AlertRule, alert models.AlertNotification, channelIDs []int64) error {
	if e.notifications == nil {
		return fmt.Errorf("notification service unavailable")
	}
	results := e.notifications.DispatchAlert(alert, channelIDs)
	var firstErr error
	for _, result := range results {
		status := models.DeliveryStatusSent
		if result.Err != nil {
			status = models.DeliveryStatusFailed
			if firstErr == nil {
				firstErr = result.Err
			}
		}
		deliveryID, err := e.repo.InsertDelivery(models.AlertDeliveryEntry{
			AlertHistoryID: historyID,
			ChannelID:      result.ChannelID,
			ChannelType:    result.ChannelType,
			Status:         models.DeliveryStatusPending,
		})
		if err != nil {
			continue
		}
		lastError := ""
		if result.Err != nil {
			lastError = result.Err.Error()
		}
		_ = e.repo.UpdateDelivery(deliveryID, status, lastError, result.Attempts)
	}
	return firstErr
}

func (e *AlertEngine) deliverNow(rule models.AlertRule, alert models.AlertNotification, channelIDs []int64) error {
	historyID, err := e.repo.InsertHistory(models.AlertHistoryEntry{
		RuleKey: rule.RuleKey, RuleName: rule.Name, Severity: alert.Severity,
		Container: alert.Container, Host: alert.Host, Source: alert.Source,
		Message: alert.Message, Status: models.AlertStatusFired,
	})
	if err != nil {
		return err
	}
	return e.deliverWithHistory(historyID, rule, alert, channelIDs)
}

func (e *AlertEngine) runDeliveryWorkers(count int) {
	for i := 0; i < count; i++ {
		go func() {
			for item := range e.queue {
				e.tryFire(item)
			}
		}()
	}
}

func (e *AlertEngine) ListDeliveries(historyID int64) ([]models.AlertDeliveryEntry, error) {
	return e.repo.ListDeliveriesForHistory(historyID)
}

func defaultInt(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}
