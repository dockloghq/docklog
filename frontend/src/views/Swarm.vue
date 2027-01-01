<template>
  <div class="swarm-view animate-fade-in">
    <div v-if="!isSwarmActive" class="swarm-unavailable-banner">
      <div class="banner-icon">
        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="8" x2="12" y2="12"></line>
          <line x1="12" y1="16" x2="12.01" y2="16"></line>
        </svg>
      </div>
      <div>
        <strong>Docker Swarm is not active on this host.</strong>
        <p>
          Run <code>docker swarm init</code> to initialize a Swarm cluster or <code>docker swarm join</code> to join an existing cluster.
        </p>
      </div>
    </div>
    <div v-else-if="fetchError" class="swarm-unavailable-banner error-banner">
      <div class="banner-icon">
        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="15" y1="9" x2="9" y2="15"></line>
          <line x1="9" y1="9" x2="15" y2="15"></line>
        </svg>
      </div>
      <div>
        <strong>Could not load Docker Swarm data.</strong>
        <p>{{ fetchError }}</p>
      </div>
    </div>

    <!-- Main Panel -->
    <section class="swarm-panel">
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-brand-inline">
            <span class="toolbar-eyebrow">CLUSTER</span>
            <h1 class="toolbar-title">Docker Swarm</h1>
          </div>

          <div class="filter-pills">
            <button
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'services' }"
              @click="switchTab('services')"
            >
              <span>Services</span>
              <span class="pill-count">{{ swarmServices.length }}</span>
            </button>
            <button
              v-if="canViewSystem"
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'nodes' }"
              @click="switchTab('nodes')"
            >
              <span>Nodes</span>
              <span class="pill-count">{{ swarmNodes.length }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'tasks' }"
              @click="switchTab('tasks')"
            >
              <span>Tasks</span>
              <span class="pill-count">{{ swarmTasks.length }}</span>
            </button>
            <button
              v-if="canViewSystem"
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'secrets' }"
              @click="switchTab('secrets')"
            >
              <span>Secrets</span>
              <span class="pill-count">{{ swarmSecrets.length }}</span>
            </button>
            <button
              v-if="canViewSystem"
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'configs' }"
              @click="switchTab('configs')"
            >
              <span>Configs</span>
              <span class="pill-count">{{ swarmConfigs.length }}</span>
            </button>
          </div>

          <div v-if="swarmOverview && swarmOverview.active" class="cluster-summary-pill mono">
            <span class="summary-running">
              <span class="summary-dot"></span>
              <span>{{ swarmOverview.running_tasks_count }} Running</span>
            </span>
            <span v-if="canViewSystem" class="summary-sep">|</span>
            <span v-if="canViewSystem" class="summary-nodes">
              <strong>{{ swarmOverview.managers_count }}</strong> Mgr · <strong>{{ swarmOverview.workers_count }}</strong> Wkr
            </span>
          </div>
        </div>

        <div class="toolbar-right">
          <div class="search-box">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.4">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              type="text"
              v-model="searchFilter"
              :placeholder="searchPlaceholder"
            />
            <button v-if="searchFilter" type="button" class="clear-search-btn" @click="searchFilter = ''">×</button>
          </div>

          <div class="view-toggle-group" role="group" aria-label="View mode">
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: viewMode === 'table' }"
              @click="viewMode = 'table'"
              title="Table View"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <rect x="3" y="3" width="18" height="18" rx="2"></rect>
                <line x1="3" y1="9" x2="21" y2="9"></line>
                <line x1="3" y1="15" x2="21" y2="15"></line>
              </svg>
              <span>Table</span>
            </button>
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: viewMode === 'list' }"
              @click="viewMode = 'list'"
              title="Compact List View"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <line x1="8" y1="6" x2="21" y2="6"></line>
                <line x1="8" y1="12" x2="21" y2="12"></line>
                <line x1="8" y1="18" x2="21" y2="18"></line>
                <line x1="3" y1="6" x2="3.01" y2="6"></line>
                <line x1="3" y1="12" x2="3.01" y2="12"></line>
                <line x1="3" y1="18" x2="3.01" y2="18"></line>
              </svg>
              <span>List</span>
            </button>
          </div>

          <button type="button" class="refresh-btn" @click="fetchSwarmData" :disabled="loading" title="Refresh">
            <svg
              viewBox="0 0 24 24"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              :class="{ spinning: loading }"
            >
              <polyline points="23 4 23 10 17 10"></polyline>
              <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
            </svg>
            <span>Refresh</span>
          </button>
        </div>
      </div>

      <!-- Services Tab -->
      <SwarmServices
        v-if="activeTab === 'services'"
        :filtered-services="filteredServices"
        :view-mode="viewMode"
        :delete-service="deleteService"
        :scale-service="scaleService"
        :page-size="pageSize"
        v-model:active-tab="activeTab"
        v-model:search-filter="searchFilter"
        v-model:current-page="currentPage"
        v-model:scaling-service="scalingService"
        v-model:target-replicas="targetReplicas"
      />

      <!-- Nodes Tab -->
      <SwarmNodes
        v-if="activeTab === 'nodes'"
        :filtered-nodes="filteredNodes"
        :view-mode="viewMode"
        :update-node-availability="updateNodeAvailability"
        :current-page="currentPage"
        :page-size="pageSize"
      />

      <!-- Tasks Tab -->
      <SwarmTasks
        v-if="activeTab === 'tasks'"
        :filtered-tasks="filteredTasks"
        :view-mode="viewMode"
        :current-page="currentPage"
        :page-size="pageSize"
      />

      <div v-if="activeTab === 'secrets'" class="swarm-content-area">
        <div class="premium-table-container">
          <table class="premium-table swarm-table card-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>ID</th>
                <th>Created</th>
                <th>Updated</th>
              </tr>
            </thead>
            <tbody v-if="filteredSecrets.length > 0">
              <tr v-for="sec in filteredSecrets" :key="sec.id">
                <td data-label="Name"><strong class="mono">{{ sec.name }}</strong></td>
                <td data-label="ID"><span class="mono text-muted">{{ sec.id.slice(0, 12) }}</span></td>
                <td data-label="Created"><span class="mono text-muted">{{ sec.created_at ? new Date(sec.created_at).toLocaleString() : '—' }}</span></td>
                <td data-label="Updated"><span class="mono text-muted">{{ sec.updated_at ? new Date(sec.updated_at).toLocaleString() : '—' }}</span></td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr>
                <td colspan="4" class="empty-table-cell">No Swarm secrets found.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div v-if="activeTab === 'configs'" class="swarm-content-area">
        <div class="premium-table-container">
          <table class="premium-table swarm-table card-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>ID</th>
                <th>Created</th>
                <th>Updated</th>
              </tr>
            </thead>
            <tbody v-if="filteredConfigs.length > 0">
              <tr v-for="cfg in filteredConfigs" :key="cfg.id">
                <td data-label="Name"><strong class="mono">{{ cfg.name }}</strong></td>
                <td data-label="ID"><span class="mono text-muted">{{ cfg.id.slice(0, 12) }}</span></td>
                <td data-label="Created"><span class="mono text-muted">{{ cfg.created_at ? new Date(cfg.created_at).toLocaleString() : '—' }}</span></td>
                <td data-label="Updated"><span class="mono text-muted">{{ cfg.updated_at ? new Date(cfg.updated_at).toLocaleString() : '—' }}</span></td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr>
                <td colspan="4" class="empty-table-cell">No Swarm configs found.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Pagination Footer -->
      <div v-if="activeListLength > 0" class="table-footer">
        <div class="footer-left-meta">
          <span>
            Showing <strong>{{ rangeStart }}–{{ rangeEnd }}</strong> of <strong>{{ activeListLength }}</strong> {{ activeTabLabel }}
          </span>
          <label class="rows-select-wrap">
            <span>Rows:</span>
            <select v-model.number="pageSize" class="rows-select mono">
              <option :value="10">10</option>
              <option :value="25">25</option>
              <option :value="50">50</option>
              <option :value="100">100</option>
            </select>
          </label>
        </div>

        <div v-if="totalPages > 1" class="pagination-controls">
          <button
            type="button"
            class="page-btn"
            :disabled="currentPage <= 1"
            @click="currentPage -= 1"
          >
            &lt; Prev
          </button>
          <template v-for="(p, idx) in paginationItems" :key="`sp-${idx}-${p}`">
            <span v-if="p === '...'" class="page-ellipsis">…</span>
            <button
              v-else
              type="button"
              class="page-btn page-num"
              :class="{ active: p === currentPage }"
              @click="currentPage = p"
            >
              {{ p }}
            </button>
          </template>
          <button
            type="button"
            class="page-btn"
            :disabled="currentPage >= totalPages"
            @click="currentPage += 1"
          >
            Next &gt;
          </button>
        </div>
      </div>
    </section>

    <!-- Scale Modal -->
    <ScaleServiceModal
      :scale-service="scaleService"
      v-model:scaling-service="scalingService"
      v-model:target-replicas="targetReplicas"
    />

    <!-- Live Logs Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="activeLogService" class="modal-overlay" @click.self="closeServiceLogs">
          <div class="modal-content shadow-2xl logs-modal-box">
            <div class="logs-modal-header">
              <div>
                <h3>Live Logs: {{ activeLogService.name }}</h3>
                <span class="container-id">{{ activeLogService.id }}</span>
              </div>
              <button class="scale-close-btn" @click="closeServiceLogs">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>
            <div class="logs-stream-container">
              <div v-if="serviceLogLines.length === 0" class="logs-loading">
                Connecting and streaming service logs...
              </div>
              <div v-for="(line, idx) in serviceLogLines" :key="idx" class="log-row" :class="line.stream">
                <span class="log-time">{{ line.timestamp }}</span>
                <span class="log-text">{{ line.message }}</span>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import { apiFetch } from "../utils/apiFetch";
import { useSwarm, startSwarmPolling, stopSwarmPolling } from "../composables/useSwarm";
import { sharedState, userCanViewSystem, buildPaginationPages } from "../utils/sharedState";
import SwarmServices from "./swarm/SwarmServices.vue";
import SwarmNodes from "./swarm/SwarmNodes.vue";
import SwarmTasks from "./swarm/SwarmTasks.vue";
import ScaleServiceModal from "./swarm/ScaleServiceModal.vue";

const {
  swarmOverview,
  swarmServices,
  swarmNodes,
  swarmTasks,
  loading,
  fetchError,
  fetchSwarmData,
  scaleService,
  deleteService,
  updateNodeAvailability,
} = useSwarm();

const router = useRouter();

const activeTab = ref('services');
const swarmSecrets = ref([]);
const swarmConfigs = ref([]);

async function fetchSwarmSecretsAndConfigs() {
  if (!canViewSystem.value) return;
  try {
    const [secRes, cfgRes] = await Promise.all([
      apiFetch('/api/swarm/secrets'),
      apiFetch('/api/swarm/configs'),
    ]);
    if (secRes.ok) {
      const secData = await secRes.json();
      swarmSecrets.value = Array.isArray(secData) ? secData : [];
    }
    if (cfgRes.ok) {
      const cfgData = await cfgRes.json();
      swarmConfigs.value = Array.isArray(cfgData) ? cfgData : [];
    }
  } catch {
    // ignore
  }
}

const filteredSecrets = computed(() => {
  const list = Array.isArray(swarmSecrets.value) ? swarmSecrets.value : [];
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return list;
  return list.filter((s) => s.name?.toLowerCase().includes(q) || s.id?.toLowerCase().includes(q));
});

const filteredConfigs = computed(() => {
  const list = Array.isArray(swarmConfigs.value) ? swarmConfigs.value : [];
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return list;
  return list.filter((c) => c.name?.toLowerCase().includes(q) || c.id?.toLowerCase().includes(q));
});
const viewMode = ref('table');
const searchFilter = ref('');
const currentPage = ref(1);
const pageSize = ref(10);

function switchTab(tab) {
  activeTab.value = tab;
  searchFilter.value = '';
  currentPage.value = 1;
}

const scalingService = ref(null);
const targetReplicas = ref(1);

const activeLogService = ref(null);
const serviceLogLines = ref([]);
let logSocket = null;

const isSwarmActive = computed(() => {
  return swarmOverview.value ? swarmOverview.value.active : sharedState.swarmActive;
});

const canViewSystem = computed(() => userCanViewSystem(sharedState.currentUser));

const searchPlaceholder = computed(() => {
  if (activeTab.value === 'nodes') return 'Filter nodes...';
  if (activeTab.value === 'tasks') return 'Filter tasks...';
  if (activeTab.value === 'secrets') return 'Filter secrets...';
  if (activeTab.value === 'configs') return 'Filter configs...';
  return 'Filter services...';
});

const filteredServices = computed(() => {
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return swarmServices.value;
  return swarmServices.value.filter(
    (s) =>
      (s.name || '').toLowerCase().includes(q) ||
      (s.image || '').toLowerCase().includes(q) ||
      (s.id || '').toLowerCase().includes(q)
  );
});

const filteredNodes = computed(() => {
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return swarmNodes.value;
  return swarmNodes.value.filter(
    (n) =>
      (n.hostname || '').toLowerCase().includes(q) ||
      (n.role || '').toLowerCase().includes(q) ||
      (n.id || '').toLowerCase().includes(q) ||
      (n.availability || '').toLowerCase().includes(q)
  );
});

const filteredTasks = computed(() => {
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return swarmTasks.value;
  return swarmTasks.value.filter(
    (t) =>
      (t.service_name || '').toLowerCase().includes(q) ||
      (t.node_hostname || '').toLowerCase().includes(q) ||
      (t.current_state || '').toLowerCase().includes(q) ||
      (t.id || '').toLowerCase().includes(q)
  );
});

const activeListLength = computed(() => {
  if (activeTab.value === 'nodes') return filteredNodes.value.length;
  if (activeTab.value === 'tasks') return filteredTasks.value.length;
  if (activeTab.value === 'secrets') return filteredSecrets.value.length;
  if (activeTab.value === 'configs') return filteredConfigs.value.length;
  return filteredServices.value.length;
});

const activeTabLabel = computed(() => {
  const n = activeListLength.value;
  if (activeTab.value === 'nodes') return n === 1 ? 'node' : 'nodes';
  if (activeTab.value === 'tasks') return n === 1 ? 'task' : 'tasks';
  if (activeTab.value === 'secrets') return n === 1 ? 'secret' : 'secrets';
  if (activeTab.value === 'configs') return n === 1 ? 'config' : 'configs';
  return n === 1 ? 'service' : 'services';
});

const totalPages = computed(() =>
  Math.max(1, Math.ceil(activeListLength.value / pageSize.value))
);

watch([searchFilter, pageSize], () => {
  currentPage.value = 1;
});

watch(totalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp;
});

const rangeStart = computed(() =>
  activeListLength.value === 0 ? 0 : (currentPage.value - 1) * pageSize.value + 1
);

const rangeEnd = computed(() =>
  Math.min(activeListLength.value, currentPage.value * pageSize.value)
);

const paginationItems = computed(() =>
  buildPaginationPages(currentPage.value, totalPages.value)
);

function closeServiceLogs() {
  if (logSocket) {
    logSocket.close();
    logSocket = null;
  }
  activeLogService.value = null;
  serviceLogLines.value = [];
}

onMounted(() => {
  fetchSwarmSecretsAndConfigs();
  startSwarmPolling();
});

onUnmounted(() => {
  stopSwarmPolling();
  closeServiceLogs();
});
</script>

<style scoped src="./swarm/swarm.css"></style>

<style scoped>
.swarm-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 1.5rem;
}

.swarm-unavailable-banner {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 1rem 1.25rem;
  border-radius: var(--radius-lg);
  background: rgba(var(--warning-rgb, 234, 179, 8), 0.1);
  border: 1px solid rgba(var(--warning-rgb, 234, 179, 8), 0.3);
  color: var(--text-main);
}

.swarm-unavailable-banner.error-banner {
  background: rgba(var(--error-rgb, 239, 68, 68), 0.1);
  border-color: rgba(var(--error-rgb, 239, 68, 68), 0.3);
}

.banner-icon {
  color: var(--warning, #eab308);
  flex-shrink: 0;
  margin-top: 2px;
}

.error-banner .banner-icon {
  color: var(--error, #ef4444);
}

.swarm-panel {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 108px);
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.panel-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.85rem;
  padding: 0.78rem 1.1rem;
  border-bottom: 1px solid var(--border);
  background: var(--bg-subtle);
  flex-wrap: wrap;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  flex-wrap: wrap;
}

.toolbar-brand-inline {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.toolbar-eyebrow {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: #38bdf8;
}

.toolbar-title {
  margin: 0;
  font-size: 0.96rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
}

.cluster-summary-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.36rem 0.72rem;
  border-radius: 9px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 0.73rem;
  color: var(--text-dim);
  white-space: nowrap;
}

.summary-running {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  color: #10b981;
  font-weight: 700;
}

.summary-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.summary-sep {
  color: var(--border);
}

.summary-nodes strong {
  color: var(--text-main);
  font-weight: 800;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.filter-pills {
  display: flex;
  gap: 0.22rem;
  padding: 0.2rem;
  border-radius: 9px;
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.35rem 0.68rem;
  border-radius: 7px;
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--text-dim);
  cursor: pointer;
  background: transparent;
  border: none;
  transition: all 0.15s ease;
}

.filter-pill:hover {
  color: var(--text-main);
  background: var(--bg-subtle);
}

.filter-pill.active {
  background: #0284c7;
  color: #ffffff;
}

.pill-count {
  font-size: 0.65rem;
  padding: 0.08rem 0.36rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.18);
  font-variant-numeric: tabular-nums;
}

.filter-pill:not(.active) .pill-count {
  background: var(--bg-subtle);
  color: var(--text-mute);
}

.search-box {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.4rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  min-width: 190px;
  transition: border-color 0.2s, box-shadow 0.2s;
  position: relative;
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px rgba(var(--accent-rgb), 0.12);
}

.search-box svg {
  color: var(--text-mute);
  flex-shrink: 0;
}

.search-box input {
  background: transparent;
  border: none;
  outline: none;
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  width: 100%;
}

.clear-search-btn {
  background: transparent;
  border: none;
  color: var(--text-mute);
  cursor: pointer;
  font-size: 1rem;
  padding: 0;
  line-height: 1;
}

.view-toggle-group {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  gap: 0.15rem;
}

.view-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.32rem;
  padding: 0.32rem 0.62rem;
  border-radius: 6px;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.74rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.view-toggle-btn:hover {
  color: var(--text-main);
}

.view-toggle-btn.active {
  background: var(--bg-card);
  color: var(--text-main);
  border: 1px solid var(--border);
}

.refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.42rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.refresh-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.refresh-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.spinning {
  animation: spin 0.9s linear infinite;
}

/* PAGINATION FOOTER */
.table-footer {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  padding: 0.75rem 1.1rem;
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--text-mute);
  border-top: 1px solid var(--border);
  background: var(--bg-subtle);
}

.footer-left-meta {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  flex-wrap: wrap;
}

.rows-select-wrap {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  color: var(--text-mute);
}

.rows-select {
  padding: 0.2rem 0.45rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  font-size: 0.72rem;
  font-weight: 700;
  outline: none;
  cursor: pointer;
}

.pagination-controls {
  display: inline-flex;
  align-items: center;
  gap: 0.28rem;
}

.page-btn {
  padding: 0.26rem 0.58rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: var(--border-active);
  color: var(--text-main);
}

.page-btn.active {
  background: #0284c7;
  border-color: #0284c7;
  color: #ffffff;
}

.page-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.page-ellipsis {
  padding: 0 0.25rem;
  color: var(--text-mute);
}

/* Logs Drawer Modal */
.logs-modal-box {
  background: #090d16;
  border: 1px solid var(--border);
  border-radius: var(--radius-xl);
  width: 100%;
  max-width: 900px;
  height: 80vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: 0 25px 50px rgba(0, 0, 0, 0.4);
}

.logs-modal-header {
  padding: 1rem 1.25rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #0f172a;
}

.logs-modal-header h3 {
  margin: 0;
  font-size: 1.1rem;
  color: #f8fafc;
}

.logs-stream-container {
  flex: 1;
  overflow-y: auto;
  padding: 1rem;
  font-family: var(--font-mono, monospace);
  font-size: 0.82rem;
  background: #090d16;
}

.logs-loading {
  color: #64748b;
  text-align: center;
  padding: 2rem;
}

.log-row {
  display: flex;
  gap: 0.75rem;
  line-height: 1.5;
  padding: 0.15rem 0;
}

.log-time {
  color: #64748b;
  flex-shrink: 0;
}

.log-text {
  color: #e2e8f0;
  word-break: break-all;
  white-space: pre-wrap;
}

.log-row.stderr .log-text {
  color: #f87171;
}

@media (max-width: 960px) {
  .panel-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .toolbar-left,
  .toolbar-right {
    width: 100%;
  }

  .toolbar-left {
    min-width: 0;
  }

  .filter-pills {
    max-width: 100%;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .filter-pill {
    flex-shrink: 0;
  }

  .search-box {
    flex: 1;
    min-width: 0;
  }
}
@media (max-width: 600px) {
  .search-box {
    flex: 1 1 100%;
  }
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
