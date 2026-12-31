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
      <div v-if="viewMode === 'table'" class="table-scroll">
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

      <!-- Compact List View -->
      <div v-else class="compact-list-wrap">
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
    <Teleport to="body">
      <Transition name="modal-bounce">
        <div
          v-if="showCreateModal || showPermissionsModal"
          class="modal-overlay"
        >
          <div class="modal-card wide-modal glass shadow-2xl">
            <div class="modal-card-header">
              <div class="header-content">
                <div class="header-icon">
                  <svg
                    v-if="showCreateModal"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
                    <circle cx="9" cy="7" r="4"></circle>
                    <line x1="19" y1="8" x2="19" y2="14"></line>
                    <line x1="16" y1="11" x2="22" y2="11"></line>
                  </svg>
                  <svg
                    v-else
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"
                    ></path>
                  </svg>
                </div>
                <div>
                  <h3 class="modal-title">
                    {{
                      showCreateModal ? "New Staff Member" : "Edit Permissions"
                    }}
                  </h3>
                  <p class="modal-subtitle">
                    {{
                      showCreateModal
                        ? "Configure credentials and access rights"
                        : `Updating access for ${editingUser?.username}`
                    }}
                  </p>
                </div>
              </div>
              <button class="close-btn" @click="closeAllModals" aria-label="Close">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>

            <div class="modal-card-body">
              <div v-if="showCreateModal" class="form-grid dual">
                <div class="input-group">
                  <label class="label-caps">Username</label>
                  <input
                    type="text"
                    v-model="newUser.username"
                    class="premium-input"
                    placeholder="e.g. john_doe"
                  />
                </div>
                <div class="input-group">
                  <label class="label-caps">Initial Password</label>
                  <input
                    type="password"
                    v-model="newUser.password"
                    class="premium-input"
                    placeholder="••••••••"
                  />
                </div>
              </div>

              <div class="perm-section">
                <label class="label-caps">{{ visibilitySectionLabel }}</label>
                <p v-if="showKubernetesVisibility" class="visibility-hint">
                  The same allowed patterns apply to Docker containers and Kubernetes
                  namespaces/pods. Restrict a namespace, a pod, or both.
                </p>
                <div class="access-toggle-container">
                  <button
                    :class="['access-choice', { active: isRestricted }]"
                    @click="setRestricted(true)"
                  >
                    <span class="dot"></span> Restricted Access
                  </button>
                  <button
                    :class="['access-choice', { active: !isRestricted }]"
                    @click="setRestricted(false)"
                  >
                    <span class="dot"></span> Full Visibility
                  </button>
                </div>

                <Transition name="slide-down">
                  <div v-if="isRestricted" class="pattern-box">
                    <label class="label-caps">Allowed Patterns</label>
                    <div class="pattern-input-wrap">
                      <input
                        type="text"
                        v-model="activeUser.allowed_containers"
                        class="premium-input"
                        :placeholder="patternPlaceholder"
                        autocomplete="off"
                        @focus="onPatternFocus"
                        @blur="hidePatternSuggestions"
                        @input="patternSuggestionsOpen = true"
                      />
                      <Transition name="fade">
                        <ul
                          v-if="patternSuggestionsOpen && filteredPatternSuggestions.length"
                          class="pattern-suggestions"
                          role="listbox"
                        >
                          <li
                            v-for="name in filteredPatternSuggestions"
                            :key="name"
                            role="option"
                          >
                            <button
                              type="button"
                              class="pattern-suggestion-btn"
                              @mousedown.prevent="applyPatternSuggestion(name)"
                            >
                              <span class="suggestion-dot"></span>
                              {{ name }}
                            </button>
                          </li>
                        </ul>
                      </Transition>
                    </div>

                    <div v-if="fleetResourceNames.length" class="pattern-fleet mt-3">
                      <div class="pattern-fleet-head">
                        <span class="label-caps label-caps-inline">{{ fleetSectionLabel }}</span>
                        <span class="pattern-fleet-count">{{ availableFleetNames.length }} available</span>
                        <button
                          v-if="fleetResourceNames.length > fleetInlineLimit"
                          type="button"
                          class="pattern-fleet-toggle"
                          @click="fleetExpanded = !fleetExpanded"
                        >
                          {{ fleetExpanded ? "Hide list" : "Browse all" }}
                        </button>
                      </div>
                      <p
                        v-if="fleetResourceNames.length > fleetInlineLimit && !fleetExpanded"
                        class="pattern-fleet-hint"
                      >
                        Type in the field for quick picks, or browse the full list.
                      </p>
                      <div
                        v-show="showFleetList"
                        class="pattern-fleet-chips"
                        :class="{ scrollable: fleetResourceNames.length > fleetInlineLimit }"
                      >
                        <button
                          v-for="name in availableFleetNames"
                          :key="name"
                          type="button"
                          class="pattern-fleet-chip"
                          @click="applyPatternSuggestion(name)"
                        >
                          {{ name }}
                        </button>
                        <span
                          v-if="!availableFleetNames.length"
                          class="pattern-fleet-all-added"
                        >
                          All listed resources are already in the pattern.
                        </span>
                      </div>
                    </div>
                    <p v-else-if="fleetLoaded" class="pattern-fleet-empty mt-3">
                      {{ fleetEmptyMessage }}
                    </p>

                    <div class="pattern-examples mt-3">
                      <template v-if="dockerEnabled()">
                        <div class="example-item">
                          <code class="tag">api-*</code>
                          <span class="desc">Docker wildcard (api-v1, api-db, …)</span>
                        </div>
                      </template>
                      <template v-if="kubernetesEnabled()">
                        <div class="example-item">
                          <code class="tag">prod</code>
                          <span class="desc">Namespace only (all pods in <code class="tag">prod</code>)</span>
                        </div>
                        <div class="example-item">
                          <code class="tag">prod/api-*</code>
                          <span class="desc">Pods in a namespace (namespace/pod)</span>
                        </div>
                        <div class="example-item">
                          <code class="tag">*-deployment-*</code>
                          <span class="desc">Pod name across namespaces</span>
                        </div>
                      </template>
                      <div class="example-item">
                        <code class="tag">^prod-.*</code>
                        <span class="desc">Regex (advanced matching)</span>
                      </div>
                      <div class="example-item">
                        <code class="tag">mysql, redis</code>
                        <span class="desc">Multiple (comma separated)</span>
                      </div>
                    </div>
                  </div>
                </Transition>
              </div>

              <div class="perm-section perm-section-compact">
                <label class="label-caps">Action Rights</label>
                <div class="modern-rights-grid">
                  <label
                    v-for="action in actionRights"
                    :key="action.key"
                    class="right-card"
                    :title="action.title"
                    :class="{
                      checked:
                        activeUser[action.field] ||
                        activeUser[action.createField],
                    }"
                  >
                    <input
                      type="checkbox"
                      v-model="
                        activeUser[
                          showCreateModal ? action.createField : action.field
                        ]
                      "
                    />
                    <div class="right-card-content">
                      <span class="right-label">{{ action.label }}</span>
                      <div class="custom-check"></div>
                    </div>
                  </label>
                </div>
              </div>
            </div>

            <div class="modal-card-footer">
              <button @click="closeAllModals" class="btn-secondary">
                Cancel
              </button>
              <button
                @click="showCreateModal ? createUser() : updatePermissions()"
                class="btn-primary"
              >
                {{ showCreateModal ? "Create Account" : "Save Changes" }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- DELETE CONFIRMATION MODAL -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showDeleteModal" class="modal-overlay">
          <div class="modal-content shadow-2xl">
            <div class="modal-icon error">
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
              >
                <path
                  d="M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"
                ></path>
              </svg>
            </div>
            <div class="modal-text-center">
              <h3>Delete Account?</h3>
              <p>Permanently remove <strong>{{ userToDelete?.username }}</strong>?</p>
            </div>
            <div class="modal-divider"></div>
            <div class="modal-actions">
              <button
                @click="closeAllModals"
                class="modal-btn cancel flex-1"
              >
                Keep User
              </button>
              <button @click="confirmDelete" class="modal-btn confirm error flex-1">
                Yes, Delete
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- RESET PASSWORD MODAL -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showResetModal" class="modal-overlay">
          <div class="modal-content shadow-2xl">
            <div class="modal-icon warning">
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
              >
                <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
              </svg>
            </div>
            <div class="modal-text-center">
              <h3>Reset Password</h3>
              <p>Update credentials for <strong>{{ resetTargetUser?.username }}</strong></p>
            </div>
            
            <div class="modal-body">
              <div class="input-group">
                <label class="label-caps">New Secure Password</label>
                <input
                  type="password"
                  v-model="resetPassword"
                  class="premium-input"
                  placeholder="••••••••"
                  @keyup.enter="confirmResetPassword"
                />
                <p class="hint-text mt-2 text-center">
                  User will be forced to change this upon login.
                </p>
              </div>
            </div>

            <div class="modal-divider"></div>

            <div class="modal-actions">
              <button @click="closeAllModals" class="modal-btn cancel">
                Cancel
              </button>
              <button @click="confirmResetPassword" class="modal-btn confirm warning">
                Update Password
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from "vue";
import { showToast, dockerEnabled, kubernetesEnabled, buildPaginationPages } from "../utils/sharedState";
import { sharedState } from "../utils/sharedState";
import { apiFetch } from "../utils/apiFetch";
import { apiErrorMessage, readApiError } from "../utils/authSession";

const props = defineProps({
  token: String,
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
const showKubernetesVisibility = computed(() => kubernetesEnabled());
const visibilitySectionLabel = computed(() => {
  if (dockerEnabled() && kubernetesEnabled()) return "Resource Visibility";
  if (kubernetesEnabled()) return "Kubernetes Visibility";
  return "Container Visibility";
});
const patternPlaceholder = computed(() => {
  if (dockerEnabled() && kubernetesEnabled()) {
    return "e.g. api-*, prod, prod/web-*";
  }
  if (kubernetesEnabled()) {
    return "e.g. prod, prod/api-*, ^prod-.*";
  }
  return "e.g. api-*, prod-web, ^front.*";
});
const fleetSectionLabel = computed(() => {
  if (dockerEnabled() && kubernetesEnabled()) return "Running resources";
  if (kubernetesEnabled()) return "Namespaces & pods";
  return "Running containers";
});
const fleetEmptyMessage = computed(() => {
  if (dockerEnabled() && kubernetesEnabled()) {
    return "No running containers or Kubernetes pods are available right now.";
  }
  if (kubernetesEnabled()) return "No Kubernetes namespaces or pods are available right now.";
  return "No running containers on this host right now.";
});

const baseActionRights = [
  { key: "start", label: "Start", field: "can_start", createField: "canStart" },
  { key: "stop", label: "Stop", field: "can_stop", createField: "canStop" },
  { key: "restart", label: "Restart", field: "can_restart", createField: "canRestart" },
  { key: "delete", label: "Delete", field: "can_delete", createField: "canDelete" },
];

const viewSystemRight = {
  key: "system",
  label: "System stats",
  title: "View host stats, Docker storage and Swarm nodes",
  field: "can_view_system",
  createField: "canViewSystem",
};

const actionRights = computed(() => {
  if (!envShellPermission.value) {
    return [...baseActionRights, viewSystemRight];
  }
  return [
    ...baseActionRights,
    viewSystemRight,
    { key: "shell", label: "Shell", field: "can_shell", createField: "canShell" },
  ];
});

const staffUsers = ref([]);
const showCreateModal = ref(false);
const showPermissionsModal = ref(false);
const showDeleteModal = ref(false);
const showResetModal = ref(false);
const resetPassword = ref("");

const newUser = ref({
  username: "",
  password: "",
  is_restricted: false,
  allowed_containers: ".*",
  canStart: true,
  canStop: true,
  canRestart: true,
  canDelete: false,
  canShell: false,
  canViewSystem: false,
});
const editingUser = ref({});
const resetTargetUser = ref(null);
const userToDelete = ref(null);

const activeUser = computed(() =>
  showCreateModal.value ? newUser.value : editingUser.value,
);
const nonAdminUsers = computed(() =>
  staffUsers.value.filter((u) => !u.is_admin),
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

const isCurrentUser = (u) =>
  Boolean(sharedState.currentUser?.username) &&
  sharedState.currentUser.username === u.username;

const userSubtitle = (u) => {
  if (u.is_admin) return "Administrator • Full access";
  if (u.is_restricted_access) return "Restricted container scope";
  return "All containers";
};

const scopeSummary = (u) => {
  if (u.is_admin || !u.is_restricted_access) return "All resources";
  const raw = (u.allowed_containers || "").trim();
  if (!raw || raw === "^$") return "None";
  return raw;
};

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
const isRestricted = computed(() =>
  showCreateModal.value
    ? newUser.value.is_restricted
    : editingUser.value.is_restricted_access,
);

const setRestricted = (val) => {
  if (showCreateModal.value) newUser.value.is_restricted = val;
  else editingUser.value.is_restricted_access = val;
  if (val) fetchFleetResources();
};

const fleetContainers = ref([]);
const k8sFleetNames = ref([]);
const fleetLoaded = ref(false);
const patternSuggestionsOpen = ref(false);
const fleetExpanded = ref(false);
const fleetInlineLimit = 6;
let patternBlurTimer = null;

const runningContainerNames = computed(() =>
  fleetContainers.value
    .filter((c) => !c.is_swarm && c.state === "running")
    .map((c) => c.name)
    .sort((a, b) => a.localeCompare(b)),
);

const fleetResourceNames = computed(() => {
  const names = new Set();
  if (dockerEnabled()) {
    runningContainerNames.value.forEach((name) => names.add(name));
  }
  if (kubernetesEnabled()) {
    k8sFleetNames.value.forEach((name) => names.add(name));
  }
  return [...names].sort((a, b) => a.localeCompare(b));
});

const selectedPatternNames = computed(() => {
  const val = activeUser.value?.allowed_containers || "";
  if (!val.trim() || val.trim() === ".*") return new Set();
  return new Set(
    val
      .split(",")
      .map((p) => p.trim())
      .filter(Boolean),
  );
});

const availableFleetNames = computed(() =>
  fleetResourceNames.value.filter((n) => !selectedPatternNames.value.has(n)),
);

const showFleetList = computed(
  () =>
    fleetResourceNames.value.length <= fleetInlineLimit || fleetExpanded.value,
);

const patternQuery = computed(() => {
  const val = activeUser.value?.allowed_containers || "";
  const segment = val.split(",").pop()?.trim() || "";
  return segment === ".*" ? "" : segment;
});

const filteredPatternSuggestions = computed(() => {
  const q = patternQuery.value.toLowerCase();
  const selected = new Set(
    (activeUser.value?.allowed_containers || "")
      .split(",")
      .map((p) => p.trim())
      .filter(Boolean),
  );
  let names = fleetResourceNames.value.filter((n) => !selected.has(n));
  if (q) {
    names = names.filter((n) => n.toLowerCase().includes(q));
  }
  return names.slice(0, 8);
});

const fetchRunningContainers = async () => {
  if (!dockerEnabled()) {
    fleetContainers.value = [];
    return;
  }
  try {
    const res = await apiFetch("/api/containers", {
      headers: { Authorization: `Bearer ${props.token}` },
    });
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
    const nsRes = await apiFetch("/api/namespaces", {
      headers: { Authorization: `Bearer ${props.token}` },
    });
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
          { headers: { Authorization: `Bearer ${props.token}` } },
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

const onPatternFocus = () => {
  clearTimeout(patternBlurTimer);
  patternSuggestionsOpen.value = true;
  fetchFleetResources();
};

const hidePatternSuggestions = () => {
  patternBlurTimer = setTimeout(() => {
    patternSuggestionsOpen.value = false;
  }, 150);
};

const applyPatternSuggestion = (name) => {
  const target = activeUser.value;
  const val = (target.allowed_containers || "").trim();
  const existing = val && val !== ".*"
    ? val.split(",").map((p) => p.trim()).filter(Boolean)
    : [];

  if (existing.includes(name)) return;

  const query = patternQuery.value;
  if (!existing.length) {
    target.allowed_containers = name;
    return;
  }

  const lastIdx = existing.length - 1;
  if (
    query &&
    existing[lastIdx].toLowerCase().includes(query.toLowerCase()) &&
    existing[lastIdx] !== name
  ) {
    existing[lastIdx] = name;
    target.allowed_containers = existing.join(", ");
    return;
  }

  target.allowed_containers = [...existing, name].join(", ");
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

const createUser = async () => {
  if (!newUser.value.username || !newUser.value.password) return;
  try {
    const formData = new FormData();
    formData.append("username", newUser.value.username);
    formData.append("password", newUser.value.password);
    formData.append("can_start", newUser.value.canStart ? "true" : "false");
    formData.append("can_stop", newUser.value.canStop ? "true" : "false");
    formData.append("can_restart", newUser.value.canRestart ? "true" : "false");
    formData.append("can_delete", newUser.value.canDelete ? "true" : "false");
    formData.append("can_shell", newUser.value.canShell ? "true" : "false");
    formData.append("can_view_system", newUser.value.canViewSystem ? "true" : "false");
    formData.append(
      "is_restricted_access",
      newUser.value.is_restricted ? "true" : "false",
    );
    formData.append(
      "allowed_containers",
      newUser.value.is_restricted ? newUser.value.allowed_containers : ".*",
    );

    const res = await apiFetch("/api/admin/users", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${props.token}`,
      },
      body: formData,
    });

    if (res.ok) {
      showToast("Success", "User created", "success");
      closeAllModals();
      newUser.value = {
        username: "",
        password: "",
        canStart: true,
        canStop: true,
        canRestart: true,
        canDelete: false,
        canShell: false,
  canViewSystem: false,
        is_restricted: false,
        allowed_containers: ".*",
      };
      fetchStaff();
    } else {
      const errorData = await res.json().catch(() => ({}));
      showToast(
        "Creation Failed",
        errorData.error || "Could not create user account",
        "error",
      );
    }
  } catch (err) {
    console.error(err);
    showToast("Error", "A network error occurred", "error");
  }
};

const toggleUserStatus = async (user) => {
  try {
    const formData = new FormData();
    formData.append("is_active", !user.is_active ? "true" : "false");

    const res = await apiFetch(`/api/admin/users/${user.id}/active`, {
      method: "PUT",
      headers: { Authorization: `Bearer ${props.token}` },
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

const confirmResetPassword = async () => {
  if (!resetPassword.value) {
    showToast("Warning", "Please enter a password", "warning");
    return;
  }
  if (!resetTargetUser.value) return;

  try {
    const formData = new FormData();
    formData.append("password", resetPassword.value);

    const res = await apiFetch(
      `/api/admin/users/${resetTargetUser.value.id}/password`,
      {
        method: "PUT",
        headers: { Authorization: `Bearer ${props.token}` },
        body: formData,
      },
    );

    if (res.ok) {
      showToast("Success", "Password reset successfully", "success");
      closeAllModals();
    } else {
      const errorData = await res.json().catch(() => ({}));
      showToast(
        "Error",
        errorData.error || "Failed to reset password",
        "error",
      );
    }
  } catch (err) {
    console.error(err);
    showToast("Error", "Network error", "error");
  }
};

const updatePermissions = async () => {
  try {
    const formData = new FormData();
    formData.append("can_start", editingUser.value.can_start ? "true" : "false");
    formData.append("can_stop", editingUser.value.can_stop ? "true" : "false");
    formData.append("can_restart", editingUser.value.can_restart ? "true" : "false");
    formData.append("can_delete", editingUser.value.can_delete ? "true" : "false");
    formData.append("can_shell", editingUser.value.can_shell ? "true" : "false");
    formData.append("can_view_system", editingUser.value.can_view_system ? "true" : "false");
    formData.append(
      "is_restricted_access",
      editingUser.value.is_restricted_access ? "true" : "false",
    );
    formData.append("allowed_containers", editingUser.value.allowed_containers);

    const res = await apiFetch(
      `/api/admin/users/${editingUser.value.id}/permissions`,
      {
        method: "PUT",
        headers: { Authorization: `Bearer ${props.token}` },
        body: formData,
      },
    );
    if (res.ok) {
      showToast("Success", "Permissions updated", "success");
      closeAllModals();
      fetchStaff();
    }
  } catch (err) {
    console.error(err);
  }
};

const openDeleteConfirm = (user) => {
  userToDelete.value = user;
  showDeleteModal.value = true;
};

const confirmDelete = async () => {
  if (!userToDelete.value) return;
  try {
    const res = await apiFetch(`/api/admin/users/${userToDelete.value.id}`, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${props.token}` },
    });
    if (res.ok) {
      showToast("Deleted", "User account removed", "success");
      fetchStaff();
      closeAllModals();
    }
  } catch (err) {
    console.error(err);
  }
};

const openCreateModal = () => {
  showCreateModal.value = true;
  fleetLoaded.value = false;
};
defineExpose({ openCreateModal });
onMounted(fetchStaff);
</script>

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

.you-badge {
  padding: 0.08rem 0.38rem;
  border-radius: 4px;
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.04em;
  background: rgba(var(--accent-rgb), 0.16);
  color: var(--accent);
}

.user-sub {
  font-size: 0.71rem;
  color: var(--text-mute);
}

.role-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.52rem;
  border-radius: 6px;
  font-size: 0.67rem;
  font-weight: 800;
  letter-spacing: 0.04em;
  border: 1px solid var(--border);
}

.role-badge.is-admin {
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.12);
  border-color: rgba(var(--accent-rgb), 0.3);
}

.role-badge.is-staff {
  color: var(--text-dim);
  background: var(--bg-subtle);
}

.perm-tier-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.55rem;
  border-radius: 6px;
  font-size: 0.67rem;
  font-weight: 800;
  letter-spacing: 0.04em;
  border: 1px solid var(--border);
}

.perm-tier-badge.tier-full {
  color: #fbbf24;
  background: rgba(245, 158, 11, 0.1);
  border-color: rgba(245, 158, 11, 0.32);
}

.perm-tier-badge.tier-operator {
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.1);
  border-color: rgba(var(--accent-rgb), 0.3);
}

.perm-tier-badge.tier-readonly {
  color: var(--text-dim);
  background: var(--bg-subtle);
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

.status-label,
.list-status-text {
  font-size: 0.7rem;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.status-label.is-active,
.list-status-text.is-active {
  color: #34d399;
}

.status-label.is-disabled,
.list-status-text.is-disabled {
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

.row-action-btn {
  width: 30px;
  height: 30px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  color: var(--text-dim);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.row-action-btn.mini {
  width: 26px;
  height: 26px;
}

.row-action-btn:hover:not(:disabled) {
  color: var(--text-main);
  border-color: var(--accent);
}

.row-action-btn.danger:hover:not(:disabled) {
  color: #f87171;
  border-color: rgba(248, 113, 113, 0.5);
}

.row-action-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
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

.mono {
  font-family: var(--font-mono);
}

.empty-state-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4rem 1rem;
  min-height: 260px;
}

.empty-state-content {
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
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
.empty-title {
  font-size: 1.25rem;
  font-weight: 800;
  color: var(--text-main);
  margin-bottom: 0.5rem;
}
.empty-text {
  font-size: 0.9rem;
  color: var(--text-mute);
  max-width: 280px;
  line-height: 1.6;
}

/* Premium Toggle Switch */
.premium-toggle {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  cursor: pointer;
  user-select: none;
  transition: all 0.2s;
}

.premium-toggle.disabled {
  cursor: not-allowed;
  opacity: 0.5;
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

.hint-text {
  font-size: 0.75rem;
  color: var(--text-mute);
  font-weight: 500;
}

/* Modal General */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.7);
  backdrop-filter: blur(10px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: 1.5rem;
  overflow-y: auto;
}

.modal-card {
  width: 100%;
  max-width: 650px;
  max-height: calc(100vh - 3rem);
  display: flex;
  flex-direction: column;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 24px;
  overflow: hidden;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.35);
}

.mini-modal {
  max-width: 400px;
  max-height: 90vh;
}

/* Header */
.modal-card-header {
  padding: 1.25rem 2rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.close-btn {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--bg-input);
  color: var(--text-dim);
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease, border-color 0.2s ease;
}

.close-btn svg {
  width: 18px;
  height: 18px;
}

.close-btn:hover {
  background: var(--bg-subtle);
  color: var(--text-main);
  border-color: var(--border-active);
}

.close-btn:active {
  transform: scale(0.96);
}

.header-content {
  display: flex;
  gap: 1.25rem;
  align-items: center;
}
.header-icon {
  width: 48px;
  height: 48px;
  background: var(--bg-subtle);
  color: var(--accent);
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.modal-title {
  font-size: 1.25rem;
  font-weight: 800;
  color: var(--text-main);
  margin: 0;
}
.modal-subtitle {
  font-size: 0.85rem;
  color: var(--text-mute);
  margin-top: 0.25rem;
}

/* Body */
.modal-card-body {
  padding: 1.75rem 2rem;
  overflow-y: auto;
  flex: 1;
  min-height: 0;
}
.form-grid.dual {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1.5rem;
  margin-bottom: 2rem;
}
.label-caps {
  display: block;
  font-family: var(--font-main);
  text-transform: uppercase;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  margin-bottom: 0.5rem;
}

.label-caps-inline {
  display: inline-block;
  margin-bottom: 0;
}

.perm-section {
  margin-bottom: 1.35rem;
}

.visibility-hint {
  margin: 0.35rem 0 0.75rem;
  font-size: 0.78rem;
  line-height: 1.45;
  color: var(--text-dim);
}

.perm-section:last-child {
  margin-bottom: 0;
}

.perm-section-compact {
  margin-top: 0.25rem;
}

.control-text {
  font-family: var(--font-main);
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-dim);
}

.premium-input {
  width: 100%;
  background: var(--bg-input);
  border: 2px solid var(--border);
  border-radius: 12px;
  padding: 0.75rem 1rem;
  font-family: var(--font-main);
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--text-main);
  transition: all 0.2s;
}
.premium-input:focus {
  outline: none;
  border-color: var(--accent);
}

/* Visibility Selection */
.access-toggle-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  background: var(--bg-input);
  padding: 0.4rem;
  border-radius: 16px;
  gap: 0.4rem;
}

.access-choice {
  border: none;
  background: transparent;
  padding: 0.65rem 0.75rem;
  border-radius: 12px;
  font-family: var(--font-main);
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-dim);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.6rem;
  transition: 0.2s;
}

.access-choice.active {
  background: var(--bg-card);
  color: var(--accent);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}
.access-choice .dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.pattern-box {
  margin-top: 1.25rem;
  padding: 1.25rem;
  background: var(--bg-subtle);
  border-radius: 16px;
  border: 1px dashed var(--border);
}

.pattern-input-wrap {
  position: relative;
}

.pattern-suggestions {
  position: absolute;
  top: calc(100% + 0.35rem);
  left: 0;
  right: 0;
  z-index: 20;
  margin: 0;
  padding: 0.35rem;
  list-style: none;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: 0 12px 28px -8px var(--shadow);
  max-height: 220px;
  overflow-y: auto;
}

.pattern-suggestion-btn {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.55rem 0.65rem;
  border: none;
  border-radius: 8px;
  background: transparent;
  font-family: var(--font-main);
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
  transition: background 0.15s ease;
}

.pattern-suggestion-btn:hover {
  background: var(--bg-subtle);
}

.suggestion-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--success);
  box-shadow: 0 0 6px rgba(var(--success-rgb), 0.45);
  flex-shrink: 0;
}

.pattern-fleet-head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
  margin-bottom: 0.45rem;
}

.pattern-fleet-count {
  font-family: var(--font-main);
  font-size: 0.62rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  color: var(--success);
  padding: 0.12rem 0.45rem;
  border-radius: 999px;
  background: rgba(var(--success-rgb), 0.1);
  border: 1px solid rgba(var(--success-rgb), 0.18);
}

.pattern-fleet-toggle {
  margin-left: auto;
  border: none;
  background: transparent;
  font-family: var(--font-main);
  color: var(--accent);
  font-size: 0.68rem;
  font-weight: 700;
  cursor: pointer;
  padding: 0.15rem 0.25rem;
}

.pattern-fleet-toggle:hover {
  text-decoration: underline;
}

.pattern-fleet-hint,
.pattern-fleet-empty,
.pattern-fleet-all-added {
  font-family: var(--font-main);
  font-size: 0.72rem;
  font-weight: 500;
  color: var(--text-mute);
  line-height: 1.4;
}

.pattern-fleet-hint {
  margin: 0 0 0.35rem;
}

.pattern-fleet-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}

.pattern-fleet-chips.scrollable {
  max-height: 5.5rem;
  overflow-y: auto;
  padding: 0.35rem;
  border-radius: 10px;
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.pattern-fleet-all-added {
  font-style: italic;
}

.pattern-fleet-chip {
  border: 1px solid rgba(var(--success-rgb), 0.22);
  background: rgba(var(--success-rgb), 0.08);
  color: var(--success);
  font-family: var(--font-main);
  font-size: 0.72rem;
  font-weight: 700;
  padding: 0.22rem 0.55rem;
  border-radius: 999px;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease;
}

.pattern-fleet-chip:hover {
  background: rgba(var(--success-rgb), 0.14);
  border-color: rgba(var(--success-rgb), 0.35);
}

.pattern-fleet-empty {
  margin: 0;
}

/* Rights Grid */
.modern-rights-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.45rem;
}

.right-card {
  cursor: pointer;
}

.right-card input {
  display: none;
}

.right-card-content {
  padding: 0.45rem 0.6rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.45rem;
  min-height: 0;
}

.right-label {
  font-family: var(--font-main);
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-dim);
}

.right-card.checked .right-label {
  color: var(--accent);
}

.right-card.checked .right-card-content {
  border-color: var(--accent);
  background: rgba(var(--accent-rgb), 0.05);
}

.custom-check {
  width: 14px;
  height: 14px;
  border-radius: 4px;
  border: 1.5px solid var(--border);
  flex-shrink: 0;
}

.right-card.checked .custom-check {
  background: var(--accent);
  border-color: var(--accent);
}

/* Footer */
.modal-card-footer {
  padding: 1.25rem 2rem;
  border-top: 1px solid var(--border);
  display: flex;
  gap: 1rem;
  justify-content: flex-end;
  flex-shrink: 0;
  background: var(--bg-card);
}
.btn-primary {
  background: var(--accent);
  color: white;
  border: none;
  padding: 0.8rem 1.5rem;
  border-radius: 12px;
  font-weight: 700;
  cursor: pointer;
}
.btn-secondary {
  background: var(--bg-subtle);
  color: var(--text-main);
  border: none;
  padding: 0.8rem 1.5rem;
  border-radius: 12px;
  font-weight: 700;
  cursor: pointer;
}
.btn-danger {
  background: var(--stop);
  color: white;
  border: none;
  padding: 0.8rem 1.5rem;
  border-radius: 12px;
  font-weight: 700;
  cursor: pointer;
}

/* Warning Icon */
.warning-icon-wrapper {
  width: 64px;
  height: 64px;
  background: rgba(239, 68, 68, 0.1);
  color: var(--stop);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.mini-avatar {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--accent-soft);
  color: var(--accent);
  border: 1px solid rgba(var(--accent-rgb), 0.15);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.8rem;
  font-weight: 800;
  flex-shrink: 0;
}

.user-name {
  font-weight: 800;
  color: var(--text-main);
}

.action-group {
  display: flex;
  gap: 0.5rem;
}

.perm-tags {
  display: flex;
  gap: 0.5rem;
}
.perm-tags span {
  padding: 0.2rem 0.6rem;
  border-radius: 6px;
  font-size: 0.7rem;
}

.perm-tags .tag-start {
  background: var(--success);
  color: white;
}
.perm-tags .tag-stop {
  background: var(--stop);
  color: white;
}
.perm-tags .tag-restart {
  background: var(--accent);
  color: white;
}
.perm-tags .tag-delete {
  background: var(--stop);
  color: white;
}

/* Transitions */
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
  .perm-tags {
    flex-wrap: wrap;
  }
}

@media (max-width: 480px) {
  .users-table tbody tr {
    padding: 0.85rem;
    margin-bottom: 0.85rem;
    border-radius: 12px;
  }
  .modal-card {
    padding: 1.25rem;
    border-radius: 20px;
  }
  .modal-title {
    font-size: 1.25rem;
  }
  .form-grid.dual {
    grid-template-columns: 1fr;
    gap: 1rem;
  }
  .modal-card-header, .modal-card-body, .modal-card-footer {
    padding: 1rem 1.25rem;
  }
  .modern-rights-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
.pattern-examples {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.75rem;
  background: rgba(255, 255, 255, 0.03);
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.05);
}

.example-item {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.tag {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  font-weight: 700;
  background: var(--accent-soft);
  color: var(--accent);
  padding: 0.15rem 0.4rem;
  border-radius: 6px;
  border: 1px solid rgba(var(--accent-rgb), 0.2);
  min-width: 80px;
  text-align: center;
}

.desc {
  font-family: var(--font-main);
  font-size: 0.72rem;
  color: var(--text-mute);
  font-weight: 500;
}
</style>
