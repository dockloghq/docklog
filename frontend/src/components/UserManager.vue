<template>
  <div class="user-manager">
    <section class="users-panel">
      <!-- Unified Toolbar -->
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-heading">
            <span class="admin-eyebrow">ADMIN</span>
            <h1 class="toolbar-title">Staff management</h1>
          </div>

          <span class="toolbar-divider" aria-hidden="true"></span>

          <div class="filter-pills">
            <button
              type="button"
              class="filter-pill"
              :class="{ active: statusFilter === 'all' }"
              @click="statusFilter = 'all'"
            >
              <span>All</span>
              <span class="pill-count">{{ nonAdminUsers.length }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: statusFilter === 'active' }"
              @click="statusFilter = 'active'"
            >
              <span>Active</span>
              <span class="pill-count">{{ activeStaffCount }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: statusFilter === 'disabled' }"
              @click="statusFilter = 'disabled'"
            >
              <span>Disabled</span>
              <span class="pill-count">{{ disabledStaffCount }}</span>
            </button>
          </div>

          <div class="status-pills">
            <span class="status-pill" :class="isSystemOnline ? 'online' : 'neutral'">
              <span class="status-dot-live" :class="{ offline: !isSystemOnline }"></span>
              {{ isSystemOnline ? 'System Online' : 'Connecting...' }}
            </span>
            <router-link v-if="auditCount !== null" to="/audit" class="status-pill neutral mono">
              Audit: {{ auditCount }} events
            </router-link>
            <router-link to="/alerts" class="status-pill warning mono">
              {{ alertsCount }} Alerts
            </router-link>
          </div>
        </div>

        <div class="toolbar-right">
          <div class="search-box">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              v-model="searchQuery"
              type="text"
              class="search-input"
              placeholder="Filter users..."
              aria-label="Filter users"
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

          <button type="button" class="add-user-btn" @click="openCreateModal">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5">
              <line x1="12" y1="5" x2="12" y2="19"></line>
              <line x1="5" y1="12" x2="19" y2="12"></line>
            </svg>
            <span>Add user</span>
          </button>
        </div>
      </div>

      <!-- Table View -->
      <UserTable
        v-if="viewMode === 'table'"
        :paginated-users="paginatedUsers"
        :permission-tooltip="permissionTooltip"
        :permission-tier="permissionTier"
        :open-reset-password="openResetPassword"
        :open-permissions="openPermissions"
        :open-delete-confirm="openDeleteConfirm"
        :search-query="searchQuery"
        :status-filter="statusFilter"
      />

      <!-- Compact List View -->
      <UserList
        v-else
        :paginated-users="paginatedUsers"
        :search-query="searchQuery"
        :status-filter="statusFilter"
        :permission-tier="permissionTier"
        :permission-tooltip="permissionTooltip"
        :open-reset-password="openResetPassword"
        :open-permissions="openPermissions"
        :open-delete-confirm="openDeleteConfirm"
      />

      <!-- Footer Pagination -->
      <div class="panel-footer">
        <div class="footer-meta">
          <span class="footer-count mono">
            <template v-if="filteredUsers.length > 0">
              Showing {{ pageStart }}–{{ pageEnd }} of {{ filteredUsers.length }} account{{ filteredUsers.length === 1 ? '' : 's' }}
            </template>
            <template v-else>
              Showing 0 accounts
            </template>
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
          <template v-for="(p, idx) in paginationItems" :key="`up-${idx}-${p}`">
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

    <!-- IMPROVED CREATE/EDIT MODAL -->
    <UserEditor
      :show-create-modal="showCreateModal"
      :show-permissions-modal="showPermissionsModal"
      :close-all-modals="closeAllModals"
      :fleet-loaded="fleetLoaded"
      :fetch-staff="fetchStaff"
      :env-shell-permission="envShellPermission"
      :k8s-fleet-names="k8sFleetNames"
      :fleet-containers="fleetContainers"
      :fetch-fleet-resources="fetchFleetResources"
      v-model:editing-user="editingUser"
      v-model:pattern-suggestions-open="patternSuggestionsOpen"
      v-model:fleet-expanded="fleetExpanded"
    />

    <!-- DELETE CONFIRMATION MODAL -->
    <DeleteUserModal
      :show-delete-modal="showDeleteModal"
      :user-to-delete="userToDelete"
      :close-all-modals="closeAllModals"
      :fetch-staff="fetchStaff"
    />

    <!-- RESET PASSWORD MODAL -->
    <ResetPasswordModal
      :show-reset-modal="showResetModal"
      :reset-target-user="resetTargetUser"
      @two-factor-off="resetTargetUser.two_factor = false"
      :close-all-modals="closeAllModals"
      v-model:reset-password="resetPassword"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from "vue";
import { showToast, dockerEnabled, kubernetesEnabled, buildPaginationPages } from "../utils/sharedState";
import { sharedState } from "../utils/sharedState";
import { apiFetch } from "../utils/apiFetch";
import { apiErrorMessage, readApiError } from "../utils/authSession";
import UserTable from "./users/UserTable.vue";
import UserList from "./users/UserList.vue";
import UserEditor from "./users/UserEditor.vue";
import DeleteUserModal from "./users/DeleteUserModal.vue";
import ResetPasswordModal from "./users/ResetPasswordModal.vue";

defineProps({
  embedded: { type: Boolean, default: false },
  auditCount: { type: Number, default: null },
  alertsCount: { type: Number, default: 0 },
});
const emit = defineEmits(["update-count"]);

const statusFilter = ref("all");
const searchQuery = ref("");
const viewMode = ref("table");
const currentPage = ref(1);
const pageSize = ref(10);

const envShellPermission = computed(() => sharedState.envShellPermission === true);

const staffUsers = ref([]);
const showCreateModal = ref(false);
const showPermissionsModal = ref(false);
const showDeleteModal = ref(false);
const showResetModal = ref(false);
const resetPassword = ref("");
const editingUser = ref({});
const resetTargetUser = ref(null);
const userToDelete = ref(null);
const nonAdminUsers = computed(() =>
  staffUsers.value.filter((u) => !u.locked),
);
const activeStaffCount = computed(() =>
  nonAdminUsers.value.filter((u) => u.is_active).length,
);
const disabledStaffCount = computed(() =>
  nonAdminUsers.value.filter((u) => !u.is_active).length,
);

const filteredUsers = computed(() => {
  let list = nonAdminUsers.value;
  if (statusFilter.value === "active") {
    list = list.filter((u) => u.is_active);
  } else if (statusFilter.value === "disabled") {
    list = list.filter((u) => !u.is_active);
  }
  const q = searchQuery.value.trim().toLowerCase();
  if (q) {
    list = list.filter((u) => {
      const scopeStr = (u.allowed_containers || "").toLowerCase();
      return (
        (u.username || "").toLowerCase().includes(q) ||
        scopeStr.includes(q)
      );
    });
  }
  return list;
});

const totalPages = computed(() =>
  Math.max(1, Math.ceil(filteredUsers.value.length / pageSize.value)),
);

const paginationItems = computed(() =>
  buildPaginationPages(currentPage.value, totalPages.value),
);

const paginatedUsers = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  return filteredUsers.value.slice(start, start + pageSize.value);
});

const pageStart = computed(() =>
  filteredUsers.value.length === 0 ? 0 : (currentPage.value - 1) * pageSize.value + 1,
);

const pageEnd = computed(() =>
  Math.min(currentPage.value * pageSize.value, filteredUsers.value.length),
);

const isSystemOnline = computed(() =>
  Number(sharedState.systemStats?.total_memory || 0) > 0 ||
  Boolean(sharedState.dockerAvailable) ||
  Boolean(sharedState.k8sAvailable),
);

watch([searchQuery, statusFilter, pageSize], () => {
  currentPage.value = 1;
});

watch(totalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp;
});

const permissionTier = (u) => {
  if (u.is_admin) {
    return { label: "FULL ACCESS", cls: "tier-full" };
  }
  const hasStart = Boolean(u.can_start);
  const hasStop = Boolean(u.can_stop);
  const hasRestart = Boolean(u.can_restart);
  const hasDelete = Boolean(u.can_delete);
  const hasShell = Boolean(envShellPermission.value && u.can_shell);
  if (hasStart && hasStop && hasRestart && hasDelete) {
    return { label: "FULL ACCESS", cls: "tier-full" };
  }
  if (hasStart || hasStop || hasRestart || hasDelete || hasShell) {
    return { label: "OPERATOR", cls: "tier-operator" };
  }
  return { label: "READ-ONLY", cls: "tier-readonly" };
};

const permissionTooltip = (u) => {
  if (u.is_admin) return "All permissions granted";
  const perms = [];
  if (u.can_start) perms.push("START");
  if (u.can_stop) perms.push("STOP");
  if (u.can_restart) perms.push("RESTART");
  if (u.can_delete) perms.push("DELETE");
  if (envShellPermission.value && u.can_shell) perms.push("SHELL");
  if (u.can_view_system) perms.push("SYSTEM STATS");
  return perms.length ? perms.join(", ") : "Read-only access";
};

const fleetContainers = ref([]);
const k8sFleetNames = ref([]);
const fleetLoaded = ref(false);
const patternSuggestionsOpen = ref(false);
const fleetExpanded = ref(false);

const fetchRunningContainers = async () => {
  if (!dockerEnabled()) {
    fleetContainers.value = [];
    return;
  }
  try {
    const res = await apiFetch("/api/containers");
    if (res.ok) {
      fleetContainers.value = await res.json();
    }
  } catch (err) {
    console.error(err);
  }
};

const fetchK8sFleet = async () => {
  if (!kubernetesEnabled() || !sharedState.k8sAvailable) {
    k8sFleetNames.value = [];
    return;
  }
  try {
    const nsRes = await apiFetch("/api/namespaces");
    if (!nsRes.ok) {
      k8sFleetNames.value = [];
      return;
    }
    const namespaces = await nsRes.json();
    const names = new Set(namespaces.map((ns) => ns.name));
    const podLists = await Promise.all(
      namespaces.map(async ({ name }) => {
        const res = await apiFetch(
          `/api/pods?namespace=${encodeURIComponent(name)}`,
        );
        if (!res.ok) return [];
        return res.json();
      }),
    );
    podLists.flat().forEach((pod) => {
      names.add(pod.namespace);
      names.add(`${pod.namespace}/${pod.name}`);
    });
    k8sFleetNames.value = [...names].sort((a, b) => a.localeCompare(b));
  } catch (err) {
    console.error(err);
    k8sFleetNames.value = [];
  }
};

const fetchFleetResources = async () => {
  fleetLoaded.value = false;
  await Promise.all([fetchRunningContainers(), fetchK8sFleet()]);
  fleetLoaded.value = true;
};

const closeAllModals = () => {
  showCreateModal.value = false;
  showPermissionsModal.value = false;
  showDeleteModal.value = false;
  showResetModal.value = false;
  resetPassword.value = "";
  resetTargetUser.value = null;
  patternSuggestionsOpen.value = false;
  fleetExpanded.value = false;
  fleetLoaded.value = false;
  fleetContainers.value = [];
  k8sFleetNames.value = [];
};

const fetchStaff = async () => {
  try {
    const res = await apiFetch("/api/admin/users");
    if (res.ok) {
      const data = await res.json();
      staffUsers.value = data.users || [];
      emit("update-count", nonAdminUsers.value.length);
    } else {
      const err = await readApiError(res, "Failed to load users");
      showToast("Error", apiErrorMessage(err, "Failed to load users"), "error");
    }
  } catch (err) {
    showToast("Error", apiErrorMessage(err, "Failed to load users"), "error");
    console.error(err);
  }
};

const openPermissions = (user) => {
  editingUser.value = JSON.parse(JSON.stringify(user));
  showPermissionsModal.value = true;
  fleetLoaded.value = false;
  if (editingUser.value.is_restricted_access) fetchFleetResources();
};

const openResetPassword = (user) => {
  resetTargetUser.value = user;
  resetPassword.value = "";
  showResetModal.value = true;
};

const openDeleteConfirm = (user) => {
  userToDelete.value = user;
  showDeleteModal.value = true;
};

const openCreateModal = () => {
  showCreateModal.value = true;
  fleetLoaded.value = false;
};
defineExpose({ openCreateModal });
onMounted(fetchStaff);
</script>

<style scoped src="./users/users.css"></style>

<style scoped>
.users-panel {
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
  min-width: 0;
}

.toolbar-heading {
  display: flex;
  align-items: center;
  gap: 0.55rem;
}

.admin-eyebrow {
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

.toolbar-divider {
  width: 1px;
  height: 18px;
  background: var(--border);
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
  flex-wrap: wrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  padding: 0.24rem 0.6rem;
  border-radius: 7px;
  font-size: 0.72rem;
  font-weight: 600;
  border: 1px solid var(--border);
  text-decoration: none;
}

.status-pill.online {
  color: #34d399;
  background: rgba(16, 185, 129, 0.08);
  border-color: rgba(16, 185, 129, 0.25);
}

.status-dot-live {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #34d399;
  box-shadow: 0 0 6px rgba(52, 211, 153, 0.75);
}

.status-pill.neutral {
  color: var(--text-dim);
  background: var(--bg-subtle);
}

.status-pill.neutral:hover {
  color: var(--text-main);
  border-color: var(--accent);
}

.status-pill.warning {
  color: #fbbf24;
  background: rgba(245, 158, 11, 0.08);
  border-color: rgba(245, 158, 11, 0.28);
}

.status-pill.warning:hover {
  border-color: #fbbf24;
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
  width: 195px;
  padding: 0.38rem 1.75rem 0.38rem 2rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-family: var(--font-main);
  font-size: 0.78rem;
  font-weight: 500;
  outline: none;
  transition: border-color 0.15s ease;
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

.add-user-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.4rem 0.85rem;
  border-radius: 8px;
  border: none;
  background: var(--accent);
  color: #04131c;
  font-family: var(--font-main);
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
  transition: filter 0.15s ease;
}

.add-user-btn:hover {
  filter: brightness(1.08);
}

/* Footer */
.panel-footer {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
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
</style>
