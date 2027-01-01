<template>
  <div class="compact-list-wrap">
    <div v-if="paginatedUsers.length === 0" class="empty-state-wrapper">
      <div class="empty-state-content">
        <h4 class="empty-title">{{ searchQuery || statusFilter !== 'all' ? 'No Matching Staff' : 'No Staff Members' }}</h4>
        <p class="empty-text">
          {{ searchQuery || statusFilter !== 'all' ? 'Try adjusting your status filter or search query.' : "Click 'Add user' to create your first staff account." }}
        </p>
      </div>
    </div>
    <div
      v-else
      v-for="u in paginatedUsers"
      :key="'list-' + u.id"
      class="compact-list-row"
    >
      <div class="list-row-left">
        <span class="list-dot" :class="u.is_active ? 'is-active' : 'is-disabled'"></span>
        <span class="list-username">{{ u.username }}</span>
        <span v-if="isCurrentUser(u)" class="you-badge">YOU</span>
        <span class="list-sub mono">{{ userSubtitle(u) }}</span>
      </div>

      <div class="list-row-right">
        <span class="role-badge" :class="u.is_admin ? 'is-admin' : 'is-staff'">
          {{ u.is_admin ? "ADMIN" : "STAFF" }}
        </span>
        <span v-if="u.sso" class="role-badge is-staff" title="Signs in with single sign-on">SSO</span>
        <span v-if="u.two_factor" class="role-badge is-staff" title="Signs in with a second step">2FA</span>
        <span class="perm-tier-badge" :class="permissionTier(u).cls" :title="permissionTooltip(u)">
          {{ permissionTier(u).label }}
        </span>
        <span class="list-status-text" :class="u.is_active ? 'is-active' : 'is-disabled'">
          {{ u.is_active ? "ACTIVE" : "DISABLED" }}
        </span>
        <div v-if="!u.locked" class="list-actions">
          <button type="button" class="row-action-btn mini" v-if="!u.is_admin" @click="openResetPassword(u)" title="Reset Password">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
            </svg>
          </button>
          <button type="button" class="row-action-btn mini" v-if="!u.is_admin" @click="openPermissions(u)" title="Manage Permissions">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path>
            </svg>
          </button>
          <button type="button" class="row-action-btn mini danger" @click="openDeleteConfirm(u)" title="Delete User">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="3 6 5 6 21 6"></polyline>
              <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
            </svg>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { isCurrentUser, userSubtitle } from "./helpers";

defineProps([
  "paginatedUsers",
  "searchQuery",
  "statusFilter",
  "permissionTier",
  "permissionTooltip",
  "openResetPassword",
  "openPermissions",
  "openDeleteConfirm",
]);
</script>

<style scoped src="./users.css"></style>

<style scoped>
.list-status-text {
  font-size: 0.7rem;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.list-status-text.is-active {
  color: #34d399;
}

.list-status-text.is-disabled {
  color: var(--text-mute);
}

.row-action-btn.mini {
  width: 26px;
  height: 26px;
}

/* Compact List View */
.compact-list-wrap {
  display: flex;
  flex-direction: column;
}

.compact-list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.85rem;
  padding: 0.65rem 1.1rem;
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
  gap: 0.65rem;
  min-width: 0;
  flex: 1;
}

.list-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.list-dot.is-active {
  background: #34d399;
}

.list-dot.is-disabled {
  background: var(--text-mute);
}

.list-username {
  font-size: 0.84rem;
  font-weight: 700;
  color: var(--text-main);
}

.list-sub {
  font-size: 0.72rem;
  color: var(--text-mute);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.list-row-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-shrink: 0;
}

.list-actions {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-left: 0.25rem;
}
@media (max-width: 700px) {
  .compact-list-row {
    flex-direction: column;
    align-items: stretch;
    gap: 0.5rem;
  }

  .list-row-left {
    flex-wrap: wrap;
  }

  .list-username {
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .list-actions {
    margin-left: auto;
  }
}
</style>
