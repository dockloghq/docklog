<template>
  <div class="alerts-view animate-fade-in">
    <div v-if="loading" class="loading-state">Loading alert rules...</div>

    <section v-else class="alerts-panel">
      <!-- Unified Toolbar -->
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-heading">
            <span class="monitoring-eyebrow">MONITORING</span>
            <h1 class="toolbar-title">Alert rules</h1>
          </div>

          <div class="filter-pills">
            <button
              type="button"
              class="filter-pill"
              :class="{ active: tab === 'rules' }"
              @click="tab = 'rules'"
            >
              <span>Rules</span>
              <span class="pill-count">{{ rules.length }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: tab === 'history' }"
              @click="openHistory"
            >
              <span>History</span>
              <span class="pill-count">{{ historyLoaded ? history.length : 0 }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: tab === 'mutes' }"
              @click="tab = 'mutes'"
            >
              <span>Muted</span>
              <span class="pill-count">{{ mutes.length }}</span>
            </button>
          </div>

          <div class="status-pills">
            <span class="status-pill enabled mono">{{ enabledCount }} Enabled</span>
            <span class="status-pill neutral mono">{{ channels.length }} Channels</span>
          </div>
        </div>

        <div class="toolbar-right">
          <select
            v-if="tab === 'rules'"
            v-model="sourceFilter"
            class="source-select"
            aria-label="Filter by source"
          >
            <option value="all">All Sources</option>
            <option v-for="opt in sourceOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>

          <div v-if="tab !== 'mutes'" class="search-box">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              v-model="searchQuery"
              type="text"
              class="search-input"
              :placeholder="tab === 'rules' ? 'Filter rules...' : 'Filter history...'"
              aria-label="Filter alerts"
            />
            <button
              v-if="searchQuery"
              type="button"
              class="search-clear"
              @click="searchQuery = ''"
              title="Clear filter"
            >
              ×
            </button>
          </div>

          <div v-if="tab === 'rules'" class="view-switch" role="group" aria-label="View mode">
            <button
              type="button"
              class="view-btn"
              :class="{ active: viewMode === 'table' }"
              @click="viewMode = 'table'"
            >
              Table
            </button>
            <button
              type="button"
              class="view-btn"
              :class="{ active: viewMode === 'list' }"
              @click="viewMode = 'list'"
            >
              List
            </button>
          </div>

          <button v-if="tab !== 'mutes'" type="button" class="new-rule-btn" @click="openCreate">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5">
              <line x1="12" y1="5" x2="12" y2="19" />
              <line x1="5" y1="12" x2="19" y2="12" />
            </svg>
            <span>New rule</span>
          </button>
        </div>
      </div>

      <!-- Rules Tab -->
      <template v-if="tab === 'rules'">
        <p v-if="shared.from_main.length" class="shared-note">
          The main DockLog also applies {{ shared.from_main.length === 1 ? "this rule" : "these rules" }} here: {{ shared.from_main.join(", ") }}.
        </p>
        <p v-for="item in shared.problems" :key="item.host" class="shared-note problem" role="alert">
          The rules for all hosts do not work on {{ item.host }}: {{ item.problem }}.
        </p>
        <AlertRules
          :filtered-rules="filteredRules"
          :rules="rules"
          :open-create="openCreate"
          :view-mode="viewMode"
          :editor-open="editorOpen"
          :editing-id="editingId"
          :edit-rule="editRule"
          :load="load"
          :channels="channels"
          :current-page="currentPage"
          :page-size="pageSize"
        />
      </template>

      <AlertMutes v-else-if="tab === 'mutes'" :mutes="mutes" @changed="loadMutes" />

      <!-- History Tab -->
      <template v-else>
        <AlertHistory
          :history-loading="historyLoading"
          :filtered-history="filteredHistory"
          :current-page="currentPage"
          :page-size="pageSize"
        />
      </template>

      <!-- Unified Pagination Footer -->
      <div v-if="activeTotalCount > 0" class="panel-footer">
        <div class="footer-meta">
          <span class="footer-count mono">
            Showing {{ activeRangeStart }}–{{ activeRangeEnd }} of {{ activeTotalCount }} {{ tab === 'rules' ? 'rules' : 'events' }}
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
        <div v-if="activeTotalPages > 1" class="pagination-controls">
          <button
            type="button"
            class="page-btn"
            :disabled="currentPage <= 1"
            @click="currentPage -= 1"
          >
            &lt; Prev
          </button>
          <template v-for="(p, idx) in paginationItems" :key="`alp-${idx}-${p}`">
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
            :disabled="currentPage >= activeTotalPages"
            @click="currentPage += 1"
          >
            Next &gt;
          </button>
        </div>
      </div>
    </section>

    <AlertRuleEditor
      :editing-id="editingId"
      :source-options="sourceOptions"
      :channels="channels"
      :load="load"
      :edited-rule="editedRule"
      v-model:editor-open="editorOpen"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from "vue";
import { showToast, kubernetesEnabled } from "../utils/sharedState";
import { fetchAlertHistory, fetchAlerts, fetchMutes, fetchNotifications, fetchSharedRules } from "../services/alertService";
import { buildPaginationPages } from "../utils/sharedState";
import AlertRules from "./alerts/AlertRules.vue";
import AlertHistory from "./alerts/AlertHistory.vue";
import AlertMutes from "./alerts/AlertMutes.vue";
import AlertRuleEditor from "./alerts/AlertRuleEditor.vue";

const loading = ref(true);
const historyLoading = ref(false);
const historyLoaded = ref(false);
const tab = ref('rules');
const viewMode = ref('table');
const sourceFilter = ref('all');
const searchQuery = ref('');
const currentPage = ref(1);
const pageSize = ref(10);
const rules = ref([]);
const history = ref([]);
const mutes = ref([]);
const shared = ref({ from_main: [], problems: [] });

const filteredRules = computed(() => {
  let list = rules.value;
  if (sourceFilter.value !== 'all') {
    list = list.filter((r) => r.source_type === sourceFilter.value);
  }
  const q = searchQuery.value.trim().toLowerCase();
  if (q) {
    list = list.filter(
      (r) =>
        (r.name || '').toLowerCase().includes(q) ||
        (r.rule_id || '').toLowerCase().includes(q) ||
        (r.source_type || '').toLowerCase().includes(q) ||
        (r.severity || '').toLowerCase().includes(q),
    );
  }
  return list;
});

const filteredHistory = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q) return history.value;
  return history.value.filter(
    (h) =>
      (h.rule_name || '').toLowerCase().includes(q) ||
      (h.rule_id || '').toLowerCase().includes(q) ||
      (h.container || '').toLowerCase().includes(q) ||
      (h.message || '').toLowerCase().includes(q),
  );
});

const activeTotalCount = computed(() => {
  if (tab.value === 'mutes') return 0;
  return tab.value === 'rules' ? filteredRules.value.length : filteredHistory.value.length;
});

const activeTotalPages = computed(() =>
  Math.max(1, Math.ceil(activeTotalCount.value / pageSize.value)),
);

const activeRangeStart = computed(() =>
  activeTotalCount.value === 0 ? 0 : (currentPage.value - 1) * pageSize.value + 1,
);

const activeRangeEnd = computed(() =>
  Math.min(currentPage.value * pageSize.value, activeTotalCount.value),
);

const paginationItems = computed(() =>
  buildPaginationPages(currentPage.value, activeTotalPages.value),
);

watch([tab, sourceFilter, searchQuery, pageSize], () => {
  currentPage.value = 1;
});

watch(activeTotalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp;
});
const channels = ref([]);
const editorOpen = ref(false);
// The rule in the editor, or null for a new one.
const editedRule = ref(null);
const editingId = computed(() => editedRule.value?.id || 0);

const baseSourceOptions = [
  { value: 'logs', label: 'Logs', hint: 'Pattern matching in container output' },
  { value: 'events', label: 'Events', hint: 'Docker lifecycle and health signals' },
  { value: 'metrics', label: 'Metrics', hint: 'CPU or memory of containers' },
  { value: 'host', label: 'Host', hint: 'Unreachable host, full disk, high CPU or memory' },
];

const sourceOptions = computed(() => {
  const options = [...baseSourceOptions];
  if (kubernetesEnabled()) {
    options.splice(2, 0, {
      value: 'k8s_events',
      label: 'Kubernetes',
      hint: 'Warning events from pods and workloads',
    });
  }
  return options;
});

const enabledCount = computed(() => rules.value.filter((rule) => rule.enabled).length);

async function load() {
  loading.value = true;
  try {
    const [alertsData, notificationData] = await Promise.all([fetchAlerts(), fetchNotifications()]);
    rules.value = alertsData.rules || [];
    channels.value = (notificationData.channels || []).filter((c) => c.configured);
  } catch (err) {
    showToast('Could not load alerts', err.message || 'Failed to load alerts', 'error');
  } finally {
    loading.value = false;
  }
}

async function loadMutes() {
  try {
    mutes.value = await fetchMutes();
  } catch (err) {
    showToast('Could not load muted containers', err.message, 'error');
  }
}

async function openHistory() {
  tab.value = 'history';
  historyLoading.value = true;
  try {
    const data = await fetchAlertHistory();
    history.value = data.history || [];
    historyLoaded.value = true;
  } catch (err) {
    showToast('Could not load history', err.message || 'Failed to load history', 'error');
  } finally {
    historyLoading.value = false;
  }
}

function openCreate() {
  editedRule.value = null;
  editorOpen.value = true;
}

function editRule(rule) {
  editedRule.value = rule;
  editorOpen.value = true;
}

async function loadShared() {
  try {
    shared.value = await fetchSharedRules();
  } catch {
    // Older hosts do not know this. The rules themselves still show.
  }
}

onMounted(() => {
  load();
  loadShared();
  loadMutes();
});
</script>

<style scoped src="./alerts/alerts.css"></style>

<style scoped>
.alerts-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 0;
}

.shared-note {
  margin: 0;
  padding: 0.7rem 1rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.82rem;
  color: var(--text-dim);
}

.shared-note.problem {
  color: var(--error);
}

.alerts-panel {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 108px);
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.toolbar-left {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.7rem;
}

.toolbar-heading {
  display: flex;
  align-items: center;
  gap: 0.55rem;
}

.monitoring-eyebrow {
  padding: 0.16rem 0.48rem;
  border-radius: 6px;
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  background: rgba(var(--accent-rgb), 0.14);
  color: var(--accent);
  border: 1px solid rgba(var(--accent-rgb), 0.3);
}

.toolbar-title {
  margin: 0;
  font-size: 0.96rem;
  font-weight: 700;
  color: var(--text-main);
  letter-spacing: -0.01em;
}

.filter-pills {
  display: inline-flex;
  align-items: center;
  padding: 2px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  gap: 2px;
}

.filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.28rem 0.65rem;
  border: none;
  border-radius: 7px;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-main);
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.filter-pill:hover {
  color: var(--text-main);
}

.filter-pill.active {
  background: var(--accent);
  color: #04131c;
}

.pill-count {
  padding: 0.04rem 0.38rem;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 700;
  background: rgba(255, 255, 255, 0.12);
}

.filter-pill.active .pill-count {
  background: rgba(4, 19, 28, 0.18);
}

.status-pills {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.24rem 0.6rem;
  border-radius: 7px;
  font-size: 0.72rem;
  font-weight: 600;
  border: 1px solid var(--border);
}

.status-pill.enabled {
  color: #34d399;
  background: rgba(16, 185, 129, 0.08);
  border-color: rgba(16, 185, 129, 0.25);
}

.status-pill.neutral {
  color: var(--text-dim);
  background: var(--bg-subtle);
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.source-select {
  padding: 0.36rem 0.65rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-family: var(--font-main);
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
  outline: none;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  color: var(--text-mute);
  padding: 0;
  border: none;
  background: transparent;
  border-radius: 0;
  min-width: 0;
  box-shadow: none;
}

.search-box:focus-within {
  border: none;
  background: transparent;
  box-shadow: none;
}

.search-box svg {
  position: absolute;
  left: 0.65rem;
  pointer-events: none;
}

.search-input {
  width: 185px;
  padding: 0.38rem 1.75rem 0.38rem 2rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-family: var(--font-main);
  font-size: 0.78rem;
  font-weight: 500;
  outline: none;
}

.search-input:focus {
  border-color: var(--accent);
}

.search-clear {
  position: absolute;
  right: 0.45rem;
  border: none;
  background: transparent;
  color: var(--text-mute);
  cursor: pointer;
  font-size: 0.95rem;
  line-height: 1;
}

.view-switch {
  display: inline-flex;
  padding: 2px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
}

.view-btn {
  padding: 0.3rem 0.65rem;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-main);
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
}

.view-btn.active {
  background: var(--bg-card);
  color: var(--text-main);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.15);
}

.panel-footer {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.75rem;
  padding: 0.68rem 1.1rem;
  border-top: 1px solid var(--border);
  background: var(--bg-card);
}

.footer-meta {
  display: inline-flex;
  align-items: center;
  gap: 0.9rem;
  flex-wrap: wrap;
}

.footer-count {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.rows-select-wrap {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.72rem;
  color: var(--text-mute);
}

.rows-select {
  padding: 0.2rem 0.45rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.72rem;
}

.pagination-controls {
  display: inline-flex;
  align-items: center;
  gap: 0.32rem;
}

.page-ellipsis {
  padding: 0 0.25rem;
  font-size: 0.74rem;
  color: var(--text-mute);
}

.page-btn.page-num {
  min-width: 28px;
  text-align: center;
  padding: 0.28rem 0.45rem;
}
</style>
