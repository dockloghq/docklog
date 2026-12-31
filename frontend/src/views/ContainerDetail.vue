<template>
  <div class="inspect-view animate-fade-in" :class="{ 'is-fullscreen': isFullscreen }">
    <div v-if="loading && !container" class="inspect-loading">
      <div class="shimmer-block"></div>
      <div class="shimmer-block wide"></div>
    </div>

    <template v-else-if="container">
      <div class="inspect-top-nav">
        <button
          type="button"
          class="back-pill-btn"
          @click="goBack"
          title="Back to containers"
        >
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M19 12H5M12 19l-7-7 7-7"></path>
          </svg>
          <span>Back to Containers</span>
        </button>
      </div>

      <!-- Hero Card: Container Identity, Actions & Section Tabs -->
      <ContainerHeader
        :container="container"
        :update-status="updateStatus"
        :update-badge-class="updateBadgeClass"
        :update-badge-label="updateBadgeLabel"
        :go-to-shell="goToShell"
        :trigger-confirm="triggerConfirm"
        :mounts-list="mountsList"
        :label-items="labelItems"
        :env-items="envItems"
        :can-see-commands="canSeeCommands"
        :load-container-top="loadContainerTop"
        :top-processes="topProcesses"
        :resolved-inspect="resolvedInspect"
        :inspect-data="inspectData"
        v-model:active-tab="activeTab"
      />

      <!-- SECTION: OVERVIEW -->
      <OverviewSection
        v-if="activeTab === 'all' || activeTab === 'overview'"
        :container="container"
        :can-see-commands="canSeeCommands"
        :resolved-inspect="resolvedInspect"
        :format-time-ago="formatTimeAgo"
      />

      <!-- SECTION: IMAGE & UPDATES -->
      <ImageSection
        v-if="activeTab === 'all' || activeTab === 'updates'"
        :container="container"
        :update-badge-class="updateBadgeClass"
        :update-badge-label="updateBadgeLabel"
        :format-time-ago="formatTimeAgo"
        :container-id="containerId"
        v-model:update-status="updateStatus"
      />

      <!-- SECTION: PORTS & NETWORKS (2-Column Grid) -->
      <NetworkSection
        v-if="activeTab === 'all' || activeTab === 'network'"
        :resolved-inspect="resolvedInspect"
        v-model:expanded-networks="expandedNetworks"
      />

      <!-- SECTION: MOUNTS -->
      <MountsSection v-if="activeTab === 'all' || activeTab === 'mounts'" :mounts-list="mountsList" />

      <!-- SECTION: LABELS -->
      <LabelsSection
        v-if="activeTab === 'all' || activeTab === 'labels'"
        :label-items="labelItems"
        :resolved-inspect="resolvedInspect"
        v-model:label-search="labelSearch"
      />

      <!-- SECTION: ENVIRONMENT -->
      <EnvironmentSection
        v-if="activeTab === 'all' || activeTab === 'env'"
        :env-items="envItems"
        v-model:env-search="envSearch"
      />

      <!-- SECTION: PROCESSES (docker top) -->
      <ProcessesSection
        v-if="canSeeCommands && (activeTab === 'all' || activeTab === 'processes')"
        :top-loading="topLoading"
        :container="container"
        :load-container-top="loadContainerTop"
        :top-error="topError"
        :top-processes="topProcesses"
        :top-titles="topTitles"
      />
    </template>

    <div v-else class="inspect-empty">
      <h2>{{ containersError ? "Container could not be loaded" : "Container not found" }}</h2>
      <p>{{ containersError || "This container may have been removed or you do not have permission to inspect it." }}</p>
      <router-link to="/containers" class="back-btn">Back to containers</router-link>
    </div>

    <!-- Confirm Action Modal -->
    <ConfirmActionModal
      :show-confirm="showConfirm"
      :close-confirm="closeConfirm"
      :action-pending="actionPending"
      :action-class="actionClass"
      :pending-action="pendingAction"
      :execute-action="executeAction"
      :fetch-containers="fetchContainers"
      :fetch-inspect="fetchInspect"
      :fetch-cached-update-status="fetchCachedUpdateStatus"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { containersError, useContainers } from "../composables/useContainers";
import { apiFetch } from "../utils/apiFetch";
import { secureStorage } from "../utils/storage";
import { sharedState, userCanShell, userCanSeeCommands } from "../utils/sharedState";
import ContainerHeader from "./container/ContainerHeader.vue";
import OverviewSection from "./container/OverviewSection.vue";
import ImageSection from "./container/ImageSection.vue";
import NetworkSection from "./container/NetworkSection.vue";
import MountsSection from "./container/MountsSection.vue";
import LabelsSection from "./container/LabelsSection.vue";
import EnvironmentSection from "./container/EnvironmentSection.vue";
import ProcessesSection from "./container/ProcessesSection.vue";
import ConfirmActionModal from "./container/ConfirmActionModal.vue";

const route = useRoute();
const router = useRouter();
const containerId = computed(() => route.params.id);

const {
  containers,
  loading,
  fetchContainers,
  goToLogs,
  goToShell,
  showConfirm,
  pendingAction,
  actionPending,
  actionClass,
  triggerConfirm,
  closeConfirm,
  executeAction,
} = useContainers({ autoPoll: true });

const clockTick = ref(0);
let clockTickTimer = null;

const inspectData = ref(null);
const isFullscreen = ref(false);
const rawNetworks = ref([]);
const updateStatus = ref(null);
const activeTab = ref("all");
const topTitles = ref([]);
const canSeeCommands = computed(() => userCanSeeCommands(sharedState.currentUser));
const topProcesses = ref([]);
const topLoading = ref(false);
const topError = ref("");

async function loadContainerTop() {
  if (!canSeeCommands.value || container.value?.state !== "running") return;
  const id = route.params.id;
  if (!id) return;
  topLoading.value = true;
  topError.value = "";
  try {
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/top`);
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Failed to load processes (${res.status})`);
    }
    const data = await res.json();
    topTitles.value = Array.isArray(data.titles) ? data.titles : [];
    topProcesses.value = Array.isArray(data.processes) ? data.processes : [];
  } catch (e) {
    topError.value = e?.message || "Failed to load processes.";
  } finally {
    topLoading.value = false;
  }
}

const labelSearch = ref("");
const envSearch = ref("");
const expandedNetworks = ref({});

const container = computed(() => {
  const id = containerId.value;
  if (!id) return null;
  return containers.value.find(
    (c) => c.id === id || c.id.startsWith(id) || id.startsWith(c.id)
  );
});

watch(
  () => container.value?.state,
  (st) => {
    if (st === "running" && topProcesses.value.length === 0 && !topLoading.value) {
      loadContainerTop();
    }
  },
  { immediate: true }
);

const resolvedInspect = computed(() => {
  const data = inspectData.value;
  if (!data) return {};
  if (data.Container && typeof data.Container === "object") {
    return { ...data, ...data.Container };
  }
  return data;
});

const canShell = computed(() => {
  return userCanShell(sharedState.currentUser);
});

function formatTimeAgo(dateString) {
  void clockTick.value;
  if (!dateString || dateString === "0001-01-01T00:00:00Z") return "Never";
  const date = new Date(dateString);
  if (Number.isNaN(date.getTime())) return dateString;

  const seconds = Math.floor((Date.now() - date.getTime()) / 1000);
  if (seconds < 0) return "Just now";
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} minute${minutes === 1 ? "" : "s"} ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} hour${hours === 1 ? "" : "s"} ago`;
  const days = Math.floor(hours / 24);
  return `${days} day${days === 1 ? "" : "s"} ago`;
}

const mountsList = computed(() => {
  const inspect = resolvedInspect.value || {};
  const mounts = inspect.Mounts || [];

  if (mounts.length > 0) {
    return mounts.map((m) => ({
      type: m.Type || (m.Name ? "volume" : "bind"),
      destination: m.Destination || m.Target || "",
      source: m.Source || m.Name || "",
      mode: m.Mode || (m.RW ? "rw" : "ro"),
      driver: m.Driver || "",
    }));
  }

  // Fallback to HostConfig.Binds if Mounts array is empty
  const binds = inspect.HostConfig?.Binds || [];
  if (Array.isArray(binds) && binds.length > 0) {
    return binds.map((b) => {
      const parts = String(b).split(":");
      return {
        type: parts[0]?.startsWith("/") ? "bind" : "volume",
        destination: parts[1] || parts[0],
        source: parts[0] || "",
        mode: parts[2] || "rw",
        driver: "",
      };
    });
  }

  return [];
});

const labelItems = computed(() => {
  const labels = resolvedInspect.value?.Config?.Labels || {};
  return Object.entries(labels)
    .map(([key, value]) => ({ key, value: String(value ?? "") }))
    .sort((a, b) => a.key.localeCompare(b.key));
});

const sensitiveKeyRe = /(key|token|secret|pass|pwd|auth|hash|sha256|sha512|digest|sig|private)/i;
const hexDigestRe = /^[a-f0-9]{32,}$/i;

function isSensitiveEnv(key, value) {
  return sensitiveKeyRe.test(key) || hexDigestRe.test(String(value || "").trim());
}

const envItems = computed(() => {
  const env = resolvedInspect.value?.Config?.Env || [];
  return env.map((line) => {
    const idx = line.indexOf("=");
    if (idx === -1) {
      return { key: line, value: "", isSensitive: isSensitiveEnv(line, "") };
    }
    const key = line.slice(0, idx);
    const value = line.slice(idx + 1);
    return { key, value, isSensitive: isSensitiveEnv(key, value) };
  });
});

function toggleFullscreen() {
  isFullscreen.value = !isFullscreen.value;
}

function goBack() {
  router.push("/containers");
}

function handleKeydown(e) {
  if (e.key === "Escape") {
    if (isFullscreen.value) {
      isFullscreen.value = false;
    } else {
      goBack();
    }
  }
}

const updateBadgeLabel = computed(() => {
  switch (updateStatus.value?.status) {
    case "update_available":
      return "Update Available";
    case "up_to_date":
      return "Up to Date";
    case "pinned":
      return "Pinned Digest";
    case "local_only":
      return "Local Image";
    case "error":
      return "Check Failed";
    case "unknown":
      return "Digest Unknown";
    default:
      return "Not Checked";
  }
});

const updateBadgeClass = computed(() => {
  switch (updateStatus.value?.status) {
    case "update_available":
      return "update-available";
    case "up_to_date":
      return "update-uptodate";
    case "pinned":
      return "update-pinned";
    case "error":
      return "update-error";
    default:
      return "update-muted";
  }
});

async function fetchCachedUpdateStatus() {
  try {
    const token = secureStorage.getItem("token");
    const res = await apiFetch(
      `/api/containers/${encodeURIComponent(containerId.value)}/update-status`,
      { headers: { Authorization: `Bearer ${token}` } }
    );
    if (res.ok) {
      updateStatus.value = await res.json();
    }
  } catch (err) {
    console.debug("Failed to load cached update status:", err);
  }
}

async function fetchInspect() {
  const id = containerId.value;
  if (!id) return;
  try {
    const token = secureStorage.getItem("token");
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/inspect`, {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok && containerId.value === id) {
      inspectData.value = await res.json();
    }
  } catch (err) {
    console.error("Inspect fetch failed", err);
  }
}

watch(containerId, async (newId) => {
  if (!newId) return;
  inspectData.value = null;
  updateStatus.value = null;
  activeTab.value = "all";
  labelSearch.value = "";
  envSearch.value = "";
  expandedNetworks.value = {};
  await fetchContainers();
  await Promise.all([fetchInspect(), fetchCachedUpdateStatus()]);
  loadContainerTop();
});

onMounted(async () => {
  window.addEventListener("keydown", handleKeydown);
  clockTickTimer = setInterval(() => {
    clockTick.value++;
  }, 30000);
  await fetchContainers();
  await Promise.all([fetchInspect(), fetchCachedUpdateStatus()]);
  loadContainerTop();
});

onUnmounted(() => {
  if (clockTickTimer) {
    clearInterval(clockTickTimer);
    clockTickTimer = null;
  }
  window.removeEventListener("keydown", handleKeydown);
});
</script>

<style scoped src="./container/container.css"></style>

<style scoped>
.inspect-view {
  max-width: 1180px;
  margin: 0 auto;
  padding: 1.25rem 1.5rem 3rem;
  color: var(--text-main);
  font-family: var(--font-main);
  transition: all 0.2s ease;
}

.inspect-view.is-fullscreen {
  max-width: 100%;
  padding: 1.5rem 2rem 4rem;
}

/* Back Top Nav */
.inspect-top-nav {
  display: flex;
  align-items: center;
  margin-bottom: 0.9rem;
}

.back-pill-btn {
  background: transparent;
  border: 1px solid transparent;
  color: var(--text-dim);
  font-size: 0.82rem;
  font-weight: 600;
  padding: 0.35rem 0.6rem 0.35rem 0.25rem;
  border-radius: 8px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  transition: all 0.15s ease;
}

.back-pill-btn:hover {
  color: var(--text-main);
  background: var(--bg-subtle);
}

/* Loading & Empty States */
.inspect-loading {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.shimmer-block {
  height: 120px;
  border-radius: 12px;
  background: var(--bg-card);
  animation: shimmer 1.5s infinite;
}

.shimmer-block.wide {
  height: 260px;
}

.inspect-empty {
  text-align: center;
  padding: 4rem 1rem;
}

.back-btn {
  display: inline-block;
  margin-top: 1rem;
  padding: 0.5rem 1.2rem;
  border-radius: 6px;
  background: var(--accent);
  color: #fff;
  font-weight: 700;
  text-decoration: none;
}
</style>
