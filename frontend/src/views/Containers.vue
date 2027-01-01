<template>
  <div class="containers-view animate-fade-in">
    <section class="containers-panel">
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-brand-inline">
            <span class="toolbar-eyebrow">FLEET</span>
            <span class="toolbar-sep">·</span>
            <h1 class="toolbar-title">Container management</h1>
          </div>
          <div class="filter-pills">
            <button
              v-for="f in filters"
              :key="f.value"
              type="button"
              class="filter-pill"
              :class="{ active: stateFilter === f.value }"
              @click="stateFilter = f.value"
            >
              <span>{{ f.label }}</span>
              <span class="pill-count">{{ f.count }}</span>
            </button>
          </div>
        </div>

        <div class="toolbar-right">
          <span class="mem-total-pill mono" title="Total memory used by running standalone containers">
            <span class="mem-lbl">MEM</span>
            <strong>{{ totalMemLabel }}</strong>
          </span>

          <div class="search-box">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.4">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              type="text"
              v-model="sharedState.searchQuery"
              placeholder="Filter containers..."
            />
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

          <div v-if="hasProjects" class="view-toggle-group">
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: grouped }"
              :aria-pressed="grouped"
              title="Group containers by Compose project"
              @click="grouped = !grouped"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
                <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                <polyline points="2 12 12 17 22 12"></polyline>
              </svg>
              <span>Projects</span>
            </button>
          </div>

          <div v-if="hasSeveralHosts()" class="view-toggle-group">
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: showAllHosts }"
              :aria-pressed="showAllHosts"
              title="Show the containers of every host"
              @click="setShowAllHosts(!showAllHosts)"
            >
              <span>All hosts</span>
            </button>
          </div>

          <router-link to="/updates" class="refresh-btn" title="Containers with a newer image">Updates</router-link>

          <button type="button" class="refresh-btn" @click="fetchContainers" :disabled="loading">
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

          <div class="col-picker-wrap" @click.stop>
            <button
              type="button"
              class="btn-toolbar col-picker-trigger"
              :class="{ active: showColumnMenu }"
              @click="showColumnMenu = !showColumnMenu"
              title="Customize columns"
              aria-label="Customize columns"
            >
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
                <line x1="9" y1="3" x2="9" y2="21"></line>
                <line x1="15" y1="3" x2="15" y2="21"></line>
              </svg>
            </button>
            <div v-if="showColumnMenu" class="col-picker-menu">
              <div class="col-picker-head">
                <span>Columns</span>
                <button type="button" class="col-reset-btn" @click="resetColumns">Reset</button>
              </div>
              <label
                v-for="col in COLUMN_OPTIONS"
                :key="col.key"
                class="col-picker-item"
              >
                <input
                  type="checkbox"
                  :checked="!!visibleColumns[col.key]"
                  @change="toggleColumn(col.key)"
                />
                <span>{{ col.label }}</span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <template v-for="(message, host) in hostErrors" :key="host">
        <!-- The layout already says so for the host that the page shows. -->
        <p v-if="message !== sharedState.hostError" class="host-error" role="alert">{{ message }}</p>
      </template>

      <ContainerTable
        :visible-columns="visibleColumns"
        :state-filter="stateFilter"
        :view-mode="viewMode"
        :grouped="grouped && hasProjects"
        selectable
        paginated
        show-inline-stats
        embedded
      />
    </section>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from "vue";
import ContainerTable from "../components/ContainerTable.vue";
import { useContainers } from "../composables/useContainers";
import { hasSeveralHosts, setShowAllHosts, showAllHosts } from "../utils/hosts";
import { sharedState, formatCompactBytesSpace } from "../utils/sharedState";

const stateFilter = ref("all");
const viewMode = ref("table");

const GROUPED_STORAGE_KEY = "docklog_containers_grouped";
const grouped = ref(localStorage.getItem(GROUPED_STORAGE_KEY) === "1");
watch(grouped, (on) => localStorage.setItem(GROUPED_STORAGE_KEY, on ? "1" : "0"));

const COLUMN_STORAGE_KEY = "docklog_container_table_columns_v1";
const COLUMN_OPTIONS = [
  { key: "image", label: "Image" },
  { key: "cpu", label: "CPU" },
  { key: "memory", label: "Memory" },
  { key: "uptime", label: "Uptime" },
  { key: "network", label: "Network" },
  { key: "disk", label: "Disk I/O" },
  { key: "ports", label: "Ports" },
  { key: "created", label: "Created" },
  { key: "status", label: "Status" },
];
const DEFAULT_COLUMNS = {
  image: true,
  cpu: false,
  memory: false,
  uptime: false,
  network: false,
  disk: false,
  ports: false,
  created: true,
  status: true,
};

function loadSavedColumns() {
  try {
    const raw = localStorage.getItem(COLUMN_STORAGE_KEY);
    if (!raw) return { ...DEFAULT_COLUMNS };
    return { ...DEFAULT_COLUMNS, ...JSON.parse(raw) };
  } catch {
    return { ...DEFAULT_COLUMNS };
  }
}

const visibleColumns = ref(loadSavedColumns());
const showColumnMenu = ref(false);

function toggleColumn(key) {
  visibleColumns.value = {
    ...visibleColumns.value,
    [key]: !visibleColumns.value[key],
  };
  try {
    localStorage.setItem(COLUMN_STORAGE_KEY, JSON.stringify(visibleColumns.value));
  } catch {
    // ignore
  }
}

function resetColumns() {
  visibleColumns.value = { ...DEFAULT_COLUMNS };
  try {
    localStorage.removeItem(COLUMN_STORAGE_KEY);
  } catch {
    // ignore
  }
}

function closeColumnMenu() {
  if (showColumnMenu.value) showColumnMenu.value = false;
}

onMounted(() => {
  document.addEventListener("click", closeColumnMenu);
});

onUnmounted(() => {
  document.removeEventListener("click", closeColumnMenu);
});

const { containers, hostErrors, loading, runningCount, stoppedCount, fetchContainers } =
  useContainers({ liveStats: true, allHosts: true });

const standaloneContainers = computed(() =>
  containers.value.filter((c) => !c.is_swarm),
);

const hasProjects = computed(() => standaloneContainers.value.some((c) => c.compose_project));

const standaloneCount = computed(() => standaloneContainers.value.length);

const totalMemLabel = computed(() => {
  const bytes = standaloneContainers.value
    .filter((c) => c.state === "running")
    .reduce((acc, c) => acc + (Number(c.memory) || 0), 0);
  return formatCompactBytesSpace(bytes);
});

const filters = computed(() => [
  { label: "All", value: "all", count: standaloneCount.value },
  { label: "Running", value: "running", count: runningCount.value },
  { label: "Stopped", value: "stopped", count: stoppedCount.value },
]);
</script>

<style scoped>
.host-error {
  margin: 0;
  padding: 0.6rem 1.1rem;
  font-size: 0.82rem;
  color: var(--error);
  border-bottom: 1px solid var(--border);
}
.containers-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 0;
}

.containers-panel {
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

.toolbar-sep {
  color: var(--text-mute);
}

.toolbar-title {
  margin: 0;
  font-size: 0.96rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.mem-total-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.38rem 0.7rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 0.74rem;
  color: var(--text-main);
  font-variant-numeric: tabular-nums;
}

.mem-lbl {
  font-size: 0.65rem;
  font-weight: 800;
  color: var(--text-mute);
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
  border: none;
  background: transparent;
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--text-dim);
  cursor: pointer;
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
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px rgba(var(--accent-rgb), 0.12);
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

.search-box svg {
  color: var(--text-mute);
  flex-shrink: 0;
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
  text-decoration: none;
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

.mono {
  font-family: var(--font-mono);
}

.spinning {
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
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

  .search-box {
    flex: 1;
    min-width: 0;
  }
}
.col-picker-wrap {
  position: relative;
  display: inline-flex;
}

.col-picker-trigger {
  padding: 0.45rem 0.55rem !important;
  min-width: 34px;
  justify-content: center;
}

.col-picker-trigger.active {
  border-color: var(--accent, #38bdf8);
  color: var(--text-main);
}

.col-picker-menu {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  z-index: 60;
  min-width: 175px;
  background: var(--bg-card, #11151c);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0.45rem;
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.45);
}

.col-picker-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.2rem 0.35rem 0.4rem;
  margin-bottom: 0.25rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.7rem;
  font-weight: 700;
  color: var(--text-mute);
}

.col-reset-btn {
  background: transparent;
  border: none;
  color: var(--accent, #38bdf8);
  font-size: 0.68rem;
  font-weight: 600;
  cursor: pointer;
  padding: 0;
}

.col-picker-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.32rem 0.35rem;
  border-radius: 6px;
  font-size: 0.76rem;
  font-weight: 500;
  color: var(--text-main);
  cursor: pointer;
}

.col-picker-item:hover {
  background: var(--bg-input);
}

.col-picker-item input[type="checkbox"] {
  accent-color: var(--accent, #38bdf8);
  cursor: pointer;
}
@media (max-width: 600px) {
  .search-box {
    flex: 1 1 100%;
    order: -1;
  }

  /* The button can be anywhere in the row, so place the menu by the toolbar. */
  .toolbar-right {
    position: relative;
  }

  .col-picker-wrap {
    position: static;
  }
}
</style>
