<template>
  <div class="swarm-content-area">
    <div v-if="filteredServices.length === 0" class="empty-state">
      <p>No Swarm services found.</p>
    </div>

    <!-- Services Table View -->
    <div v-else-if="viewMode === 'table'" class="table-scroll">
      <table class="premium-table card-table">
        <thead>
          <tr>
            <th style="min-width: 190px;">Service</th>
            <th>Image</th>
            <th>Mode</th>
            <th>Replicas</th>
            <th>Ports</th>
            <th>Created</th>
            <th class="text-right" style="min-width: 150px;">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="svc in paginatedServices"
            :key="svc.id"
            class="clickable-row"
            @click="goToServiceDetail(svc.id)"
          >
            <td data-label="Service">
              <div class="name-cell-flex">
                <div class="container-avatar" :class="serviceHealthClass(svc)">
                  <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                    <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                    <polyline points="2 17 12 22 22 17"></polyline>
                    <polyline points="2 12 12 17 22 12"></polyline>
                  </svg>
                </div>
                <div class="name-main">
                  <router-link
                    :to="`/swarm/services/${encodeURIComponent(svc.id)}`"
                    class="service-link"
                    @click.stop
                  >
                    <span class="container-title" :title="svc.name">{{ svc.name }}</span>
                  </router-link>
                  <button
                    type="button"
                    class="container-id id-copy-btn mono"
                    @click.stop="copyId(svc.id, 'Service ID')"
                    title="Copy service ID"
                  >
                    {{ svc.id.substring(0, 12) }}
                  </button>
                </div>
              </div>
            </td>
            <td data-label="Image">
              <div class="image-cell-inline" :title="svc.image">
                <span class="image-name mono">{{ splitImageRef(svc.image).repo }}</span>
                <span v-if="splitImageRef(svc.image).tag" class="image-tag-pill mono">
                  {{ splitImageRef(svc.image).tag }}
                </span>
              </div>
            </td>
            <td data-label="Mode">
              <span class="mode-badge" :class="svc.mode === 'global' ? 'is-global' : 'is-replicated'">
                {{ svc.mode }}
              </span>
            </td>
            <td data-label="Replicas" @click.stop>
              <div class="replicas-cell-flex">
                <button
                  v-if="svc.mode === 'replicated' && canRestart"
                  type="button"
                  class="step-mini-btn"
                  :disabled="svc.replicas <= 0 || quickScaleLoadingId === svc.id"
                  @click="quickScale(svc, -1)"
                  title="Scale down by 1"
                >
                  −
                </button>
                <span class="replica-inline">
                  <span class="replica-dot" :class="serviceHealthClass(svc)"></span>
                  <strong class="mono">{{ svc.running }} / {{ svc.mode === 'global' ? svc.running : svc.replicas }}</strong>
                </span>
                <button
                  v-if="svc.mode === 'replicated' && canRestart"
                  type="button"
                  class="step-mini-btn"
                  :disabled="quickScaleLoadingId === svc.id"
                  @click="quickScale(svc, 1)"
                  title="Scale up by 1"
                >
                  +
                </button>
              </div>
            </td>
            <td data-label="Ports">
              <span v-if="svc.ports && svc.ports.length > 0" class="ports-badge">
                {{ svc.ports.join(', ') }}
              </span>
              <span v-else class="text-muted mono">—</span>
            </td>
            <td data-label="Created" class="date-cell">
              <span class="date-label mono">{{ formatSwarmDate(svc.created_at) }}</span>
            </td>
            <td data-label="Actions" class="text-right action-cell" @click.stop>
              <div class="action-group justify-end">
                <div class="action-cluster clean">
                  <button
                    v-if="svc.mode === 'replicated' && canRestart"
                    class="icon-btn scale-btn"
                    @click="openScaleModal(svc)"
                    data-tooltip="Set replica count"
                    type="button"
                  >
                    <AppIcon name="refresh" :size="14" :stroke-width="2.2" />
                  </button>
                  <button
                    class="icon-btn tasks-btn"
                    @click="viewServiceTasks(svc.name)"
                    data-tooltip="View tasks"
                    type="button"
                  >
                    <AppIcon name="containers" :size="14" />
                  </button>
                  <button
                    class="icon-btn logs-btn"
                    @click="viewServiceLogs(svc.id, svc.name)"
                    data-tooltip="Service logs"
                    type="button"
                  >
                    <AppIcon name="logsBubble" :size="14" />
                  </button>
                  <span v-if="canDelete" class="action-divider"></span>
                  <button
                    v-if="canDelete"
                    class="icon-btn delete-btn"
                    @click="confirmDeleteService(svc)"
                    data-tooltip="Delete service"
                    type="button"
                  >
                    <AppIcon name="trash" :size="14" />
                  </button>
                </div>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Services Compact List View -->
    <div v-else class="compact-list-wrap">
      <div
        v-for="svc in paginatedServices"
        :key="'svc-list-' + svc.id"
        class="compact-list-row"
        @click="goToServiceDetail(svc.id)"
      >
        <div class="list-row-left">
          <span class="list-dot" :class="serviceHealthClass(svc)"></span>
          <router-link
            :to="`/swarm/services/${encodeURIComponent(svc.id)}`"
            class="service-link"
            @click.stop
          >
            <span class="list-name">{{ svc.name }}</span>
          </router-link>
          <span class="list-image-plain mono" :title="svc.image">{{ svc.image }}</span>
          <span class="mode-badge" :class="svc.mode === 'global' ? 'is-global' : 'is-replicated'">
            {{ svc.mode }}
          </span>
        </div>

        <div class="list-row-right" @click.stop>
          <span class="list-ports-meta mono">
            {{ svc.ports && svc.ports.length ? svc.ports.join(', ') : '—' }}
          </span>
          <strong class="list-replicas-label mono">
            {{ svc.running }}/{{ svc.mode === 'global' ? svc.running : svc.replicas }} replicas
          </strong>
          <div v-if="svc.mode === 'replicated' && canRestart" class="scale-steppers">
            <button
              type="button"
              class="step-mini-btn"
              :disabled="svc.replicas <= 0 || quickScaleLoadingId === svc.id"
              @click="quickScale(svc, -1)"
              title="Scale down by 1"
            >
              −
            </button>
            <button
              type="button"
              class="step-mini-btn"
              :disabled="quickScaleLoadingId === svc.id"
              @click="quickScale(svc, 1)"
              title="Scale up by 1"
            >
              +
            </button>
          </div>
          <button
            type="button"
            class="list-logs-btn"
            @click="viewServiceLogs(svc.id, svc.name)"
          >
            Logs
          </button>
          <button
            type="button"
            class="icon-btn list-icon-btn tasks-btn"
            @click="viewServiceTasks(svc.name)"
            data-tooltip="View tasks"
          >
            <AppIcon name="containers" :size="13" />
          </button>
          <button
            v-if="canDelete"
            type="button"
            class="icon-btn list-icon-btn delete-btn"
            @click="confirmDeleteService(svc)"
            data-tooltip="Delete service"
          >
            <AppIcon name="trash" :size="13" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import AppIcon from "../../components/AppIcon.vue";
import { formatSwarmDate } from "../../composables/useSwarm";
import { sharedState, showToast, userCanRestart, userCanDelete, splitImageRef } from "../../utils/sharedState";
import { copyId } from "./helpers";

const { filteredServices, deleteService, scaleService, pageSize } = defineProps([
  "filteredServices",
  "viewMode",
  "deleteService",
  "scaleService",
  "pageSize",
]);
const activeTab = defineModel("activeTab");
const searchFilter = defineModel("searchFilter");
const currentPage = defineModel("currentPage");
const scalingService = defineModel("scalingService");
const targetReplicas = defineModel("targetReplicas");
const router = useRouter();

const quickScaleLoadingId = ref(null);

const canRestart = computed(() => {
  return userCanRestart(sharedState.currentUser);
});

const canDelete = computed(() => {
  return userCanDelete(sharedState.currentUser);
});

function serviceHealthClass(svc) {
  if (svc.running > 0 && (svc.mode === 'global' || svc.running >= svc.replicas)) {
    return 'running';
  }
  if (svc.running > 0) return 'partial';
  return 'stopped';
}

function goToServiceDetail(serviceId) {
  router.push(`/swarm/services/${encodeURIComponent(serviceId)}`);
}

async function quickScale(svc, delta) {
  if (quickScaleLoadingId.value === svc.id) return;
  const next = Math.max(0, (svc.replicas || 0) + delta);
  if (next === svc.replicas) return;
  quickScaleLoadingId.value = svc.id;
  try {
    await scaleService(svc.id, next);
    showToast('Scaled', `${svc.name} replicas set to ${next}`, 'success');
  } catch (err) {
    showToast('Scale Failed', err.message, 'error');
  } finally {
    quickScaleLoadingId.value = null;
  }
}

const paginatedServices = computed(() => {
  const start = (currentPage.value - 1) * pageSize;
  return filteredServices.slice(start, start + pageSize);
});

function openScaleModal(svc) {
  scalingService.value = svc;
  targetReplicas.value = svc.replicas;
}

async function confirmDeleteService(svc) {
  if (!confirm(`Are you sure you want to delete Swarm service "${svc.name}"?`)) {
    return;
  }
  try {
    await deleteService(svc.id);
    showToast('Service Deleted', `Deleted service ${svc.name}`, 'success');
  } catch (err) {
    showToast('Delete Failed', err.message, 'error');
  }
}

function viewServiceTasks(serviceName) {
  activeTab.value = 'tasks';
  searchFilter.value = serviceName;
  currentPage.value = 1;
}

function viewServiceLogs(serviceId) {
  router.push({ path: '/logs', query: { s: serviceId } });
}
</script>

<style scoped src="./swarm.css"></style>

<style scoped>
/* Table cells matching ContainerTable.vue */
.name-cell-flex {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  min-width: 0;
}

.container-avatar {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.container-avatar.running {
  background: rgba(14, 165, 233, 0.12);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.25);
}

.container-avatar.partial {
  background: rgba(245, 158, 11, 0.12);
  color: #f59e0b;
  border-color: rgba(245, 158, 11, 0.3);
}

.container-avatar.stopped {
  background: var(--bg-subtle);
  color: var(--text-mute);
}

.name-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.image-cell-inline {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.42rem;
  min-width: 0;
}

.image-name {
  font-weight: 700;
  font-size: 0.82rem;
  color: var(--text-main);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 190px;
}

.image-tag-pill {
  font-size: 0.68rem;
  font-weight: 600;
  padding: 0.12rem 0.45rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  white-space: nowrap;
}

/* MODE & REPLICAS CELLS */
.mode-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.5rem;
  border-radius: 5px;
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  border: 1px solid transparent;
}

.mode-badge.is-replicated {
  background: rgba(14, 165, 233, 0.12);
  border-color: rgba(56, 189, 248, 0.25);
  color: #38bdf8;
}

.mode-badge.is-global {
  background: rgba(20, 184, 166, 0.12);
  border-color: rgba(45, 212, 191, 0.25);
  color: #2dd4bf;
}

.replicas-cell-flex {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.15rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
}

.step-mini-btn {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.9rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.step-mini-btn:hover:not(:disabled) {
  background: var(--bg-card);
  color: var(--text-main);
}

.step-mini-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.replica-inline {
  display: inline-flex;
  align-items: center;
  gap: 0.42rem;
  font-size: 0.82rem;
  white-space: nowrap;
  color: var(--text-main);
  font-variant-numeric: tabular-nums;
}

.replica-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.replica-dot.running {
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.replica-dot.partial {
  background: #f59e0b;
}

.replica-dot.stopped {
  background: var(--error);
}

.scale-steppers {
  display: inline-flex;
  align-items: center;
  gap: 0.2rem;
}

.step-mini-btn {
  width: 21px;
  height: 21px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.82rem;
  font-weight: 700;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.step-mini-btn:hover:not(:disabled) {
  border-color: var(--border-active);
  color: var(--text-main);
  background: var(--bg-subtle);
}

.step-mini-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.ports-badge {
  display: inline-block;
  font-family: var(--font-mono);
  font-size: 0.72rem;
  padding: 0.16rem 0.48rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-dim);
  white-space: nowrap;
}

.action-cluster.clean {
  background: transparent;
  border: none;
  padding: 0;
  gap: 0.25rem;
  align-items: center;
}

.action-cluster.clean .icon-btn {
  width: 28px;
  height: 28px;
  background: transparent;
}

.action-cluster.clean .icon-btn:hover {
  background: var(--bg-input);
}

.action-divider {
  width: 1px;
  height: 16px;
  background: var(--border);
  margin: 0 0.18rem;
}

.list-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.list-dot.running {
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.list-dot.partial {
  background: #f59e0b;
}

.list-dot.failed {
  background: #f43f5e;
}

.list-dot.stopped {
  background: var(--text-mute);
}

.list-image-plain {
  font-size: 0.75rem;
  color: var(--text-mute);
  max-width: 280px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.list-replicas-label {
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--text-main);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.list-logs-btn {
  padding: 0.22rem 0.58rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.list-logs-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
}

.icon-btn.list-icon-btn {
  width: 26px;
  height: 26px;
  border-radius: 6px;
  background: transparent;
}

.icon-btn.list-icon-btn:hover {
  background: var(--bg-input);
}

/* Action group styling matching Kubernetes & ContainerTable */
.action-cell {
  white-space: nowrap;
}

.action-group {
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.action-cluster {
  display: flex;
  gap: 0.35rem;
  padding: 0.25rem;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle, var(--border));
}

.icon-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: var(--bg-input);
  color: var(--text-dim);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s ease;
}

.icon-btn:hover {
  transform: translateY(-1px);
  color: var(--text-main);
  border-color: var(--border);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.08);
}

.icon-btn.delete-btn:hover {
  color: var(--error);
  background: rgba(var(--error-rgb), 0.12);
  border-color: rgba(var(--error-rgb), 0.3);
}

.icon-btn.scale-btn:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.3);
}

.icon-btn.logs-btn:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.3);
}
.justify-end { justify-content: flex-end; }

.clickable-row {
  cursor: pointer;
}

.service-link {
  text-decoration: none;
  color: inherit;
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}
</style>
