<template>
  <div
    class="logs-container-layout"
    :class="{ 'sidebar-collapsed': isSidebarHidden }"
  >
    <!-- RESOURCES SIDEBAR -->
    <aside class="resources-sidebar glass">
      <div class="sidebar-top-nav">
        <!-- Mobile Header Row -->
        <div class="mobile-header-row show-mobile">
          <router-link to="/dashboard" class="back-nav-link-mobile">
            <svg
              viewBox="0 0 24 24"
              width="16"
              height="16"
              fill="none"
              stroke="currentColor"
              stroke-width="3"
            >
              <polyline points="15 18 9 12 15 6"></polyline>
            </svg>
            <span>Dashboard</span>
          </router-link>

          <button
            class="minimal-close-btn-glass"
            @click="isSidebarHidden = true"
          >
            <svg
              viewBox="0 0 24 24"
              width="20"
              height="20"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <line x1="18" y1="6" x2="6" y2="18"></line>
              <line x1="6" y1="6" x2="18" y2="18"></line>
            </svg>
          </button>
        </div>
      </div>

      <div class="sidebar-header">
        <div class="sidebar-header-top">
          <span class="label-caps">Log Resources</span>
          <div class="sidebar-controls">
            <button
              class="mini-icon-btn"
              @click="isSidebarHidden = true"
              data-tooltip="Collapse Sidebar"
            >
              <svg
                viewBox="0 0 24 24"
                width="12"
                height="12"
                fill="none"
                stroke="currentColor"
                stroke-width="3"
              >
                <polyline points="15 18 9 12 15 6"></polyline>
              </svg>
            </button>

            <button
              class="mini-icon-btn hide-mobile"
              :class="{ 'active-toggle': splitView }"
              @click="toggleSplitView"
              :data-tooltip="
                splitView ? 'Disable Split View' : 'Enable Split View'
              "
            >
              <svg
                viewBox="0 0 24 24"
                width="12"
                height="12"
                fill="none"
                stroke="currentColor"
                stroke-width="3"
              >
                <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
                <line x1="12" y1="3" x2="12" y2="21"></line>
              </svg>
            </button>
          </div>
        </div>

        <div v-if="showRuntimeToggle" class="runtime-toggle">
          <button
            class="runtime-btn"
            :class="{ active: activeRuntime === 'docker' }"
            @click="setRuntime('docker')"
          >
            Docker
          </button>
          <button
            v-if="hasSwarmSupport"
            class="runtime-btn"
            :class="{ active: activeRuntime === 'swarm' }"
            @click="setRuntime('swarm')"
          >
            Swarm
          </button>
          <button
            v-if="kubernetesEnabled()"
            class="runtime-btn"
            :class="{ active: activeRuntime === 'kubernetes' }"
            @click="setRuntime('kubernetes')"
          >
            Kubernetes
          </button>
        </div>
      </div>

      <router-link v-if="dockerEnabled()" to="/logs/search" class="removed-link">Search several containers</router-link>
      <router-link v-if="dockerEnabled()" to="/logs/removed" class="removed-link">Logs of removed containers</router-link>

      <div class="resource-list tree-resource-list">
        <!-- DOCKER RUNTIME: STANDALONE DOCKER CONTAINERS ONLY -->
        <DockerLogTree
          v-if="dockerEnabled() && activeRuntime === 'docker'"
          :is-container-visible="isContainerVisible"
          :toggle-container-stream="toggleContainerStream"
          :handle-container-mouse-enter="handleContainerMouseEnter"
          :handle-container-mouse-leave="handleContainerMouseLeave"
          :containers="containers"
        />

        <!-- SWARM RUNTIME: SWARM STACKS, SERVICES & TASK CONTAINERS -->
        <SwarmLogTree
          v-if="activeRuntime === 'swarm'"
          :is-container-visible="isContainerVisible"
          :toggle-container-stream="toggleContainerStream"
          :handle-container-mouse-enter="handleContainerMouseEnter"
          :handle-container-mouse-leave="handleContainerMouseLeave"
          :split-view="splitView"
          :update-url="updateUrl"
          :display-services="displayServices"
          :containers="containers"
          :swarm-services="swarmServices"
          v-model:selected-service-ids="selectedServiceIds"
          v-model:selected-container-ids="selectedContainerIds"
          v-model:selected-pod-keys="selectedPodKeys"
          v-model:is-sidebar-hidden="isSidebarHidden"
        />

        <!-- KUBERNETES RUNTIME: NAMESPACES & PODS (TREE-VIEW STYLED) -->
        <KubernetesLogTree
          v-if="kubernetesEnabled() && activeRuntime === 'kubernetes'"
          :split-view="splitView"
          :update-url="updateUrl"
          :display-pods="displayPods"
          :pods="pods"
          v-model:selected-pod-keys="selectedPodKeys"
          v-model:selected-container-ids="selectedContainerIds"
          v-model:selected-service-ids="selectedServiceIds"
          v-model:is-sidebar-hidden="isSidebarHidden"
        />
      </div>
    </aside>

    <!-- Mobile Overlay -->
    <div
      v-if="!isSidebarHidden"
      class="mobile-sidebar-overlay show-mobile"
      @click="isSidebarHidden = true"
    ></div>

    <!-- FIXED TRIGGER (Always accessible to reopen sidebar) -->
    <button
      v-if="isSidebarHidden"
      class="fixed-open-trigger glass shadow-xl"
      @click="isSidebarHidden = false"
    >
      <svg
        viewBox="0 0 24 24"
        width="16"
        height="16"
        fill="none"
        stroke="currentColor"
        stroke-width="3"
      >
        <polyline points="9 18 15 12 9 6"></polyline>
      </svg>
    </button>

    <!-- MAIN VIEWPORT -->
    <main class="logs-main-content">
      <div
        v-if="displayStreams.length > 0"
        class="logs-grid"
        :class="gridClass"
      >
        <LogViewer
          v-for="stream in displayStreams"
          :key="stream.key"
          :container="stream.type === 'container' ? stream.data : undefined"
          :pod="stream.type === 'pod' ? stream.data : undefined"
          :service="stream.type === 'service' ? stream.data : undefined"
          showClose
          @close="removeStream(stream)"
          @stats="handleViewerStats"
        />
      </div>

      <!-- PREMIUM HERO EMPTY STATE -->
      <LogsWelcome v-else v-model:is-sidebar-hidden="isSidebarHidden" />
    </main>

    <!-- Interactive Container Hover Card -->
    <Teleport to="body">
      <ContainerHoverCard
        :visible="isHoverCardActive"
        :container="hoveredContainer"
        :stats="liveStats"
        :position="hoverPosition"
        metrics-only
        @card-mouseenter="handleCardMouseEnter"
        @card-mouseleave="handleCardMouseLeave"
      />
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  sharedState,
  dockerEnabled,
  kubernetesEnabled,
  swarmEnabled,
  showToast,
  normalizeContainerStats,
} from "../utils/sharedState";
import { parsePodKey } from "../utils/logRoutes";
import { usePods } from "../composables/usePods";
import { changesContainerList } from "../composables/useContainers";
import { useSwarm } from "../composables/useSwarm";
import { secureStorage } from "../utils/storage";
import { apiFetch } from "../utils/apiFetch";
import { createAuthenticatedWebSocket } from "../utils/wsAuth";
import { canHover } from "../utils/device";
import ContainerHoverCard from "../components/ContainerHoverCard.vue";
import LogViewer from "../components/LogViewer.vue";
import DockerLogTree from "./logstream/DockerLogTree.vue";
import SwarmLogTree from "./logstream/SwarmLogTree.vue";
import KubernetesLogTree from "./logstream/KubernetesLogTree.vue";
import LogsWelcome from "./logstream/LogsWelcome.vue";
import { podKey } from "./logstream/helpers";

const route = useRoute();
const router = useRouter();

const formatBytes = (bytes) => {
  if (!bytes || bytes === 0) return "0B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + sizes[i];
};

const containers = ref([]);
const { pods } = usePods({ autoPoll: false });
const { swarmServices, fetchSwarmData } = useSwarm();

// Live Stats on Hover Logic
const activeLiveId = ref(null);
const hoveredContainer = ref(null);
const hoverPosition = ref({ top: 0, left: 0 });
const isHoverCardActive = ref(false);
let hoverLeaveTimeout = null;
const liveStats = ref(normalizeContainerStats());
let liveInterval = null;

const handleViewerStats = (data) => {
  if (data.id === activeLiveId.value) {
    liveStats.value = normalizeContainerStats(data);
  }
};

const handleContainerMouseEnter = (c, event) => {
  if (!canHover()) return;
  if (hoverLeaveTimeout) {
    clearTimeout(hoverLeaveTimeout);
    hoverLeaveTimeout = null;
  }
  hoveredContainer.value = c;
  // Initialize with container's cached values so it doesn't flash 0
  liveStats.value = normalizeContainerStats(c);
  if (event && event.currentTarget) {
    const rect = event.currentTarget.getBoundingClientRect();
    const top = Math.max(10, Math.min(window.innerHeight - 350, rect.top));
    const left = rect.right + 12;
    hoverPosition.value = { top, left };
  }
  isHoverCardActive.value = true;
  startLiveStats(c.id);
};

const handleContainerMouseLeave = () => {
  hoverLeaveTimeout = setTimeout(() => {
    isHoverCardActive.value = false;
    hoveredContainer.value = null;
    stopLiveStats();
  }, 220);
};

const handleCardMouseEnter = () => {
  if (hoverLeaveTimeout) {
    clearTimeout(hoverLeaveTimeout);
    hoverLeaveTimeout = null;
  }
};

const handleCardMouseLeave = () => {
  isHoverCardActive.value = false;
  hoveredContainer.value = null;
  stopLiveStats();
};

let liveStatsWs = null;

const startLiveStats = (id) => {
  activeLiveId.value = id;
  stopLiveStats();
  activeLiveId.value = id;
  try {
    liveStatsWs = createAuthenticatedWebSocket(`/ws/containers/${id}/stats`);
    liveStatsWs.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        liveStats.value = normalizeContainerStats(data);
      } catch (e) {}
    };
    liveStatsWs.onerror = () => {
      stopLiveStats();
    };
  } catch (e) {
    liveStatsWs = null;
  }
};

const stopLiveStats = () => {
  activeLiveId.value = null;
  if (liveStatsWs) {
    liveStatsWs.onclose = null;
    liveStatsWs.close();
    liveStatsWs = null;
  }
};

const containerScope = ref('all'); // 'all', 'docker', 'swarm'

const hasSwarmContainers = computed(() => {
  return containers.value.some((c) => c.is_swarm) || swarmServices.value.length > 0;
});

const filteredContainers = computed(() => {
  let list = containers.value;
  if (containerScope.value === 'docker') {
    list = list.filter((c) => !c.is_swarm);
  } else if (containerScope.value === 'swarm') {
    list = list.filter((c) => c.is_swarm);
  }

  if (!sharedState.searchQuery) return list;
  const q = sharedState.searchQuery.toLowerCase();
  return list.filter(
    (c) =>
      c.name.toLowerCase().includes(q) ||
      c.id.toLowerCase().includes(q) ||
      (c.swarm_service && c.swarm_service.toLowerCase().includes(q)),
  );
});

const filteredSwarmServices = computed(() => {
  if (!sharedState.searchQuery) return swarmServices.value;
  const q = sharedState.searchQuery.toLowerCase();
  return swarmServices.value.filter(
    (s) =>
      s.name.toLowerCase().includes(q) ||
      s.id.toLowerCase().includes(q) ||
      s.image.toLowerCase().includes(q)
  );
});

const selectedContainerIds = ref([]);
const selectedPodKeys = ref([]);
const selectedServiceIds = ref([]);
const isSidebarHidden = ref(window.innerWidth < 1024);
const splitView = ref(route.query.split === "true");
const activeRuntime = ref(dockerEnabled() ? "docker" : "kubernetes");

const hasSwarmSupport = computed(() => {
  return swarmEnabled() || sharedState.swarmActive || hasSwarmContainers.value;
});

const showRuntimeToggle = computed(() => {
  let count = 0;
  if (dockerEnabled()) count++;
  if (hasSwarmSupport.value) count++;
  if (kubernetesEnabled()) count++;
  return count > 1;
});

const syncStateFromUrl = () => {
  const containerParam = route.query.c;
  let podParam = route.query.p;
  // Handle fallback params if navigated from older links: k8s_ns & k8s_pod
  if (!podParam && route.query.k8s_ns && route.query.k8s_pod) {
    podParam = `${route.query.k8s_ns}/${route.query.k8s_pod}`;
  }
  const serviceParam = route.query.s || route.query.service;

  selectedContainerIds.value = containerParam
    ? String(containerParam).split(",").filter(Boolean)
    : [];
  selectedPodKeys.value = podParam
    ? String(podParam).split(",").filter(Boolean)
    : [];
  selectedServiceIds.value = serviceParam
    ? String(serviceParam).split(",").filter(Boolean)
    : [];

  splitView.value = route.query.split === "true";
  if (showRuntimeToggle.value) {
    const rt = String(route.query.rt || "").toLowerCase();
    if (rt === "kubernetes" || rt === "docker" || rt === "swarm") {
      activeRuntime.value = rt;
    } else if (selectedPodKeys.value.length > 0) {
      activeRuntime.value = "kubernetes";
    } else if (selectedServiceIds.value.length > 0) {
      activeRuntime.value = "swarm";
    } else if (selectedContainerIds.value.length > 0) {
      const match = containers.value.find(
        (c) =>
          selectedContainerIds.value.includes(c.id) ||
          selectedContainerIds.value.some((id) => c.id.startsWith(id) || id.startsWith(c.id)),
      );
      if (match?.is_swarm) {
        activeRuntime.value = "swarm";
      } else if (match) {
        activeRuntime.value = "docker";
      }
    } else {
      activeRuntime.value = dockerEnabled() ? "docker" : (hasSwarmSupport.value ? "swarm" : "kubernetes");
    }
  } else {
    activeRuntime.value = dockerEnabled() ? "docker" : (hasSwarmSupport.value ? "swarm" : "kubernetes");
  }
};

// Helper matching functions for container identification & recreation tracking
const cleanContainerName = (name) => {
  if (!name) return "";
  return name.startsWith("/") ? name.slice(1).trim().toLowerCase() : name.trim().toLowerCase();
};

const cleanImageName = (image) => {
  if (!image) return "";
  const trimmed = image.trim().toLowerCase();
  // Strip tag or sha if present for base comparison (e.g., adminer:latest -> adminer)
  const atIdx = trimmed.indexOf("@");
  const withoutSha = atIdx !== -1 ? trimmed.slice(0, atIdx) : trimmed;
  const colonIdx = withoutSha.lastIndexOf(":");
  return colonIdx !== -1 ? withoutSha.slice(0, colonIdx) : withoutSha;
};

const isImageMatch = (img1, img2) => {
  if (!img1 || !img2) return true; // If one doesn't specify image, fall back to name match
  const t1 = img1.trim().toLowerCase();
  const t2 = img2.trim().toLowerCase();
  return t1 === t2 || cleanImageName(t1) === cleanImageName(t2);
};

const isContainerRecreationMatch = (candidate, target) => {
  if (!candidate || !target) return false;
  const nameMatch = cleanContainerName(candidate.name) === cleanContainerName(target.name);
  if (!nameMatch) return false;
  // Must match image as well
  return isImageMatch(candidate.image, target.image);
};

const displayContainers = computed(() => {
  if (containers.value.length === 0 || selectedContainerIds.value.length === 0) {
    return [];
  }

  const ordered = selectedContainerIds.value
    .map((id) => {
      let match = containers.value.find((c) => c.id === id);
      if (!match) {
        match = containers.value.find(
          (c) => c.id.startsWith(id) || id.startsWith(c.id),
        );
      }
      // If container was recreated (ID changed, but same name and same image)
      if (!match && previousContainersMap.size > 0) {
        const prev = previousContainersMap.get(id) ||
          Array.from(previousContainersMap.values()).find(
            (c) => c.id === id || c.id.startsWith(id) || id.startsWith(c.id)
          );
        if (prev && prev.name) {
          match = containers.value.find((c) => isContainerRecreationMatch(c, prev));
        }
      }
      return match;
    })
    .filter(Boolean);

  return splitView.value ? ordered.slice(-2) : [ordered[ordered.length - 1]].filter(Boolean);
});

watch(containers, (list) => {
  if (!list.length || previousContainersMap.size === 0 || selectedContainerIds.value.length === 0) {
    return;
  }
  let changed = false;
  const nextIds = [...selectedContainerIds.value];
  for (let idx = 0; idx < nextIds.length; idx++) {
    const id = nextIds[idx];
    const direct = list.find((c) => c.id === id || c.id.startsWith(id) || id.startsWith(c.id));
    if (direct) continue;
    const prev = previousContainersMap.get(id) ||
      Array.from(previousContainersMap.values()).find(
        (c) => c.id === id || c.id.startsWith(id) || id.startsWith(c.id)
      );
    if (!prev?.name) continue;
    const match = list.find((c) => isContainerRecreationMatch(c, prev));
    if (match) {
      nextIds[idx] = match.id;
      changed = true;
      showToast(
        "Container Reconnected",
        `Container "${match.name}" restarted with new ID (${match.id.substring(0, 12)}). Stream reconnected.`,
        "info"
      );
    }
  }
  if (changed) {
    selectedContainerIds.value = nextIds;
    updateUrl();
  }
});

const displayPods = computed(() => {
  if (selectedPodKeys.value.length === 0) {
    return [];
  }

  const ordered = selectedPodKeys.value
    .map((key) => {
      const match = pods.value.find((pod) => podKey(pod) === key);
      if (match) return match;
      const parsed = parsePodKey(key);
      if (!parsed) return null;
      return { ...parsed, phase: "", ready: "", images: [] };
    })
    .filter(Boolean);

  return splitView.value ? ordered.slice(-2) : [ordered[ordered.length - 1]].filter(Boolean);
});

const displayServices = computed(() => {
  if (selectedServiceIds.value.length === 0) {
    return [];
  }

  const ordered = selectedServiceIds.value
    .map((id) => {
      let match = swarmServices.value.find((s) => s.id === id);
      if (!match) {
        match = swarmServices.value.find((s) => s.id.startsWith(id) || s.name === id);
      }
      if (match) return match;
      return { id, name: id, running: 1, replicas: 1 };
    })
    .filter(Boolean);

  return splitView.value ? ordered.slice(-2) : [ordered[ordered.length - 1]].filter(Boolean);
});

const displayStreams = computed(() => {
  const streams = [
    ...displayContainers.value.map((container) => ({
      type: "container",
      key: `container:${container.id}`,
      data: container,
    })),
    ...displayPods.value.map((pod) => ({
      type: "pod",
      key: `pod:${podKey(pod)}`,
      data: pod,
    })),
    ...displayServices.value.map((service) => ({
      type: "service",
      key: `service:${service.id}`,
      data: service,
    })),
  ];
  return splitView.value ? streams.slice(-2) : streams.slice(-1);
});

watch(
  () => [containers.value, pods.value, swarmServices.value],
  () => {
    if (selectedContainerIds.value.length > 0 || selectedPodKeys.value.length > 0 || selectedServiceIds.value.length > 0) {
      syncStateFromUrl();
    }
  },
  { immediate: true },
);

const isContainerVisible = (id) =>
  displayContainers.value.some((c) => c.id === id);

const gridClass = computed(() =>
  displayStreams.value.length > 1 ? "grid-dual" : "grid-single",
);

let previousContainersMap = new Map();
let followTransitionTimers = new Map();

// Update known containers cache so stopped containers retain their metadata (name, image)
const updateKnownContainersCache = (newContainersList) => {
  if (!Array.isArray(newContainersList)) return;
  newContainersList.forEach((c) => {
    if (c && c.id) {
      previousContainersMap.set(c.id, c);
    }
  });
  // Cap map size to avoid memory leak over time
  if (previousContainersMap.size > 200) {
    const keys = Array.from(previousContainersMap.keys());
    for (let i = 0; i < keys.length - 100; i++) {
      // Don't delete currently selected IDs
      if (!selectedContainerIds.value.includes(keys[i])) {
        previousContainersMap.delete(keys[i]);
      }
    }
  }
};

const handleContainerRecreationTracking = (newContainersList) => {
  if (!Array.isArray(newContainersList)) return;
  const followMode = sharedState.generalSettings?.followRecreated || "delayed";
  if (followMode === "never") {
    updateKnownContainersCache(newContainersList);
    return;
  }

  // Check each currently selected container
  if (selectedContainerIds.value.length > 0 && previousContainersMap.size > 0) {
    selectedContainerIds.value.forEach((currentId, index) => {
      // Check if currentId exists in new list
      const stillExists = newContainersList.some(
        (c) => c.id === currentId || c.id.startsWith(currentId) || currentId.startsWith(c.id)
      );

      if (!stillExists) {
        // Container was stopped or recreated. Find previous container details
        const prevContainer = previousContainersMap.get(currentId) ||
          Array.from(previousContainersMap.values()).find(
            (c) => c.id === currentId || c.id.startsWith(currentId) || currentId.startsWith(c.id)
          );

        if (prevContainer && prevContainer.name) {
          // Look for new container with matching name and image
          const replacement = newContainersList.find(
            (c) => isContainerRecreationMatch(c, prevContainer) && c.id !== currentId
          );

          if (replacement) {
            const doSwitch = () => {
              if (selectedContainerIds.value[index] === currentId) {
                selectedContainerIds.value[index] = replacement.id;
                updateUrl();
                showToast(
                  "Container Reconnected",
                  `Container "${replacement.name}" restarted with new ID (${replacement.id.substring(0, 12)}). Stream reconnected.`,
                  "info"
                );
              }
            };

            if (followMode === "immediate") {
              doSwitch();
            } else if (followMode === "delayed") {
              // Delayed (Smooth): wait 1500ms before seamlessly switching
              if (!followTransitionTimers.has(currentId)) {
                showToast(
                  "Recreation Detected",
                  `Switching to new ${replacement.name} container in 1.5s...`,
                  "info"
                );
                const timer = setTimeout(() => {
                  followTransitionTimers.delete(currentId);
                  doSwitch();
                }, 1500);
                followTransitionTimers.set(currentId, timer);
              }
            }
          }
        }
      }
    });
  }

  updateKnownContainersCache(newContainersList);
};

const fetchContainers = async () => {
  try {
    const token = secureStorage.getItem("token");
    const res = await apiFetch("/api/containers", {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok) {
      const data = await res.json();
      handleContainerRecreationTracking(data);
      containers.value = data;
    }
  } catch (err) {
    console.error(err);
  }
};

const fetchPodsForLogs = async () => {
  if (!kubernetesEnabled() || !sharedState.k8sAvailable) return;
  try {
    const token = secureStorage.getItem("token");
    const nsRes = await apiFetch("/api/namespaces", {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (!nsRes.ok) return;
    const namespaces = await nsRes.json();
    if (!Array.isArray(namespaces)) return;
    const results = await Promise.all(
      namespaces.map(async ({ name }) => {
        const res = await apiFetch(
          `/api/pods?namespace=${encodeURIComponent(name)}`,
          { headers: { Authorization: `Bearer ${token}` } },
        );
        if (!res.ok) return [];
        return res.json();
      }),
    );
    pods.value = results.flat();
  } catch (err) {
    console.error(err);
  }
};

const fetchResources = async () => {
  const tasks = [];
  if (dockerEnabled()) tasks.push(fetchContainers());
  if (kubernetesEnabled() && sharedState.k8sAvailable) tasks.push(fetchPodsForLogs());
  if (swarmEnabled() || sharedState.swarmActive) tasks.push(fetchSwarmData());
  await Promise.all(tasks);
  syncStateFromUrl();
  ensureUrlReflectsSelection();
};

const ensureUrlReflectsSelection = () => {
  if (!showRuntimeToggle.value) return;

  let expectedRt = activeRuntime.value;
  if (selectedPodKeys.value.length > 0) {
    expectedRt = "kubernetes";
  } else if (selectedServiceIds.value.length > 0) {
    expectedRt = "swarm";
  } else if (selectedContainerIds.value.length > 0) {
    const match = containers.value.find(
      (c) =>
        selectedContainerIds.value.includes(c.id) ||
        selectedContainerIds.value.some((id) => c.id.startsWith(id) || id.startsWith(c.id)),
    );
    if (match?.is_swarm) {
      expectedRt = "swarm";
    } else if (match) {
      expectedRt = "docker";
    }
  }

  const expectedP =
    selectedPodKeys.value.length > 0
      ? selectedPodKeys.value.join(",")
      : "";
  const expectedC =
    selectedContainerIds.value.length > 0
      ? selectedContainerIds.value.join(",")
      : "";
  const expectedS =
    selectedServiceIds.value.length > 0
      ? selectedServiceIds.value.join(",")
      : "";

  const currentRt = String(route.query.rt || "");
  const currentP = String(route.query.p || "");
  const currentC = String(route.query.c || "");
  const currentS = String(route.query.s || route.query.service || "");

  if (
    currentRt !== expectedRt ||
    (expectedP && currentP !== expectedP) ||
    (expectedC && currentC !== expectedC) ||
    (expectedS && currentS !== expectedS) ||
    (!expectedP && currentP) ||
    (!expectedC && currentC) ||
    (!expectedS && currentS)
  ) {
    updateUrl();
  }
};

const updateUrl = () => {
  const query = { ...route.query };

  if (selectedContainerIds.value.length > 0) {
    query.c = selectedContainerIds.value.join(",");
  } else {
    delete query.c;
  }

  if (selectedPodKeys.value.length > 0) {
    query.p = selectedPodKeys.value.join(",");
  } else {
    delete query.p;
  }

  if (selectedServiceIds.value.length > 0) {
    query.s = selectedServiceIds.value.join(",");
    delete query.service;
  } else {
    delete query.s;
    delete query.service;
  }

  if (splitView.value) {
    query.split = "true";
  } else {
    delete query.split;
  }

  if (showRuntimeToggle.value) {
    query.rt = activeRuntime.value;
  } else {
    delete query.rt;
  }

  router.replace({ query });
};

const setRuntime = (runtime) => {
  if (!showRuntimeToggle.value) return;
  if (runtime !== "docker" && runtime !== "kubernetes" && runtime !== "swarm") return;
  if (activeRuntime.value === runtime) return;
  activeRuntime.value = runtime;
  selectedContainerIds.value = [];
  selectedPodKeys.value = [];
  selectedServiceIds.value = [];
  updateUrl();
};

const toggleSplitView = () => {
  splitView.value = !splitView.value;
  updateUrl();
};

const toggleContainerStream = (id) => {
  if (splitView.value) {
    if (selectedContainerIds.value.includes(id)) {
      selectedContainerIds.value = selectedContainerIds.value.filter((sid) => sid !== id);
    } else {
      if (selectedContainerIds.value.length + selectedServiceIds.value.length >= 2) {
        if (selectedServiceIds.value.length > 0) {
          selectedServiceIds.value.shift();
        } else {
          selectedContainerIds.value.shift();
        }
      }
      selectedContainerIds.value.push(id);
    }
  } else {
    selectedPodKeys.value = [];
    selectedServiceIds.value = [];
    selectedContainerIds.value = selectedContainerIds.value.includes(id) ? [] : [id];
  }
  if (window.innerWidth < 900) {
    isSidebarHidden.value = true;
  }
  updateUrl();
};

const removeStream = (stream) => {
  if (stream.type === "container") {
    selectedContainerIds.value = selectedContainerIds.value.filter(
      (sid) => sid !== stream.data.id,
    );
  } else if (stream.type === "service") {
    selectedServiceIds.value = selectedServiceIds.value.filter(
      (sid) => sid !== stream.data.id,
    );
  } else {
    selectedPodKeys.value = selectedPodKeys.value.filter(
      (sid) => sid !== podKey(stream.data),
    );
  }
  updateUrl();
};

let logsEventsWs = null;
let statusInterval = null;
let logsReconnectTimer = null;
let logsDebounceTimer = null;

const scheduleLogsResourceRefresh = (delay = 400) => {
  if (logsDebounceTimer) clearTimeout(logsDebounceTimer);
  logsDebounceTimer = setTimeout(() => {
    fetchResources();
  }, delay);
};

const connectLogsEventsWebSocket = () => {
  if (logsEventsWs) return;
  if (logsReconnectTimer) {
    clearTimeout(logsReconnectTimer);
    logsReconnectTimer = null;
  }
  try {
    logsEventsWs = createAuthenticatedWebSocket('/ws/events');
    logsEventsWs.onopen = () => {
      if (logsReconnectTimer) {
        clearTimeout(logsReconnectTimer);
        logsReconnectTimer = null;
      }
    };
    logsEventsWs.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        // Health checks send container events all the time that change no list.
        if (msg.Type !== 'container' || changesContainerList(msg)) {
          scheduleLogsResourceRefresh(300);
        }
      } catch (e) {
        scheduleLogsResourceRefresh(500);
      }
    };
    logsEventsWs.onclose = () => {
      logsEventsWs = null;
      if (!logsReconnectTimer) {
        logsReconnectTimer = setTimeout(() => {
          logsReconnectTimer = null;
          connectLogsEventsWebSocket();
        }, 5000);
      }
    };
    logsEventsWs.onerror = () => {
      if (logsEventsWs) logsEventsWs.close();
    };
  } catch (e) {
    logsEventsWs = null;
  }
};

onMounted(() => {
  fetchResources();
  connectLogsEventsWebSocket();
});

onUnmounted(() => {
  if (logsEventsWs) {
    logsEventsWs.onclose = null;
    logsEventsWs.close();
    logsEventsWs = null;
  }
  if (logsReconnectTimer) {
    clearTimeout(logsReconnectTimer);
    logsReconnectTimer = null;
  }
  if (logsDebounceTimer) {
    clearTimeout(logsDebounceTimer);
    logsDebounceTimer = null;
  }
  if (hoverLeaveTimeout) {
    clearTimeout(hoverLeaveTimeout);
    hoverLeaveTimeout = null;
  }
  if (statusInterval) clearInterval(statusInterval);
  stopLiveStats();
  followTransitionTimers.forEach((timer) => clearTimeout(timer));
  followTransitionTimers.clear();
});

watch(() => route.query, syncStateFromUrl, { immediate: true });
</script>

<style scoped src="./logstream/logs.css"></style>

<style scoped>
.logs-container-layout {
  display: flex;
  height: 100%;
  position: relative;
  overflow: hidden;
  background: var(--bg-main);
}

/* SIDEBAR UI FIXES */
.resources-sidebar {
  width: 300px;
  height: 100%;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  padding: 1.5rem 1.25rem;
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  background: var(--bg-sidebar);
  border-right: 1px solid var(--border);
}

.sidebar-top-nav {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.back-nav-link-mobile {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.45rem 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.75rem;
  font-weight: 700;
  text-decoration: none;
  transition: all 0.2s;
}

.back-nav-link-mobile:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.35);
  background: var(--accent-soft);
  transform: none;
}

.sidebar-header {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 0.75rem;
  margin-bottom: 1.25rem;
}

.sidebar-header-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.label-caps {
  text-transform: uppercase;
  font-size: 0.75rem;
  font-weight: 900;
  color: var(--text-mute);
  letter-spacing: 0.05em;
}

.resource-list {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  overflow-y: auto;
  padding: 0 0.5rem;
}

.mini-icon-btn {
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
  width: 28px;
  height: 28px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.active-toggle {
  background: var(--accent) !important;
  color: white !important;
  border-color: var(--accent) !important;
  box-shadow: 0 4px 14px rgba(var(--accent-rgb), 0.35);
}

.sidebar-controls {
  display: flex;
  gap: 0.5rem;
}

.sidebar-collapsed .resources-sidebar {
  width: 0;
  margin-right: -1.5rem;
  opacity: 0;
  pointer-events: none;
}

.fixed-open-trigger {
  position: fixed;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 24px;
  height: 60px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-left: none;
  border-radius: 0 12px 12px 0;
  z-index: 500;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* GRID */
.logs-main-content {
  flex: 1;
  min-width: 0;
  min-height: 0;
  padding: 1.5rem;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
.logs-grid {
  display: grid;
  gap: 1.5rem;
  flex: 1;
  min-height: 0;
}
.logs-grid > :deep(.log-viewer) {
  min-height: 0;
  height: 100%;
}
.grid-single {
  grid-template-columns: 1fr;
}
.grid-dual {
  grid-template-columns: 1fr 1fr;
}

.runtime-toggle {
  display: flex;
  width: 100%;
  gap: 0.25rem;
  padding: 0.25rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
}

.runtime-btn {
  flex: 1;
  text-align: center;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.72rem;
  font-weight: 800;
  padding: 0.35rem 0.4rem;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
  white-space: nowrap;
}

.runtime-btn.active {
  background: var(--accent);
  color: #fff;
  box-shadow: 0 2px 8px rgba(var(--accent-rgb), 0.25);
}

@media (max-width: 1024px) {
  .logs-container-layout {
    flex-direction: column;
  }

  .resources-sidebar {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    width: 280px;
    z-index: 10000 !important;
    box-shadow: 20px 0 60px rgba(0, 0, 0, 0.8);
    transform: translateX(0);
    opacity: 1;
    padding: 1.25rem 1rem;
    backdrop-filter: none !important;
    transition: all 0.4s cubic-bezier(0.23, 1, 0.32, 1);
    visibility: visible;
  }

  .sidebar-top-nav {
    margin-bottom: 1.5rem !important;
    display: flex !important;
    flex-direction: column !important;
    gap: 0.75rem !important;
  }

  .mobile-header-row {
    display: flex !important;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid var(--border);
  }

  .minimal-close-btn-glass {
    width: 40px;
    height: 40px;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 10px;
    color: var(--text-mute);
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s cubic-bezier(0.23, 1, 0.32, 1);
  }

  .minimal-close-btn-glass:hover {
    background: rgba(239, 68, 68, 0.15);
    color: var(--error);
    border-color: rgba(239, 68, 68, 0.3);
    transform: rotate(90deg);
  }

  .minimal-close-btn-glass:active {
    transform: scale(0.9);
  }

  .back-nav-link-mobile {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--text-main);
    text-decoration: none;
    font-weight: 850;
    font-size: 0.9rem;
    padding: 0.5rem 0.75rem;
    background: rgba(255, 255, 255, 0.05);
    border-radius: 10px;
    border: 1px solid rgba(255, 255, 255, 0.1);
    transition: all 0.2s;
  }

  .back-nav-link-mobile:hover {
    background: var(--accent-soft);
    color: var(--accent);
    border-color: rgba(var(--accent-rgb), 0.3);
  }

  .sidebar-header {
    margin-bottom: 1rem !important;
  }

  .sidebar-collapsed .resources-sidebar {
    transform: translateX(-100%);
    opacity: 0;
    visibility: hidden;
    pointer-events: none;
  }

  .logs-main-content {
    padding: 1rem;
    height: 100%;
    min-height: 0;
    z-index: 1;
    position: relative;
  }

  .grid-dual {
    grid-template-columns: 1fr;
    grid-template-rows: 1fr 1fr;
  }

  .hide-mobile {
    display: none !important;
  }

  .show-mobile {
    display: flex !important;
  }

  .mobile-sidebar-overlay {
    position: fixed;
    inset: 0;
    background: rgba(2, 6, 23, 0.8);
    z-index: 4000;
    animation: fade-in 0.4s ease;
  }
}

.show-mobile {
  display: none;
}

@media (max-width: 600px) {
  .resources-sidebar {
    width: 100%;
    max-width: none;
  }
}

/* TREE VIEW SIDEBAR STYLING MATCHING REFERENCE */
.tree-resource-list {
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}


.removed-link {
  padding: 0.5rem 1rem;
  color: var(--accent);
  font-size: 0.75rem;
  font-weight: 600;
  text-decoration: none;
}
.removed-link:hover {
  text-decoration: underline;
}

@keyframes fade-in {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
</style>
