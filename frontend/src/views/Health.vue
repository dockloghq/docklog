<template>
  <div class="health-view-wrap animate-fade-in" :class="{ 'is-container-mode': isContainerHealth }">
    <!-- Top Header Banner Card -->
    <HealthHeader
      :is-container-health="isContainerHealth"
      :container-id="containerId"
      :container-meta="containerMeta"
      :max-cpu="maxCpu"
      :live-paused="livePaused"
      :toggle-live-pause="toggleLivePause"
      :active-history="activeHistory"
      :live-stream-active="liveStreamActive"
      :clock-tick="clockTick"
      :history="history"
      v-model:active-filter="activeFilter"
      v-model:show-custom-modal="showCustomModal"
    />

    <!-- Live Telemetry Row (Container Only, Running State) -->
    <ContainerVitals
      v-if="isContainerHealth && containerMeta.state === 'running'"
      :container-meta="containerMeta"
      :live-stats="liveStats"
    />

    <!-- 4 Metric Cards Row -->
    <HealthMetrics
      :max-cpu="maxCpu"
      :mem-unit="memUnit"
      :peak-mem-obj="peakMemObj"
      :active-history="activeHistory"
      :mem-capacity-bytes="memCapacityBytes"
      :peak-cpu-obj="peakCpuObj"
    />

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
import { parseTime, peakOf } from "../utils/metricHistory";
import { createAuthenticatedWebSocket } from "../utils/wsAuth";
import HealthHeader from "./health/HealthHeader.vue";
import ContainerVitals from "./health/ContainerVitals.vue";
import HealthMetrics from "./health/HealthMetrics.vue";
import { formatBytesCompact, formatCpuPercent } from "./health/helpers";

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

const peakCpuObj = computed(() => {
  if (!activeHistory.value.length) return null;
  return activeHistory.value.reduce((max, h) => (!max || peakOf(h, "cpu") > peakOf(max, "cpu") ? h : max), null);
});

const maxCpu = computed(() => {
  return peakCpuObj.value ? formatCpuPercent(peakOf(peakCpuObj.value, "cpu")) : "0.00";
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

<style scoped src="./health/health.css"></style>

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
@media (max-width: 1200px) {
  .health-charts-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .chart-inner-wrap {
    height: 245px;
  }
}

@media (max-width: 640px) {
  .chart-inner-wrap {
    height: 250px;
  }
}

.error-text {
  color: #f87171;
  font-size: 0.78rem;
  font-weight: 600;
  margin-top: 0.45rem;
}
</style>
