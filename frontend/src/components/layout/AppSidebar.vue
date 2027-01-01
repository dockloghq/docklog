<template>
  <aside :class="[
      'main-sidebar',
      { 'mobile-open': isMobileMenuOpen, collapsed: isSidebarCollapsed },
    ]"
  >
    <div class="sidebar-header">
      <router-link to="/dashboard" class="sidebar-logo">
        <img :src="logoSrc" alt="DockLog" class="logo-img-sidebar" />
        <span class="logo-text">DockLog</span>
      </router-link>

      <button
        class="sidebar-toggle-btn desktop-only"
        @click="isSidebarCollapsed = !isSidebarCollapsed"
        aria-label="Toggle sidebar"
      >
        <svg
          viewBox="0 0 24 24"
          width="18"
          height="18"
          fill="none"
          stroke="currentColor"
          stroke-width="3"
        >
          <line
            v-if="!isSidebarCollapsed"
            x1="3"
            y1="12"
            x2="21"
            y2="12"
          ></line>
          <line
            v-if="!isSidebarCollapsed"
            x1="3"
            y1="6"
            x2="21"
            y2="6"
          ></line>
          <line
            v-if="!isSidebarCollapsed"
            x1="3"
            y1="18"
            x2="21"
            y2="18"
          ></line>
          <path v-else d="M9 18l6-6-6-6"></path>
        </svg>
      </button>

      <!-- Mobile Close Button -->
      <button
        class="sidebar-close-btn mobile-only"
        @click="isMobileMenuOpen = false"
        aria-label="Close menu"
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


    <nav class="menu-groups">
      <router-link
        to="/dashboard"
        class="nav-link"
        :class="{ active: route.path === '/dashboard' }"
        :data-tooltip="isSidebarCollapsed ? 'Dashboard' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <rect x="3" y="3" width="7" height="7"></rect>
          <rect x="14" y="3" width="7" height="7"></rect>
          <rect x="14" y="14" width="7" height="7"></rect>
          <rect x="3" y="14" width="7" height="7"></rect>
        </svg>
        Dashboard
      </router-link>
      <router-link
        v-if="dockerEnabled()"
        to="/containers"
        class="nav-link"
        :class="{ active: route.path === '/containers' || route.path.startsWith('/containers/') || route.path === '/updates' }"
        :data-tooltip="isSidebarCollapsed ? 'Containers' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path
            d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"
          ></path>
        </svg>
        Containers
      </router-link>

      <router-link
        v-if="dockerEnabled()"
        to="/compose"
        class="nav-link"
        :class="{ active: route.path === '/compose' }"
        :data-tooltip="isSidebarCollapsed ? 'Compose' : null"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.3">
          <rect x="3" y="3" width="8" height="8" rx="1.5"></rect>
          <rect x="13" y="3" width="8" height="8" rx="1.5"></rect>
          <rect x="3" y="13" width="8" height="8" rx="1.5"></rect>
          <rect x="13" y="13" width="8" height="8" rx="1.5"></rect>
        </svg>
        Compose
      </router-link>

      <router-link
        v-if="swarmEnabled()"
        to="/swarm"
        class="nav-link"
        :class="{ active: route.path === '/swarm' || route.path.startsWith('/swarm/') }"
        :data-tooltip="isSidebarCollapsed ? 'Swarm' : null"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
          <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
          <polyline points="2 17 12 22 22 17"></polyline>
          <polyline points="2 12 12 17 22 12"></polyline>
        </svg>
        Swarm
      </router-link>

      <router-link
        v-if="kubernetesEnabled()"
        to="/kubernetes"
        class="nav-link"
        :class="{ active: route.path === '/kubernetes' || route.path.startsWith('/kubernetes/') || route.path === '/pods' }"
        :data-tooltip="isSidebarCollapsed ? 'Kubernetes' : null"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="9"></circle>
          <circle cx="12" cy="12" r="3"></circle>
          <line x1="12" y1="3" x2="12" y2="9"></line>
          <line x1="12" y1="15" x2="12" y2="21"></line>
          <line x1="4.2" y1="7.5" x2="9.4" y2="10.5"></line>
          <line x1="14.6" y1="13.5" x2="19.8" y2="16.5"></line>
          <line x1="4.2" y1="16.5" x2="9.4" y2="13.5"></line>
          <line x1="14.6" y1="10.5" x2="19.8" y2="7.5"></line>
        </svg>
        Kubernetes
      </router-link>

      <router-link
        to="/logs"
        class="nav-link"
        :class="{ active: route.path.startsWith('/logs') }"
        :data-tooltip="isSidebarCollapsed ? 'Logs' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <line x1="8" y1="6" x2="21" y2="6"></line>
          <line x1="8" y1="12" x2="21" y2="12"></line>
          <line x1="8" y1="18" x2="21" y2="18"></line>
          <line x1="3" y1="6" x2="3.01" y2="6"></line>
          <line x1="3" y1="12" x2="3.01" y2="12"></line>
          <line x1="3" y1="18" x2="3.01" y2="18"></line>
        </svg>
        Logs
      </router-link>
      <router-link
        v-if="canViewSystem"
        to="/health"
        class="nav-link"
        :class="{ active: route.path === '/health' }"
        :data-tooltip="isSidebarCollapsed ? 'System Health' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path d="M22 12h-4l-3 9L9 3l-3 9H2"></path>
        </svg>
        System Health
      </router-link>

      <div class="menu-divider" v-if="!sharedState.isAuthDisabled && sharedState.currentUser?.is_admin"></div>

      <router-link
        v-if="!sharedState.isAuthDisabled && sharedState.currentUser?.is_admin"
        to="/admin"
        class="nav-link"
        :class="{ active: route.path === '/admin' }"
        :data-tooltip="isSidebarCollapsed ? 'User Management' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
          <circle cx="9" cy="7" r="4"></circle>
          <polyline points="16 3.13 16 3.13 16 3.13"></polyline>
          <path d="M23 21v-2a4 4 0 0 0-3-3.87"></path>
          <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
        </svg>
        Users
      </router-link>

      <router-link
        v-if="!sharedState.isAuthDisabled && sharedState.currentUser?.is_admin"
        to="/audit"
        class="nav-link"
        :class="{ active: route.path === '/audit' }"
        :data-tooltip="isSidebarCollapsed ? 'Audit Logs' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
          <polyline points="14 2 14 8 20 8"></polyline>
          <line x1="16" y1="13" x2="8" y2="13"></line>
          <line x1="16" y1="17" x2="8" y2="17"></line>
          <polyline points="10 9 9 9 8 9"></polyline>
        </svg>
        Audit Logs
      </router-link>

      <router-link
        v-if="!sharedState.isAuthDisabled && sharedState.currentUser?.is_admin"
        to="/notifications"
        class="nav-link"
        :class="{ active: route.path === '/notifications' }"
        :data-tooltip="isSidebarCollapsed ? 'Notifications' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
          <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
        </svg>
        Notifications
      </router-link>

      <router-link
        v-if="!sharedState.isAuthDisabled && sharedState.currentUser?.is_admin"
        to="/alerts"
        class="nav-link"
        :class="{ active: route.path === '/alerts' }"
        :data-tooltip="isSidebarCollapsed ? 'Alerts' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
          <line x1="12" y1="9" x2="12" y2="13"></line>
          <line x1="12" y1="17" x2="12.01" y2="17"></line>
        </svg>
        Alerts
      </router-link>

      <a
        href="https://www.docklog.dev/docs"
        target="_blank"
        rel="noopener noreferrer"
        class="nav-link"
        :data-tooltip="isSidebarCollapsed ? 'Documentation' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"></path>
          <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5V4.5A2.5 2.5 0 0 1 6.5 2z"></path>
        </svg>
        Documentation
      </a>

      <div
        class="menu-divider"
        v-if="!sharedState.isAuthDisabled"
      ></div>

      <router-link
        v-if="!sharedState.isAuthDisabled"
        to="/settings"
        class="nav-link"
        :class="{ active: route.path === '/settings' }"
        :data-tooltip="isSidebarCollapsed ? 'Settings' : null"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <circle cx="12" cy="12" r="3"></circle>
          <path
            d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"
          ></path>
        </svg>
        Settings
      </router-link>
    </nav>

    <div class="sidebar-profile" v-if="!sharedState.isAuthDisabled">
      <div class="profile-card">
        <div class="p-avatar-circle">{{ userInitial }}</div>
        <div class="p-info">
          <span class="p-name">{{ sharedState.currentUser?.username }}</span>
          <span class="p-role">{{
            sharedState.currentUser?.is_admin
              ? "ADMINISTRATOR"
              : "STAFF MEMBER"
          }}</span>
        </div>
      </div>
      <div class="logout-button">
        <button class="logout-link" @click="logout">
          <svg
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="3"
          >
            <path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"></path>
            <polyline points="10 17 15 12 10 7"></polyline>
            <line x1="15" y1="12" x2="3" y2="12"></line>
          </svg>
          Sign Out
        </button>
      </div>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { clearSession, sharedState, dockerEnabled, swarmEnabled, kubernetesEnabled } from "../../utils/sharedState";

defineProps(["logoSrc", "canViewSystem"]);
const isMobileMenuOpen = defineModel("isMobileMenuOpen");
const route = useRoute();
const router = useRouter();

const isSidebarCollapsed = ref(false);

const userInitial = computed(
  () => sharedState.currentUser?.username?.charAt(0).toUpperCase() || "A",
);

const logout = () => {
  clearSession();
  router.push("/login");
};
</script>

<style scoped src="./layout.css"></style>

<style scoped>
/* Redesigned Sidebar Profile Section */
.sidebar-profile {
  margin-top: auto;
  position: relative;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  overflow: hidden;
}

.profile-card {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  padding: 0.75rem 0.85rem;
  width: 100%;
  min-width: 0;
}

.sidebar-profile:hover {
  border-color: rgba(var(--accent-rgb), 0.25);
}

.p-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
}

.p-name {
  font-size: 0.875rem;
  font-weight: 700;
  color: var(--text-main);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  letter-spacing: -0.01em;
}

.p-role {
  font-size: 0.65rem;
  font-weight: 700;
  color: var(--accent);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  opacity: 0.85;
}

.menu-divider {
  height: 1px;
  background: var(--border);
  margin: 0.1rem 0;
}

@media (max-width: 480px) {
  .p-name {
    font-size: 0.85rem;
  }
  .p-role {
    font-size: 0.6rem;
  }
}

@media (max-width: 1024px) {
  .main-sidebar {
    position: fixed;
    top: 0;
    left: 0;
    bottom: 0;
    z-index: 2000;
    transform: translateX(-100%);
    opacity: 0;
    visibility: hidden;
    transition: all 0.4s cubic-bezier(0.23, 1, 0.32, 1);
  }

  .main-sidebar.mobile-open {
    transform: translateX(0);
    opacity: 1;
    visibility: visible;
  }

  .sidebar-close-btn {
    width: 38px;
    height: 38px;
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid var(--border);
    color: var(--text-mute);
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s cubic-bezier(0.23, 1, 0.32, 1);
  }

  .sidebar-close-btn:hover {
    background: rgba(239, 68, 68, 0.1);
    color: var(--error);
    transform: rotate(90deg);
  }

  .sidebar-close-btn:active {
    transform: scale(0.9);
  }
}
</style>
