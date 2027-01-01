<template>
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
</template>

<script setup>
import { computed } from "vue";
import { Line } from "vue-chartjs";
import { sharedState } from "../../utils/sharedState";
import { averageOverTime, parseTime, peakOf } from "../../utils/metricHistory";
import { formatBytesCompact, formatCpuPercent } from "./helpers";

const { maxCpu, memUnit, peakMemObj, activeHistory, memCapacityBytes, peakCpuObj } = defineProps([
  "maxCpu",
  "memUnit",
  "peakMemObj",
  "activeHistory",
  "memCapacityBytes",
  "peakCpuObj",
]);

const formatTimeLabel = (date) => {
  const now = new Date();
  const isToday = date.toDateString() === now.toDateString();
  return isToday
    ? date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
    : `${date.toLocaleDateString([], { month: "short", day: "numeric" })} ${date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`;
};

const avgCpu = computed(() => {
  if (!activeHistory.length) return "0.00";
  return formatCpuPercent(averageOverTime(activeHistory, "cpu"));
});

const peakCpuTime = computed(() => {
  return peakCpuObj ? formatTimeLabel(parseTime(peakCpuObj.timestamp)) : "";
});

const avgMem = computed(() => {
  if (!activeHistory.length) return "0.00";
  const divisor = memUnit === "MB" ? 1024 * 1024 : 1024 * 1024 * 1024;
  return (averageOverTime(activeHistory, "memory") / divisor).toFixed(2);
});

const maxMem = computed(() => {
  if (!peakMemObj) return "0.00";
  const divisor = memUnit === "MB" ? 1024 * 1024 : 1024 * 1024 * 1024;
  return (peakOf(peakMemObj, "memory") / divisor).toFixed(2);
});

const peakMemTime = computed(() => {
  return peakMemObj ? formatTimeLabel(parseTime(peakMemObj.timestamp)) : "";
});

const avgMemPctLabel = computed(() => {
  const list = activeHistory;
  const cap = memCapacityBytes;
  if (!list.length || cap <= 0) return "Usage summary";
  const avgBytes = averageOverTime(list, "memory");
  const pct = ((avgBytes / cap) * 100).toFixed(1);
  return `${pct}% of ${formatBytesCompact(cap)}`;
});

const cpuTrendDelta = computed(() => {
  const list = activeHistory;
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
  const peak = Number(maxCpu || 0);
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
  return buildSparklinePoints(activeHistory.map((h) => Number(peakOf(h, "cpu")) || 0));
});

const memSparkPoints = computed(() => {
  return buildSparklinePoints(activeHistory.map((h) => Number(peakOf(h, "memory")) || 0));
});
</script>

<style scoped src="./health.css"></style>

<style scoped>
.icon-bell {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
}

.icon-layers {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
}

.tag-avg {
  background: rgba(148, 163, 184, 0.12);
  color: #94a3b8;
}

.tag-peak {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
}

.tag-max {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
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
</style>
