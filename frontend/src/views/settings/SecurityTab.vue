<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header storage-panel-header">
      <div>
        <h2 class="panel-title">Security &amp; Access Controls</h2>
        <p class="panel-subtitle">Instance authentication status, container execution permissions, and account password updates.</p>
      </div>
    </div>

    <!-- Auth Status Banner -->
    <div class="status-banner" :class="sharedState.isAuthDisabled ? 'banner-warn' : 'banner-success'">
      <div class="banner-icon-col">
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="16" x2="12" y2="12"></line>
          <line x1="12" y1="8" x2="12.01" y2="8"></line>
        </svg>
      </div>
      <div class="banner-body">
        <span class="banner-title">
          {{ sharedState.isAuthDisabled ? "Authentication Disabled (Open Mode)" : "Role-Based Authentication Active" }}
        </span>
        <span class="banner-desc">
          {{ sharedState.isAuthDisabled
            ? "Without authentication enabled, any network client with access to this port can view container logs."
            : "Signed JWT sessions with granular container permissions are strictly enforced." }}
        </span>
      </div>
    </div>

    <!-- Authentication Overview -->
    <div class="config-block">
      <div class="config-block-header">
        <span class="config-kicker">AUTHENTICATION MODE</span>
      </div>

      <div class="config-row auth-status-row">
        <div class="auth-identity">
          <div class="shield-badge" :class="sharedState.isAuthDisabled ? 'open' : 'locked'">
            <svg v-if="sharedState.isAuthDisabled" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 9.9-1"></path>
            </svg>
            <svg v-else viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
            </svg>
          </div>
          <div class="setting-text-col">
            <span class="setting-name">{{ sharedState.isAuthDisabled ? "No Authentication" : "Password / JWT Session" }}</span>
            <span class="setting-caption">Provider: {{ sharedState.isAuthDisabled ? "none" : "built-in bcrypt / HMAC-SHA256" }}</span>
          </div>
        </div>
        <div class="auth-action-group">
          <span class="status-pill" :class="sharedState.isAuthDisabled ? 'pill-warn' : 'pill-success'">
            {{ sharedState.isAuthDisabled ? "NO LOGIN" : "ENFORCED" }}
          </span>
          <button
            v-if="!sharedState.isAuthDisabled && !sharedState.currentUser?.sso_only"
            type="button"
            class="action-sub-btn"
            @click="openChangePasswordModal"
          >
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
            </svg>
            <span>Update password</span>
          </button>
        </div>
      </div>

      <TwoFactorRows v-if="!sharedState.isAuthDisabled" />
    </div>

    <ApiTokens v-if="!sharedState.isAuthDisabled" />

    <!-- Actions & Shell Controls -->
    <div class="config-block">
      <div class="config-block-header">
        <span class="config-kicker">YOUR PERMISSIONS</span>
        <span class="config-kicker-tag mono">RBAC.POLICY</span>
      </div>

      <div v-for="permission in myPermissions" :key="permission.name" class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">{{ permission.name }}</span>
          <span class="setting-caption">{{ permission.caption }}</span>
        </div>
        <span class="status-pill" :class="permission.allowed ? 'pill-success' : 'pill-neutral'">
          {{ permission.allowed ? "ALLOWED" : permission.serverEnabled ? "NOT ALLOWED" : "OFF ON THIS SERVER" }}
        </span>
      </div>

      <div class="notice-callout">
        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
          <polyline points="4 17 10 11 4 5"></polyline>
          <line x1="12" y1="19" x2="20" y2="19"></line>
        </svg>
        <span>Container shell access grants direct command execution. Disable in unauthenticated setups.</span>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from "vue";
import ApiTokens from "./ApiTokens.vue";
import TwoFactorRows from "./TwoFactorRows.vue";
import {
  sharedState,
  userCanStart,
  userCanStop,
  userCanRestart,
  userCanDelete,
  userCanShell,
} from "../../utils/sharedState";

const { canViewSystem } = defineProps(["canViewSystem"]);

const myPermissions = computed(() => {
  const user = sharedState.currentUser;
  return [
    { name: "Start", caption: "Start stopped containers and pull newer images.", allowed: userCanStart(user), serverEnabled: sharedState.envStartPermission },
    { name: "Stop", caption: "Stop running containers.", allowed: userCanStop(user), serverEnabled: sharedState.envStopPermission },
    { name: "Restart", caption: "Restart containers and scale Swarm services.", allowed: userCanRestart(user), serverEnabled: sharedState.envRestartPermission },
    { name: "Delete", caption: "Remove containers, pods and Swarm services.", allowed: userCanDelete(user), serverEnabled: sharedState.envDeletePermission },
    { name: "Shell", caption: "Open a terminal inside running containers.", allowed: userCanShell(user), serverEnabled: sharedState.envShellPermission },
    { name: "System stats", caption: "View System Health, Docker storage and Swarm nodes.", allowed: canViewSystem, serverEnabled: true },
  ];
});

function openChangePasswordModal() {
  sharedState.showPasswordModal = true;
}
</script>

<style scoped src="./settings.css"></style>

<style scoped>
/* Status Banners */
.status-banner {
  display: flex;
  align-items: flex-start;
  gap: 0.85rem;
  padding: 1rem 1.25rem;
  border-radius: 10px;
  margin-bottom: 1.5rem;
  border: 1px solid var(--border);
}

.banner-success {
  background: rgba(16, 185, 129, 0.08);
  border-color: rgba(16, 185, 129, 0.25);
  color: #10b981;
}

[data-theme="light"] .banner-success {
  background: #ecfdf5;
  border-color: #a7f3d0;
  color: #065f46;
}

.banner-warn {
  background: rgba(245, 158, 11, 0.08);
  border-color: rgba(245, 158, 11, 0.25);
  color: #f59e0b;
}

[data-theme="light"] .banner-warn {
  background: #fffbeb;
  border-color: #fde68a;
  color: #92400e;
}

.banner-body {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.banner-title {
  font-size: 0.85rem;
  font-weight: 800;
  color: var(--text-main);
}

.banner-desc {
  font-size: 0.78rem;
  color: var(--text-dim);
  line-height: 1.4;
}

.shield-badge {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.shield-badge.locked {
  color: #10b981;
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.2);
}

.pill-warn {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
  border: 1px solid rgba(245, 158, 11, 0.3);
}

.auth-identity {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.auth-action-group {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.notice-callout {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.85rem 1.25rem;
  background: rgba(245, 158, 11, 0.06);
  border-top: 1px solid rgba(245, 158, 11, 0.15);
  color: #f59e0b;
  font-size: 0.78rem;
  font-weight: 600;
}

[data-theme="light"] .notice-callout {
  background: #fffbeb;
  border-top-color: #fde68a;
  color: #b45309;
}
@media (max-width: 600px) {
  .auth-status-row {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
