package services

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"docklog/models"
)

const hostAlertInterval = 30 * time.Second

// HostSample is how a host is doing at one moment.
type HostSample struct {
	Name string
	// ListName is the name in the list of hosts, if it is another one.
	ListName string
	// Problem says why there are no values, such as "does not answer".
	Problem string
	// CPU, Memory and Disk are in percent.
	CPU, Memory, Disk float64
}

// StartHostAlertMonitor checks the hosts against the rules about hosts. It asks
// the hosts only while there is such a rule.
func StartHostAlertMonitor(engine *AlertEngine, sample func(context.Context) []HostSample) {
	if engine == nil {
		return
	}
	go func() {
		for range time.Tick(hostAlertInterval) {
			if rules := engine.rulesBySource(models.AlertSourceHost); len(rules) > 0 {
				ctx, cancel := context.WithTimeout(context.Background(), hostAlertInterval)
				engine.checkHosts(rules, sample(ctx), time.Now())
				cancel()
			}
		}
	}()
}

func (e *AlertEngine) checkHosts(rules []models.AlertRule, samples []HostSample, now time.Time) {
	for _, rule := range rules {
		cfg, err := parseMetricAlertConfig(rule.ConfigJSON)
		if err != nil {
			continue
		}
		scope, err := parseAlertScope(rule.ScopeJSON)
		if err != nil {
			continue
		}
		for _, host := range samples {
			if !containerMatchesScope(host.Name, "", nil, scope) && !containerMatchesScope(host.ListName, "", nil, scope) {
				continue
			}
			e.checkHost(rule, cfg, host, now)
		}
	}
}

func (e *AlertEngine) checkHost(rule models.AlertRule, cfg models.MetricAlertConfig, host HostSample, now time.Time) {
	alert := models.AlertNotification{
		RuleID: rule.RuleKey, Severity: rule.Severity, Container: host.Name, Host: host.Name,
		Source: models.AlertSourceHost, URL: "/health?host=" + url.QueryEscape(host.ListName),
	}
	var breached bool
	var firing, recovered string
	if cfg.Metric == "unreachable" {
		breached = host.Problem != ""
		firing = fmt.Sprintf("%s %s for %s", host.Name, host.Problem, minutes(cfg.DurationMinutes))
		recovered = host.Name + " answers again"
	} else {
		if host.Problem != "" {
			// Nothing is known, so neither alert nor give the all-clear.
			return
		}
		value, name := host.CPU, "CPU use"
		switch cfg.Metric {
		case "memory":
			value, name = host.Memory, "memory use"
		case "disk":
			value, name = host.Disk, "disk use"
		}
		breached = metricThresholdMet(cfg, value)
		firing = fmt.Sprintf("%s: %s is %.0f%%, above %.0f%% for %s", host.Name, name, value, cfg.Threshold, minutes(cfg.DurationMinutes))
		recovered = fmt.Sprintf("%s: %s is back to %.0f%%", host.Name, name, value)
		alert.Metadata = map[string]any{cfg.Metric: value, "threshold": cfg.Threshold}
	}

	if fire, _ := e.metricTracker.observe(rule.RuleKey, host.Name, breached, time.Duration(cfg.DurationMinutes)*time.Minute, now); fire {
		alert.Message = firing
		e.Emit(rule, alert)
		if rule.RecoveryEnabled {
			e.metricTracker.markFired(rule.RuleKey, host.Name)
		}
		return
	}
	if !breached && rule.RecoveryEnabled && e.metricTracker.consumeRecovery(rule.RuleKey, host.Name) {
		e.suppressor.clearRecovery(rule.RuleKey, host.Name)
		alert.Message, alert.Recovery = recovered, true
		e.Emit(rule, alert)
	}
}

func minutes(count int) string {
	if count == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", count)
}
