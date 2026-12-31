<template>
  <div class="health-view-wrap animate-fade-in" :class="{ 'is-container-mode': isContainerHealth }">
    <!-- Top Header Banner Card -->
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

    <!-- Live Telemetry Row (Container Only, Running State) -->
    <section v-if="isContainerHealth && containerMeta.state === 'running'" class="health-metrics-row">
      <div class="health-stat-card live-card">
        <div class="card-left-icon icon-live">
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2">
            <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
          </svg>
        </div>
        <div class="card-middle-content">
          <span class="card-label">Live CPU</span>
          <span class="card-number">{{ liveStats.cpuFormatted }}%</span>
          <span class="card-sub-info">{{ liveStats.coresLabel }}</span>
        </div>
        <div class="card-right-tag tag-live">LIVE</div>
      </div>

      <div class="health-stat-card live-card">
        <div class="card-left-icon icon-ram">
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.3">
            <rect x="3" y="4" width="18" height="7" rx="2"></rect>
            <rect x="3" y="13" width="18" height="7" rx="2"></rect>
          </svg>
        </div>
        <div class="card-middle-content">
          <span class="card-label">Live Memory</span>
          <span class="card-number">{{ formatBytesCompact(liveStats.memory) }}</span>
          <span class="card-sub-info">{{ liveMemSubtitle }}</span>
        </div>
        <div class="card-right-tag tag-mem">RAM</div>
      </div>

      <div class="health-stat-card live-card">
        <div class="card-left-icon icon-net">
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M7 17V3M7 3l-4 4M7 3l4 4M17 7v14m0 0l-4-4m4 4l4-4"></path>
          </svg>
        </div>
        <div class="card-middle-content">
          <span class="card-label">Network I/O</span>
          <span class="card-number compact-num">
            <em class="io-sym sym-rx">↓</em>{{ formatRateCompact(liveStats.netRxRate) }} <span class="io-sep">·</span> <em class="io-sym sym-tx">↑</em>{{ formatRateCompact(liveStats.netTxRate) }}
          </span>
          <span class="card-sub-info">
            Total {{ formatBytesCompact(liveStats.netRx) }} / {{ formatBytesCompact(liveStats.netTx) }}
          </span>
        </div>
        <div class="card-right-tag tag-net">NET</div>
      </div>

      <div class="health-stat-card live-card">
        <div class="card-left-icon icon-disk">
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
            <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
            <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
            <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
          </svg>
        </div>
        <div class="card-middle-content">
          <span class="card-label">Disk I/O &amp; PIDs</span>
          <span class="card-number compact-num">
            <em class="io-sym sym-read">R</em> {{ formatBytesCompact(liveStats.blkRead) }} <span class="io-sep">·</span> <em class="io-sym sym-write">W</em> {{ formatBytesCompact(liveStats.blkWrite) }}
          </span>
          <span class="card-sub-info">
            PIDs: {{ liveStats.pids }}{{ liveStats.pidsLimit > 0 ? ` / ${liveStats.pidsLimit}` : ' (unlimited)' }}
          </span>
        </div>
        <div class="card-right-tag tag-disk">I/O</div>
      </div>
    </section>

    <!-- 4 Metric Cards Row -->
    <section class="health-metrics-row">
      <!-- 1. Avg CPU Load -->
      <div class="health-stat-card summary-card card-glow-cyan">
        <div class="summary-card-top">
          <div class="card-left-icon icon-cpu-cyan">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="4" y="4" width="16" height="16" rx="2"></rect>
              <rect x="9" y="9" width="6" height="6"></rect>
              <line x1="9" y1="1" x2="9" y2="4"></line>
              <line x1="15" y1="1" x2="15" y2="4"></line>
              <line x1="9" y1="20" x2="9" y2="23"></line>
              <line x1="15" y1="20" x2="15" y2="23"></line>
              <line x1="20" y1="9" x2="23" y2="9"></line>
              <line x1="20" y1="14" x2="23" y2="14"></line>
              <line x1="1" y1="9" x2="4" y2="9"></line>
              <line x1="1" y1="14" x2="4" y2="14"></line>
            </svg>
          </div>
          <div class="card-middle-content">
            <span class="card-label">Avg CPU Load</span>
            <span class="card-number">{{ avgCpu }}%</span>
          </div>
          <div class="card-right-tag tag-avg">AVG</div>
        </div>
        <div class="summary-card-footer">
          <span class="footer-meta-text" :class="cpuTrendClass">{{ cpuTrendLabel }}</span>
          <svg v-if="cpuSparkPoints" class="mini-spark" viewBox="0 0 58 18" preserveAspectRatio="none">
            <polyline fill="none" stroke="#38bdf8" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" :points="cpuSparkPoints" />
          </svg>
        </div>
      </div>

      <!-- 2. Peak CPU Spike -->
      <div class="health-stat-card summary-card card-glow-red" :class="{ 'is-spike-card': Number(maxCpu) > 85 }">
        <div class="summary-card-top">
          <div class="card-left-icon icon-bell">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.1">
              <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
              <line x1="12" y1="9" x2="12" y2="13"></line>
              <line x1="12" y1="17" x2="12.01" y2="17"></line>
            </svg>
          </div>
          <div class="card-middle-content">
            <span class="card-label">Peak CPU Spike</span>
            <span class="card-number">{{ maxCpu }}%</span>
          </div>
          <div class="card-right-tag tag-peak">PEAK</div>
        </div>
        <div class="summary-card-footer">
          <span class="footer-meta-text meta-red">{{ peakCpuTime ? `at ${peakCpuTime}` : 'No data' }}</span>
          <span v-if="peakSatLabel" class="footer-meta-sub">{{ peakSatLabel }}</span>
        </div>
      </div>

      <!-- 3. Avg Memory -->
      <div class="health-stat-card summary-card card-glow-green">
        <div class="summary-card-top">
          <div class="card-left-icon icon-ram">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.3">
              <rect x="3" y="4" width="18" height="7" rx="2"></rect>
              <rect x="3" y="13" width="18" height="7" rx="2"></rect>
            </svg>
          </div>
          <div class="card-middle-content">
            <span class="card-label">Avg Memory</span>
            <span class="card-number">{{ avgMem }} {{ memUnit }}</span>
          </div>
          <div class="card-right-tag tag-mem">MEM</div>
        </div>
        <div class="summary-card-footer">
          <span class="footer-meta-text">{{ avgMemPctLabel }}</span>
          <svg v-if="memSparkPoints" class="mini-spark" viewBox="0 0 58 18" preserveAspectRatio="none">
            <polyline fill="none" stroke="#10b981" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" :points="memSparkPoints" />
          </svg>
        </div>
      </div>

      <!-- 4. Peak Memory -->
      <div class="health-stat-card summary-card card-glow-amber">
        <div class="summary-card-top">
          <div class="card-left-icon icon-layers">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
              <polyline points="2 17 12 22 22 17"></polyline>
              <polyline points="2 12 12 17 22 12"></polyline>
            </svg>
          </div>
          <div class="card-middle-content">
            <span class="card-label">Peak Memory</span>
            <span class="card-number">{{ maxMem }} {{ memUnit }}</span>
          </div>
          <div class="card-right-tag tag-max">MAX</div>
        </div>
        <div class="summary-card-footer">
          <span class="footer-meta-text meta-amber">{{ peakMemTime ? `at ${peakMemTime}` : 'No data' }}</span>
          <svg v-if="memSparkPoints" class="mini-spark" viewBox="0 0 58 18" preserveAspectRatio="none">
            <polyline fill="none" stroke="#f59e0b" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" :points="memSparkPoints" />
          </svg>
        </div>
      </div>
    </section>

    <!-- Side-by-Side Charts -->
    <section class="health-charts-grid">
      <!-- CPU Chart Card -->
      <div class="chart-card">
        <div class="chart-card-top">
          <div class="chart-title-group">
            <h2 class="chart-title">CPU Utilization</h2>
            <span class="chart-badge badge-warn">Warn: 85%</span>
          </div>
          <span class="chart-unit-pill">% Load</span>
        </div>
        <div class="chart-inner-wrap">
          <Line
            v-if="hasHistoryPoints"
            :data="chartData.cpu"
            :options="cpuChartOptions"
          />
          <div v-else-if="loaded" class="chart-no-data">
            No CPU metrics recorded in this range yet.
          </div>
          <div v-else class="chart-empty-pulse"></div>
        </div>
      </div>

      <!-- Memory Chart Card -->
      <div class="chart-card">
        <div class="chart-card-top">
          <div class="chart-title-group">
            <h2 class="chart-title">Memory Consumption</h2>
            <span v-if="memCapacityLabel" class="chart-badge badge-cap">Cap: {{ memCapacityLabel }}</span>
          </div>
          <span class="chart-unit-pill">{{ memUnit === 'MB' ? 'Megabytes' : 'Gigabytes' }}</span>
        </div>
        <div class="chart-inner-wrap">
          <Line
            v-if="hasHistoryPoints"
            :data="chartData.mem"
            :options="memChartOptions"
          />
          <div v-else-if="loaded" class="chart-no-data">
            No memory metrics recorded in this range yet.
          </div>
          <div v-else class="chart-empty-pulse"></div>
        </div>
      </div>
    </section>

    <!-- Custom Range Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showCustomModal" class="modal-overlay">
          <div class="modal-content shadow-2xl">
            <div class="modal-header">
              <h3>Custom Range</h3>
            </div>
            <div class="modal-body">
              <div class="input-group">
                <label>Start Date</label>
                <input type="date" v-model="tempStart" :max="today" class="premium-input" />
              </div>
              <div class="input-group">
                <label>End Date</label>
                <input type="date" v-model="tempEnd" :max="today" class="premium-input" />
              </div>
              <p v-if="modalError" class="error-text">{{ modalError }}</p>
            </div>
            <div class="modal-actions">
              <button @click="showCustomModal = false" class="modal-btn cancel">Cancel</button>
              <button @click="applyCustomRange" class="modal-btn confirm">Apply Range</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import AppIcon from "../components/AppIcon.vue";
import { ref, onMounted, onUnmounted, watch, computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Line } from "vue-chartjs";
import {
  Chart as ChartJS,
  Title,
  Tooltip,
  Legend,
  LineElement,
  LinearScale,
  PointElement,
  CategoryScale,
  Filler,
} from "chart.js";
import { secureStorage } from "../utils/storage";
import { sharedState } from "../utils/sharedState";
import { apiFetch } from "../utils/apiFetch";
import { averageOverTime, parseTime, peakOf } from "../utils/metricHistory";
import { createAuthenticatedWebSocket } from "../utils/wsAuth";
import { logsRouteForContainer } from "../utils/logRoutes";

const docklogChartPlugin = {
  id: "docklogChartPlugin",
  beforeDatasetsDraw(chart) {
    const cfg = chart.options?.plugins?.docklogThresholdLine;
    if (!cfg || !cfg.value || !chart.scales?.y || !chart.chartArea) return;
    const yScale = chart.scales.y;
    if (cfg.value > yScale.max || cfg.value < yScale.min) return;
    const yPx = yScale.getPixelForValue(cfg.value);
    const { left, right } = chart.chartArea;
    const ctx = chart.ctx;
    ctx.save();
    ctx.beginPath();
    ctx.setLineDash([4, 4]);
    ctx.lineWidth = 1;
    ctx.strokeStyle = cfg.color || "rgba(245, 158, 11, 0.7)";
    ctx.moveTo(left, yPx);
    ctx.lineTo(right, yPx);
    ctx.stroke();
    if (cfg.label) {
      ctx.font = "600 10px 'JetBrains Mono', monospace";
      ctx.fillStyle = cfg.color || "rgba(245, 158, 11, 0.85)";
      ctx.textAlign = "right";
      ctx.fillText(cfg.label, right - 4, Math.max(chart.chartArea.top + 10, yPx - 5));
    }
    ctx.restore();
  },
  afterDatasetsDraw(chart) {
    const active = chart.tooltip?._active;
    if (!active || !active.length || !chart.chartArea) return;
    const xPx = active[0].element?.x;
    if (xPx == null) return;
    const { top, bottom } = chart.chartArea;
    const ctx = chart.ctx;
    ctx.save();
    ctx.beginPath();
    ctx.setLineDash([3, 3]);
    ctx.lineWidth = 1;
    ctx.strokeStyle = "rgba(148, 163, 184, 0.32)";
    ctx.moveTo(xPx, top);
    ctx.lineTo(xPx, bottom);
    ctx.stroke();
    ctx.restore();
  },
};

ChartJS.register(
  Title,
  Tooltip,
  Legend,
  LineElement,
  LinearScale,
  PointElement,
  CategoryScale,
  Filler,
  docklogChartPlugin,
);

const isDark = computed(() => sharedState.theme === 'dark');
const route = useRoute();
const router = useRouter();
const containerId = computed(() => (route.params.id ? String(route.params.id) : ""));
const isContainerHealth = computed(() => !!containerId.value);
const containerMeta = ref({
  name: "",
  image: "",
  state: "",
  uptime: "",
  restarts: 0,
  oomKilled: false,
  cpuLimitLabel: "Unlimited",
  memLimitLabel: "Unlimited",
  memoryLimitBytes: 0,
  isSwarm: false,
});
const loaded = ref(false);
const hasDrawnOnce = ref(false);
const liveStreamActive = ref(false);
const livePaused = ref(false);

const showLiveToggle = computed(() => {
  if (isContainerHealth.value) {
    return containerMeta.value.state === "running" && (liveStreamActive.value || livePaused.value);
  }
  return liveStreamActive.value || livePaused.value;
});

const liveStats = ref({
  cpu: 0,
  cpuFormatted: "0.00",
  coresLabel: "-",
  memory: 0,
  memoryLimit: 0,
  netRx: 0,
  netTx: 0,
  netRxRate: 0,
  netTxRate: 0,
  blkRead: 0,
  blkWrite: 0,
  pids: 0,
  pidsLimit: 0,
});

let liveStatsWs = null;
let liveStatsRetryTimer = null;
let lastChartAppendMs = 0;
let viewMounted = false;

const filters = [
  { label: "1H", short: "1H", note: "Last hour", value: 1 },
  { label: "6H", short: "6H", note: "Last 6 hours", value: 6 },
  { label: "12H", short: "12H", note: "Last 12 hours", value: 12 },
  { label: "24H", short: "24H", note: "Last 24 hours", value: 24 },
];

const activeFilter = ref(24);
const customStart = ref("");
const customEnd = ref("");
const tempStart = ref("");
const tempEnd = ref("");
const showCustomModal = ref(false);
const modalError = ref("");
const today = new Date().toISOString().split("T")[0];

const history = ref([]);
const clockTick = ref(0);
let clockTickTimer = null;

const parseLocalDateInput = (val, endOfDay = false) => {
  if (!val) return new Date();
  const parts = String(val).split("-").map(Number);
  if (parts.length === 3 && parts.every((n) => Number.isFinite(n))) {
    const d = new Date(parts[0], parts[1] - 1, parts[2]);
    if (endOfDay) d.setHours(23, 59, 59, 999);
    else d.setHours(0, 0, 0, 0);
    return d;
  }
  const d = new Date(val);
  if (endOfDay) d.setHours(23, 59, 59, 999);
  return d;
};

const formatTimeLabel = (date) => {
  const now = new Date();
  const isToday = date.toDateString() === now.toDateString();
  return isToday
    ? date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
    : `${date.toLocaleDateString([], { month: "short", day: "numeric" })} ${date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`;
};

const availableHours = computed(() => {
  void clockTick.value;
  if (history.value.length === 0) return 0;
  const timestamps = history.value.map((h) => parseTime(h.timestamp).getTime());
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
const chartData = ref({
  cpu: { labels: [], datasets: [] },
  mem: { labels: [], datasets: [] },
});

const activeHistory = computed(() => {
  void clockTick.value;
  let start, end;
  if (activeFilter.value === "custom") {
    if (!customStart.value || !customEnd.value) return history.value;
    start = parseLocalDateInput(customStart.value, false);
    end = parseLocalDateInput(customEnd.value, true);
  } else {
    end = new Date();
    start = new Date(end.getTime() - activeFilter.value * 60 * 60 * 1000);
  }
  return history.value.filter((h) => {
    const t = parseTime(h.timestamp);
    return t >= start && t <= end;
  });
});

const getActiveRange = () => {
  if (activeFilter.value === "custom" && customStart.value && customEnd.value) {
    const start = parseLocalDateInput(customStart.value, false);
    const end = parseLocalDateInput(customEnd.value, true);
    return { start, end };
  }
  const end = new Date();
  const start = new Date(end.getTime() - activeFilter.value * 60 * 60 * 1000);
  return { start, end };
};

const formatCpuPercent = (val) => {
  const num = Number(val || 0);
  if (Math.abs(Number(num.toFixed(1))) === 0) {
    return num.toFixed(2);
  }
  return num.toFixed(1);
};

const avgCpu = computed(() => {
  if (!activeHistory.value.length) return "0.00";
  return formatCpuPercent(averageOverTime(activeHistory.value, "cpu"));
});

const peakCpuObj = computed(() => {
  if (!activeHistory.value.length) return null;
  return activeHistory.value.reduce((max, h) => (!max || peakOf(h, "cpu") > peakOf(max, "cpu") ? h : max), null);
});

const maxCpu = computed(() => {
  return peakCpuObj.value ? formatCpuPercent(peakOf(peakCpuObj.value, "cpu")) : "0.00";
});

const peakCpuTime = computed(() => {
  return peakCpuObj.value ? formatTimeLabel(parseTime(peakCpuObj.value.timestamp)) : "";
});

const avgMem = computed(() => {
  if (!activeHistory.value.length) return "0.00";
  const divisor = memUnit.value === "MB" ? 1024 * 1024 : 1024 * 1024 * 1024;
  return (averageOverTime(activeHistory.value, "memory") / divisor).toFixed(2);
});

const peakMemObj = computed(() => {
  if (!activeHistory.value.length) return null;
  return activeHistory.value.reduce((max, h) => (!max || peakOf(h, "memory") > peakOf(max, "memory") ? h : max), null);
});

const memUnit = computed(() => {
  if (!isContainerHealth.value) return "GB";
  const peak = peakMemObj.value ? peakOf(peakMemObj.value, "memory") : 0;
  return peak < 1024 * 1024 * 1024 ? "MB" : "GB";
});

const hasHistoryPoints = computed(() => activeHistory.value.length > 0 && chartData.value.cpu.labels.length > 0);

const maxMem = computed(() => {
  if (!peakMemObj.value) return "0.00";
  const divisor = memUnit.value === "MB" ? 1024 * 1024 : 1024 * 1024 * 1024;
  return (peakOf(peakMemObj.value, "memory") / divisor).toFixed(2);
});

const peakMemTime = computed(() => {
  return peakMemObj.value ? formatTimeLabel(parseTime(peakMemObj.value.timestamp)) : "";
});

const systemHostBadge = computed(() => {
  const cores = sharedState.systemStats?.cores;
  const totalMem = Number(sharedState.systemStats?.total_memory || 0);
  if (!cores && !totalMem) return "";
  const parts = [];
  if (cores) parts.push(`${cores} Cores`);
  if (totalMem > 0) parts.push(formatBytesCompact(totalMem));
  return parts.join(" · ");
});

const memCapacityBytes = computed(() => {
  if (isContainerHealth.value) {
    return (
      Number(containerMeta.value.memoryLimitBytes || 0) ||
      Number(liveStats.value.memoryLimit || 0) ||
      Number(sharedState.systemStats?.total_memory || 0)
    );
  }
  return Number(sharedState.systemStats?.total_memory || 0);
});

const memCapacityLabel = computed(() => {
  return memCapacityBytes.value > 0 ? formatBytesCompact(memCapacityBytes.value) : "";
});

const avgMemPctLabel = computed(() => {
  const list = activeHistory.value;
  const cap = memCapacityBytes.value;
  if (!list.length || cap <= 0) return "Usage summary";
  const avgBytes = averageOverTime(list, "memory");
  const pct = ((avgBytes / cap) * 100).toFixed(1);
  return `${pct}% of ${formatBytesCompact(cap)}`;
});

const cpuTrendDelta = computed(() => {
  const list = activeHistory.value;
  if (list.length < 4) return null;
  const mid = Math.floor(list.length / 2);
  const firstAvg = averageOverTime(list.slice(0, mid), "cpu");
  const secondAvg = averageOverTime(list.slice(mid), "cpu");
  return secondAvg - firstAvg;
});

const cpuTrendLabel = computed(() => {
  if (cpuTrendDelta.value === null) return "Current window";
  const d = cpuTrendDelta.value;
  if (Math.abs(d) < 0.05) return "Steady vs prev";
  return d > 0 ? `↗ +${d.toFixed(1)}% vs prev` : `↘ ${d.toFixed(1)}% vs prev`;
});

const cpuTrendClass = computed(() => {
  if (cpuTrendDelta.value === null) return "";
  if (cpuTrendDelta.value > 1) return "meta-amber";
  if (cpuTrendDelta.value < -0.1) return "meta-cyan";
  return "";
});

const peakSatLabel = computed(() => {
  const peak = Number(maxCpu.value || 0);
  const cores = sharedState.systemStats?.cores;
  if (peak > 85 && cores) return `${cores}/${cores} cores sat.`;
  if (peak > 85) return "High load spike";
  return "";
});

const buildSparklinePoints = (nums, width = 58, height = 18) => {
  if (!nums || nums.length < 2) return "";
  const maxSamples = 16;
  const step = nums.length > maxSamples ? (nums.length - 1) / (maxSamples - 1) : 1;
  const sampled = [];
  if (nums.length > maxSamples) {
    for (let i = 0; i < maxSamples; i++) {
      sampled.push(nums[Math.round(i * step)]);
    }
  } else {
    sampled.push(...nums);
  }
  const min = Math.min(...sampled);
  const max = Math.max(...sampled);
  const span = max - min || 1;
  const padY = 2;
  const innerH = height - padY * 2;
  return sampled
    .map((v, idx) => {
      const x = ((idx / (sampled.length - 1)) * width).toFixed(1);
      const y = (padY + innerH - ((v - min) / span) * innerH).toFixed(1);
      return `${x},${y}`;
    })
    .join(" ");
};

const cpuSparkPoints = computed(() => {
  return buildSparklinePoints(activeHistory.value.map((h) => Number(peakOf(h, "cpu")) || 0));
});

const memSparkPoints = computed(() => {
  return buildSparklinePoints(activeHistory.value.map((h) => Number(peakOf(h, "memory")) || 0));
});

const applyCustomRange = () => {
  if (!tempStart.value || !tempEnd.value) {
    modalError.value = "Select both dates";
    return;
  }
  modalError.value = "";
  customStart.value = tempStart.value;
  customEnd.value = tempEnd.value;
  activeFilter.value = "custom";
  showCustomModal.value = false;
  updateUrl();
};

const syncStateFromUrl = () => {
  const { range, start, end } = route.query;
  if (range) {
    activeFilter.value = range === "custom" ? "custom" : parseInt(range);
  }
  if (start) customStart.value = start;
  if (end) customEnd.value = end;
};

const updateUrl = () => {
  const query = { ...route.query };
  query.range = activeFilter.value;
  if (activeFilter.value === "custom") {
    query.start = customStart.value;
    query.end = customEnd.value;
  } else {
    delete query.start;
    delete query.end;
  }
  router.replace({ query });
};

const formatBytesCompact = (bytes) => {
  const b = Number(bytes) || 0;
  if (b <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(1024)));
  const val = b / Math.pow(1024, idx);
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(val >= 10 ? 1 : 2)} ${units[idx]}`;
};

const formatRateCompact = (bytesPerSec) => `${formatBytesCompact(bytesPerSec)}/s`;

const formatUptimeAgo = (startedAt) => {
  if (!startedAt) return "";
  const start = new Date(startedAt);
  if (Number.isNaN(start.getTime())) return "";
  const diffSec = Math.max(0, Math.floor((Date.now() - start.getTime()) / 1000));
  if (diffSec < 60) return `${diffSec}s`;
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ${Math.floor((diffSec % 3600) / 60)}m`;
  return `${Math.floor(diffSec / 86400)}d ${Math.floor((diffSec % 86400) / 3600)}h`;
};

const formatCpuLimit = (hostConfig) => {
  if (!hostConfig) return "Unlimited";
  const nano = Number(hostConfig.NanoCpus || hostConfig.NanoCPUs || 0);
  if (nano > 0) {
    return `${(nano / 1e9).toFixed(2).replace(/\.?0+$/, "")} vCPU`;
  }
  const quota = Number(hostConfig.CpuQuota || hostConfig.CPUQuota || 0);
  if (quota > 0) {
    const period = Number(hostConfig.CpuPeriod || hostConfig.CPUPeriod || 100000) || 100000;
    return `${(quota / period).toFixed(2).replace(/\.?0+$/, "")} vCPU`;
  }
  return "Unlimited";
};

const defaultContainerMeta = () => ({
  name: "",
  image: "",
  state: "",
  uptime: "",
  restarts: 0,
  oomKilled: false,
  cpuLimitLabel: "Unlimited",
  memLimitLabel: "Unlimited",
  memoryLimitBytes: 0,
  isSwarm: false,
});

const resetLiveStats = () => {
  liveStats.value = {
    cpu: 0,
    cpuFormatted: "0.00",
    coresLabel: "-",
    memory: 0,
    memoryLimit: 0,
    netRx: 0,
    netTx: 0,
    netRxRate: 0,
    netTxRate: 0,
    blkRead: 0,
    blkWrite: 0,
    pids: 0,
    pidsLimit: 0,
  };
};

const liveMemSubtitle = computed(() => {
  const limit = liveStats.value.memoryLimit || containerMeta.value.memoryLimitBytes || 0;
  if (limit > 0) {
    const pct = ((liveStats.value.memory / limit) * 100).toFixed(1);
    return `${pct}% of ${formatBytesCompact(limit)}`;
  }
  return "No hard limit";
});

const goToContainerLogs = () => {
  if (!containerId.value) return;
  router.push(logsRouteForContainer(containerId.value, containerMeta.value.isSwarm));
};

const exportMetricsCsv = () => {
  if (!activeHistory.value.length) return;
  const rows = ["timestamp,cpu_percent,memory_bytes,cpu_percent_peak,memory_bytes_peak"];
  for (const item of activeHistory.value) {
    const ts = parseTime(item.timestamp).toISOString();
    const cpu = typeof item.cpu === "number" ? item.cpu.toFixed(4) : "0";
    const mem = Number(item.memory) || 0;
    rows.push(`${ts},${cpu},${mem},${Number(peakOf(item, "cpu") || 0).toFixed(4)},${Number(peakOf(item, "memory")) || 0}`);
  }
  const blob = new Blob([rows.join("\n")], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  const slug = (containerMeta.value.name || containerId.value || "system").replace(/[^a-zA-Z0-9._-]+/g, "-");
  a.href = url;
  a.download = `${slug}-metrics.csv`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
};

// Room for a day of minutes, a week of averages and hours of live points
const maxHistoryPoints = 8000;

const appendLiveHistoryPoint = (cpuVal, memVal) => {
  if (livePaused.value || activeFilter.value === "custom") return;
  const now = Date.now();
  if (now - lastChartAppendMs < 5000) return;
  lastChartAppendMs = now;
  const point = {
    timestamp: new Date(now).toISOString(),
    cpu: cpuVal,
    memory: memVal,
  };
  history.value =
    history.value.length >= maxHistoryPoints
      ? [...history.value.slice(1 - maxHistoryPoints), point]
      : [...history.value, point];
  updateCharts();
};

const toggleLivePause = () => {
  livePaused.value = !livePaused.value;
  if (livePaused.value) {
    if (isContainerHealth.value) {
      stopLiveContainerStats();
    } else {
      liveStreamActive.value = false;
    }
  } else {
    lastChartAppendMs = 0;
    if (isContainerHealth.value) {
      connectLiveContainerStats();
    } else if (Number(sharedState.systemStats?.total_memory || 0) > 0) {
      liveStreamActive.value = true;
      const cpuVal = Number(sharedState.systemStats?.cpu);
      const memBytes = typeof sharedState.systemStats?.memory === "number" ? sharedState.systemStats.memory : NaN;
      if (Number.isFinite(cpuVal) && Number.isFinite(memBytes)) {
        appendLiveHistoryPoint(cpuVal, memBytes);
      }
    }
  }
};

const stopLiveContainerStats = () => {
  liveStreamActive.value = false;
  if (liveStatsRetryTimer) {
    clearTimeout(liveStatsRetryTimer);
    liveStatsRetryTimer = null;
  }
  if (liveStatsWs) {
    const ws = liveStatsWs;
    liveStatsWs = null;
    ws.onclose = null;
    ws.close();
  }
};

const connectLiveContainerStats = () => {
  stopLiveContainerStats();
  if (
    !viewMounted ||
    livePaused.value ||
    !isContainerHealth.value ||
    containerMeta.value.state !== "running" ||
    document.hidden
  ) {
    return;
  }

  const ws = createAuthenticatedWebSocket(`/ws/containers/${encodeURIComponent(containerId.value)}/stats`);
  liveStatsWs = ws;
  ws.onopen = () => {
    if (liveStatsWs === ws) liveStreamActive.value = true;
  };

  ws.onmessage = (event) => {
    if (liveStatsWs !== ws || !viewMounted || livePaused.value) return;
    try {
      const data = JSON.parse(event.data);
      const cpuVal = Number(data.cpu) || 0;
      const cores = Number(data.cores) || 0;
      const memVal = Number(data.memory) || 0;
      const rawPidsLimit = Number(data.pids_limit) || 0;
      liveStats.value = {
        cpu: cpuVal,
        cpuFormatted: formatCpuPercent(cpuVal),
        coresLabel: cores > 0 ? `/ ${cores} Cores` : "-",
        memory: memVal,
        memoryLimit: Number(data.memory_limit) || 0,
        netRx: Number(data.net_rx) || 0,
        netTx: Number(data.net_tx) || 0,
        netRxRate: Number(data.net_rx_rate) || 0,
        netTxRate: Number(data.net_tx_rate) || 0,
        blkRead: Number(data.blk_read) || 0,
        blkWrite: Number(data.blk_write) || 0,
        pids: Number(data.pids) || 0,
        pidsLimit: rawPidsLimit > 0 && rawPidsLimit < 1e12 ? rawPidsLimit : 0,
      };

      appendLiveHistoryPoint(cpuVal, memVal);
    } catch {
      // Ignore malformed stats frame
    }
  };

  ws.onclose = () => {
    if (liveStatsWs !== ws) return;
    liveStatsWs = null;
    liveStreamActive.value = false;
    if (
      viewMounted &&
      !livePaused.value &&
      isContainerHealth.value &&
      containerMeta.value.state === "running" &&
      !document.hidden
    ) {
      liveStatsRetryTimer = setTimeout(connectLiveContainerStats, 3000);
    }
  };
};

const handleVisibilityChange = () => {
  if (document.hidden) {
    liveStreamActive.value = false;
    stopLiveContainerStats();
  } else if (!livePaused.value) {
    if (isContainerHealth.value) {
      connectLiveContainerStats();
    } else if (Number(sharedState.systemStats?.total_memory || 0) > 0) {
      liveStreamActive.value = true;
    }
  }
};

const makeChartOptions = (unit, showLegend = false, extra = {}) => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: { duration: hasDrawnOnce.value ? 0 : 700, easing: "easeOutQuart" },
  interaction: { mode: "index", intersect: false },
  scales: {
    y: {
      beginAtZero: true,
      grid: { color: isDark.value ? "rgba(255, 255, 255, 0.04)" : "rgba(0, 0, 0, 0.04)" },
      ticks: {
        color: isDark.value ? "rgba(255, 255, 255, 0.42)" : "rgba(0, 0, 0, 0.45)",
        font: { size: 10, family: "JetBrains Mono" },
        maxTicksLimit: 6,
        callback: (value) => {
          if (unit === "%") return `${Math.round(Number(value))}%`;
          return `${Number(value).toFixed(unit === "GB" ? 1 : 0)} ${unit}`;
        },
      },
    },
    x: {
      grid: { display: false },
      ticks: {
        color: isDark.value ? "rgba(255, 255, 255, 0.34)" : "rgba(0, 0, 0, 0.35)",
        font: { size: 9, family: "JetBrains Mono" },
        maxRotation: 0,
        maxTicksLimit: 8,
      },
    },
  },
  plugins: {
    docklogThresholdLine: extra.thresholdLine || null,
    legend: {
      display: showLegend,
      position: "top",
      align: "end",
      labels: {
        color: isDark.value ? "#94a3b8" : "#475569",
        boxWidth: 16,
        boxHeight: 2,
        font: { size: 11, weight: "600" },
        padding: 10,
      },
    },
    tooltip: {
      backgroundColor: isDark.value ? "#0b111c" : "#ffffff",
      titleColor: isDark.value ? "#f1f5f9" : "#0f172a",
      bodyColor: isDark.value ? "#cbd5e1" : "#334155",
      borderColor: isDark.value ? "rgba(148, 163, 184, 0.22)" : "#cbd5e1",
      borderWidth: 1,
      padding: 12,
      cornerRadius: 10,
      titleFont: { family: "JetBrains Mono", size: 11, weight: "700" },
      bodyFont: { family: "JetBrains Mono", size: 11, weight: "600" },
      titleMarginBottom: 6,
      bodySpacing: 4,
      displayColors: showLegend,
      callbacks: {
        label: (item) => {
          const val =
            unit === "%" && typeof item.raw === "number"
              ? `${formatCpuPercent(item.raw)}%`
              : `${item.formattedValue} ${unit}`;
          if (showLegend) return `${item.dataset.label}: ${val}`;
          return unit === "%" ? `CPU Load:  ${val}` : `Memory:     ${val}`;
        },
        afterLabel: extra.afterLabel || undefined,
      },
    },
  },
  elements: {
    point: { radius: 0, hoverRadius: 5, hoverBorderWidth: 2.5, hoverBackgroundColor: "#ffffff" },
    line: { tension: 0.4 },
  },
});

const cpuChartOptions = computed(() => {
  const values = chartData.value.cpu.datasets[0]?.data?.filter((v) => v != null) ?? [];
  const dataMax = values.length ? Math.max(...values) : 0;
  const cores = Number(sharedState.systemStats?.cores || 0);
  const thresholdLine = {
    value: 85,
    color: "rgba(245, 158, 11, 0.72)",
    label: "85% Threshold",
  };
  const opts = makeChartOptions("%", false, {
    thresholdLine,
    afterLabel: (item) => {
      if (cores <= 0 || typeof item.raw !== "number") return "";
      const load = (item.raw / 100) * cores;
      return `Load Avg:  ${load.toFixed(2)} / ${cores.toFixed(2)}`;
    },
  });
  if (dataMax >= 45) {
    opts.scales.y.suggestedMax = 100;
  } else if (dataMax > 0) {
    opts.scales.y.suggestedMax = Math.min(100, Math.ceil(dataMax * 1.15));
  }
  return opts;
});
const memChartOptions = computed(() => {
  const hasLimitLine = chartData.value.mem.datasets.length > 1;
  const memDivisor = memUnit.value === "MB" ? 1024 * 1024 : 1024 * 1024 * 1024;
  const capBytes = memCapacityBytes.value;
  let thresholdLine = null;
  let softUnit = 0;
  if (!hasLimitLine && capBytes > 0) {
    const softBytes = capBytes * 0.8;
    softUnit = softBytes / memDivisor;
    thresholdLine = {
      value: softUnit,
      color: "rgba(16, 185, 129, 0.62)",
      label: `${softUnit.toFixed(2)} ${memUnit.value} Soft Limit`,
    };
  }
  const opts = makeChartOptions(memUnit.value, hasLimitLine, {
    thresholdLine,
    afterLabel: (item) => {
      if (item.datasetIndex !== 0 || capBytes <= 0 || typeof item.raw !== "number") return "";
      const usedBytes = item.raw * memDivisor;
      const pct = ((usedBytes / capBytes) * 100).toFixed(1);
      return `Allocated:  ${pct}% of ${formatBytesCompact(capBytes)}`;
    },
  });
  const values = chartData.value.mem.datasets[0]?.data?.filter((v) => v != null) ?? [];
  const dataMax = values.length ? Math.max(...values) : 0;
  const limitMax =
    hasLimitLine && containerMeta.value.memoryLimitBytes > 0
      ? containerMeta.value.memoryLimitBytes / memDivisor
      : 0;
  const includeLimit = limitMax > 0 && (dataMax === 0 || limitMax <= dataMax * 8);
  const includeSoft = !isContainerHealth.value && softUnit > 0 && (dataMax === 0 || softUnit <= dataMax * 4.5);
  let maxRef = dataMax;
  if (includeLimit) maxRef = Math.max(maxRef, limitMax);
  if (includeSoft) maxRef = Math.max(maxRef, softUnit);
  if (maxRef > 0) {
    opts.scales.y.suggestedMax = Math.ceil(maxRef * 1.15 * 100) / 100;
  }
  return opts;
});

watch(
  () => sharedState.theme,
  () => {
    updateCharts();
  },
);

let fetchSeq = 0;

const fetchData = async () => {
  const mySeq = ++fetchSeq;
  loaded.value = false;
  try {
    const token = secureStorage.getItem("token");
    const headers = { Authorization: `Bearer ${token}` };

    if (isContainerHealth.value) {
      const id = encodeURIComponent(containerId.value);
      const [histRes, inspectRes] = await Promise.all([
        apiFetch(`/api/containers/${id}/history?days=7`, { headers }),
        apiFetch(`/api/containers/${id}/inspect`, { headers }).catch(() => null),
      ]);
      if (mySeq !== fetchSeq || !viewMounted) return;

      if (inspectRes && inspectRes.ok) {
        const inspect = await inspectRes.json();
        const ctr = inspect.Container && typeof inspect.Container === "object" ? inspect.Container : inspect;
        const hostCfg = ctr.HostConfig || {};
        const memLimitBytes = Number(hostCfg.Memory) || 0;
        const stateObj = ctr.State || {};
        const stateStr = (stateObj.Status || (stateObj.Running ? "running" : "") || "").toLowerCase();
        const isRunning = stateStr === "running" || stateObj.Running === true;
        const swarmSvcId = ctr.Config?.Labels?.["com.docker.swarm.service.id"];
        containerMeta.value = {
          name: (ctr.Name || "").replace(/^\//, ""),
          image: ctr.Config?.Image || "",
          state: stateStr || "unknown",
          uptime: isRunning ? formatUptimeAgo(stateObj.StartedAt) : "",
          restarts: Number(ctr.RestartCount) || 0,
          oomKilled: Boolean(stateObj.OOMKilled),
          cpuLimitLabel: formatCpuLimit(hostCfg),
          memLimitLabel: memLimitBytes > 0 ? formatBytesCompact(memLimitBytes) : "Unlimited",
          memoryLimitBytes: memLimitBytes,
          isSwarm: Boolean(swarmSvcId),
        };
      } else {
        containerMeta.value = defaultContainerMeta();
      }

      if (histRes.ok) {
        const data = await histRes.json();
        const list = Array.isArray(data) ? data : [];
        history.value = list.sort((a, b) => parseTime(a.timestamp) - parseTime(b.timestamp));
      } else {
        history.value = [];
      }
    } else {
      stopLiveContainerStats();
      resetLiveStats();
      containerMeta.value = defaultContainerMeta();
      const res = await apiFetch("/api/system/history", { headers });
      if (mySeq !== fetchSeq || !viewMounted) return;
      if (res.ok) {
        const data = await res.json();
        const list = Array.isArray(data) ? data : [];
        history.value = list.sort((a, b) => parseTime(a.timestamp) - parseTime(b.timestamp));
      } else {
        history.value = [];
      }
    }

    if (!route.query.range && activeFilter.value !== "custom") {
      activeFilter.value = 1;
    }

    updateCharts();
    if (isContainerHealth.value) {
      connectLiveContainerStats();
    } else if (!livePaused.value && !document.hidden && Number(sharedState.systemStats?.total_memory || 0) > 0) {
      liveStreamActive.value = true;
    }
  } catch (err) {
    console.error(err);
  } finally {
    loaded.value = true;
  }
};

const updateCharts = () => {
  const { start: startTime, end: endTime } = getActiveRange();
  const rangeHours = Math.max((endTime.getTime() - startTime.getTime()) / (1000 * 60 * 60), 1 / 60);
  const now = new Date();

  // 1. Generate fixed timeline bins (e.g., 60 bins for any range)
  const binCount = 60;
  const binSizeMs = (rangeHours * 60 * 60 * 1000) / binCount;
  const timeline = [];

  for (let i = 0; i <= binCount; i++) {
    const t = new Date(startTime.getTime() + i * binSizeMs);
    const isToday = t.toDateString() === now.toDateString();
    const label = isToday
      ? t.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
      : `${t.toLocaleDateString([], { month: "short", day: "numeric" })} ${t.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`;

    timeline.push({
      time: t,
      label,
      cpu: null,
      mem: null,
    });
  }

  // 2. Map filtered history to bins (peak CPU + peak memory per bin, matching summary cards)
  activeHistory.value.forEach((h) => {
    const hTime = parseTime(h.timestamp);
    const binIndex = Math.floor((hTime.getTime() - startTime.getTime()) / binSizeMs);
    if (binIndex >= 0 && binIndex <= binCount) {
      const bin = timeline[binIndex];
      bin.cpu = Math.max(bin.cpu ?? 0, peakOf(h, "cpu"));
      bin.mem = Math.max(bin.mem ?? 0, peakOf(h, "memory"));
    }
  });

  const labels = timeline.map((t) => t.label);

  const cpuFillGradient = (context) => {
    const chart = context.chart;
    const { ctx, chartArea } = chart;
    if (!chartArea) return "rgba(56, 189, 248, 0.14)";
    const grad = ctx.createLinearGradient(0, chartArea.top, 0, chartArea.bottom);
    grad.addColorStop(0, "rgba(56, 189, 248, 0.28)");
    grad.addColorStop(1, "rgba(56, 189, 248, 0.0)");
    return grad;
  };

  const memFillGradient = (context) => {
    const chart = context.chart;
    const { ctx, chartArea } = chart;
    if (!chartArea) return "rgba(16, 185, 129, 0.14)";
    const grad = ctx.createLinearGradient(0, chartArea.top, 0, chartArea.bottom);
    grad.addColorStop(0, "rgba(16, 185, 129, 0.26)");
    grad.addColorStop(1, "rgba(16, 185, 129, 0.0)");
    return grad;
  };

  // Only bridge minor sampling jitter / hourly SQLite intervals, never long offline gaps
  const maxSpanGapBins = rangeHours <= 2 ? 2 : 3;

  chartData.value.cpu = {
    labels,
    datasets: [
      {
        label: "CPU Load",
        data: timeline.map((t) => t.cpu),
        borderColor: "#38bdf8",
        backgroundColor: cpuFillGradient,
        fill: true,
        borderWidth: 2.2,
        spanGaps: maxSpanGapBins,
      },
    ],
  };

  const memDivisor = memUnit.value === "MB" ? 1024 * 1024 : 1024 * 1024 * 1024;
  const memDatasets = [
    {
      label: "Memory",
      data: timeline.map((t) => (t.mem != null ? t.mem / memDivisor : null)),
      borderColor: "#10b981",
      backgroundColor: memFillGradient,
      fill: true,
      borderWidth: 2.2,
      spanGaps: maxSpanGapBins,
    },
  ];
  if (isContainerHealth.value && containerMeta.value.memoryLimitBytes > 0 && labels.length > 0) {
    const limitVal = containerMeta.value.memoryLimitBytes / memDivisor;
    memDatasets.push({
      label: `Limit (${containerMeta.value.memLimitLabel})`,
      data: labels.map(() => limitVal),
      borderColor: "rgba(239, 68, 68, 0.75)",
      borderDash: [6, 4],
      borderWidth: 1.5,
      pointRadius: 0,
      pointHoverRadius: 0,
      fill: false,
    });
  }
  chartData.value.mem = {
    labels,
    datasets: memDatasets,
  };
  hasDrawnOnce.value = true;
};

watch([activeFilter, customStart, customEnd], () => {
  updateCharts();
  updateUrl();
});

watch(containerId, () => {
  stopLiveContainerStats();
  resetLiveStats();
  livePaused.value = false;
  lastChartAppendMs = 0;
  hasDrawnOnce.value = false;
  history.value = [];
  containerMeta.value = defaultContainerMeta();
  fetchData();
});

watch(
  () => sharedState.systemStats,
  (s) => {
    if (!viewMounted || isContainerHealth.value || !loaded.value || livePaused.value || document.hidden) {
      return;
    }
    const cpuVal = Number(s?.cpu);
    const memBytes = typeof s?.memory === "number" ? s.memory : NaN;
    const totalMem = Number(s?.total_memory || 0);
    if (!Number.isFinite(cpuVal) || !Number.isFinite(memBytes) || totalMem <= 0) {
      return;
    }
    liveStreamActive.value = true;
    appendLiveHistoryPoint(cpuVal, memBytes);
  },
  { deep: true },
);

onMounted(() => {
  viewMounted = true;
  clockTickTimer = setInterval(() => {
    clockTick.value++;
  }, 30000);
  document.addEventListener("visibilitychange", handleVisibilityChange);
  syncStateFromUrl();
  fetchData();
});

onUnmounted(() => {
  viewMounted = false;
  if (clockTickTimer) {
    clearInterval(clockTickTimer);
    clockTickTimer = null;
  }
  document.removeEventListener("visibilitychange", handleVisibilityChange);
  stopLiveContainerStats();
});
</script>

<style scoped>
.health-view-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.72rem;
  padding: 0.85rem 1.25rem 1rem;
  max-width: 1440px;
  margin: 0 auto;
  color: #f1f5f9;
}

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

/* 2. 4 Health Stat Cards */
.health-metrics-row {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 0.72rem;
}

.health-stat-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.68rem 0.9rem;
  background: #0d121c;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  gap: 0.65rem;
  transition: transform 0.15s ease, border-color 0.15s ease;
}

[data-theme="light"] .health-stat-card {
  background: #ffffff;
  border-color: #e2e8f0;
}

.health-stat-card:hover {
  border-color: rgba(255, 255, 255, 0.16);
  transform: translateY(-1px);
}

.card-left-icon {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.icon-chip {
  background: rgba(148, 163, 184, 0.12);
  color: #94a3b8;
}

.icon-bell {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
}

.icon-ram {
  background: rgba(34, 197, 94, 0.15);
  color: #22c55e;
}

.icon-layers {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
}

.card-middle-content {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  flex: 1;
  min-width: 0;
}

.card-label {
  font-size: 0.68rem;
  font-weight: 700;
  color: #94a3b8;
  letter-spacing: 0.01em;
  white-space: nowrap;
}

.card-sub-info {
  font-size: 0.65rem;
  font-weight: 600;
  color: var(--accent, #38bdf8);
  font-family: var(--font-mono, monospace);
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.01em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.card-number {
  font-size: 1.18rem;
  font-weight: 800;
  color: #f8fafc;
  letter-spacing: -0.02em;
  line-height: 1.15;
  font-family: var(--font-mono, monospace);
  font-variant-numeric: tabular-nums;
}

[data-theme="light"] .card-number {
  color: #0f172a;
}

.card-right-tag {
  font-size: 0.58rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  padding: 0.14rem 0.44rem;
  border-radius: 5px;
  align-self: flex-start;
}

.tag-avg {
  background: rgba(148, 163, 184, 0.12);
  color: #94a3b8;
}

.tag-peak {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
}

.tag-mem {
  background: rgba(34, 197, 94, 0.15);
  color: #22c55e;
}

.tag-max {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
}

/* 3. Charts Grid */
.health-charts-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
}

.chart-card {
  padding: 0.9rem 1.1rem;
  background: #0d121c;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

[data-theme="light"] .chart-card {
  background: #ffffff;
  border-color: #e2e8f0;
}

.chart-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.chart-title {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 800;
  color: #f8fafc;
}

[data-theme="light"] .chart-title {
  color: #0f172a;
}

.chart-unit-pill {
  font-size: 0.68rem;
  font-weight: 800;
  color: #94a3b8;
  background: #080c14;
  border: 1px solid rgba(255, 255, 255, 0.08);
  padding: 0.2rem 0.65rem;
  border-radius: 6px;
  letter-spacing: 0.03em;
}

[data-theme="light"] .chart-unit-pill {
  background: #f1f5f9;
  border-color: #cbd5e1;
}

.chart-inner-wrap {
  height: clamp(235px, calc(100vh - 335px), 360px);
  position: relative;
}

.health-view-wrap.is-container-mode .chart-inner-wrap {
  height: clamp(195px, calc(100vh - 425px), 295px);
}

.chart-empty-pulse {
  height: 100%;
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);
  animation: pulse 1.5s infinite;
}

.chart-no-data {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.85rem;
  color: #64748b;
  border-radius: 10px;
  border: 1px dashed rgba(255, 255, 255, 0.08);
}

[data-theme="light"] .chart-no-data {
  border-color: #cbd5e1;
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

/* Enhanced Summary Cards with Glow & Sparklines */
.health-stat-card.summary-card {
  position: relative;
  flex-direction: column;
  align-items: stretch;
  gap: 0.55rem;
  padding: 0.78rem 0.95rem 0.68rem;
  overflow: hidden;
}

.summary-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.65rem;
}

.icon-cpu-cyan {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
}

.card-glow-cyan {
  background-image: radial-gradient(120% 90% at 15% 0%, rgba(56, 189, 248, 0.1), transparent 65%);
}

.card-glow-green {
  background-image: radial-gradient(120% 90% at 15% 0%, rgba(16, 185, 129, 0.1), transparent 65%);
}

.card-glow-amber {
  background-image: radial-gradient(120% 90% at 15% 0%, rgba(245, 158, 11, 0.1), transparent 65%);
}

.card-glow-red {
  background-image: radial-gradient(120% 90% at 15% 0%, rgba(239, 68, 68, 0.08), transparent 65%);
}

.health-stat-card.is-spike-card {
  border-color: rgba(244, 63, 94, 0.42);
  background-image: radial-gradient(125% 95% at 20% 0%, rgba(244, 63, 94, 0.16), transparent 70%);
}

[data-theme="light"] .health-stat-card.summary-card {
  background-image: none;
}

[data-theme="light"] .health-stat-card.is-spike-card {
  border-color: rgba(239, 68, 68, 0.45);
  background-image: radial-gradient(125% 95% at 20% 0%, rgba(239, 68, 68, 0.08), transparent 70%);
}

.summary-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  min-height: 18px;
}

.footer-meta-text {
  font-family: var(--font-mono, monospace);
  font-size: 0.67rem;
  font-weight: 600;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.footer-meta-text.meta-cyan { color: #38bdf8; }
.footer-meta-text.meta-red { color: #f87171; }
.footer-meta-text.meta-amber { color: #f59e0b; }

.footer-meta-sub {
  font-family: var(--font-mono, monospace);
  font-size: 0.65rem;
  color: #64748b;
  white-space: nowrap;
}

.mini-spark {
  width: 58px;
  height: 18px;
  flex-shrink: 0;
}

/* Chart Header Badges */
.chart-title-group {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.chart-badge {
  font-family: var(--font-mono, monospace);
  font-size: 0.66rem;
  font-weight: 700;
  padding: 0.14rem 0.48rem;
  border-radius: 6px;
}

.chart-badge.badge-warn {
  background: rgba(245, 158, 11, 0.14);
  color: #f59e0b;
  border: 1px solid rgba(245, 158, 11, 0.3);
}

.chart-badge.badge-cap {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.3);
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

.ctx-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot-run {
  background: #22c55e;
  box-shadow: 0 0 8px rgba(34, 197, 94, 0.65);
}

.dot-stop {
  background: #64748b;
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

.ctx-sub {
  font-family: var(--font-mono, monospace);
  color: #94a3b8;
  font-size: 0.74rem;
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

/* Live Telemetry Cards */
.icon-live {
  background: rgba(56, 189, 248, 0.15);
  color: #38bdf8;
}

.icon-net {
  background: rgba(168, 85, 247, 0.15);
  color: #a855f7;
}

.icon-disk {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
}

.tag-live {
  background: rgba(56, 189, 248, 0.15);
  color: #38bdf8;
}

.tag-net {
  background: rgba(168, 85, 247, 0.15);
  color: #a855f7;
}

.tag-disk {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
}

.card-number.compact-num {
  font-size: 0.94rem;
  line-height: 1.2;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.io-sym {
  font-style: normal;
  font-weight: 800;
  margin-right: 0.12rem;
}

.sym-rx { color: #38bdf8; }
.sym-tx { color: #a855f7; }
.sym-read { color: #f59e0b; }
.sym-write { color: #10b981; }

.io-sep {
  color: #64748b;
  margin: 0 0.1rem;
}

/* Responsive */
@media (max-width: 1200px) {
  .health-metrics-row {
    grid-template-columns: repeat(2, 1fr);
  }
  .health-charts-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .chart-inner-wrap {
    height: 245px;
  }
}

@media (max-width: 640px) {
  .health-metrics-row {
    grid-template-columns: 1fr;
  }
  .chart-inner-wrap {
    height: 250px;
  }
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
  .card-number.compact-num {
    font-size: 0.95rem;
  }
}

.error-text {
  color: #f87171;
  font-size: 0.78rem;
  font-weight: 600;
  margin-top: 0.45rem;
}
</style>
