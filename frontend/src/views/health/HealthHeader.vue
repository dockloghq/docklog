<template>
  <header class="health-top-card">
    <div class="header-main-info">
      <div class="header-title-row">
        <button
          v-if="isContainerHealth"
          type="button"
          class="health-back-btn"
          @click="router.push(`/containers/${encodeURIComponent(containerId)}`)"
          title="Back to Container Details"
        >
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M19 12H5M12 19l-7-7 7-7"></path>
          </svg>
          <span>Container</span>
        </button>
        <h1 class="header-title">
          {{ isContainerHealth ? (containerMeta.name ? `${containerMeta.name} Metrics` : 'Container Metrics') : 'System Health' }}
        </h1>
        <span
          v-if="!isContainerHealth"
          class="health-status-pill"
          :class="Number(maxCpu) > 85 ? 'status-warn' : 'status-ok'"
        >
          <span class="status-pill-dot"></span>
          {{ Number(maxCpu) > 85 ? 'High Load' : 'Healthy' }}
        </span>
        <span
          v-else-if="containerMeta.state"
          class="health-status-pill"
          :class="containerMeta.state === 'running' ? 'status-ok' : 'status-muted'"
        >
          <span class="status-pill-dot"></span>
          {{ containerMeta.state.toUpperCase() }}
        </span>
      </div>
      <p class="header-subtitle">
        <span v-if="isContainerHealth && containerMeta.image" class="container-sub-meta">
          {{ containerMeta.image }} ·
        </span>
        Historical CPU &amp; memory utilization
        <span v-if="!isContainerHealth && systemHostBadge" class="host-badge-pill">
          {{ systemHostBadge }}
        </span>
        <span v-if="isPartialData" class="coverage-gold">
          · {{ formatDuration(availableHours) }} of data
        </span>
      </p>

      <!-- Container Lifecycle & Limits Context Strip -->
      <div v-if="isContainerHealth && containerMeta.state" class="container-context-strip">
        <div class="context-pill" v-if="containerMeta.uptime">
          <span class="ctx-key">UPTIME</span>
          <span class="ctx-val">{{ containerMeta.uptime }}</span>
        </div>
        <div class="context-pill" :class="{ 'pill-warn': containerMeta.restarts > 0 }">
          <span class="ctx-key">RESTARTS</span>
          <span class="ctx-val">{{ containerMeta.restarts }}</span>
        </div>
        <div v-if="containerMeta.oomKilled" class="context-pill pill-danger">
          <span class="ctx-val">OOM KILLED</span>
        </div>
        <div class="context-pill">
          <span class="ctx-key">CPU LIMIT</span>
          <span class="ctx-val">{{ containerMeta.cpuLimitLabel }}</span>
        </div>
        <div class="context-pill">
          <span class="ctx-key">MEM LIMIT</span>
          <span class="ctx-val">{{ containerMeta.memLimitLabel }}</span>
        </div>
      </div>
    </div>

    <div class="header-time-filters">
      <button
        v-if="showLiveToggle"
        type="button"
        class="live-indicator-pill"
        :class="{ 'is-paused': livePaused }"
        @click="toggleLivePause"
        :title="livePaused ? 'Resume live 5s chart updates' : 'Pause live chart updates'"
      >
        <span v-if="!livePaused" class="live-dot-pulse"></span>
        <svg v-else viewBox="0 0 24 24" width="11" height="11" fill="currentColor">
          <rect x="6" y="4" width="4" height="16" rx="1"></rect>
          <rect x="14" y="4" width="4" height="16" rx="1"></rect>
        </svg>
        <span>{{ livePaused ? 'Paused' : 'Live: 5s' }}</span>
      </button>
      <div v-if="isContainerHealth" class="container-header-actions">
        <button
          type="button"
          class="health-action-btn"
          @click="goToContainerLogs"
          title="View Container Logs"
        >
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"></path>
            <line x1="8" y1="8" x2="16" y2="8"></line>
            <line x1="8" y1="12" x2="13" y2="12"></line>
          </svg>
          <span>Logs</span>
        </button>
        <button
          type="button"
          class="health-action-btn"
          :disabled="!activeHistory.length"
          @click="exportMetricsCsv"
          title="Export filtered metrics to CSV"
        >
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
            <polyline points="7 10 12 15 17 10"></polyline>
            <line x1="12" y1="15" x2="12" y2="3"></line>
          </svg>
          <span>Export CSV</span>
        </button>
      </div>

      <div class="filter-pill-group">
        <button
          v-for="f in filters"
          :key="f.label"
          type="button"
          class="filter-pill-item"
          :class="{
            active: activeFilter === f.value,
            'is-partial': availableHours < f.value,
          }"
          @click="activeFilter = f.value"
          :data-tooltip="availableHours < f.value ? `${f.note} (partial data)` : f.note"
        >
          {{ f.short }}
        </button>
        <button
          type="button"
          class="filter-pill-item"
          :class="{ active: activeFilter === 'custom' }"
          @click="showCustomModal = true"
          data-tooltip="Select specific dates"
        >
          Custom
        </button>
      </div>
    </div>
  </header>
</template>

<script setup>
import { computed } from "vue";
import { useRouter } from "vue-router";
import { Line } from "vue-chartjs";
import { sharedState } from "../../utils/sharedState";
import { parseTime, peakOf } from "../../utils/metricHistory";
import { logsRouteForContainer } from "../../utils/logRoutes";
import { formatBytesCompact } from "./helpers";

const { isContainerHealth, containerId, containerMeta, livePaused, activeHistory, liveStreamActive, clockTick, history } = defineProps([
  "isContainerHealth",
  "containerId",
  "containerMeta",
  "maxCpu",
  "livePaused",
  "toggleLivePause",
  "activeHistory",
  "liveStreamActive",
  "clockTick",
  "history",
]);
const activeFilter = defineModel("activeFilter");
const showCustomModal = defineModel("showCustomModal");
const router = useRouter();

const showLiveToggle = computed(() => {
  if (isContainerHealth) {
    return containerMeta.state === "running" && (liveStreamActive || livePaused);
  }
  return liveStreamActive || livePaused;
});

const filters = [
  { label: "1H", short: "1H", note: "Last hour", value: 1 },
  { label: "6H", short: "6H", note: "Last 6 hours", value: 6 },
  { label: "12H", short: "12H", note: "Last 12 hours", value: 12 },
  { label: "24H", short: "24H", note: "Last 24 hours", value: 24 },
];

const availableHours = computed(() => {
  void clockTick;
  if (history.length === 0) return 0;
  const timestamps = history.map((h) => parseTime(h.timestamp).getTime());
  const oldest = Math.min(...timestamps);
  const now = Date.now();
  return Math.max(0, (now - oldest) / (1000 * 60 * 60));
});

const isPartialData = computed(() => {
  if (activeFilter.value === 'custom') return false;
  // If we have less than 95% of the requested range, call it partial
  return availableHours.value < (activeFilter.value * 0.95);
});

const formatDuration = (hours) => {
  const totalMinutes = Math.round(hours * 60);
  if (totalMinutes < 60) return `${totalMinutes}m`;
  
  const h = Math.floor(totalMinutes / 60);
  const m = totalMinutes % 60;
  
  if (m === 0) return `${h}h`;
  return `${h}h ${m}m`;
};

const systemHostBadge = computed(() => {
  const cores = sharedState.systemStats?.cores;
  const totalMem = Number(sharedState.systemStats?.total_memory || 0);
  if (!cores && !totalMem) return "";
  const parts = [];
  if (cores) parts.push(`${cores} Cores`);
  if (totalMem > 0) parts.push(formatBytesCompact(totalMem));
  return parts.join(" · ");
});

const goToContainerLogs = () => {
  if (!containerId) return;
  router.push(logsRouteForContainer(containerId, containerMeta.isSwarm));
};

const exportMetricsCsv = () => {
  if (!activeHistory.length) return;
  const rows = ["timestamp,cpu_percent,memory_bytes,cpu_percent_peak,memory_bytes_peak"];
  for (const item of activeHistory) {
    const ts = parseTime(item.timestamp).toISOString();
    const cpu = typeof item.cpu === "number" ? item.cpu.toFixed(4) : "0";
    const mem = Number(item.memory) || 0;
    rows.push(`${ts},${cpu},${mem},${Number(peakOf(item, "cpu") || 0).toFixed(4)},${Number(peakOf(item, "memory")) || 0}`);
  }
  const blob = new Blob([rows.join("\n")], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  const slug = (containerMeta.name || containerId || "system").replace(/[^a-zA-Z0-9._-]+/g, "-");
  a.href = url;
  a.download = `${slug}-metrics.csv`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
};
</script>

<style scoped src="./health.css"></style>

<style scoped>
/* 1. Header Card */
.health-top-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  flex-wrap: wrap;
  padding: 0.9rem 1.25rem;
  background: #0d121c;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
}

[data-theme="light"] .health-top-card {
  background: #ffffff;
  border-color: #e2e8f0;
}

.header-main-info {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.header-title-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.health-back-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.35rem 0.7rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.04);
  color: #cbd5e1;
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.health-back-btn:hover {
  border-color: #38bdf8;
  color: #38bdf8;
}

[data-theme="light"] .health-back-btn {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #334155;
}

.container-sub-meta {
  font-family: var(--font-mono, monospace);
  color: #cbd5e1;
}

[data-theme="light"] .container-sub-meta {
  color: #475569;
}

.header-title {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 800;
  color: #f8fafc;
  letter-spacing: -0.02em;
}

[data-theme="light"] .header-title {
  color: #0f172a;
}

.header-subtitle {
  margin: 0;
  font-size: 0.8rem;
  color: #94a3b8;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.35rem;
}

.coverage-gold {
  color: #f59e0b;
  font-weight: 700;
}

/* Time range filter buttons */
.filter-pill-group {
  display: inline-flex;
  align-items: center;
  background: #080c14;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 8px;
  padding: 3px;
  gap: 2px;
}

[data-theme="light"] .filter-pill-group {
  background: #f1f5f9;
  border-color: #cbd5e1;
}

.filter-pill-item {
  background: transparent;
  border: none;
  color: #94a3b8;
  font-size: 0.8rem;
  font-weight: 700;
  padding: 0.4rem 0.9rem;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.filter-pill-item:hover {
  color: #f8fafc;
}

[data-theme="light"] .filter-pill-item:hover {
  color: #0f172a;
}

.filter-pill-item.active {
  background: #0284c7;
  color: #ffffff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
}

.filter-pill-item.is-partial {
  opacity: 0.85;
}

.header-time-filters {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.container-header-actions {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
}

.health-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.45rem 0.85rem;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.04);
  color: #e2e8f0;
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.health-action-btn:hover:not(:disabled) {
  border-color: #38bdf8;
  color: #38bdf8;
  background: rgba(56, 189, 248, 0.08);
}

.health-action-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

[data-theme="light"] .health-action-btn {
  background: #f8fafc;
  border-color: #cbd5e1;
  color: #334155;
}

[data-theme="light"] .health-action-btn:hover:not(:disabled) {
  border-color: #0284c7;
  color: #0284c7;
  background: rgba(2, 132, 199, 0.06);
}

/* Header Badges */
.health-status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.36rem;
  padding: 0.16rem 0.56rem;
  border-radius: 999px;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.health-status-pill.status-ok {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.32);
}

.health-status-pill.status-warn {
  background: rgba(244, 63, 94, 0.14);
  color: #f43f5e;
  border: 1px solid rgba(244, 63, 94, 0.35);
}

.health-status-pill.status-muted {
  background: rgba(100, 116, 139, 0.14);
  color: #94a3b8;
  border: 1px solid rgba(100, 116, 139, 0.3);
}

.status-pill-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.host-badge-pill {
  font-family: var(--font-mono, monospace);
  font-size: 0.72rem;
  padding: 0.1rem 0.45rem;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08);
  color: #cbd5e1;
}

[data-theme="light"] .host-badge-pill {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #475569;
}

.live-indicator-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  padding: 0.32rem 0.68rem;
  border-radius: 8px;
  background: rgba(56, 189, 248, 0.08);
  border: 1px solid rgba(56, 189, 248, 0.25);
  color: #38bdf8;
  font-family: var(--font-mono, monospace);
  font-size: 0.74rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.live-indicator-pill:hover {
  border-color: #38bdf8;
  background: rgba(56, 189, 248, 0.14);
}

.live-indicator-pill.is-paused {
  background: rgba(245, 158, 11, 0.1);
  border-color: rgba(245, 158, 11, 0.35);
  color: #f59e0b;
}

.live-indicator-pill.is-paused:hover {
  border-color: #f59e0b;
  background: rgba(245, 158, 11, 0.18);
}

.live-dot-pulse {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #38bdf8;
  box-shadow: 0 0 8px rgba(56, 189, 248, 0.75);
}

/* Container Lifecycle & Limits Strip */
.container-context-strip {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.42rem;
  margin-top: 0.45rem;
}

.context-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.36rem;
  padding: 0.24rem 0.58rem;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.08);
  font-size: 0.71rem;
}

[data-theme="light"] .context-pill {
  background: #f8fafc;
  border-color: #e2e8f0;
}

.ctx-key {
  font-size: 0.66rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  color: #64748b;
}

.ctx-val {
  font-weight: 700;
  font-family: var(--font-mono, monospace);
  color: #f1f5f9;
}

[data-theme="light"] .ctx-val {
  color: #0f172a;
}

.context-pill.pill-warn {
  border-color: rgba(245, 158, 11, 0.35);
  background: rgba(245, 158, 11, 0.08);
}

.context-pill.pill-warn .ctx-val {
  color: #f59e0b;
}

.context-pill.pill-danger {
  border-color: rgba(239, 68, 68, 0.45);
  background: rgba(239, 68, 68, 0.14);
}

.context-pill.pill-danger .ctx-val {
  color: #ef4444;
}

@media (max-width: 640px) {
  .health-top-card {
    flex-direction: column;
    flex-wrap: nowrap;
    align-items: stretch;
  }
  .filter-pill-group {
    width: 100%;
  }
  .filter-pill-item {
    flex: 1;
    padding: 0.4rem 0.3rem;
  }
}
</style>
