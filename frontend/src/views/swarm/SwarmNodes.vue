<template>
  <div class="swarm-content-area">
    <div v-if="filteredNodes.length === 0" class="empty-state">
      <p>No Swarm nodes found.</p>
    </div>

    <div v-else-if="viewMode === 'table'" class="table-scroll">
      <table class="premium-table card-table">
        <thead>
          <tr>
            <th>Hostname</th>
            <th>Role</th>
            <th>Status</th>
            <th>Availability</th>
            <th>Engine</th>
            <th>CPUs / Memory</th>
            <th class="text-right">Manage</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="node in paginatedNodes" :key="node.id">
            <td data-label="Hostname" class="name-cell">
              <div class="container-title" :title="node.hostname">
                {{ node.hostname }}
                <span v-if="node.leader" class="leader-badge">Leader</span>
              </div>
              <button
                type="button"
                class="container-id id-copy-btn mono"
                @click="copyId(node.id, 'Node ID')"
                title="Copy node ID"
              >
                {{ node.id.substring(0, 12) }}
              </button>
            </td>
            <td data-label="Role">
              <span class="node-role-pill" :class="node.manager ? 'is-manager' : 'is-worker'">
                {{ node.role }}
              </span>
            </td>
            <td data-label="Status">
              <span class="node-state-pill" :class="node.state === 'ready' ? 'is-ready' : 'is-down'">
                {{ node.state }}
              </span>
            </td>
            <td data-label="Availability">
              <span class="avail-pill" :class="'avail-' + node.availability">
                {{ node.availability }}
              </span>
            </td>
            <td data-label="Engine" class="text-muted mono-text">
              {{ node.engine_version || '—' }}
            </td>
            <td data-label="CPUs / Memory" class="text-muted mono-text">
              {{ node.cpus }} CPUs / {{ formatMemory(node.memory) }}
            </td>
            <td data-label="Manage" class="text-right">
              <div class="availability-actions" v-if="isAdmin">
                <select
                  :value="node.availability"
                  @change="handleAvailabilityChange(node, $event.target.value)"
                  class="avail-select"
                >
                  <option value="active">Active</option>
                  <option value="pause">Pause</option>
                  <option value="drain">Drain</option>
                </select>
              </div>
              <span v-else class="text-muted">—</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Nodes Compact List View -->
    <div v-else class="compact-list-wrap">
      <div v-for="node in paginatedNodes" :key="'node-list-' + node.id" class="compact-list-row static-row">
        <div class="list-row-left">
          <span class="list-name">
            {{ node.hostname }}
            <span v-if="node.leader" class="leader-badge">Leader</span>
          </span>
          <span class="node-role-text" :class="node.manager ? 'is-manager' : 'is-worker'">
            {{ node.role }}
          </span>
          <span class="list-ports-meta mono">· Engine {{ node.engine_version || 'N/A' }}</span>
        </div>

        <div class="list-row-right">
          <span class="list-ports-meta mono">{{ node.cpus }} CPUs / {{ formatMemory(node.memory) }}</span>
          <span class="node-avail-text" :class="'avail-text-' + node.availability">
            {{ capitalize(node.availability) }}
          </span>
          <select
            v-if="isAdmin"
            :value="node.availability"
            @change="handleAvailabilityChange(node, $event.target.value)"
            class="avail-select compact"
            title="Change node availability"
          >
            <option value="active">Active</option>
            <option value="pause">Pause</option>
            <option value="drain">Drain</option>
          </select>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { formatMemory } from "../../composables/useSwarm";
import { sharedState, showToast } from "../../utils/sharedState";
import { copyId } from "./helpers";

const { filteredNodes, updateNodeAvailability, currentPage, pageSize } = defineProps([
  "filteredNodes",
  "viewMode",
  "updateNodeAvailability",
  "currentPage",
  "pageSize",
]);

const isAdmin = computed(() => {
  return sharedState.currentUser?.is_admin === true || sharedState.isAuthDisabled;
});

function capitalize(str) {
  if (!str) return '';
  return str.charAt(0).toUpperCase() + str.slice(1);
}

const paginatedNodes = computed(() => {
  const start = (currentPage - 1) * pageSize;
  return filteredNodes.slice(start, start + pageSize);
});

async function handleAvailabilityChange(node, newAvail) {
  try {
    await updateNodeAvailability(node.id, newAvail);
    showToast('Node Updated', `${node.hostname} availability set to ${newAvail}`, 'success');
  } catch (err) {
    showToast('Update Failed', err.message, 'error');
  }
}
</script>

<style scoped src="./swarm.css"></style>

<style scoped>
/* NODE & TASK BADGES / CELLS */
.node-role-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.52rem;
  border-radius: 5px;
  font-size: 0.66rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  border: 1px solid transparent;
}

.node-role-pill.is-manager {
  background: rgba(16, 185, 129, 0.12);
  border-color: rgba(16, 185, 129, 0.28);
  color: #10b981;
}

.node-role-pill.is-worker {
  background: rgba(14, 165, 233, 0.12);
  border-color: rgba(56, 189, 248, 0.25);
  color: #38bdf8;
}

.node-state-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.55rem;
  border-radius: 6px;
  font-size: 0.72rem;
  font-weight: 700;
}

.node-state-pill.is-ready {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
}

.node-state-pill.is-down {
  background: rgba(var(--error-rgb), 0.14);
  color: var(--error);
}

.node-role-text {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.node-role-text.is-manager {
  color: #10b981;
}

.node-role-text.is-worker {
  color: #38bdf8;
}

.node-avail-text {
  font-size: 0.76rem;
  font-weight: 700;
}

.node-avail-text.avail-text-active {
  color: #10b981;
}

.node-avail-text.avail-text-pause,
.node-avail-text.avail-text-drain {
  color: #f59e0b;
}

.leader-badge {
  font-size: 0.65rem;
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
  background: #f59e0b;
  color: #000;
  font-weight: 800;
  margin-left: 0.35rem;
  display: inline-block;
}

.avail-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem 0.55rem;
  border-radius: 99px;
  font-size: 0.72rem;
  font-weight: 800;
  text-transform: capitalize;
}

.avail-active { background: rgba(var(--success-rgb), 0.15); color: var(--success); }
.avail-pause { background: rgba(245, 158, 11, 0.15); color: #f59e0b; }
.avail-drain { background: rgba(var(--error-rgb), 0.15); color: var(--error); }

.avail-select {
  padding: 0.3rem 0.6rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  border-radius: var(--radius-sm, 4px);
  font-size: 0.8rem;
  font-weight: 600;
}

.avail-select.compact {
  padding: 0.18rem 0.45rem;
  font-size: 0.72rem;
}
</style>
