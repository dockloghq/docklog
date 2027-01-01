package services

import "docklog/models"

var defaultAlertTemplates = []models.AlertTemplate{
	{RuleKey: "container-unhealthy", Name: "Container unhealthy", Description: "Docker HEALTHCHECK reported unhealthy", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceEvents},
	{RuleKey: "oom-killed", Name: "OOM killed", Description: "Container was killed by the OOM killer", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceEvents},
	{RuleKey: "restart-loop", Name: "Container restart loop", Description: "Repeated restarts within a short window", Severity: models.AlertSeverityWarning, SourceType: models.AlertSourceEvents},
	{RuleKey: "high-cpu", Name: "High CPU usage", Description: "CPU usage above 90% for 5 minutes", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceMetrics},
	{RuleKey: "high-memory", Name: "High memory usage", Description: "Memory usage above 80% for 10 minutes", Severity: models.AlertSeverityWarning, SourceType: models.AlertSourceMetrics},
	{RuleKey: "host-unreachable", Name: "Host unreachable", Description: "A host has not answered for 2 minutes", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceHost},
	{RuleKey: "host-disk-full", Name: "Host disk almost full", Description: "Disk use above 90%", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceHost},
	{RuleKey: "host-high-cpu", Name: "Host CPU high", Description: "CPU use above 90% for 10 minutes", Severity: models.AlertSeverityWarning, SourceType: models.AlertSourceHost},
	{RuleKey: "host-high-memory", Name: "Host memory high", Description: "Memory use above 90% for 10 minutes", Severity: models.AlertSeverityWarning, SourceType: models.AlertSourceHost},
	{RuleKey: "error-log-spike", Name: "Error log spike", Description: "10 ERROR log lines within 2 minutes", Severity: models.AlertSeverityWarning, SourceType: models.AlertSourceLogs},
	{RuleKey: "k8s-crash-loop", Name: "Pod crash loop", Description: "Kubernetes CrashLoopBackOff warning event", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceK8sEvents},
	{RuleKey: "k8s-image-pull", Name: "Image pull failure", Description: "Kubernetes ImagePullBackOff warning event", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceK8sEvents},
	{RuleKey: "k8s-failed-scheduling", Name: "Failed scheduling", Description: "Pod could not be scheduled to a node", Severity: models.AlertSeverityWarning, SourceType: models.AlertSourceK8sEvents},
	{RuleKey: "k8s-oom-killed", Name: "Pod OOM killed", Description: "Container terminated by the OOM killer", Severity: models.AlertSeverityCritical, SourceType: models.AlertSourceK8sEvents},
}

func defaultTemplateRules() []models.AlertRule {
	return []models.AlertRule{
		{
			RuleKey: "container-unhealthy", Name: "Container unhealthy",
			Description: "Docker HEALTHCHECK reported unhealthy",
			Severity: models.AlertSeverityCritical, Enabled: false, SourceType: models.AlertSourceEvents,
			ConfigJSON: `{"events":["unhealthy"],"min_occurrences":1,"window_seconds":60}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 20, GroupWindowMinutes: 5, RecoveryEnabled: true, IsTemplate: true,
		},
		{
			RuleKey: "oom-killed", Name: "OOM killed",
			Description: "Container was killed by the OOM killer",
			Severity: models.AlertSeverityCritical, Enabled: false, SourceType: models.AlertSourceEvents,
			ConfigJSON: `{"events":["oom"],"min_occurrences":1,"window_seconds":60}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 20, GroupWindowMinutes: 5, IsTemplate: true,
		},
		{
			RuleKey: "restart-loop", Name: "Container restart loop",
			Description: "Repeated restarts within a short window",
			Severity: models.AlertSeverityWarning, Enabled: false, SourceType: models.AlertSourceEvents,
			ConfigJSON: `{"events":["restart"],"min_occurrences":3,"window_seconds":300}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 10, MaxPerHour: 12, GroupWindowMinutes: 5, IsTemplate: true,
		},
		{
			RuleKey: "high-cpu", Name: "High CPU usage",
			Description: "CPU usage above 90% for 5 minutes",
			Severity: models.AlertSeverityCritical, Enabled: false, SourceType: models.AlertSourceMetrics,
			ConfigJSON: `{"metric":"cpu","operator":"gt","threshold":90,"duration_minutes":5}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 10, GroupWindowMinutes: 5, RecoveryEnabled: true, IsTemplate: true,
		},
		{
			RuleKey: "high-memory", Name: "High memory usage",
			Description: "Memory usage above 80% for 10 minutes",
			Severity: models.AlertSeverityWarning, Enabled: false, SourceType: models.AlertSourceMetrics,
			ConfigJSON: `{"metric":"memory","operator":"gt","threshold":80,"duration_minutes":10}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 10, GroupWindowMinutes: 5, RecoveryEnabled: true, IsTemplate: true,
		},
		{
			RuleKey: "error-log-spike", Name: "Error log spike",
			Description: "10 ERROR log lines within 2 minutes",
			Severity: models.AlertSeverityWarning, Enabled: false, SourceType: models.AlertSourceLogs,
			ConfigJSON: `{"patterns":[{"pattern":"ERROR"},{"pattern":"FATAL"},{"pattern":"panic","regex":false}],"match_count":10,"window_seconds":120,"case_sensitive":false}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 10, MaxPerHour: 12, GroupWindowMinutes: 5, IsTemplate: true,
		},
		{
			RuleKey: "k8s-crash-loop", Name: "Pod crash loop",
			Description: "Kubernetes CrashLoopBackOff warning event",
			Severity: models.AlertSeverityCritical, Enabled: false, SourceType: models.AlertSourceK8sEvents,
			ConfigJSON: `{"events":["crash_loop_backoff"],"min_occurrences":1,"window_seconds":300}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 20, GroupWindowMinutes: 5, IsTemplate: true,
		},
		{
			RuleKey: "k8s-image-pull", Name: "Image pull failure",
			Description: "Kubernetes ImagePullBackOff warning event",
			Severity: models.AlertSeverityCritical, Enabled: false, SourceType: models.AlertSourceK8sEvents,
			ConfigJSON: `{"events":["image_pull_backoff"],"min_occurrences":1,"window_seconds":300}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 20, GroupWindowMinutes: 5, IsTemplate: true,
		},
		{
			RuleKey: "k8s-failed-scheduling", Name: "Failed scheduling",
			Description: "Pod could not be scheduled to a node",
			Severity: models.AlertSeverityWarning, Enabled: false, SourceType: models.AlertSourceK8sEvents,
			ConfigJSON: `{"events":["failed_scheduling"],"min_occurrences":1,"window_seconds":300}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 20, GroupWindowMinutes: 5, IsTemplate: true,
		},
		{
			RuleKey: "k8s-oom-killed", Name: "Pod OOM killed",
			Description: "Container terminated by the OOM killer",
			Severity: models.AlertSeverityCritical, Enabled: false, SourceType: models.AlertSourceK8sEvents,
			ConfigJSON: `{"events":["oom_killed"],"min_occurrences":1,"window_seconds":300}`,
			ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 15, MaxPerHour: 20, GroupWindowMinutes: 5, IsTemplate: true,
		},
	}
}

// hostTemplateRules are about the servers themselves.
func hostTemplateRules() []models.AlertRule {
	rule := func(key, name, description, severity, config string) models.AlertRule {
		return models.AlertRule{
			RuleKey: key, Name: name, Description: description, Severity: severity,
			SourceType: models.AlertSourceHost, ConfigJSON: config, ScopeJSON: `{"type":"all"}`, ChannelIDsJSON: "[]",
			CooldownMinutes: 60, MaxPerHour: 10, GroupWindowMinutes: 5, RecoveryEnabled: true, IsTemplate: true,
		}
	}
	return []models.AlertRule{
		rule("host-unreachable", "Host unreachable", "A host has not answered for 2 minutes", models.AlertSeverityCritical, `{"metric":"unreachable","duration_minutes":2}`),
		rule("host-disk-full", "Host disk almost full", "Disk use above 90%", models.AlertSeverityCritical, `{"metric":"disk","operator":"gt","threshold":90,"duration_minutes":1}`),
		rule("host-high-cpu", "Host CPU high", "CPU use above 90% for 10 minutes", models.AlertSeverityWarning, `{"metric":"cpu","operator":"gt","threshold":90,"duration_minutes":10}`),
		rule("host-high-memory", "Host memory high", "Memory use above 90% for 10 minutes", models.AlertSeverityWarning, `{"metric":"memory","operator":"gt","threshold":90,"duration_minutes":10}`),
	}
}
