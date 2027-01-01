<template>
  <div :class="['viewer-header', { 'compact-header': compactHeader }]">
    <div class="header-left">
      <div :class="['status-pulse', `status-${resourceState}`]"></div>
      <div class="name-group">
        <span class="c-name">{{ resourceName }}</span>
        <span class="c-id">{{ resourceSubtitle }}</span>
      </div>
    </div>

    <div class="header-right">
      <!-- Stopped Badge -->
      <div v-if="resourceState !== 'running'" class="stopped-badge">
        <span class="stopped-dot"></span>
        <span>{{ (resourceState || 'stopped').toUpperCase() }}</span>
      </div>

      <!-- Reconnection Badge if disconnected -->
      <div v-if="isReconnecting" class="reconnect-badge">
        <span class="pulse-dot"></span>
        <span>Reconnecting...</span>
        <button type="button" class="reconnect-now-btn" @click="connect(true)">Retry</button>
      </div>

      <!-- Live Stats in Header -->
      <div v-if="!isPod && !isService && container && container.state === 'running'" class="header-stats-live">
        <!-- Capsule 1: CPU & MEM -->
        <div class="stat-capsule" :class="{ 'is-spike': parseFloat(stats.cpu || 0) > 80 || (stats.memPercent || 0) > 90 }">
          <div class="stat-line stat-line-top">
            <span class="stat-label-group">
              <span
                class="h-dot"
                :class="{ 'is-spike': parseFloat(stats.cpu || 0) > 80 }"
                :style="{ background: getStatColor(stats.cpu || 0) }"
              ></span>
              <span class="h-label">CPU</span>
            </span>
            <span class="h-value">
              <span :style="{ color: getStatColor(stats.cpu || 0) }">{{ stats.cpu }}%</span>
              <span v-if="stats.assignedCores" class="h-sub">/{{ stats.assignedCores }}c</span>
            </span>
          </div>
          <div class="stat-line">
            <span class="stat-label-group">
              <span
                class="h-dot h-dot-mem"
                :class="{ 'is-spike': (stats.memPercent || 0) > 90 }"
                :style="{ background: getMemDotColor(stats.memPercent || 0) }"
              ></span>
              <span class="h-label">MEM</span>
            </span>
            <span class="h-value">
              <span :style="{ color: (stats.memPercent || 0) > 90 ? 'var(--error)' : 'var(--text-main)' }">{{ stats.memUsedShort || "0B" }}</span>
              <span v-if="stats.memLimitShort" class="h-sub">/{{ stats.memLimitShort }}</span>
            </span>
          </div>
        </div>

        <!-- Capsule 2: NET & DISK -->
        <div class="stat-capsule">
          <div class="stat-line stat-line-top" :title="stats.networkTooltip">
            <span class="stat-label-group stat-label-io">
              <span class="h-label">NET</span>
            </span>
            <span class="h-value h-split">
              <span class="io-pair"><em class="sym sym-rx">↓</em>{{ stats.netRxRateShort || "0B/s" }}</span>
              <span class="io-pair"><em class="sym sym-tx">↑</em>{{ stats.netTxRateShort || "0B/s" }}</span>
            </span>
          </div>
          <div class="stat-line" :title="stats.diskTooltip">
            <span class="stat-label-group stat-label-io">
              <span class="h-label">DISK</span>
            </span>
            <span class="h-value h-split">
              <span class="io-pair"><em class="sym sym-read">R</em>{{ stats.blkReadShort || "0B" }}</span>
              <span class="io-pair"><em class="sym sym-write">W</em>{{ stats.blkWriteShort || "0B" }}</span>
            </span>
          </div>
        </div>
      </div>

      <div class="log-search glass">
        <svg
          viewBox="0 0 24 24"
          width="12"
          height="12"
          stroke="currentColor"
          stroke-width="3"
          fill="none"
        >
          <circle cx="11" cy="11" r="8"></circle>
          <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
        </svg>
        <input
          ref="logSearchInputRef"
          type="text"
          v-model="filter.text"
          maxlength="512"
          aria-label="Search logs"
          @focus="filterOpen = true"
          @keydown.enter="searchWholeLog"
          :placeholder="sharedState.generalSettings?.searchIntercept !== false ? 'Search logs (⌘F)...' : 'Search logs...'"
          class="search-input"
        />
      </div>

      <div class="action-buttons">
        <template v-if="!isPod && !isService && container?.id">
          <router-link
            :to="`/containers/${container.id}`"
            class="icon-btn"
            data-tooltip="Container Details"
            aria-label="Container Details"
          >
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="10"></circle>
              <line x1="12" y1="16" x2="12" y2="12"></line>
              <line x1="12" y1="8" x2="12.01" y2="8"></line>
            </svg>
          </router-link>
          <router-link
            :to="`/containers/${container.id}/metrics`"
            class="icon-btn"
            data-tooltip="Container Metrics"
            aria-label="Container Metrics"
          >
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
            </svg>
          </router-link>
          <router-link
            v-if="userCanShell(sharedState.currentUser) && container.state === 'running'"
            :to="{ path: '/shell', query: { c: container.id } }"
            class="icon-btn"
            data-tooltip="Attach Shell"
            aria-label="Attach Shell"
          >
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="4 17 10 11 4 5"></polyline>
              <line x1="12" y1="19" x2="20" y2="19"></line>
            </svg>
          </router-link>
        </template>
        <button
          @click="isFullScreen = !isFullScreen"
          class="icon-btn"
          :data-tooltip="isFullScreen ? 'Exit Full Screen' : 'Full Screen'"
        >
          <svg
            v-if="!isFullScreen"
            viewBox="0 0 24 24"
            width="14"
            height="14"
            stroke="currentColor"
            stroke-width="2.5"
            fill="none"
          >
            <path d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7"></path>
          </svg>
          <svg
            v-else
            viewBox="0 0 24 24"
            width="14"
            height="14"
            stroke="currentColor"
            stroke-width="2.5"
            fill="none"
          >
            <path d="M4 14h6v6M20 10h-6V4M14 10l7-7M10 14l-7 7"></path>
          </svg>
        </button>
        <button
          @click="showDownloadModal = true"
          class="icon-btn"
          data-tooltip="Download Logs"
        >
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            stroke="currentColor"
            stroke-width="2.5"
            fill="none"
          >
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
            <polyline points="7 10 12 15 17 10"></polyline>
            <line x1="12" y1="15" x2="12" y2="3"></line>
          </svg>
        </button>
        <button @click="clearLogs" class="icon-btn" data-tooltip="Clear View">
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            stroke="currentColor"
            stroke-width="2.5"
            fill="none"
          >
            <polyline points="3 6 5 6 21 6"></polyline>
            <path
              d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"
            ></path>
          </svg>
        </button>
        <button
          v-if="showClose"
          @click="$emit('close')"
          class="icon-btn stop"
          data-tooltip="Close Viewer"
        >
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            stroke="currentColor"
            stroke-width="3"
            fill="none"
          >
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { sharedState, userCanShell } from "../../utils/sharedState";

defineProps([
  "container",
  "compactHeader",
  "showClose",
  "resourceState",
  "resourceName",
  "resourceSubtitle",
  "isReconnecting",
  "connect",
  "isPod",
  "isService",
  "stats",
  "searchWholeLog",
  "clearLogs",
]);
defineEmits(["close"]);
const logSearchInputRef = defineModel("logSearchInputRef");
const filter = defineModel("filter");
const filterOpen = defineModel("filterOpen");
const isFullScreen = defineModel("isFullScreen");
const showDownloadModal = defineModel("showDownloadModal");

const getStatColor = (val) => {
  const n = parseFloat(val);
  if (n > 80) return "#f43f5e";
  if (n > 50) return "var(--warning)";
  return "var(--success)";
};

const getMemDotColor = (pct) => {
  const n = parseFloat(pct);
  if (n > 90) return "#f43f5e";
  return "#38bdf8";
};
</script>

<style scoped>
.viewer-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem 1rem;
  flex-wrap: wrap;
  padding: 0.75rem 1.25rem;
  background: var(--glass-bg);
  border-bottom: 1px solid var(--border);
  backdrop-filter: blur(20px);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
}

.name-group {
  display: flex;
  align-items: baseline;
  min-width: 0;
}

.status-pulse {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.status-running {
  background: var(--success);
  box-shadow: 0 0 8px var(--success);
}
.status-exited {
  background: var(--text-mute);
}

.c-name {
  font-size: 0.85rem;
  font-weight: 900;
  color: var(--text-main);
}

.c-id {
  font-size: 0.65rem;
  color: var(--text-mute);
  font-family: var(--font-mono);
  margin-left: 0.5rem;
}

.header-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.75rem 1rem;
  min-width: 0;
}

.header-stats-live {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem;
  flex-shrink: 1;
  min-width: 0;
}

.stat-capsule {
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  overflow: hidden;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.stat-capsule:hover {
  border-color: var(--border-active);
}

.stat-capsule.is-spike {
  border-color: rgba(244, 63, 94, 0.42);
  box-shadow: 0 0 12px rgba(244, 63, 94, 0.12);
}

.stat-line {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.22rem 0.62rem;
}

.stat-line-top {
  border-bottom: 1px solid var(--border-subtle);
}

.stat-label-group {
  display: inline-flex;
  align-items: center;
  gap: 0.36rem;
  min-width: 36px;
}

.stat-label-io {
  min-width: 28px;
}

.h-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.h-dot.is-spike {
  box-shadow: 0 0 0 2px rgba(244, 63, 94, 0.28);
  animation: spikePulse 1.4s ease-in-out infinite;
}

.h-label {
  font-size: 0.56rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  white-space: nowrap;
  line-height: 1;
}

.h-value {
  display: inline-flex;
  align-items: baseline;
  gap: 0.2rem;
  font-size: 0.7rem;
  font-weight: 700;
  font-family: var(--font-mono);
  font-variant-numeric: tabular-nums;
  color: var(--text-main);
  white-space: nowrap;
  line-height: 1.15;
}

.h-sub {
  font-size: 0.64rem;
  font-weight: 600;
  color: var(--text-mute);
}

.h-split {
  gap: 0.45rem;
}

.io-pair {
  display: inline-flex;
  align-items: baseline;
}

.sym {
  font-style: normal;
  font-weight: 800;
  margin-right: 0.1rem;
}

.sym-rx {
  color: #38bdf8;
}

.sym-tx {
  color: #a855f7;
}

.sym-read {
  color: #f59e0b;
}

.sym-write {
  color: #10b981;
}

.log-search {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.4rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  min-width: 0;
}

.search-input {
  background: transparent;
  border: none;
  color: var(--text-main);
  font-size: 0.75rem;
  font-weight: 600;
  width: 130px;
  outline: none;
}

.action-buttons {
  display: flex;
  gap: 0.6rem;
  flex-shrink: 0;
}

.icon-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-mute);
  display: flex;
  align-items: center;
  justify-content: center;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.23, 1, 0.32, 1);
}

.icon-btn:hover {
  background: var(--bg-card);
  color: var(--text-main);
  border-color: var(--accent);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
}

.icon-btn.stop:hover {
  color: var(--error);
  border-color: var(--error);
  box-shadow: 0 4px 12px rgba(239, 68, 68, 0.2);
}

.reconnect-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.2rem 0.6rem;
  border-radius: 6px;
  background: rgba(245, 158, 11, 0.15);
  border: 1px solid rgba(245, 158, 11, 0.35);
  color: #f59e0b;
  font-size: 0.72rem;
  font-weight: 700;
}

.reconnect-now-btn {
  background: rgba(245, 158, 11, 0.25);
  border: none;
  border-radius: 4px;
  color: #fbbf24;
  padding: 0.1rem 0.35rem;
  font-size: 0.68rem;
  font-weight: 800;
  cursor: pointer;
  transition: all 0.15s ease;
}

.reconnect-now-btn:hover {
  background: rgba(245, 158, 11, 0.4);
  color: #ffffff;
}

.pulse-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #f59e0b;
  animation: pulse 1.5s infinite;
}

@container (max-width: 820px) {
  .viewer-header {
    flex-direction: column;
    align-items: stretch;
    gap: 0.65rem;
    padding: 0.85rem 1rem;
  }
  .header-right {
    width: 100%;
    gap: 0.65rem;
    justify-content: space-between;
  }
  .header-stats-live {
    border-right: none;
    padding-right: 0;
  }
  .log-search {
    flex: 1 1 160px;
    min-width: 0;
  }
  .search-input {
    width: 100%;
  }
}

@media (max-width: 600px) {
  .viewer-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.75rem;
    padding: 1rem;
    z-index: 10 !important;
    background: var(--bg-main) !important;
    backdrop-filter: none !important;
  }
  .header-right {
    width: 100%;
    gap: 0.5rem;
    flex-wrap: wrap;
    justify-content: space-between;
  }
  .header-stats-live {
    display: none;
  }
  .log-search {
    flex: 1 1 100%;
    min-width: 0;
  }
  .search-input {
    width: 100%;
  }
  .action-buttons {
    width: 100%;
    gap: 0.3rem;
  }
  .action-buttons .icon-btn {
    flex: 1;
    width: auto;
    min-width: 0;
    max-width: 44px;
    height: 36px;
    min-height: 0;
  }
}
.stopped-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.25rem 0.65rem;
  border-radius: 999px;
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.04em;
  background: rgba(148, 163, 184, 0.14);
  border: 1px solid rgba(148, 163, 184, 0.3);
  color: var(--text-mute);
}

.stopped-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #94a3b8;
}

@keyframes spikePulse {
  0%, 100% {
    box-shadow: 0 0 0 2px rgba(244, 63, 94, 0.35);
  }
  50% {
    box-shadow: 0 0 0 4px rgba(244, 63, 94, 0.1);
  }
}
</style>
