<template>
  <div class="app-layout">
    <div
      v-if="isMobileMenuOpen"
      class="mobile-overlay"
      @click="isMobileMenuOpen = false"
    ></div>

    <!-- Redesigned Sidebar -->
    <AppSidebar
      v-if="!isFullBleedPage || isMobileMenuOpen"
      :logo-src="logoSrc"
      :can-view-system="canViewSystem"
      v-model:is-mobile-menu-open="isMobileMenuOpen"
    />

    <div class="layout-main-content">
      <header class="main-header glass">
        <div class="header-left">
          <!-- Mobile Menu Trigger -->
          <button
            class="nav-icon-btn mobile-only"
            v-if="!isFullBleedPage"
            @click="isMobileMenuOpen = true"
            aria-label="Open menu"
          >
            <svg
              viewBox="0 0 24 24"
              width="24"
              height="24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <line x1="3" y1="12" x2="21" y2="12"></line>
              <line x1="3" y1="6" x2="21" y2="6"></line>
              <line x1="3" y1="18" x2="21" y2="18"></line>
            </svg>
          </button>

          <router-link
            to="/dashboard"
            class="sidebar-logo logs-route desktop-only"
            v-if="isFullBleedPage"
          >
            <img :src="logoSrc" alt="DockLog" class="logo-img-sidebar" />
            <span class="logo-text">DockLog</span>
          </router-link>

          <!-- Mobile Logo Brand -->
          <router-link to="/dashboard" class="mobile-logo-brand mobile-only">
            <img :src="logoSrc" alt="DockLog" class="m-logo-img" />
            <span class="m-logo-text">DockLog</span>
          </router-link>

          <div class="title-group desktop-only">
            <h2>{{ PAGE_HEADINGS[route.name] || route.name || "DockLog" }}</h2>
          </div>
        </div>

        <div class="header-right">
          <select
            v-if="hasSeveralHosts()"
            class="host-select"
            aria-label="Docker host"
            :value="hostState.active"
            @change="openHost($event.target.value)"
          >
            <option v-for="name in hostState.names" :key="name" :value="name">{{ name }}</option>
          </select>
          <div v-if="canViewSystem" class="system-stats-global desktop-only">
            <div class="h-stat-global" v-if="sharedState.systemStats">
              <span class="h-label">SYS CPU</span>
              <span
                class="h-value"
                :style="{
                  color: getStatColor(sharedState.systemStats.cpu || 0),
                }"
              >
                {{ parseFloat(sharedState.systemStats.cpu || 0).toFixed(2) }}%
                <small v-if="sharedState.systemStats.cores">
                  / {{ sharedState.systemStats.cores }} Core{{
                    sharedState.systemStats.cores > 1 ? "s" : ""
                  }}
                </small>
              </span>
            </div>
            <div class="h-stat-global" v-if="sharedState.systemStats">
              <span class="h-label">SYS MEM</span>
              <span class="h-value">
                {{ formatBytes(sharedState.systemStats.memory || 0) }} / 
                {{ formatBytes(sharedState.systemStats.total_memory || 0) }}
              </span>
            </div>
          </div>

          <button
            class="nav-icon-btn glass"
            @click="toggleTheme"
            :data-tooltip="themeToggleLabel"
            :aria-label="themeToggleLabel"
          >
            <svg
              v-if="sharedState.theme === 'dark'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <circle cx="12" cy="12" r="5"></circle>
              <line x1="12" y1="1" x2="12" y2="3"></line>
              <line x1="12" y1="21" x2="12" y2="23"></line>
              <line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line>
              <line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line>
              <line x1="1" y1="12" x2="3" y2="12"></line>
              <line x1="21" y1="12" x2="23" y2="12"></line>
              <line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line>
              <line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line>
            </svg>
            <svg
              v-else
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path>
            </svg>
          </button>

          <button
            class="nav-icon-btn glass mobile-only"
            @click="isMobileSearchOpen = !isMobileSearchOpen"
            aria-label="Search containers"
            data-tooltip="Search containers"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
          </button>

          <!-- Global Search (Trigger Button / Search Bar) -->
          <button
            class="search-trigger-btn glass desktop-only"
            @click="openSpotlight"
            aria-label="Open spotlight search"
          >
            <svg
              class="search-icon"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <span class="search-trigger-placeholder">Search...</span>
            <span class="search-keybinding-badge"><kbd>⌘</kbd><kbd>K</kbd></span>
          </button>
        </div>
      </header>

      <p v-if="sharedState.hostError" class="host-banner" role="alert">{{ sharedState.hostError }}</p>

      <div
        v-if="isMobileSearchOpen"
        class="mobile-search-bar mobile-only"
      >
        <button
          class="search-trigger-btn glass mobile-search-btn"
          @click="openSpotlight"
          aria-label="Search"
        >
          <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <circle cx="11" cy="11" r="8"></circle>
            <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
          </svg>
          <span class="search-trigger-placeholder">Search...</span>
        </button>
      </div>

      <div :class="['layout-body', { 'no-padding': isFullBleedPage }]">
        <slot v-if="!sharedState.forcePasswordChange" />
      </div>
    </div>

    <!-- Global Toast Notification -->
    <ToastMessage />

    <!-- Spotlight Search Modal (Mac Style) -->
    <SpotlightSearch
      :is-spotlight-open="isSpotlightOpen"
      :close-spotlight="closeSpotlight"
      :can-view-system="canViewSystem"
    />

    <!-- Password Change Modal -->
    <PasswordModal />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  sharedState,
  fetchCurrentUser,
  fetchLogcConfig,
  fetchGeneralConfig,
  showToast,
  formatBytes,
  toggleTheme,
  kubernetesEnabled,
  userCanViewSystem,
} from "../utils/sharedState";
import { hasSeveralHosts, hostState } from "../utils/hosts";
import { createAuthenticatedWebSocket } from "../utils/wsAuth";
import { fetchContainers } from "../composables/useContainers";
import { fetchSwarmData } from "../composables/useSwarm";
import { fetchKubernetesData, fetchNamespaces } from "../composables/useKubernetes";
import AppSidebar from "./layout/AppSidebar.vue";
import ToastMessage from "./layout/ToastMessage.vue";
import SpotlightSearch from "./layout/SpotlightSearch.vue";
import PasswordModal from "./layout/PasswordModal.vue";

// Pages whose route name is not what the menu calls them.
const PAGE_HEADINGS = {
  SavedLogs: "Saved logs",
  ContainerDetail: "Container",
  ContainerMetrics: "Container metrics",
  SwarmServiceDetail: "Swarm service",
  PodDetail: "Pod",
  Health: "System Health",
  Admin: "Users",
  Audit: "Audit Logs",
};

const route = useRoute();
const router = useRouter();
const canViewSystem = computed(() => userCanViewSystem(sharedState.currentUser));
const showUserMenu = ref(false);
const globalSearchInputRef = ref(null);
const isMobileMenuOpen = ref(false);
const isMobileSearchOpen = ref(false);
const isFullBleedPage = computed(() => route.name === "Logs" || route.name === "Shell");

// Spotlight state
const isSpotlightOpen = ref(false);

const openSpotlight = () => {
  isSpotlightOpen.value = true;
};

const closeSpotlight = () => {
  isSpotlightOpen.value = false;
};
let statsWs = null;
let userInterval = null;
let statsReconnectTimer = null;
let syncSystemStats = null;
let layoutMounted = false;
let handleLayoutVisibilityChange = null;

const logoSrc = computed(() =>
  sharedState.theme === "light" ? "/logo-icon-light.png" : "/logo-icon-dark.png",
);

const themeToggleLabel = computed(() =>
  sharedState.theme === "dark" ? "Switch to light mode" : "Switch to dark mode",
);

const getStatColor = (val) => {
  const v = parseFloat(val);
  if (v > 80) return "var(--error)";
  if (v > 50) return "var(--warning)";
  return "var(--accent)";
};

const toggleDashboardSidebar = () => {
  isMobileMenuOpen.value = !isMobileMenuOpen.value;
};

// The page itself may be about something that the other host does not have, so
// open its section instead.
const openHost = (host) => {
  router.push({ path: `/${route.path.split("/")[1]}`, query: { host } });
};

const handleGlobalClick = () => {
  showUserMenu.value = false;
};

watch(
  () => route.path,
  () => {
    isMobileMenuOpen.value = false;
    isMobileSearchOpen.value = false;
  },
);

const initializeLayoutData = () => {
  if (sharedState.forcePasswordChange) return;

  fetchLogcConfig();
  fetchGeneralConfig();

  const closeStatsWs = () => {
    if (statsReconnectTimer) {
      clearTimeout(statsReconnectTimer);
      statsReconnectTimer = null;
    }
    if (statsWs) {
      statsWs.onclose = null;
      statsWs.close();
      statsWs = null;
    }
  };

  const connectSysStats = () => {
    if (typeof document !== "undefined" && document.hidden) return;
    closeStatsWs();
    if (!canViewSystem.value) return;
    statsWs = createAuthenticatedWebSocket("/ws/system-stats");

    statsWs.onopen = () => {
      if (sharedState.isBackendDisconnected) {
        sharedState.isBackendDisconnected = false;
        showToast("Backend Reconnected", "Connection to the server has been restored", "success");
      }
    };

    statsWs.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        sharedState.systemStats = data;
      } catch (e) {}
    };

    statsWs.onclose = () => {
      statsWs = null;
      if (!layoutMounted || (typeof document !== "undefined" && document.hidden)) return;
      statsReconnectTimer = setTimeout(connectSysStats, 3000);
    };
  };

  if (handleLayoutVisibilityChange) {
    document.removeEventListener("visibilitychange", handleLayoutVisibilityChange);
  }
  handleLayoutVisibilityChange = () => {
    if (!layoutMounted || sharedState.forcePasswordChange) return;
    if (document.hidden) {
      closeStatsWs();
    } else {
      connectSysStats();
    }
  };
  document.addEventListener("visibilitychange", handleLayoutVisibilityChange);

  syncSystemStats = connectSysStats;
  connectSysStats();

  if (userInterval) clearInterval(userInterval);
  // Periodic session check: every 60s (or when a 401 is triggered by apiFetch) instead of hammering every 2s
  userInterval = setInterval(async () => {
    if (typeof document !== 'undefined' && document.hidden) return;
    const current = await fetchCurrentUser();
    if (current.status === "forbidden" && !sharedState.isAuthDisabled) {
      clearInterval(userInterval);
      router.replace("/login");
    }
  }, 60000);
};

const handleGlobalSearchKeydown = (e) => {
  // ⌘K or Ctrl+K opens Spotlight search modal
  if ((e.metaKey || e.ctrlKey) && (e.key === "k" || e.key === "K")) {
    e.preventDefault();
    if (isSpotlightOpen.value) {
      closeSpotlight();
    } else {
      openSpotlight();
    }
    return;
  }

  // ⌘F or Ctrl+F opens Spotlight if on any non-log screen
  if ((e.metaKey || e.ctrlKey) && (e.key === "f" || e.key === "F")) {
    if (sharedState.generalSettings?.searchIntercept !== false) {
      // If we are on Logs page and log viewer search exists, let LogViewer handle it
      const logSearch = document.querySelector(".log-search .search-input");
      if (logSearch) {
        return;
      }
      e.preventDefault();
      openSpotlight();
    }
  }

  if (e.key === "Escape" && isSpotlightOpen.value) {
    closeSpotlight();
  }
};

onMounted(async () => {
  layoutMounted = true;
  window.addEventListener("click", handleGlobalClick);
  window.addEventListener("keydown", handleGlobalSearchKeydown);
  const session = await fetchCurrentUser();
  if (session.status === "forbidden" && !sharedState.isAuthDisabled) {
    router.replace("/login");
    return;
  }
  sharedState.forcePasswordChange =
    !sharedState.isAuthDisabled && sharedState.currentUser?.password_changed === false;
  sharedState.showPasswordModal =
    !sharedState.isAuthDisabled && sharedState.currentUser?.password_changed === false;

  if (!sharedState.forcePasswordChange) {
    initializeLayoutData();
    fetchContainers();
    fetchSwarmData();
    if (kubernetesEnabled() && sharedState.k8sAvailable) {
      fetchNamespaces();
      fetchKubernetesData();
    }
  }

  window.addEventListener("online", handleOnline);
  window.addEventListener("offline", handleOffline);
});

// Open or close the host stats stream when an admin changes this permission.
watch(canViewSystem, () => {
  if (layoutMounted && !sharedState.forcePasswordChange) syncSystemStats?.();
});

const handleOnline = () => {
  showToast(
    "Back Online",
    "Your internet connection has been restored",
    "success",
  );
};

const handleOffline = () => {
  showToast("Offline", "You are currently disconnected", "error");
};

watch(
  () => sharedState.currentUser?.password_changed,
  (passwordChanged) => {
    if (passwordChanged === false) {
      sharedState.forcePasswordChange = true;
      sharedState.showPasswordModal = true;
    }
  },
);

watch(
  () => sharedState.forcePasswordChange,
  (forced) => {
    if (!forced) {
      initializeLayoutData();
    } else {
      if (statsWs) {
        statsWs.onclose = null;
        statsWs.close();
        statsWs = null;
      }
      if (userInterval) clearInterval(userInterval);
    }
  }
);

onUnmounted(() => {
  layoutMounted = false;
  window.removeEventListener("keydown", handleGlobalSearchKeydown);
  window.removeEventListener("click", handleGlobalClick);
  window.removeEventListener("online", handleOnline);
  window.removeEventListener("offline", handleOffline);
  if (handleLayoutVisibilityChange) {
    document.removeEventListener("visibilitychange", handleLayoutVisibilityChange);
    handleLayoutVisibilityChange = null;
  }
  if (statsReconnectTimer) {
    clearTimeout(statsReconnectTimer);
    statsReconnectTimer = null;
  }
  if (statsWs) {
    statsWs.onclose = null;
    statsWs.close();
    statsWs = null;
  }
  if (userInterval) clearInterval(userInterval);
});
</script>

<style scoped src="./layout/layout.css"></style>

<style scoped>
.app-layout {
  height: 100vh;
  display: flex;
  overflow: hidden;
  background: var(--bg-main);
}

.layout-main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.main-header {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 1.75rem;
  background: var(--glass-bg);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-bottom: 1px solid var(--border);
  z-index: 100;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.title-group h2 {
  font-size: 1.05rem;
  font-weight: 800;
  color: var(--text-main);
  letter-spacing: -0.02em;
  margin: 0;
}

.host-select {
  height: 34px;
  max-width: 11rem;
  padding: 0 0.6rem;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg-subtle);
  color: var(--text-main);
  font-size: 0.82rem;
  font-weight: 600;
}
.host-banner {
  margin: 0;
  padding: 0.7rem 1.5rem;
  color: var(--error);
  font-size: 0.86rem;
  font-weight: 600;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 1.25rem;
}

.search-trigger-btn {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.45rem 0.9rem;
  border-radius: var(--radius-md);
  width: 240px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
  cursor: pointer;
  text-align: left;
  transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
  overflow: hidden;
}

.search-trigger-btn .search-icon {
  width: 18px;
  min-width: 18px;
  max-width: 18px;
  height: 18px;
  min-height: 18px;
  max-height: 18px;
  color: var(--text-mute);
  flex-shrink: 0;
  display: block;
}

.search-trigger-btn:hover {
  border-color: var(--accent);
  background: var(--bg-card);
  color: var(--text-main);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.search-trigger-placeholder {
  flex: 1;
  font-size: 0.86rem;
  font-weight: 500;
  color: var(--text-mute);
}

.search-keybinding-badge {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.search-keybinding-badge kbd {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 4px;
  font-size: 0.65rem;
  font-family: inherit;
  font-weight: 700;
  color: var(--text-mute);
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid var(--border);
  border-radius: 4px;
}

.mobile-search-btn {
  width: 100%;
}

.mobile-search-bar {
  padding: 0.75rem 1rem;
  border-bottom: 1px solid var(--border);
  background: var(--glass-bg);
}

.layout-body {
  flex: 1;
  overflow-y: auto;
  padding: 1.25rem 1.5rem;
  scrollbar-width: thin;
  background:
    radial-gradient(ellipse 80% 50% at 50% -20%, rgba(var(--accent-rgb), 0.06), transparent 70%),
    var(--bg-main);
}

.layout-body.no-padding {
  padding: 0;
}

@media (max-width: 1024px) {
  .main-header {
    padding: 0 1.5rem;
  }

  .layout-body {
    padding: 1.5rem;
  }
}

@media (max-width: 480px) {
  .main-header {
    height: 64px;
    padding: 0 1rem;
  }
  .mobile-logo-brand {
    gap: 0.5rem;
  }
  .m-logo-text {
    font-size: 0.95rem;
  }
  .header-right {
    gap: 0.5rem;
    min-width: 0;
  }
  .header-right .nav-icon-btn {
    flex-shrink: 0;
  }
  .host-select {
    min-width: 0;
    max-width: 7.5rem;
    text-overflow: ellipsis;
  }
  /* The logo alone leaves room for the host picker. */
  .main-header:has(.host-select) .m-logo-text {
    display: none;
  }
  .layout-body {
    padding: 1rem;
  }
}

@media (max-width: 1024px) {

  .mobile-logo-brand {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    color: var(--text-main);
    text-decoration: none;
  }

  .m-logo-text {
    font-size: 1.1rem;
    font-weight: 900;
    letter-spacing: -0.02em;
  }

  .nav-icon-btn.mobile-only {
    height: 40px;
    border-radius: 20%;
    align-items: center;
    justify-content: center;
  }
}

img.m-logo-img {
  width: 32px;
  height: 32px;
  object-fit: contain;
  border-radius: var(--radius-sm);
  background: transparent;
  border: none;
  padding: 0;
}
.system-stats-global {
  display: flex;
  gap: 1.5rem;
  padding-right: 1.5rem;
}

.h-stat-global {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.h-stat-global .h-label {
  font-size: 0.65rem;
  font-weight: 900;
  color: var(--text-mute);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.h-stat-global .h-value {
  font-size: 0.85rem;
  font-weight: 850;
  color: var(--text-main);
  font-family: "JetBrains Mono", monospace;
}

@media (max-width: 1100px) {
  .system-stats-global {
    display: none;
  }
}
</style>
