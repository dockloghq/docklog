<template>
  <div class="audit-manager">
    <div v-if="loadError" class="audit-load-error">{{ loadError }}</div>

    <section class="audit-panel">
      <!-- Unified Toolbar -->
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-heading">
            <span class="security-eyebrow">SECURITY</span>
            <h1 class="toolbar-title">Audit logs</h1>
          </div>

          <div class="filter-pills">
            <button
              type="button"
              class="filter-pill"
              :class="{ active: initiatorFilter === 'all' }"
              @click="setInitiatorFilter('all')"
            >
              <span>All</span>
              <span class="pill-count">{{ allCount }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: initiatorFilter === 'docker' }"
              @click="setInitiatorFilter('docker')"
            >
              <span>Docker</span>
              <span class="pill-count">{{ dockerCount }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: initiatorFilter === 'users' }"
              @click="setInitiatorFilter('users')"
            >
              <span>Admin</span>
              <span class="pill-count">{{ adminCount }}</span>
            </button>
          </div>
        </div>

        <div class="toolbar-right">
          <div class="search-box">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              type="text"
              v-model="auditSearch"
              class="search-input"
              placeholder="Search user, action, resource..."
              aria-label="Search audit logs"
            />
            <button
              v-if="auditSearch"
              type="button"
              class="search-clear"
              @click="auditSearch = ''"
              title="Clear search"
            >
              ×
            </button>
          </div>

          <select
            v-model="datePreset"
            class="date-select"
            aria-label="Date filter"
            @change="onDatePresetChange"
          >
            <option value="all">All Dates</option>
            <option value="today">Today</option>
            <option value="yesterday">Yesterday</option>
            <option value="7d">Last 7 Days</option>
            <option value="custom">{{ dateRange.from && dateRange.to ? dateLabel : 'Custom Range...' }}</option>
          </select>

          <div class="view-switch" role="group" aria-label="View mode">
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

          <button
            type="button"
            class="csv-btn"
            :disabled="filteredAuditLogs.length === 0"
            @click="exportCsv"
            title="Export visible events to CSV"
          >
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
              <polyline points="7 10 12 15 17 10"></polyline>
              <line x1="12" y1="15" x2="12" y2="3"></line>
            </svg>
            <span>CSV</span>
          </button>

          <button
            type="button"
            @click="fetchAuditLogs"
            class="refresh-btn"
            :disabled="loadingLogs"
          >
            <svg
              viewBox="0 0 24 24"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              stroke-width="2.4"
              :class="{ rotating: loadingLogs }"
            >
              <polyline points="23 4 23 10 17 10"></polyline>
              <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
            </svg>
            <span>Refresh</span>
          </button>
        </div>
      </div>

      <!-- Table View -->
      <div v-if="viewMode === 'table'" class="table-scroll">
        <table class="audit-table">
          <thead>
            <tr>
              <th>TIME</th>
              <th>INITIATOR</th>
              <th>ACTION</th>
              <th>RESOURCE</th>
              <th>STATUS</th>
              <th>DETAILS</th>
            </tr>
          </thead>
          <tbody v-if="filteredAuditLogs.length > 0">
            <tr v-for="log in filteredAuditLogs" :key="log.id" class="audit-row">
              <td class="time-cell" data-label="Time">
                <span class="date-part mono">{{ formatAuditDate(log.timestamp) }}</span>
                <span class="time-part mono">{{ formatAuditTimeOnly(log.timestamp) }}</span>
              </td>
              <td data-label="Initiator">
                <div class="user-pill">
                  <div class="mini-avatar" :class="isDockerInitiator(log) ? 'is-docker' : 'is-admin'">
                    {{ (log.username || "S")[0].toUpperCase() }}
                  </div>
                  <span class="user-label">{{ log.username || "system" }}</span>
                </div>
              </td>
              <td data-label="Action">
                <span :class="['action-badge mono', getActionClass(log.action)]">
                  {{ (log.action || '').toUpperCase() }}
                </span>
              </td>
              <td data-label="Resource">
                <code class="resource-code mono">{{ log.resource }}</code>
              </td>
              <td data-label="Status">
                <div :class="['status-indicator', getStatusClass(log.status)]">
                  <span class="status-dot-mini"></span>
                  <span>{{ log.status }}</span>
                </div>
              </td>
              <td class="message-cell" data-label="Details">
                <p class="truncate-msg" :title="log.message">{{ log.message }}</p>
              </td>
            </tr>
          </tbody>
          <tbody v-else>
            <tr>
              <td colspan="6">
                <div class="empty-state-wrapper">
                  <div class="empty-state-content">
                    <div class="empty-icon-box">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                        <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                        <polyline points="14 2 14 8 20 8"></polyline>
                        <line x1="16" y1="13" x2="8" y2="13"></line>
                        <line x1="16" y1="17" x2="8" y2="17"></line>
                      </svg>
                    </div>
                    <h4 class="empty-title">No Audit Logs Found</h4>
                    <p class="empty-text">
                      We couldn't find any activity matching your current filters.
                    </p>
                    <button
                      v-if="hasFilters"
                      type="button"
                      @click="resetFilters"
                      class="page-btn"
                    >
                      Clear Filters
                    </button>
                  </div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Compact List View -->
      <div v-else class="compact-list-wrap">
        <div v-if="filteredAuditLogs.length === 0" class="empty-state-wrapper">
          <div class="empty-state-content">
            <h4 class="empty-title">No Audit Logs Found</h4>
            <p class="empty-text">
              We couldn't find any activity matching your current filters.
            </p>
          </div>
        </div>
        <div
          v-else
          v-for="log in filteredAuditLogs"
          :key="'list-' + log.id"
          class="compact-list-row"
        >
          <div class="list-row-left">
            <span class="list-time mono">
              {{ formatAuditDate(log.timestamp) }} {{ formatAuditTimeOnly(log.timestamp) }}
            </span>
            <span :class="['action-badge mono', getActionClass(log.action)]">
              {{ (log.action || '').toUpperCase() }}
            </span>
            <code class="resource-code mono" :title="log.message">{{ log.resource }}</code>
          </div>
          <div class="list-row-right">
            <span class="list-by">by <strong>{{ log.username || "system" }}</strong></span>
            <div :class="['status-indicator', getStatusClass(log.status)]">
              <span class="status-dot-mini"></span>
              <span>{{ log.status }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination Footer -->
      <div v-if="totalLogs > 0" class="audit-pagination">
        <div class="pagination-meta">
          <span class="footer-count mono">
            Showing {{ auditRangeStart }}–{{ auditRangeEnd }} of {{ totalLogs.toLocaleString() }} event{{ totalLogs === 1 ? '' : 's' }}
          </span>
          <label class="rows-select-wrap">
            <span>Rows:</span>
            <select v-model.number="pageSize" class="rows-select mono" @change="changePageSize">
              <option v-for="size in pageSizeOptions" :key="size" :value="size">
                {{ size }}
              </option>
            </select>
          </label>
        </div>
        <div v-if="totalPages > 1" class="pagination-controls">
          <button
            type="button"
            class="page-btn"
            :disabled="page <= 1 || loadingLogs"
            @click="goToPage(page - 1)"
          >
            &lt; Prev
          </button>
          <template v-for="(p, idx) in paginationItems" :key="`ap-${idx}-${p}`">
            <span v-if="p === '...'" class="page-ellipsis">…</span>
            <button
              v-else
              type="button"
              class="page-btn page-num"
              :class="{ active: p === page }"
              :disabled="loadingLogs"
              @click="goToPage(p)"
            >
              {{ p }}
            </button>
          </template>
          <button
            type="button"
            class="page-btn"
            :disabled="page >= totalPages || loadingLogs"
            @click="goToPage(page + 1)"
          >
            Next &gt;
          </button>
        </div>
      </div>
    </section>

    <!-- DATE RANGE MODAL -->
    <Teleport to="body">
      <Transition name="modal-bounce">
        <div v-if="showDateModal" class="modal-overlay">
          <div class="modal-card wide-modal glass shadow-2xl">
            <div class="modal-card-header">
              <div class="header-content">
                <div class="header-icon">
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <rect
                      x="3"
                      y="4"
                      width="18"
                      height="18"
                      rx="2"
                      ry="2"
                    ></rect>
                    <line x1="16" y1="2" x2="16" y2="6"></line>
                    <line x1="8" y1="2" x2="8" y2="6"></line>
                  </svg>
                </div>
                <div>
                  <h3 class="modal-title">Time Filter</h3>
                  <p class="modal-subtitle">
                    Narrow down logs by a specific window
                  </p>
                </div>
              </div>
              <button class="close-btn" @click="showDateModal = false">
                ×
              </button>
            </div>

            <div class="modal-card-body">
              <div class="form-grid dual">
                <div class="input-group">
                  <label class="label-caps">From</label>
                  <input
                    type="datetime-local"
                    v-model="dateRange.from"
                    class="premium-input"
                  />
                </div>
                <div class="input-group">
                  <label class="label-caps">To</label>
                  <input
                    type="datetime-local"
                    v-model="dateRange.to"
                    class="premium-input"
                  />
                </div>
              </div>

              <div class="perm-section">
                <label class="label-caps mb-3">Quick Presets</label>
                <div class="preset-grid">
                  <button @click="setPreset('today')" class="preset-tag">
                    Today
                  </button>
                  <button @click="setPreset('yesterday')" class="preset-tag">
                    Yesterday
                  </button>
                  <button @click="setPreset('7d')" class="preset-tag">
                    Last 7 Days
                  </button>
                  <button @click="setPreset('30d')" class="preset-tag">
                    Last 30 Days
                  </button>
                </div>
              </div>
            </div>

            <div class="modal-card-footer">
              <button @click="showDateModal = false" class="btn-secondary">
                Cancel
              </button>
              <button @click="applyDateRange" class="btn-primary">
                Apply Window
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { apiFetch } from "../utils/apiFetch";
import { apiErrorMessage, readApiError } from "../utils/authSession";
import { buildPaginationPages } from "../utils/sharedState";

const PAGE_SIZE_OPTIONS = [10, 25, 50, 100];
const DEFAULT_PAGE_SIZE = 10;

const normalizePageSize = (value) => {
  const parsed = Number(value);
  return PAGE_SIZE_OPTIONS.includes(parsed) ? parsed : DEFAULT_PAGE_SIZE;
};

const props = defineProps({
  token: String,
  embedded: { type: Boolean, default: false },
});
const emit = defineEmits(["update-count"]);

const route = useRoute();
const router = useRouter();

const auditLogs = ref([]);
const loadingLogs = ref(false);
const loadError = ref("");
const auditSearch = ref("");
const showDateModal = ref(false);
const dateRange = ref({ from: "", to: "" });
const page = ref(1);
const pageSize = ref(DEFAULT_PAGE_SIZE);
const pageSizeOptions = PAGE_SIZE_OPTIONS;
const totalLogs = ref(0);
const allCount = ref(0);
const dockerCount = ref(0);
const adminCount = ref(0);
const totalPages = ref(0);
const viewMode = ref("table");
const initiatorFilter = ref("all");
const datePreset = ref("all");

const isDockerInitiator = (log) =>
  (log.username || "").toLowerCase() === "docker";

const filteredAuditLogs = computed(() => auditLogs.value);

const setInitiatorFilter = async (next) => {
  if (initiatorFilter.value === next) return;
  initiatorFilter.value = next;
  page.value = 1;
  await updateUrl();
  fetchAuditLogs();
};

const paginationItems = computed(() =>
  buildPaginationPages(page.value, Math.max(1, totalPages.value)),
);

const auditRangeStart = computed(() =>
  totalLogs.value === 0 ? 0 : (page.value - 1) * pageSize.value + 1,
);

const auditRangeEnd = computed(() =>
  Math.min(page.value * pageSize.value, totalLogs.value),
);

const onDatePresetChange = async () => {
  if (datePreset.value === "all") {
    dateRange.value = { from: "", to: "" };
    page.value = 1;
    await updateUrl();
    fetchAuditLogs();
  } else if (datePreset.value === "custom") {
    showDateModal.value = true;
  } else {
    setPreset(datePreset.value);
    page.value = 1;
    await updateUrl();
    fetchAuditLogs();
  }
};

const exportCsv = () => {
  const rows = [
    ["Timestamp", "Initiator", "Action", "Resource", "Status", "Details"],
    ...filteredAuditLogs.value.map((l) => [
      l.timestamp || "",
      l.username || "system",
      l.action || "",
      l.resource || "",
      l.status || "",
      (l.message || "").replace(/\r?\n/g, " "),
    ]),
  ];
  const csv = rows
    .map((r) => r.map((v) => `"${String(v).replace(/"/g, '""')}"`).join(","))
    .join("\n");
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `docklog-audit-page-${page.value}.csv`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
};

let searchTimer = null;
let urlSyncing = false;

const dateLabel = computed(() => {
  if (!dateRange.value.from || !dateRange.value.to) return "Filter Date";
  const f = new Date(dateRange.value.from).toLocaleDateString([], {
    month: "short",
    day: "numeric",
  });
  const t = new Date(dateRange.value.to).toLocaleDateString([], {
    month: "short",
    day: "numeric",
  });
  return `${f} - ${t}`;
});

const hasFilters = computed(
  () => dateRange.value.from || dateRange.value.to || auditSearch.value || initiatorFilter.value !== "all",
);

const buildAuditUrl = () => {
  const params = new URLSearchParams({
    page: String(page.value),
    limit: String(pageSize.value),
  });
  if (dateRange.value.from && dateRange.value.to) {
    params.set("from", dateRange.value.from.replace("T", " ") + ":00");
    params.set("to", dateRange.value.to.replace("T", " ") + ":59");
  }
  if (auditSearch.value.trim()) {
    params.set("q", auditSearch.value.trim());
  }
  if (initiatorFilter.value && initiatorFilter.value !== "all") {
    params.set("initiator", initiatorFilter.value);
  }
  return `/api/admin/audit?${params.toString()}`;
};

const syncStateFromUrl = () => {
  const query = route.query;
  page.value = Math.max(1, Number.parseInt(String(query.page || "1"), 10) || 1);
  pageSize.value = normalizePageSize(query.limit ?? query.size);
  auditSearch.value = typeof query.q === "string" ? query.q : "";
  const initQ = typeof query.initiator === "string" ? query.initiator.toLowerCase() : "all";
  initiatorFilter.value = initQ === "docker" || initQ === "users" ? initQ : "all";
  dateRange.value = {
    from: typeof query.from === "string" ? query.from : "",
    to: typeof query.to === "string" ? query.to : "",
  };
};

const updateUrl = async () => {
  const query = { ...route.query };
  query.page = String(page.value);
  query.limit = String(pageSize.value);
  delete query.size;

  if (auditSearch.value.trim()) {
    query.q = auditSearch.value.trim();
  } else {
    delete query.q;
  }

  if (initiatorFilter.value && initiatorFilter.value !== "all") {
    query.initiator = initiatorFilter.value;
  } else {
    delete query.initiator;
  }

  if (dateRange.value.from && dateRange.value.to) {
    query.from = dateRange.value.from;
    query.to = dateRange.value.to;
  } else {
    delete query.from;
    delete query.to;
  }

  urlSyncing = true;
  await router.replace({ query });
  urlSyncing = false;
};

const getActionClass = (action) => {
  const a = (action || "").toLowerCase();
  if (a.includes("delete") || a.includes("stop") || a.includes("remove")) return "action-danger";
  if (a.includes("start") || a.includes("create")) return "action-success";
  if (a.includes("restart") || a.includes("update")) return "action-warning";
  return "action-default";
};

const getStatusClass = (status) => {
  const normalized = (status || "").toLowerCase();
  if (normalized === "success") return "is-success";
  if (normalized === "forbidden") return "is-warning";
  if (normalized === "error" || normalized === "failure" || normalized === "failed") {
    return "is-error";
  }
  return "is-neutral";
};

const fetchAuditLogs = async () => {
  loadingLogs.value = true;
  loadError.value = "";
  try {
    const res = await apiFetch(buildAuditUrl());
    if (res.ok) {
      const data = await res.json();
      auditLogs.value = data.logs || [];
      totalLogs.value = data.total || 0;
      allCount.value = typeof data.all_count === "number" ? data.all_count : totalLogs.value;
      dockerCount.value = typeof data.docker_count === "number" ? data.docker_count : 0;
      adminCount.value = typeof data.admin_count === "number" ? data.admin_count : 0;
      totalPages.value = data.pages || 0;
      page.value = data.page || 1;
      if (totalPages.value > 0 && page.value > totalPages.value) {
        page.value = totalPages.value;
        await fetchAuditLogs();
        return;
      }
      emit("update-count", totalLogs.value);
    } else {
      const err = await readApiError(res, "Failed to load audit logs");
      loadError.value = apiErrorMessage(err, "Failed to load audit logs");
    }
  } catch (err) {
    loadError.value = apiErrorMessage(err, "Failed to load audit logs");
    console.error(err);
  } finally {
    loadingLogs.value = false;
  }
};

const goToPage = async (nextPage) => {
  if (nextPage < 1 || nextPage > totalPages.value || nextPage === page.value) return;
  page.value = nextPage;
  await updateUrl();
  fetchAuditLogs();
};

const changePageSize = async () => {
  pageSize.value = normalizePageSize(pageSize.value);
  page.value = 1;
  await updateUrl();
  fetchAuditLogs();
};

const setPreset = (type) => {
  const now = new Date();
  const today = now.toISOString().split("T")[0];
  const nowTime = now.toTimeString().split(" ")[0].substring(0, 5);

  if (type === "today") {
    dateRange.value = { from: `${today}T00:00`, to: `${today}T${nowTime}` };
  } else if (type === "yesterday") {
    const yesterday = new Date(now);
    yesterday.setDate(now.getDate() - 1);
    const yStr = yesterday.toISOString().split("T")[0];
    dateRange.value = { from: `${yStr}T00:00`, to: `${yStr}T23:59` };
  } else if (type === "7d") {
    const start = new Date(now);
    start.setDate(now.getDate() - 7);
    dateRange.value = {
      from: start.toISOString().substring(0, 16),
      to: now.toISOString().substring(0, 16),
    };
  } else if (type === "30d") {
    const start = new Date(now);
    start.setDate(now.getDate() - 30);
    dateRange.value = {
      from: start.toISOString().substring(0, 16),
      to: now.toISOString().substring(0, 16),
    };
  }
};

const applyDateRange = async () => {
  showDateModal.value = false;
  page.value = 1;
  await updateUrl();
  fetchAuditLogs();
};

const resetFilters = async () => {
  dateRange.value = { from: "", to: "" };
  datePreset.value = "all";
  initiatorFilter.value = "all";
  auditSearch.value = "";
  page.value = 1;
  await updateUrl();
  fetchAuditLogs();
};

const formatAuditDate = (ts) =>
  new Date(ts).toLocaleDateString([], { month: "short", day: "numeric" });
const formatAuditTimeOnly = (ts) =>
  new Date(ts).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });

onMounted(async () => {
  syncStateFromUrl();
  await updateUrl();
  fetchAuditLogs();
});

watch(
  () => route.query,
  (query, previous) => {
    if (urlSyncing) return;
    if (JSON.stringify(query) === JSON.stringify(previous)) return;
    syncStateFromUrl();
    fetchAuditLogs();
  },
);

watch(auditSearch, () => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(async () => {
    page.value = 1;
    await updateUrl();
    fetchAuditLogs();
  }, 300);
});
</script>

<style scoped>
.audit-load-error {
  margin-bottom: 1rem;
  padding: 0.85rem 1rem;
  border-radius: var(--radius-md);
  border: 1px solid color-mix(in srgb, var(--error) 35%, transparent);
  background: color-mix(in srgb, var(--error) 12%, transparent);
  color: var(--error);
  font-size: 0.9rem;
}

.audit-panel {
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
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.75rem 1rem;
  padding: 0.75rem 1.1rem;
  border-bottom: 1px solid var(--border);
  background: var(--bg-card);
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

.security-eyebrow {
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

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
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
  width: 240px;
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

.date-select {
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

.csv-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  padding: 0.38rem 0.72rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  color: var(--text-dim);
  font-family: var(--font-main);
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
}

.csv-btn:hover:not(:disabled) {
  color: var(--text-main);
  border-color: var(--accent);
}

.csv-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  padding: 0.38rem 0.85rem;
  border-radius: 8px;
  border: none;
  background: var(--accent);
  color: #04131c;
  font-family: var(--font-main);
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
}

.refresh-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.table-scroll {
  width: 100%;
  overflow-x: auto;
}

.audit-table {
  width: 100%;
  border-collapse: collapse;
}

.audit-table thead th {
  padding: 0.68rem 1.1rem;
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  text-align: left;
  border-bottom: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.01);
}

.audit-row td {
  padding: 0.66rem 1.1rem;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

.audit-row:last-child td {
  border-bottom: none;
}

.audit-row:hover td {
  background: var(--card-hover);
}

.time-cell {
  display: flex;
  flex-direction: column;
  gap: 0.08rem;
  white-space: nowrap;
}

.date-part {
  font-size: 0.66rem;
  color: var(--text-mute);
  text-transform: uppercase;
}

.time-part {
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-main);
}

.user-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
}

.mini-avatar {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.7rem;
  font-weight: 800;
  background: rgba(var(--accent-rgb), 0.16);
  color: var(--accent);
}

.mini-avatar.is-docker {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
}

.user-label {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text-main);
}

.resource-code {
  font-size: 0.76rem;
  color: var(--accent);
  background: transparent;
  padding: 0;
}

.truncate-msg {
  margin: 0;
  font-size: 0.8rem;
  color: var(--text-dim);
  max-width: 340px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.compact-list-wrap {
  display: flex;
  flex-direction: column;
}

.compact-list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.85rem;
  padding: 0.62rem 1.1rem;
  border-bottom: 1px solid var(--border);
  transition: background 0.15s ease;
}

.compact-list-row:last-child {
  border-bottom: none;
}

.compact-list-row:hover {
  background: var(--card-hover);
}

.list-row-left {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
  flex: 1;
}

.list-time {
  font-size: 0.72rem;
  color: var(--text-mute);
  white-space: nowrap;
}

.list-row-right {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  flex-shrink: 0;
}

.list-by {
  font-size: 0.76rem;
  color: var(--text-dim);
}

.list-by strong {
  color: var(--text-main);
}

.audit-pagination {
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

.pagination-meta {
  display: flex;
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

.page-btn {
  padding: 0.28rem 0.62rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  color: var(--text-dim);
  font-family: var(--font-main);
  font-size: 0.74rem;
  font-weight: 600;
  cursor: pointer;
}

.page-btn.page-num {
  min-width: 28px;
  text-align: center;
  padding: 0.28rem 0.45rem;
}

.page-btn.active {
  background: var(--accent);
  color: #04131c;
  border-color: var(--accent);
  font-weight: 700;
}

.page-btn:hover:not(:disabled) {
  color: var(--text-main);
  border-color: var(--accent);
}

.page-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.mono {
  font-family: var(--font-mono);
}

/* Legacy selectors kept for modal compatibility */
.audit-toolbar {
  display: flex;
  gap: 1.5rem;
  align-items: center;
  justify-content: space-between;
}

.filter-group {
  display: flex;
  gap: 0.75rem;
}

.date-trigger {
  padding: 0.7rem 1.25rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.8rem;
  font-weight: 700;
}

/* Table Enhancements */
.premium-table-container {
  min-height: 500px;
  display: flex;
  flex-direction: column;
}

.audit-row:hover {
  background: rgba(var(--accent-rgb), 0.02);
}

.time-cell {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}

.date-part {
  font-size: 0.7rem;
  font-weight: 800;
  color: var(--text-mute);
  text-transform: uppercase;
}
.time-part {
  font-size: 0.85rem;
  font-weight: 700;
  font-family: "JetBrains Mono", monospace;
  color: var(--text-main);
}

.user-pill {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: var(--bg-subtle);
  padding: 0.25rem 0.6rem 0.25rem 0.25rem;
  border-radius: 8px;
  width: fit-content;
}

.mini-avatar {
  width: 20px;
  height: 20px;
  background: var(--accent);
  color: white;
  border-radius: 5px;
  font-size: 10px;
  font-weight: 900;
  display: flex;
  align-items: center;
  justify-content: center;
}

.user-label {
  font-size: 0.75rem;
  font-weight: 800;
}

.resource-code {
  font-family: "JetBrains Mono", monospace;
  font-size: 0.75rem;
  background: var(--bg-input);
  padding: 0.2rem 0.4rem;
  border-radius: 4px;
  color: var(--accent);
}

/* Status UI */
.status-indicator {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.75rem;
  font-weight: 800;
  text-transform: capitalize;
}

.status-dot-mini {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}
.is-success {
  color: var(--success);
}
.is-success .status-dot-mini {
  background: var(--success);
  box-shadow: 0 0 8px var(--success);
}
.is-error {
  color: var(--stop);
}
.is-error .status-dot-mini {
  background: var(--stop);
  box-shadow: 0 0 8px var(--stop);
}
.is-warning {
  color: var(--warning);
}
.is-warning .status-dot-mini {
  background: var(--warning);
  box-shadow: 0 0 8px var(--warning);
}
.is-neutral {
  color: var(--text-mute);
}
.is-neutral .status-dot-mini {
  background: var(--text-mute);
  box-shadow: none;
}

/* Action Badges */
.action-badge {
  font-size: 0.65rem;
  font-weight: 900;
  padding: 0.2rem 0.5rem;
  border-radius: 6px;
  border: 1px solid transparent;
}

.action-success {
  background: rgba(var(--success-rgb), 0.1);
  color: var(--success);
  border-color: rgba(var(--success-rgb), 0.2);
}
.action-danger {
  background: rgba(var(--stop-rgb), 0.1);
  color: var(--stop);
  border-color: rgba(var(--stop-rgb), 0.2);
}
.action-warning {
  background: rgba(var(--warning-rgb), 0.1);
  color: var(--warning);
  border-color: rgba(var(--warning-rgb), 0.2);
}
.action-default {
  background: var(--bg-input);
  color: var(--text-mute);
}

.message-cell {
  max-width: 250px;
}
.truncate-msg {
  font-size: 0.75rem;
  color: var(--text-mute);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin: 0;
}

/* Modal Specifics */
.preset-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 0.75rem;
}

.preset-tag {
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  padding: 0.6rem;
  border-radius: 10px;
  font-size: 0.8rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s;
}

.preset-tag:hover {
  background: var(--bg-subtle);
  border-color: var(--accent);
  color: var(--accent);
}

/* Shared Modal Styles (Consistent with User Manager) */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.75);
  backdrop-filter: blur(10px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: 1rem;
}

.modal-card {
  width: 100%;
  max-width: 550px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 24px;
  overflow: hidden;
}

.modal-card-header {
  padding: 1.5rem 2rem;
  display: flex;
  justify-content: space-between;
  border-bottom: 1px solid var(--border);
}
.header-content {
  display: flex;
  gap: 1rem;
  align-items: center;
}
.header-icon {
  width: 42px;
  height: 42px;
  background: var(--bg-subtle);
  color: var(--accent);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.modal-title {
  font-size: 1.1rem;
  font-weight: 800;
  color: var(--text-main);
  margin: 0;
}
.modal-subtitle {
  font-size: 0.8rem;
  color: var(--text-mute);
  margin: 0;
}
.close-btn {
  background: none;
  border: none;
  color: var(--text-mute);
  font-size: 1.5rem;
  cursor: pointer;
}

.modal-card-body {
  padding: 1.5rem 2rem;
}
.modal-card-footer {
  padding: 1.5rem 2rem;
  border-top: 1px solid var(--border);
  display: flex;
  gap: 1rem;
  justify-content: flex-end;
}

.label-caps {
  display: block;
  text-transform: uppercase;
  font-size: 0.7rem;
  font-weight: 800;
  color: var(--text-mute);
  margin-bottom: 0.5rem;
}
.premium-input {
  width: 100%;
  background: var(--bg-input);
  border: 2px solid var(--border);
  border-radius: 12px;
  padding: 0.75rem 1rem;
  color: var(--text-main);
  font-family: inherit;
}

.btn-primary {
  background: var(--accent);
  color: white;
  border: none;
  padding: 0.75rem 1.5rem;
  border-radius: 12px;
  font-weight: 700;
  cursor: pointer;
}
.btn-secondary {
  background: var(--bg-subtle);
  color: var(--text-main);
  border: none;
  padding: 0.75rem 1.5rem;
  border-radius: 12px;
  font-weight: 700;
  cursor: pointer;
}

/* Empty State Styling (Shared) */
.empty-state-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 350px;
}
.empty-state-content {
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.audit-toolbar {
  margin-bottom: 1rem;
}

.empty-icon-box {
  width: 68px;
  height: 68px;
  background: var(--accent-soft);
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--accent);
  margin-bottom: 1rem;
  border: 1px solid rgba(var(--accent-rgb), 0.15);
}
.empty-title {
  font-size: 1.2rem;
  font-weight: 800;
  color: var(--text-main);
  margin-bottom: 0.5rem;
}
.empty-text {
  font-size: 0.85rem;
  color: var(--text-mute);
  max-width: 250px;
  line-height: 1.6;
}

/* Animations */
.rotating {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.modal-bounce-enter-active {
  animation: bounce 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
}
@keyframes bounce {
  from {
    opacity: 0;
    transform: scale(0.9);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}

/* Responsive Overrides */
@media (max-width: 1024px) {
  .audit-toolbar {
    flex-direction: column;
    align-items: stretch;
    gap: 1rem;
  }
  .search-box {
    margin-bottom: 0;
  }
  .filter-group {
    justify-content: space-between;
  }
  .date-trigger {
    flex: 1;
    justify-content: center;
  }
}

@media (max-width: 850px) {
  .audit-pagination {
    flex-direction: column;
    align-items: stretch;
  }
  .audit-table thead {
    display: none;
  }
  .audit-table, .audit-table tbody, .audit-table tr, .audit-table td {
    display: block;
    width: 100%;
  }
  .audit-row {
    margin-bottom: 1.25rem;
    padding: 1.25rem;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 20px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
  }
  .audit-row td {
    padding: 0.6rem 0;
    border: none;
    text-align: left !important;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }
  .audit-row td::before {
    content: attr(data-label);
    display: block;
    font-size: 0.65rem;
    font-weight: 800;
    color: var(--text-mute);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }
  .message-cell {
    max-width: 100%;
  }
  .truncate-msg {
    white-space: normal;
    overflow: visible;
    text-overflow: clip;
  }
  .time-cell {
    flex-direction: row !important;
    gap: 0.5rem;
    align-items: baseline;
  }
}

@media (max-width: 480px) {
  .audit-row {
    padding: 1rem;
    margin-bottom: 1rem;
    border-radius: 16px;
  }
  .search-input {
    width: 100%;
  }
  .filter-group {
    gap: 0.5rem;
  }
  .date-trigger {
    padding: 0.6rem 0.75rem;
    font-size: 0.75rem;
  }
  .user-pill {
    padding: 0.2rem 0.5rem 0.2rem 0.2rem;
  }
}
@media (max-width: 850px) {
  .action-badge,
  .resource-code {
    align-self: flex-start;
  }
}
</style>
