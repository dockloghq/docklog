<template>
  <section class="health-metrics-row">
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
</template>

<script setup>
import { computed } from "vue";
import { formatBytesCompact } from "./helpers";

const { containerMeta, liveStats } = defineProps(["containerMeta", "liveStats"]);

const formatRateCompact = (bytesPerSec) => `${formatBytesCompact(bytesPerSec)}/s`;

const liveMemSubtitle = computed(() => {
  const limit = liveStats.memoryLimit || containerMeta.memoryLimitBytes || 0;
  if (limit > 0) {
    const pct = ((liveStats.memory / limit) * 100).toFixed(1);
    return `${pct}% of ${formatBytesCompact(limit)}`;
  }
  return "No hard limit";
});
</script>

<style scoped src="./health.css"></style>

<style scoped>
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

@media (max-width: 640px) {
  .card-number.compact-num {
    font-size: 0.95rem;
  }
}
</style>
