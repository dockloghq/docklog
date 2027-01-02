<template>
  <div class="settings-page animate-fade-in">
    <!-- Compact Top Bar -->
    <header class="settings-top-bar">
      <div class="top-bar-left">
        <span class="platform-badge">PLATFORM</span>
        <span class="breadcrumb-separator">/</span>
        <h1 class="top-bar-title">Workspace &amp; System Settings</h1>
        <span class="top-bar-sub"> {{ headerSubtitle }}</span>
      </div>

      <div class="top-bar-actions">
        <button
          type="button"
          class="reset-btn"
          @click="resetToDefaults"
          title="Reset personal preferences to default"
        >
          <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"></path>
            <path d="M3 3v5h5"></path>
          </svg>
          <span>Reset</span>
        </button>
      </div>
    </header>

    <!-- Main Container -->
    <div class="settings-layout">
      <!-- Sidebar Navigation -->
      <aside class="settings-sidebar">
        <div class="sidebar-category-label">PERSONAL PREFERENCES</div>
        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'general' }"
          @click="selectTab('general')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="3"></circle>
              <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">General</span>
            <span class="tab-desc">Theme &amp; shortcuts</span>
          </div>
        </button>

        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'logs' }"
          @click="selectTab('logs')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="4" y1="6" x2="20" y2="6"></line>
              <line x1="4" y1="12" x2="14" y2="12"></line>
              <line x1="4" y1="18" x2="18" y2="18"></line>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Logs Stream</span>
            <span class="tab-desc">Font, wrap, time format</span>
          </div>
        </button>

        <div class="sidebar-category-label mt-5">SYSTEM &amp; INSTANCE</div>
        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'security' }"
          @click="selectTab('security')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Security &amp; Auth</span>
            <span class="tab-desc">Permissions, shell, password</span>
          </div>
        </button>

        <button
          v-if="canViewSystem"
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'storage' }"
          @click="selectTab('storage')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
              <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
              <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Docker Storage</span>
            <span class="tab-desc">Images, volumes &amp; build cache</span>
          </div>
        </button>

        <button
          v-if="canOpenTab('registries')"
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'registries' }"
          @click="selectTab('registries')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="7.5" cy="15.5" r="4.5"></circle>
              <path d="M10.7 12.3 20 3"></path>
              <path d="m16 7 3 3"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Registries</span>
            <span class="tab-desc">Sign-ins for private images</span>
          </div>
        </button>

        <button
          v-if="canOpenTab('hosts')"
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'hosts' }"
          @click="selectTab('hosts')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="2" y="3" width="20" height="7" rx="2"></rect>
              <rect x="2" y="14" width="20" height="7" rx="2"></rect>
              <line x1="6" y1="6.5" x2="6.01" y2="6.5"></line>
              <line x1="6" y1="17.5" x2="6.01" y2="17.5"></line>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Hosts</span>
            <span class="tab-desc">Add other Docker servers</span>
          </div>
        </button>

        <button
          v-if="canOpenTab('backup')"
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'backup' }"
          @click="selectTab('backup')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
              <polyline points="7 10 12 15 17 10"></polyline>
              <line x1="12" y1="15" x2="12" y2="3"></line>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Backup</span>
            <span class="tab-desc">Save or restore everything</span>
          </div>
        </button>

        <div class="sidebar-category-label mt-5">SYSTEM INFO</div>
        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'about' }"
          @click="selectTab('about')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="10"></circle>
              <line x1="12" y1="16" x2="12" y2="12"></line>
              <line x1="12" y1="8" x2="12.01" y2="8"></line>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">About DockLog</span>
            <span class="tab-desc">Version, Swarm &amp; K8s status</span>
          </div>
        </button>

        <!-- Quick Shortcuts Card -->
        <div class="shortcuts-card">
          <div class="shortcuts-card-title">QUICK SHORTCUTS</div>
          <div class="shortcut-row">
            <span>Global Search</span>
            <kbd class="shortcut-kbd">⌘ K</kbd>
          </div>
          <div v-if="generalPrefs.searchIntercept" class="shortcut-row">
            <span>Log Stream Filter</span>
            <kbd class="shortcut-kbd">⌘ F</kbd>
          </div>
        </div>
      </aside>

      <!-- Main Content Area -->
      <main class="settings-content">
        <!-- ================= TAB: GENERAL ================= -->
        <GeneralTab
          v-if="currentTab === 'general'"
          :save-general-prefs="saveGeneralPrefs"
          v-model:general-prefs="generalPrefs"
        />

        <!-- ================= TAB: LOGS ================= -->
        <LogsTab
          v-else-if="currentTab === 'logs'"
          :general-prefs="generalPrefs"
          :update-log-pref="updateLogPref"
          v-model:log-prefs="logPrefs"
        />

        <!-- ================= TAB: SECURITY ================= -->
        <SecurityTab v-else-if="currentTab === 'security'" :can-view-system="canViewSystem" />

        <!-- ================= TAB: HOSTS ================= -->
        <RegistriesTab v-else-if="currentTab === 'registries'" />
        <BackupTab v-else-if="currentTab === 'backup'" />
        <HostsTab v-else-if="currentTab === 'hosts'" />

        <!-- ================= TAB: USERS ================= -->
        <section v-else-if="currentTab === 'users'" class="settings-panel animate-fade-in">
          <div class="panel-header flex justify-between items-center">
            <div>
              <h2 class="panel-title">User Management</h2>
              <p class="panel-subtitle">Manage staff accounts, privileges, shell permissions, and container access scopes.</p>
            </div>
            <button @click="userManagerRef?.openCreateModal()" class="dock-btn-primary">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="3">
                <line x1="12" y1="5" x2="12" y2="19"></line>
                <line x1="5" y1="12" x2="19" y2="12"></line>
              </svg>
              <span>Add User</span>
            </button>
          </div>

          <div class="embedded-manager-card">
            <UserManager ref="userManagerRef" :token="token" embedded />
          </div>
        </section>

        <!-- ================= TAB: AUDIT ================= -->
        <section v-else-if="currentTab === 'audit'" class="settings-panel animate-fade-in">
          <div class="panel-header storage-panel-header">
            <div>
              <h2 class="panel-title">Security &amp; Audit Logs</h2>
              <p class="panel-subtitle">Chronological record of administrative operations, container lifecycle actions, and security events.</p>
            </div>
          </div>

          <div class="embedded-manager-card">
            <AuditManager :token="token" embedded />
          </div>
        </section>

        <!-- ================= TAB: NOTIFICATIONS ================= -->
        <section v-else-if="currentTab === 'notifications'" class="settings-panel animate-fade-in">
          <div class="embedded-manager-card">
            <NotificationsView />
          </div>
        </section>

        <!-- ================= TAB: ALERTS ================= -->
        <section v-else-if="currentTab === 'alerts'" class="settings-panel animate-fade-in">
          <div class="embedded-manager-card">
            <AlertsView />
          </div>
        </section>

        <!-- ================= TAB: ABOUT ================= -->
        <StorageTab
          v-else-if="currentTab === 'storage'"
          :can-manage-storage="canManageStorage"
          :docker-df-loading="dockerDfLoading"
          :docker-df="dockerDf"
          :docker-df-slow="dockerDfSlow"
          :load-docker-df="loadDockerDf"
          :docker-resources="dockerResources"
          :explorer-loading="explorerLoading"
          :load-docker-resources="loadDockerResources"
          v-model:docker-df-error="dockerDfError"
        />

        <AboutTab
          v-else-if="currentTab === 'about'"
          :is-admin="isAdmin"
          :checking-update="checkingUpdate"
          :check-version-update="checkVersionUpdate"
          :version-status-text="versionStatusText"
          :update-available="updateAvailable"
          :can-view-system="canViewSystem"
          :latest-version="latestVersion"
          v-model:db-stats="dbStats"
        />
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount, watch, nextTick } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  sharedState,
  saveLogSettings,
  fetchLogcConfig,
  fetchGeneralConfig,
  saveGeneralConfig,
  applyTheme,
  showToast,
  userIsAdmin,
  userCanViewSystem,
  userCanManageStorage,
  dockerEnabled,
} from "../utils/sharedState";
import { secureStorage } from "../utils/storage";
import { apiFetch } from "../utils/apiFetch";
import UserManager from "../components/UserManager.vue";
import AuditManager from "../components/AuditManager.vue";
import NotificationsView from "./Notifications.vue";
import AlertsView from "./Alerts.vue";
import GeneralTab from "./settings/GeneralTab.vue";
import LogsTab from "./settings/LogsTab.vue";
import SecurityTab from "./settings/SecurityTab.vue";
import BackupTab from "./settings/BackupTab.vue";
import HostsTab from "./settings/HostsTab.vue";
import RegistriesTab from "./settings/RegistriesTab.vue";
import StorageTab from "./settings/StorageTab.vue";
import AboutTab from "./settings/AboutTab.vue";

const route = useRoute();
const router = useRouter();

const token = secureStorage.getItem("token");
const userManagerRef = ref(null);

const isAdmin = computed(() => userIsAdmin(sharedState.currentUser));
const canViewSystem = computed(() => userCanViewSystem(sharedState.currentUser));
const canManageStorage = computed(() => userCanManageStorage(sharedState.currentUser));

const ADMIN_TABS = ["users", "audit", "notifications", "alerts"];
function canOpenTab(tab) {
  if (ADMIN_TABS.includes(tab)) return isAdmin.value;
  // Without sign-in anybody could add a host or take a backup, so the server refuses it too.
  if (tab === "hosts" || tab === "backup") return isAdmin.value && !sharedState.isAuthDisabled;
  if (tab === "registries") return isAdmin.value && dockerEnabled();
  if (tab === "storage") return canViewSystem.value;
  return true;
}

const requestedTab = ref(route.query.tab || "general");
// A link to a tab this user may not open falls back to General.
const currentTab = computed({
  get: () => (canOpenTab(requestedTab.value) ? requestedTab.value : "general"),
  set: (tab) => {
    requestedTab.value = tab;
  },
});
const showAdvanced = ref(true);

const checkingUpdate = ref(false);
const versionStatusText = ref("Check for Updates");
const updateAvailable = ref(false);
const latestVersion = ref("");
const dbStats = ref({
  db_size_human: "",
  db_size_bytes: 0,
  stats_count: 0,
  system_stats_count: 0,
  docker_version: "",
  api_version: "",
  architecture: "",
  uptime_seconds: 0,
});

async function checkVersionUpdate(silent = false) {
  checkingUpdate.value = true;
  if (!silent) versionStatusText.value = "Checking...";
  try {
    const res = await apiFetch("/api/system/version");
    if (res.ok) {
      const data = await res.json();
      updateAvailable.value = !!data.update_available;
      latestVersion.value = data.latest || "";
      if (data.update_available) {
        versionStatusText.value = `Update Available (${data.latest})`;
        if (!silent) showToast("Update Available", `New version ${data.latest} is available on Docker Hub!`, "info", 5000);
      } else {
        versionStatusText.value = "Up to date";
        if (!silent) showToast("Up to date", "DockLog is running the latest available build.", "success", 3000);
      }
    } else {
      versionStatusText.value = "Check for Updates";
      if (!silent) showToast("Error", `Failed to check for updates (${res.status}).`, "error", 4000);
    }
  } catch (err) {
    versionStatusText.value = "Check for Updates";
    if (!silent) showToast("Error", "Failed to check Docker Hub for updates.", "error", 4000);
  } finally {
    checkingUpdate.value = false;
  }
}

onMounted(() => {
  if (isAdmin.value) checkVersionUpdate(true);
});

async function fetchDbStats() {
  if (!canViewSystem.value) return;
  try {
    const res = await apiFetch("/api/system/db-stats");
    if (res.ok) {
      dbStats.value = await res.json();
    }
  } catch (err) {
    console.error("Failed to load db stats:", err);
  }
}

function selectTab(tab) {
  currentTab.value = tab;
  router.replace({ query: { ...route.query, tab } });
  nextTick(() => {
    window.scrollTo({ top: 0, behavior: 'instant' });
    document.documentElement.scrollTop = 0;
    document.body.scrollTop = 0;
    document.querySelectorAll('.main-content, .page-content, .content-wrapper, .settings-content, .settings-layout').forEach((el) => {
      el.scrollTop = 0;
    });
  });
}

watch(
  currentTab,
  (tab) => {
    if (tab === 'storage' && !dockerDf.value && !dockerDfLoading.value) {
      loadDockerDf();
    }
  }
);

onMounted(() => {
  // On a phone the tabs are one row, and the open one may be out of sight.
  document.querySelector('.nav-tab-btn.active')?.scrollIntoView({ inline: 'center', block: 'nearest' });
  if (currentTab.value === 'storage' && !dockerDf.value && !dockerDfLoading.value) {
    loadDockerDf();
  }
});

const dockerDf = ref(null);
const dockerDfLoading = ref(false);
const dockerDfError = ref('');
// Docker needs minutes to measure a large server.
const dockerDfSlow = ref(false);
// Only the newest load goes on; leaving the page ends it.
let dockerDfTurn = 0;
onBeforeUnmount(() => {
  dockerDfTurn++;
});

const dockerResources = ref({ images: [], volumes: [], networks: [] });
const explorerLoading = ref(false);

async function loadDockerResources() {
  explorerLoading.value = true;
  try {
    const res = await apiFetch('/api/system/docker-resources');
    if (res.ok) {
      const data = await res.json();
      dockerResources.value = {
        images: Array.isArray(data.images) ? data.images : [],
        volumes: Array.isArray(data.volumes) ? data.volumes : [],
        networks: Array.isArray(data.networks) ? data.networks : [],
      };
    }
  } catch {
    // ignore
  } finally {
    explorerLoading.value = false;
  }
}

async function loadDockerDf(force = false) {
  const turn = ++dockerDfTurn;
  dockerDfLoading.value = true;
  dockerDfError.value = '';
  try {
    loadDockerResources();
    let url = force ? '/api/system/docker-df?refresh=1' : '/api/system/docker-df';
    for (;;) {
      const res = await apiFetch(url);
      const data = await res.json().catch(() => ({}));
      if (turn !== dockerDfTurn) return;
      if (!res.ok) {
        throw new Error(data.error || `Failed to load Docker storage (${res.status})`);
      }
      // 202 comes without numbers; otherwise the last ones are there at once.
      if (res.status !== 202) {
        dockerDf.value = data;
        dockerDfError.value = data.error || '';
      }
      if (!data.measuring) break;
      dockerDfSlow.value = true;
      await new Promise((resolve) => setTimeout(resolve, 2000));
      if (turn !== dockerDfTurn) return;
      url = '/api/system/docker-df';
    }
  } catch (e) {
    if (turn === dockerDfTurn) dockerDfError.value = e?.message || 'Unable to load Docker storage usage.';
  } finally {
    if (turn === dockerDfTurn) {
      dockerDfLoading.value = false;
      dockerDfSlow.value = false;
    }
  }
}

watch(
  () => route.query.tab,
  (newTab) => {
    if (newTab && newTab !== currentTab.value) {
      currentTab.value = newTab;
    }
  }
);

const headerSubtitle = computed(() => {
  if (currentTab.value === "general") {
    return "Theme, shortcuts, and UI defaults.";
  }
  if (currentTab.value === "logs") {
    return "Log viewer font, wrapping, and timestamp format.";
  }
  if (currentTab.value === "security") {
    return "Permissions, shell access, and password.";
  }
  if (currentTab.value === "users") {
    return "User accounts, roles, and container access.";
  }
  if (currentTab.value === "audit") {
    return "Activity logs and login events.";
  }
  if (currentTab.value === "notifications") {
    return "Alert webhooks (Slack, Teams, Discord, HTTP).";
  }
  if (currentTab.value === "alerts") {
    return "Log pattern and resource threshold alerts.";
  }
  if (currentTab.value === "storage") {
    return canManageStorage.value
      ? "Docker disk usage, prune, and resource cleanup."
      : "Docker disk usage.";
  }
  if (currentTab.value === "about") {
    return "Version info, updates, and engine status.";
  }
  return "Display and system settings.";
});

// General preferences (stored in secureStorage)
const generalPrefs = reactive({
  language: secureStorage.getItem("docklog_language") || "auto",
  followRecreated: secureStorage.getItem("docklog_follow_recreated") || "delayed",
  searchIntercept: secureStorage.getItem("docklog_search_intercept") !== "false", // default true
});

function saveGeneralPrefs() {
  saveGeneralConfig(generalPrefs);
}

// Log stream reactive preferences
const logPrefs = reactive({
  fontSize: sharedState.logSettings?.fontSize || "small",
  compactMode: sharedState.logSettings?.compactMode ?? false,
  showTimestamps: sharedState.logSettings?.showTimestamps ?? true,
  softWrap: sharedState.logSettings?.softWrap ?? true,
  formatJson: sharedState.logSettings?.formatJson ?? true,
  highlightErrors: sharedState.logSettings?.highlightErrors ?? true,
  timeFormat: sharedState.logSettings?.timeFormat || "auto",
  dateFormat: sharedState.logSettings?.dateFormat || "YYYY-MM-DD",
  showStreamLabels: sharedState.logSettings?.showStreamLabels ?? false,
  showLineNumbers: sharedState.logSettings?.showLineNumbers ?? false,
  autoScrollMode: sharedState.logSettings?.autoScrollMode || "smart",
  defaultTail: sharedState.logSettings?.defaultTail || "100",
});

watch(
  () => sharedState.logSettings,
  (newSettings) => {
    if (newSettings) {
      logPrefs.fontSize = newSettings.fontSize;
      logPrefs.compactMode = newSettings.compactMode;
      logPrefs.showTimestamps = newSettings.showTimestamps;
      logPrefs.softWrap = newSettings.softWrap;
      logPrefs.formatJson = newSettings.formatJson;
      logPrefs.highlightErrors = newSettings.highlightErrors;
      logPrefs.timeFormat = newSettings.timeFormat;
      if (newSettings.dateFormat !== undefined) logPrefs.dateFormat = newSettings.dateFormat;
      if (newSettings.showStreamLabels !== undefined) logPrefs.showStreamLabels = newSettings.showStreamLabels;
      if (newSettings.showLineNumbers !== undefined) logPrefs.showLineNumbers = newSettings.showLineNumbers;
      if (newSettings.autoScrollMode !== undefined) logPrefs.autoScrollMode = newSettings.autoScrollMode;
      if (newSettings.defaultTail !== undefined) logPrefs.defaultTail = newSettings.defaultTail;
    }
  },
  { deep: true }
);

watch(
  () => sharedState.generalSettings,
  (newGeneral) => {
    if (newGeneral) {
      if (newGeneral.language) generalPrefs.language = newGeneral.language;
      if (newGeneral.followRecreated) generalPrefs.followRecreated = newGeneral.followRecreated;
      if (newGeneral.searchIntercept !== undefined) generalPrefs.searchIntercept = newGeneral.searchIntercept;
    }
  },
  { deep: true }
);

function updateLogPref(key, value) {
  logPrefs[key] = value;
  saveLogSettings({ [key]: value });
}

onMounted(async () => {
  await Promise.all([fetchLogcConfig(), fetchGeneralConfig()]);
  fetchDbStats();
  const lang = secureStorage.getItem("docklog_language");
  if (lang) generalPrefs.language = lang;
  const follow = secureStorage.getItem("docklog_follow_recreated");
  if (follow) generalPrefs.followRecreated = follow;
  const intercept = secureStorage.getItem("docklog_search_intercept");
  if (intercept !== null) generalPrefs.searchIntercept = intercept === true || intercept === "true";
  const dateFormat = secureStorage.getItem("docklog_log_date_format");
  if (dateFormat) logPrefs.dateFormat = dateFormat;
  const streamLabels = secureStorage.getItem("docklog_stream_labels");
  if (streamLabels !== null) logPrefs.showStreamLabels = streamLabels === true || streamLabels === "true";
  const lineNumbers = secureStorage.getItem("docklog_line_numbers");
  if (lineNumbers !== null) logPrefs.showLineNumbers = lineNumbers === true || lineNumbers === "true";
  const autoScroll = secureStorage.getItem("docklog_autoscroll_mode");
  if (autoScroll) logPrefs.autoScrollMode = autoScroll;
  const defTail = secureStorage.getItem("docklog_default_tail");
  if (defTail) logPrefs.defaultTail = defTail;
});

// Reset to defaults
function resetToDefaults() {
  applyTheme("auto");
  updateLogPref("fontSize", "small");
  updateLogPref("compactMode", false);
  updateLogPref("showTimestamps", true);
  updateLogPref("softWrap", true);
  updateLogPref("formatJson", true);
  updateLogPref("highlightErrors", true);
  updateLogPref("timeFormat", "auto");
  updateLogPref("dateFormat", "YYYY-MM-DD");
  updateLogPref("showStreamLabels", false);
  updateLogPref("showLineNumbers", false);
  updateLogPref("autoScrollMode", "smart");
  generalPrefs.language = "auto";
  generalPrefs.followRecreated = "delayed";
  generalPrefs.searchIntercept = true;
  saveGeneralPrefs();
  showToast("Reset", "Preferences reset to defaults", "info");
}
</script>

<style scoped src="./settings/settings.css"></style>

<style scoped>
.settings-page {
  max-width: 1220px;
  margin: 0 auto;
  padding: 1.1rem 1.5rem 3rem;
  font-family: var(--font-main);
  color: var(--text-main);
}

/* Top bar */
.settings-top-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  flex-wrap: wrap;
  margin-bottom: 1.5rem;
  padding: 0.72rem 1rem;
  border-radius: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border);
}

.top-bar-left {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
  min-width: 0;
}

.platform-badge {
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  padding: 0.22rem 0.52rem;
  border-radius: 6px;
  background: rgba(14, 165, 233, 0.14);
  border: 1px solid rgba(56, 189, 248, 0.28);
  color: #38bdf8;
}

.breadcrumb-separator {
  color: var(--text-mute);
  opacity: 0.5;
}

.top-bar-title {
  margin: 0;
  font-size: 0.92rem;
  font-weight: 800;
  color: var(--text-main);
  letter-spacing: -0.01em;
}

.top-bar-sub {
  font-size: 0.8rem;
  color: var(--text-mute);
}

.top-bar-actions {
  display: flex;
  align-items: center;
  gap: 0.55rem;
}

.reset-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.36rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.reset-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
  background: var(--bg-subtle);
}

/* Main Layout */
.settings-layout {
  display: flex;
  gap: 2.25rem;
  align-items: flex-start;
}

@media (max-width: 900px) {
  .settings-layout {
    flex-direction: column;
    align-items: stretch;
    gap: 1.25rem;
  }
}

/* Sidebar Navigation */
.settings-sidebar {
  width: 250px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  position: sticky;
  top: 1rem;
  max-height: calc(100vh - 120px);
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}

@media (max-width: 900px) {
  .settings-sidebar {
    position: static;
    max-height: none;
    width: 100%;
    flex-direction: row;
    overflow-x: auto;
    padding-bottom: 0.75rem;
  }
  .nav-tab-btn {
    flex-shrink: 0;
  }
}

.sidebar-category-label {
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--text-mute);
  padding: 0.4rem 0.65rem;
}

.nav-tab-btn {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.65rem 0.85rem;
  border-radius: 10px;
  background: transparent;
  border: 1px solid transparent;
  cursor: pointer;
  text-align: left;
  transition: all 0.15s ease;
}

.nav-tab-btn:hover {
  background: var(--bg-card);
  border-color: var(--border);
}

.nav-tab-btn.active {
  background: var(--bg-card);
  border-color: var(--accent);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.tab-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-input);
  color: var(--text-dim);
  flex-shrink: 0;
  transition: all 0.15s ease;
}

.nav-tab-btn.active .tab-icon {
  background: var(--accent-soft);
  color: var(--accent);
}

.tab-label-group {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
}

.tab-title {
  font-size: 0.85rem;
  font-weight: 700;
  color: var(--text-main);
}

.tab-desc {
  font-size: 0.72rem;
  color: var(--text-mute);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* Content Area */
.settings-content {
  flex: 1;
  min-width: 0;
}

.dock-btn-primary {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 1.25rem;
  background: var(--accent);
  color: #ffffff;
  border: none;
  border-radius: 8px;
  font-size: 0.82rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.dock-btn-primary:hover:not(:disabled) {
  opacity: 0.9;
  transform: translateY(-1px);
}

.dock-btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.embedded-manager-card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
  padding: 1.25rem;
}

.embedded-manager-card :deep(.page-hero),
.embedded-manager-card :deep(.page-metrics) {
  display: none !important;
}

.embedded-manager-card :deep(.page-view) {
  padding: 0 !important;
  max-width: none !important;
}

/* Quick Shortcuts Sidebar Card */
.shortcuts-card {
  margin-top: 1.25rem;
  padding: 0.85rem 0.95rem;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.shortcuts-card-title {
  font-size: 0.64rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--text-mute);
}

.shortcut-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.76rem;
  color: var(--text-dim);
}

.shortcut-kbd {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.14rem 0.42rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

@media (max-width: 900px) {
  .sidebar-category-label,
  .shortcuts-card {
    display: none;
  }
}

@media (max-width: 600px) {
  .settings-page {
    padding: 0 0 2rem;
  }
}
</style>
