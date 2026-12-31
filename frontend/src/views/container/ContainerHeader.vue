<template>
  <header class="card inspect-hero-card">
    <div class="hero-top-row">
      <div class="hero-identity">
        <div class="hero-icon-tile" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.9">
            <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
            <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
            <line x1="12" y1="22.08" x2="12" y2="12"></line>
          </svg>
        </div>
        <div class="hero-meta">
          <div class="hero-title-line">
            <h1 class="container-name">{{ container.name }}</h1>
            <span
              class="hero-pill"
              :class="container.state === 'running' ? 'state-running' : 'state-stopped'"
            >
              <span class="pill-dot"></span>
              {{ (container.state || 'stopped').toUpperCase() }}
            </span>
            <span
              v-if="healthStatus"
              class="hero-pill"
              :class="`health-${healthStatus}`"
            >
              <span class="pill-dot"></span>
              {{ healthStatus.toUpperCase() }}
            </span>
            <span
              v-if="updateStatus && updateStatus.status !== 'unchecked'"
              class="hero-pill clickable-pill"
              :class="updateBadgeClass"
              @click="activeTab = 'updates'"
              title="View image update details"
            >
              {{ updateBadgeLabel }}
            </span>
          </div>

          <div class="hero-sub-line mono">
            <button
              type="button"
              class="meta-copy-chip"
              @click="copyText(container.image, 'Image')"
              title="Copy image reference"
            >
              <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                <polyline points="2 17 12 22 22 17"></polyline>
                <polyline points="2 12 12 17 22 12"></polyline>
              </svg>
              <span>{{ container.image }}</span>
              <svg class="copy-mini-ic" viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
            <span class="meta-dot">·</span>
            <button
              type="button"
              class="meta-copy-chip"
              @click="copyText(container.id, 'Container ID')"
              title="Copy full container ID"
            >
              <span>{{ container.id.substring(0, 12) }}</span>
              <svg class="copy-mini-ic" viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
          </div>

          <div v-if="composeSummary" class="hero-compose-line mono">
            <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="18" cy="18" r="3"></circle>
              <circle cx="6" cy="6" r="3"></circle>
              <path d="M6 21V9a9 9 0 0 0 9 9"></path>
            </svg>
            <span>Compose: {{ composeSummary }}</span>
          </div>
        </div>
      </div>

      <div class="hero-actions-col">
        <div class="actions-cluster-row">
          <div class="action-segment-group">
            <button
              type="button"
              class="seg-btn logs-btn"
              @click="handleContainerLogs"
              title="View Logs"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                <polyline points="14 2 14 8 20 8"></polyline>
                <line x1="8" y1="13" x2="16" y2="13"></line>
                <line x1="8" y1="17" x2="12" y2="17"></line>
              </svg>
              <span>Logs</span>
            </button>
            <button
              type="button"
              class="seg-btn metrics-btn"
              @click="goToMetrics"
              title="Container Metrics & History"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
              </svg>
              <span>Metrics</span>
            </button>
            <button
              v-if="userCanShell(sharedState.currentUser) && container.state === 'running'"
              type="button"
              class="seg-btn shell-btn"
              @click="goToShell(container.id)"
              title="Terminal Shell"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                <polyline points="4 17 10 11 4 5"></polyline>
                <line x1="12" y1="19" x2="20" y2="19"></line>
              </svg>
              <span>Shell</span>
            </button>
          </div>
        </div>

        <div class="actions-cluster-row" v-if="hasContainerActions">
          <div class="action-segment-group">
            <button
              v-if="userCanStart(sharedState.currentUser) && container.state !== 'running'"
              type="button"
              class="seg-btn start-btn"
              @click="triggerConfirm(container.id, 'start')"
              title="Start Container"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <polygon points="5 3 19 12 5 21 5 3"></polygon>
              </svg>
              <span>Start</span>
            </button>
            <button
              v-if="userCanStop(sharedState.currentUser) && container.state === 'running'"
              type="button"
              class="seg-btn stop-btn"
              @click="triggerConfirm(container.id, 'stop')"
              title="Stop Container"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <rect x="5" y="5" width="14" height="14" rx="2" ry="2"></rect>
              </svg>
              <span>Stop</span>
            </button>
            <button
              v-if="userCanRestart(sharedState.currentUser)"
              type="button"
              class="seg-btn restart-btn"
              @click="triggerConfirm(container.id, 'restart')"
              title="Restart Container"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <polyline points="23 4 23 10 17 10"></polyline>
                <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
              </svg>
              <span>Restart</span>
            </button>
            <button
              v-if="userCanDelete(sharedState.currentUser)"
              type="button"
              class="seg-btn delete-btn"
              @click="triggerConfirm(container.id, 'remove')"
              title="Delete Container"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <polyline points="3 6 5 6 21 6"></polyline>
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
              </svg>
              <span>Delete</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Section Navigation Tabs -->
    <nav class="inspect-tabs-bar" aria-label="Container inspection sections">
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'all' }"
        @click="activeTab = 'all'"
      >
        <span>All Details</span>
      </button>
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'overview' }"
        @click="activeTab = 'overview'"
      >
        <span>Overview</span>
      </button>
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'updates' }"
        @click="activeTab = 'updates'"
      >
        <span>Image &amp; Updates</span>
        <span
          v-if="updateStatus && updateStatus.status !== 'unchecked'"
          class="tab-status-dot"
          :class="updateStatus.update_available ? 'dot-warn' : updateStatus.status === 'up_to_date' ? 'dot-ok' : 'dot-muted'"
        ></span>
      </button>
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'network' }"
        @click="activeTab = 'network'"
      >
        <span>Ports &amp; Networks</span>
      </button>
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'mounts' }"
        @click="activeTab = 'mounts'"
      >
        <span>Mounts</span>
        <span class="tab-count">{{ mountsList.length }}</span>
      </button>
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'labels' }"
        @click="activeTab = 'labels'"
      >
        <span>Labels</span>
        <span class="tab-count">{{ labelItems.length }}</span>
      </button>
      <button
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'env' }"
        @click="activeTab = 'env'"
      >
        <span>Environment</span>
        <span class="tab-count">{{ envItems.length }}</span>
      </button>
      <button
        v-if="canSeeCommands"
        type="button"
        class="inspect-tab"
        :class="{ active: activeTab === 'processes' }"
        @click="activeTab = 'processes'; loadContainerTop()"
      >
        <span>Processes</span>
        <span v-if="topProcesses.length" class="tab-count">{{ topProcesses.length }}</span>
      </button>
    </nav>
  </header>
</template>

<script setup>
import { computed } from "vue";
import { useRouter } from "vue-router";
import { logsRouteForContainer } from "../../utils/logRoutes";
import {
  sharedState,
  userCanStart,
  userCanStop,
  userCanRestart,
  userCanDelete,
  userCanShell,
} from "../../utils/sharedState";
import { copyText } from "./helpers";

const { container, resolvedInspect, inspectData } = defineProps([
  "container",
  "updateStatus",
  "updateBadgeClass",
  "updateBadgeLabel",
  "goToShell",
  "triggerConfirm",
  "mountsList",
  "labelItems",
  "envItems",
  "canSeeCommands",
  "loadContainerTop",
  "topProcesses",
  "resolvedInspect",
  "inspectData",
]);
const activeTab = defineModel("activeTab");
const router = useRouter();

const healthStatus = computed(() => {
  const s = inspectData?.Container?.State?.Health?.Status || container?.health || "";
  return String(s).trim().toLowerCase();
});

const handleContainerLogs = () => {
  if (!container) return;
  router.push(logsRouteForContainer(container));
};
const hasContainerActions = computed(() => {
  const user = sharedState.currentUser;
  const running = container?.state === "running";
  return (
    (running ? userCanStop(user) : userCanStart(user)) ||
    userCanRestart(user) ||
    userCanDelete(user)
  );
});

const composeSummary = computed(() => {
  const labels = resolvedInspect?.Config?.Labels || {};
  const project = labels["com.docker.compose.project"];
  if (!project) return "";
  const version = labels["org.opencontainers.image.version"];
  const service = labels["com.docker.compose.service"];
  if (version) return `${project} (${version.startsWith("v") ? version : `v${version}`})`;
  if (service && service !== project) return `${project} (${service})`;
  return project;
});

function goToMetrics() {
  if (!container?.id) return;
  router.push(`/containers/${encodeURIComponent(container.id)}/metrics`);
}
</script>

<style scoped src="./container.css"></style>

<style scoped>
/* Hero Card */
.inspect-hero-card {
  margin-bottom: 1.25rem;
  border-radius: 12px;
}

.hero-top-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1.25rem;
  flex-wrap: wrap;
  padding: 1.25rem 1.4rem 1.15rem;
}

.hero-identity {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  min-width: 0;
  flex: 1;
}

.hero-icon-tile {
  width: 44px;
  height: 44px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: rgba(56, 189, 248, 0.08);
  border: 1px solid rgba(56, 189, 248, 0.22);
  color: #38bdf8;
}

.hero-meta {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}

.hero-title-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.55rem;
}

.container-name {
  font-size: 1.4rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
  margin: 0;
  line-height: 1.15;
}

.hero-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.18rem 0.6rem;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.03em;
  border-radius: 999px;
}

.hero-pill.clickable-pill {
  cursor: pointer;
}

.pill-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.state-running {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.32);
}

.state-stopped {
  background: var(--bg-subtle);
  color: var(--text-mute);
  border: 1px solid var(--border);
}

.hero-sub-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.35rem;
  font-size: 0.78rem;
  color: var(--text-dim);
}

.meta-copy-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.1rem 0.2rem;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: inherit;
  font-size: inherit;
  cursor: pointer;
  border-radius: 4px;
  transition: color 0.15s ease;
}

.meta-copy-chip:hover {
  color: var(--accent);
}

.meta-dot {
  color: var(--text-mute);
}

.hero-compose-line {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.76rem;
  color: var(--text-mute);
}

/* Action Clusters */
.hero-actions-col {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.5rem;
}

.actions-cluster-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.55rem;
}

.action-segment-group {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  background: var(--bg-input);
}

.seg-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  padding: 0.42rem 0.78rem;
  border: none;
  border-right: 1px solid var(--border);
  background: transparent;
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}

.seg-btn:last-child {
  border-right: none;
}

.seg-btn:hover {
  background: var(--bg-subtle);
}

.seg-btn.logs-btn:hover { color: var(--accent); }
.seg-btn.metrics-btn:hover { color: var(--success); }
.seg-btn.shell-btn:hover { color: #a78bfa; }
.seg-btn.start-btn:hover { color: var(--success); }
.seg-btn.stop-btn:hover { color: var(--warning); }
.seg-btn.restart-btn:hover { color: #38bdf8; }
.seg-btn.delete-btn { color: #f87171; }
.seg-btn.delete-btn:hover { background: rgba(239, 68, 68, 0.12); color: #ef4444; }

/* Section Tabs Bar */
.inspect-tabs-bar {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0 1.25rem;
  border-top: 1px solid var(--border);
  overflow-x: auto;
  scrollbar-width: none;
}

.inspect-tabs-bar::-webkit-scrollbar {
  display: none;
}

.inspect-tab {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.72rem 0.85rem;
  border: none;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--text-dim);
  font-size: 0.8rem;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: color 0.15s ease, border-color 0.15s ease;
}

.inspect-tab:hover {
  color: var(--text-main);
}

.inspect-tab.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
}

.tab-count {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.08rem 0.42rem;
  border-radius: 6px;
  background: var(--bg-subtle);
  color: var(--text-mute);
  border: 1px solid var(--border);
}

.tab-status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}
.tab-status-dot.dot-warn { background: #f59e0b; }
.tab-status-dot.dot-ok { background: #10b981; }
.tab-status-dot.dot-muted { background: #64748b; }

@media (max-width: 720px) {
  .hero-actions-col {
    align-items: flex-start;
  }
}
.hero-pill.health-healthy {
  background: rgba(16, 185, 129, 0.14);
  border-color: rgba(16, 185, 129, 0.35);
  color: #34d399;
}

.hero-pill.health-unhealthy {
  background: rgba(239, 68, 68, 0.14);
  border-color: rgba(239, 68, 68, 0.35);
  color: #f87171;
}

.hero-pill.health-starting {
  background: rgba(245, 158, 11, 0.14);
  border-color: rgba(245, 158, 11, 0.35);
  color: #fbbf24;
}

.card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
}

.update-available {
  background: rgba(245, 158, 11, 0.16);
  color: #f59e0b;
  border-color: rgba(245, 158, 11, 0.4);
}

.update-uptodate {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border-color: rgba(16, 185, 129, 0.35);
}

.update-pinned {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.35);
}

.update-error {
  background: rgba(239, 68, 68, 0.14);
  color: #ef4444;
  border-color: rgba(239, 68, 68, 0.35);
}

.update-muted {
  background: var(--bg-subtle);
  color: var(--text-mute);
  border-color: var(--border);
}
</style>
