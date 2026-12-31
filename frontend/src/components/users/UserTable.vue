<template>
  <div class="table-scroll">
    <table class="users-table">
      <thead>
        <tr>
          <th>USER</th>
          <th>ROLE</th>
          <th>PERMISSIONS</th>
          <th>STATUS</th>
          <th>SCOPE</th>
          <th class="text-right">ACTIONS</th>
        </tr>
      </thead>
      <tbody v-if="paginatedUsers.length > 0">
        <tr v-for="u in paginatedUsers" :key="u.id" class="user-row">
          <td data-label="User">
            <div class="user-cell">
              <div class="user-avatar" :class="u.is_admin ? 'is-admin' : 'is-staff'">
                {{ u.username?.[0]?.toUpperCase() || '?' }}
              </div>
              <div class="user-meta">
                <div class="user-name-line">
                  <span class="user-name">{{ u.username }}</span>
                  <span v-if="isCurrentUser(u)" class="you-badge">YOU</span>
                </div>
                <span class="user-sub mono">{{ userSubtitle(u) }}</span>
              </div>
            </div>
          </td>
          <td data-label="Role">
            <span class="role-badge" :class="u.is_admin ? 'is-admin' : 'is-staff'">
              {{ u.is_admin ? "ADMIN" : "STAFF" }}
            </span>
            <span v-if="u.sso" class="role-badge is-staff" title="Signs in with single sign-on">SSO</span>
          </td>
          <td data-label="Permissions">
            <div class="perm-cell" :title="permissionTooltip(u)">
              <span class="perm-tier-badge" :class="permissionTier(u).cls">
                {{ permissionTier(u).label }}
              </span>
            </div>
          </td>
          <td data-label="Status">
            <div
              class="status-toggle"
              :class="{ active: u.is_active, disabled: u.locked }"
              @click="!u.locked && toggleUserStatus(u)"
              :title="u.locked ? 'Admin accounts remain active' : 'Toggle account active status'"
            >
              <div class="toggle-rail">
                <div class="toggle-handle"></div>
              </div>
              <span class="status-label" :class="u.is_active ? 'is-active' : 'is-disabled'">
                {{ u.is_active ? "ACTIVE" : "DISABLED" }}
              </span>
            </div>
          </td>
          <td data-label="Scope">
            <span class="scope-text mono" :title="u.allowed_containers || 'All containers'">
              {{ scopeSummary(u) }}
            </span>
          </td>
          <td class="text-right" data-label="Actions">
            <div class="action-group justify-end">
              <button
                type="button"
                @click="openResetPassword(u)"
                class="row-action-btn"
                :disabled="u.is_admin"
                :title="u.is_admin ? 'Use Settings to change own password' : 'Reset Password'"
              >
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                  <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                  <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
                </svg>
              </button>
              <button
                type="button"
                @click="openPermissions(u)"
                class="row-action-btn"
                :disabled="u.is_admin"
                :title="u.is_admin ? 'Admins have full permissions' : 'Manage Permissions'"
              >
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path>
                </svg>
              </button>
              <span class="action-sep" aria-hidden="true"></span>
              <button
                type="button"
                @click="openDeleteConfirm(u)"
                class="row-action-btn danger"
                :disabled="u.locked"
                :title="u.locked ? 'Admin accounts cannot be deleted' : 'Delete User'"
              >
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="3 6 5 6 21 6"></polyline>
                  <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                </svg>
              </button>
            </div>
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
                    <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
                    <circle cx="9" cy="7" r="4"></circle>
                    <line x1="23" y1="11" x2="17" y2="11"></line>
                  </svg>
                </div>
                <h4 class="empty-title">{{ searchQuery || statusFilter !== 'all' ? 'No Matching Staff' : 'No Staff Members' }}</h4>
                <p class="empty-text">
                  {{ searchQuery || statusFilter !== 'all' ? 'Try adjusting your status filter or search query.' : "Click 'Add user' to create your first staff account." }}
                </p>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { showToast } from "../../utils/sharedState";
import { apiFetch } from "../../utils/apiFetch";
import { isCurrentUser, userSubtitle } from "./helpers";

defineProps([
  "paginatedUsers",
  "permissionTooltip",
  "permissionTier",
  "openResetPassword",
  "openPermissions",
  "openDeleteConfirm",
  "searchQuery",
  "statusFilter",
]);

const scopeSummary = (u) => {
  if (u.is_admin || !u.is_restricted_access) return "All resources";
  const raw = (u.allowed_containers || "").trim();
  if (!raw || raw === "^$") return "None";
  return raw;
};

const toggleUserStatus = async (user) => {
  try {
    const formData = new FormData();
    formData.append("is_active", !user.is_active ? "true" : "false");

    const res = await apiFetch(`/api/admin/users/${user.id}/active`, {
      method: "PUT",
      body: formData,
    });
    if (res.ok) {
      user.is_active = !user.is_active;
      showToast(
        "Updated",
        `User ${user.is_active ? "enabled" : "disabled"}`,
        "success",
      );
    }
  } catch (err) {
    console.error(err);
  }
};
</script>

<style scoped src="./users.css"></style>

<style scoped>
.table-scroll {
  width: 100%;
  overflow-x: auto;
}

.users-table {
  width: 100%;
  border-collapse: collapse;
}

.users-table thead th {
  padding: 0.68rem 1.1rem;
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  text-align: left;
  border-bottom: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.01);
}

.users-table thead th.text-right {
  text-align: right;
}

.user-row td {
  padding: 0.72rem 1.1rem;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

.user-row:last-child td {
  border-bottom: none;
}

.user-row:hover td {
  background: var(--card-hover);
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.user-avatar {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.82rem;
  font-weight: 800;
  flex-shrink: 0;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  color: var(--text-main);
}

.user-avatar.is-admin {
  background: rgba(var(--accent-rgb), 0.14);
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.28);
}

.user-meta {
  display: flex;
  flex-direction: column;
  gap: 0.12rem;
  min-width: 0;
}

.user-name-line {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.user-name {
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--text-main);
}

.user-sub {
  font-size: 0.71rem;
  color: var(--text-mute);
}

.status-toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  cursor: pointer;
  user-select: none;
}

.status-toggle.disabled {
  cursor: not-allowed;
  opacity: 0.78;
}

.status-toggle .toggle-rail {
  width: 34px;
  height: 18px;
  border-radius: 999px;
  background: var(--border);
  position: relative;
  transition: background 0.2s ease;
}

.status-toggle.active .toggle-rail {
  background: #10b981;
}

.status-toggle .toggle-handle {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: #fff;
  position: absolute;
  top: 2px;
  left: 2px;
  transition: transform 0.2s ease;
}

.status-toggle.active .toggle-handle {
  transform: translateX(16px);
}

.status-label {
  font-size: 0.7rem;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.status-label.is-active {
  color: #34d399;
}

.status-label.is-disabled {
  color: var(--text-mute);
}

.scope-text {
  font-size: 0.74rem;
  color: var(--text-dim);
  max-width: 210px;
  display: inline-block;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.action-group {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}

.action-sep {
  width: 1px;
  height: 16px;
  background: var(--border);
  margin: 0 0.15rem;
}

.empty-icon-box {
  width: 80px;
  height: 80px;
  background: var(--bg-input);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-mute);
  opacity: 0.6;
  margin-bottom: 1.5rem;
  border: 1px dashed var(--border);
}

.empty-icon-box svg {
  width: 40px;
  height: 40px;
}

.toggle-rail {
  width: 36px;
  height: 20px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 20px;
  position: relative;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.premium-toggle.active .toggle-rail {
  background: var(--success);
  border-color: var(--success);
  box-shadow: 0 0 12px rgba(16, 185, 129, 0.2);
}

.toggle-handle {
  width: 14px;
  height: 14px;
  background: #fff;
  border-radius: 50%;
  position: absolute;
  top: 2px;
  left: 2px;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.premium-toggle.active .toggle-handle {
  transform: translateX(16px);
}

.status-label {
  font-size: 0.8rem;
  font-weight: 800;
  color: var(--text-mute);
  text-transform: uppercase;
  letter-spacing: 0.02em;
}

.premium-toggle.active .status-label {
  color: var(--success);
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.user-name {
  font-weight: 800;
  color: var(--text-main);
}

.action-group {
  display: flex;
  gap: 0.5rem;
}

@media (max-width: 850px) {
  .users-table thead {
    display: none;
  }
  .users-table, .users-table tbody, .users-table tr, .users-table td {
    display: block;
    width: 100%;
  }
  .users-table tbody tr {
    margin-bottom: 1rem;
    padding: 1rem;
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: 14px;
  }
  .users-table tbody tr td {
    padding: 0.45rem 0;
    border: none;
    text-align: left !important;
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .users-table tbody tr td::before {
    content: attr(data-label);
    display: block;
    font-size: 0.65rem;
    font-weight: 800;
    color: var(--text-mute);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }
  .action-group {
    justify-content: flex-start !important;
    margin-top: 0.35rem;
    gap: 0.5rem;
    flex-direction: row !important;
  }
}

@media (max-width: 480px) {
  .users-table tbody tr {
    padding: 0.85rem;
    margin-bottom: 0.85rem;
    border-radius: 12px;
  }
}
@media (max-width: 850px) {
  .role-badge {
    align-self: flex-start;
  }
}
</style>
