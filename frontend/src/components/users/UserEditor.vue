<template>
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
</template>

<script setup>
import { ref, computed } from "vue";
import { showToast, dockerEnabled, kubernetesEnabled } from "../../utils/sharedState";
import { apiFetch } from "../../utils/apiFetch";

const { showCreateModal, closeAllModals, fetchStaff, envShellPermission, k8sFleetNames, fleetContainers, fetchFleetResources } = defineProps([
  "showCreateModal",
  "showPermissionsModal",
  "closeAllModals",
  "fleetLoaded",
  "fetchStaff",
  "envShellPermission",
  "k8sFleetNames",
  "fleetContainers",
  "fetchFleetResources",
]);
const editingUser = defineModel("editingUser");
const patternSuggestionsOpen = defineModel("patternSuggestionsOpen");
const fleetExpanded = defineModel("fleetExpanded");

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
  title: "View System Health, Docker storage and Swarm nodes",
  field: "can_view_system",
  createField: "canViewSystem",
};

const actionRights = computed(() => {
  if (!envShellPermission) {
    return [...baseActionRights, viewSystemRight];
  }
  return [
    ...baseActionRights,
    viewSystemRight,
    { key: "shell", label: "Shell", field: "can_shell", createField: "canShell" },
  ];
});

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

const activeUser = computed(() =>
  showCreateModal ? newUser.value : editingUser.value,
);
const isRestricted = computed(() =>
  showCreateModal
    ? newUser.value.is_restricted
    : editingUser.value.is_restricted_access,
);

const setRestricted = (val) => {
  if (showCreateModal) newUser.value.is_restricted = val;
  else editingUser.value.is_restricted_access = val;
  if (val) fetchFleetResources();
};
const fleetInlineLimit = 6;
let patternBlurTimer = null;

const runningContainerNames = computed(() =>
  fleetContainers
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
    k8sFleetNames.forEach((name) => names.add(name));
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
</script>

<style scoped src="./users.css"></style>

<style scoped>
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

/* Transitions */
.modal-bounce-enter-active {
  animation: bounce 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
}

@media (max-width: 480px) {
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
</style>
