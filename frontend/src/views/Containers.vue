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
        </div>
      </div>

      <ContainerTable
        :state-filter="stateFilter"
        :view-mode="viewMode"
        paginated
        show-inline-stats
        embedded
      />
    </section>
  </div>
</template>

<script setup>
import { ref, computed } from "vue";
import ContainerTable from "../components/ContainerTable.vue";
import { useContainers } from "../composables/useContainers";
import { sharedState, formatCompactBytesSpace } from "../utils/sharedState";

const stateFilter = ref("all");
const viewMode = ref("table");

const { containers, loading, runningCount, stoppedCount, fetchContainers } =
  useContainers();

const standaloneContainers = computed(() =>
  containers.value.filter((c) => !c.is_swarm),
);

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
</style>
