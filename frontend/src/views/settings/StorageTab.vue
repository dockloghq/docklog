<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header">
      <h2>Docker Storage</h2>
      <p class="panel-subtitle">Inspect Docker disk usage across images, containers, volumes, and build cache{{ canManageStorage ? ", and reclaim unused space" : "" }}.</p>
    </div>

    <div v-if="deleteTurnedOff" class="storage-alert info">
      Delete and prune are turned off on this server, also for administrators. To use them, set
      <code>ALLOW_DELETE=true</code> for the DockLog container and recreate it.
    </div>
    <div v-if="dockerDfError" class="storage-alert error">
      {{ dockerDfError }}
    </div>
    <div v-if="dockerPruneResult" class="storage-alert success">
      {{ dockerPruneResult }}
    </div>

    <div v-if="dockerDfLoading && !dockerDf" class="storage-loading">
      {{ dockerDfSlow ? 'Docker is still measuring. This can take a few minutes on a server with many images or volumes...' : 'Loading Docker storage usage...' }}
    </div>
    <button v-else-if="!dockerDf" type="button" class="btn-secondary-sm" @click="loadDockerDf(true)">Try again</button>

    <template v-else-if="dockerDf">
      <div class="storage-summary-grid">
        <div class="storage-stat-card">
          <span class="storage-stat-label">TOTAL USED</span>
          <span class="storage-stat-val mono">{{ formatStorageBytes(dockerDf.total_size) }}</span>
        </div>
        <div class="storage-stat-card">
          <span class="storage-stat-label">RECLAIMABLE</span>
          <span class="storage-stat-val mono accent">{{ formatStorageBytes(totalReclaimableBytes) }}</span>
        </div>
      </div>

      <div class="storage-header-actions" style="margin-bottom: 0.85rem; justify-content: flex-end;">
        <span v-if="dockerDf.measured_at" class="storage-measured">
          Measured {{ new Date(dockerDf.measured_at).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) }}
        </span>
        <button type="button" class="btn-secondary-sm" :disabled="dockerDfLoading" @click="loadDockerDf(true)">
          {{ dockerDfSlow ? 'Measuring again...' : dockerDfLoading ? 'Refreshing...' : 'Refresh' }}
        </button>
        <button
          v-if="canManageStorage && selectedPruneTargets.length > 0"
          type="button"
          class="btn-secondary-sm"
          :disabled="!!dockerPruneBusy"
          @click="requestPrune('selected')"
        >
          Prune Selected ({{ selectedPruneTargets.length }})
        </button>
        <button
          v-if="canManageStorage"
          type="button"
          class="btn-danger-sm"
          :disabled="!!dockerPruneBusy || !dockerDf || reclaimableWithoutVolumes <= 0"
          @click="requestPrune('all')"
        >
          {{ dockerPruneBusy === 'all' ? 'Pruning...' : 'Prune Unused (Keeps Volumes)' }}
        </button>
      </div>

      <div v-if="(dockerDf.total_size || 0) > 0" class="storage-breakdown-bar" title="Storage breakdown by category">
        <div
          v-for="item in dockerStorageItems"
          :key="`bar-${item.key}`"
          class="storage-breakdown-seg"
          :class="`seg-${item.key}`"
          :style="{ width: `${Math.max(item.size > 0 ? 2 : 0, (item.size / dockerDf.total_size) * 100)}%` }"
          :title="`${item.label}: ${formatStorageBytes(item.size)}`"
        ></div>
      </div>

      <div v-if="canManageStorage" class="storage-presets-bar">
        <label class="storage-option-toggle">
          <input type="checkbox" v-model="includeUnusedImages" :disabled="!!dockerPruneBusy" />
          <span>Include all unused images (not just dangling)</span>
        </label>
        <div class="storage-preset-btns">
          <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('safe')">
            Safe Cleanup (No Volumes)
          </button>
          <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('images')">
            Images Only
          </button>
          <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('volumes')">
            Volumes Only
          </button>
          <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('networks')">
            Unused Networks
          </button>
        </div>
      </div>

      <div class="storage-rows">
        <div v-for="item in dockerStorageItems" :key="item.key" class="storage-row">
          <label v-if="canManageStorage" class="storage-check-wrap">
            <input
              type="checkbox"
              :value="item.key"
              v-model="selectedPruneTargets"
              :disabled="item.reclaimable <= 0 || !!dockerPruneBusy"
            />
          </label>
          <span class="storage-dot" :class="`seg-${item.key}`"></span>
          <div class="storage-row-info">
            <div class="storage-row-title">{{ item.label }}</div>
            <div class="storage-row-meta mono">{{ item.meta }}</div>
          </div>
          <div class="storage-row-metrics mono">
            <div class="storage-row-size">{{ formatStorageBytes(item.size) }}</div>
            <div class="storage-row-reclaim">Reclaimable: {{ formatStorageBytes(item.reclaimable) }}</div>
          </div>
          <button
            v-if="canManageStorage"
            type="button"
            class="btn-secondary-sm"
            :disabled="!!dockerPruneBusy || item.reclaimable <= 0"
            @click="requestPrune(item.key)"
          >
            {{ dockerPruneBusy === item.key ? 'Pruning...' : 'Prune' }}
          </button>
        </div>
      </div>

      <div v-if="canManageStorage && pruneHistory.length > 0" class="storage-history-card">
        <div class="storage-history-head">
          <span>RECENT CLEANUPS</span>
          <button type="button" class="col-reset-btn" @click="clearPruneHistory">Clear</button>
        </div>
        <div v-for="(entry, idx) in pruneHistory" :key="idx" class="storage-history-row mono">
          <span class="storage-history-target">{{ entry.target }}</span>
          <span class="storage-history-reclaimed">+{{ formatStorageBytes(entry.reclaimed) }}</span>
          <span class="storage-history-time">{{ entry.time }}</span>
        </div>
      </div>

      <div class="explorer-card">
        <div class="explorer-header">
          <div class="explorer-tabs">
            <button
              type="button"
              class="explorer-tab-btn"
              :class="{ active: explorerTab === 'images' }"
              @click="explorerTab = 'images'"
            >
              Images ({{ dockerResources.images.length }})
            </button>
            <button
              type="button"
              class="explorer-tab-btn"
              :class="{ active: explorerTab === 'volumes' }"
              @click="explorerTab = 'volumes'"
            >
              Volumes ({{ dockerResources.volumes.length }})
            </button>
            <button
              type="button"
              class="explorer-tab-btn"
              :class="{ active: explorerTab === 'networks' }"
              @click="explorerTab = 'networks'"
            >
              Networks ({{ dockerResources.networks.length }})
            </button>
          </div>
          <input
            v-model="explorerQuery"
            type="text"
            class="explorer-search"
            placeholder="Filter..."
          />
        </div>

        <div v-if="explorerLoading" class="storage-loading">Loading resources...</div>
        <div v-else-if="filteredExplorerItems.length === 0" class="storage-loading">No matching items.</div>
        <div v-else class="explorer-list">
          <div v-for="item in filteredExplorerItems" :key="item.key" class="explorer-row">
            <div class="explorer-row-main">
              <div class="explorer-row-title mono">{{ item.title }}</div>
              <div class="explorer-row-sub mono">{{ item.subtitle }}</div>
            </div>
            <div v-if="item.size !== null" class="explorer-row-size mono">
              {{ formatStorageBytes(item.size) }}
            </div>
            <button
              v-if="canManageStorage"
              type="button"
              class="btn-danger-sm"
              :disabled="item.locked || deletingResourceId === item.deleteId"
              @click="requestDeleteResource(explorerTab, item.deleteId, item.title)"
            >
              {{ deletingResourceId === item.deleteId ? 'Deleting...' : 'Delete' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Delete Resource Confirmation Modal -->
      <Teleport to="body">
        <div v-if="pendingDeleteResource" class="storage-modal-backdrop" @click.self="pendingDeleteResource = null">
          <div class="storage-modal">
            <h3>Confirm Delete</h3>
            <p class="storage-modal-desc">
              Permanently delete {{ pendingDeleteResource.typeLabel }}
              <strong class="mono">{{ pendingDeleteResource.title }}</strong>?
            </p>
            <div class="storage-modal-actions">
              <button type="button" class="btn-secondary-sm" @click="pendingDeleteResource = null">Cancel</button>
              <button type="button" class="btn-danger-sm" @click="confirmDeleteResource">Confirm Delete</button>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- Prune Confirmation Modal -->
      <Teleport to="body">
        <div v-if="pendingPruneTarget" class="storage-modal-backdrop" @click.self="pendingPruneTarget = ''">
          <div class="storage-modal">
            <h3>Confirm Docker Prune</h3>
            <p class="storage-modal-desc">
              This will permanently remove unused
              <strong>{{ pendingPruneLabel }}</strong>
              (reclaimable: up to <strong class="mono">{{ formatStorageBytes(pendingPruneReclaimable) }}</strong>).
            </p>
            <div class="storage-modal-actions">
              <button type="button" class="btn-secondary-sm" @click="pendingPruneTarget = ''">Cancel</button>
              <button type="button" class="btn-danger-sm" @click="confirmPrune">Confirm Prune</button>
            </div>
          </div>
        </div>
      </Teleport>
    </template>
  </section>
</template>

<script setup>
import { ref, computed } from "vue";
import { apiFetch } from "../../utils/apiFetch";
import { sharedState, userIsAdmin } from "../../utils/sharedState";

const { dockerDf, loadDockerDf, dockerResources, loadDockerResources } = defineProps([
  "canManageStorage",
  "dockerDfLoading",
  "dockerDf",
  "dockerDfSlow",
  "loadDockerDf",
  "dockerResources",
  "explorerLoading",
  "loadDockerResources",
]);
const dockerDfError = defineModel("dockerDfError");

// Only administrators can act on it; staff may simply lack the permission.
const deleteTurnedOff = computed(() => userIsAdmin(sharedState.currentUser) && !sharedState.envDeletePermission);

const dockerPruneBusy = ref('');
const dockerPruneResult = ref('');
const selectedPruneTargets = ref([]);
const pendingPruneTarget = ref('');
const includeUnusedImages = ref(false);
const PRUNE_HISTORY_KEY = 'docklog_docker_prune_history_v1';

function loadPruneHistory() {
  try {
    const raw = localStorage.getItem(PRUNE_HISTORY_KEY);
    return raw ? JSON.parse(raw) : [];
  } catch {
    return [];
  }
}

const pruneHistory = ref(loadPruneHistory());

function recordPruneHistory(targetLabel, reclaimed) {
  const next = [
    {
      target: targetLabel,
      reclaimed: Number(reclaimed || 0),
      time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
    },
    ...pruneHistory.value,
  ].slice(0, 5);
  pruneHistory.value = next;
  try {
    localStorage.setItem(PRUNE_HISTORY_KEY, JSON.stringify(next));
  } catch {
    // ignore storage errors
  }
}

function clearPruneHistory() {
  pruneHistory.value = [];
  try {
    localStorage.removeItem(PRUNE_HISTORY_KEY);
  } catch {
    // ignore storage errors
  }
}

// What Docker really removes, which is less than what it counts as reclaimable.
const PRUNE_LABELS = {
  images: () => (includeUnusedImages.value ? 'Images Without a Container' : 'Untagged Images'),
  volumes: () => 'Anonymous Volumes (named volumes are kept)',
  containers: () => 'Stopped Containers',
};

const pendingPruneLabel = computed(() => {
  if (['all', 'safe'].includes(pendingPruneTarget.value)) {
    return `Stopped Containers, ${PRUNE_LABELS.images()} & Build Cache (all volumes are kept)`;
  }
  if (pendingPruneTarget.value === 'networks') return 'Unused Docker Networks';
  if (pendingPruneTarget.value === 'selected') {
    return dockerStorageItems.value
      .filter((i) => selectedPruneTargets.value.includes(i.key))
      .map((i) => PRUNE_LABELS[i.key]?.() || i.label)
      .join(', ');
  }
  const found = dockerStorageItems.value.find((i) => i.key === pendingPruneTarget.value);
  return PRUNE_LABELS[pendingPruneTarget.value]?.() || found?.label || pendingPruneTarget.value;
});

const totalReclaimableBytes = computed(() => {
  const raw = Number(dockerDf?.reclaimable_bytes || 0);
  if (raw > 0) return raw;
  return dockerStorageItems.value.reduce((sum, i) => sum + i.reclaimable, 0);
});

const reclaimableWithoutVolumes = computed(() =>
  dockerStorageItems.value
    .filter((i) => i.key !== 'volumes')
    .reduce((sum, i) => sum + i.reclaimable, 0),
);

const pendingPruneReclaimable = computed(() => {
  if (['all', 'safe'].includes(pendingPruneTarget.value)) return reclaimableWithoutVolumes.value;
  if (pendingPruneTarget.value === 'networks') return 0;
  if (pendingPruneTarget.value === 'selected') {
    return dockerStorageItems.value
      .filter((i) => selectedPruneTargets.value.includes(i.key))
      .reduce((sum, i) => sum + i.reclaimable, 0);
  }
  const found = dockerStorageItems.value.find((i) => i.key === pendingPruneTarget.value);
  return found ? found.reclaimable : 0;
});

function requestPrune(target) {
  pendingPruneTarget.value = target;
}

async function confirmPrune() {
  const target = pendingPruneTarget.value;
  pendingPruneTarget.value = '';
  if (!target) return;
  if (target === 'selected' || target === 'safe') {
    const targets = target === 'safe' ? ['containers', 'images', 'build_cache'] : [...selectedPruneTargets.value];
    if (target === 'selected') selectedPruneTargets.value = [];
    let totalReclaimed = 0;
    dockerPruneBusy.value = target;
    dockerDfError.value = '';
    dockerPruneResult.value = '';
    try {
      for (const t of targets) {
        const res = await apiFetch('/api/system/docker-prune', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ target: t, include_unused_images: includeUnusedImages.value }),
        });
        if (!res.ok) {
          const err = await res.json().catch(() => ({}));
          throw new Error(err.error || `Prune failed for ${t} (${res.status})`);
        }
        const data = await res.json();
        totalReclaimed += Number(data.reclaimed_bytes || 0);
      }
      dockerPruneResult.value = `Reclaimed ${formatStorageBytes(totalReclaimed)}.`;
      recordPruneHistory(target === 'safe' ? 'Safe Cleanup' : targets.join(', '), totalReclaimed);
      loadDockerDf(true); // may take minutes, so the buttons do not wait for it
    } catch (e) {
      dockerDfError.value = e?.message || 'Failed to prune selected Docker storage.';
    } finally {
      dockerPruneBusy.value = '';
    }
    return;
  }
  await pruneDockerStorage(target);
}

function formatStorageBytes(bytes) {
  const b = Number(bytes) || 0;
  if (b <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(1024)));
  const val = b / Math.pow(1024, idx);
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(val >= 10 ? 1 : 2)} ${units[idx]}`;
}

const dockerStorageItems = computed(() => {
  const df = dockerDf;
  if (!df) return [];
  const make = (key, label, obj, metaFn) => ({
    key,
    label,
    size: Number(obj?.size || 0),
    reclaimable: Number(obj?.reclaimable || 0),
    meta: metaFn(obj || {}),
  });
  return [
    make('images', 'Images', df.images, (o) => `${o.total || 0} total · ${o.active || 0} active`),
    make('containers', 'Containers', df.containers, (o) => `${o.total || 0} total · ${o.active || 0} running`),
    make('volumes', 'Volumes', df.volumes, (o) => `${o.total || 0} total · ${o.active || 0} active`),
    make('build_cache', 'Build Cache', df.build_cache, (o) => `${o.total || 0} entries`),
  ];
});
const explorerTab = ref('images');
const explorerQuery = ref('');
const deletingResourceId = ref('');
const pendingDeleteResource = ref(null);

function requestDeleteResource(type, id, title) {
  const typeLabel = type === 'images' ? 'image' : type === 'volumes' ? 'volume' : 'network';
  pendingDeleteResource.value = { type, id, title, typeLabel };
}

async function confirmDeleteResource() {
  const target = pendingDeleteResource.value;
  pendingDeleteResource.value = null;
  if (!target) return;
  await deleteDockerResource(target.type, target.id);
}

const filteredExplorerItems = computed(() => {
  const q = explorerQuery.value.trim().toLowerCase();
  if (explorerTab.value === 'images') {
    return dockerResources.images
      .map((img) => ({
        key: img.id,
        deleteId: img.id,
        title: (img.tags && img.tags[0]) || '<none>:<none>',
        subtitle: `${img.short_id}${img.tags && img.tags.length > 1 ? ` (+${img.tags.length - 1} tags)` : ''}`,
        size: img.size,
        locked: false,
      }))
      .filter((i) => !q || i.title.toLowerCase().includes(q) || i.subtitle.toLowerCase().includes(q));
  }
  if (explorerTab.value === 'volumes') {
    return dockerResources.volumes
      .map((v) => ({
        key: v.name,
        deleteId: v.name,
        title: v.name,
        subtitle: `${v.driver} · ${v.mountpoint}`,
        size: null,
        locked: false,
      }))
      .filter((i) => !q || i.title.toLowerCase().includes(q) || i.subtitle.toLowerCase().includes(q));
  }
  return dockerResources.networks
    .map((n) => ({
      key: n.id,
      deleteId: n.id,
      title: n.name,
      subtitle: `${n.driver} · ${n.scope} · ${n.short_id}`,
      size: null,
      locked: ['bridge', 'host', 'none'].includes(n.name),
    }))
    .filter((i) => !q || i.title.toLowerCase().includes(q) || i.subtitle.toLowerCase().includes(q));
});

async function deleteDockerResource(type, id) {
  deletingResourceId.value = id;
  dockerDfError.value = '';
  try {
    const res = await apiFetch(`/api/system/docker-resources/${encodeURIComponent(type)}/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Failed to delete ${type}`);
    }
    loadDockerDf(true); // may take minutes, so the buttons do not wait for it
  } catch (e) {
    dockerDfError.value = e?.message || `Failed to delete ${type}.`;
  } finally {
    deletingResourceId.value = '';
  }
}

async function pruneDockerStorage(target) {
  dockerPruneBusy.value = target;
  dockerDfError.value = '';
  dockerPruneResult.value = '';
  try {
    const res = await apiFetch('/api/system/docker-prune', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ target, include_unused_images: includeUnusedImages.value }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Prune failed (${res.status})`);
    }
    const data = await res.json();
    dockerPruneResult.value = `Reclaimed ${formatStorageBytes(data.reclaimed_bytes || 0)}.`;
    recordPruneHistory(target, data.reclaimed_bytes || 0);
    loadDockerDf(true); // may take minutes, so the buttons do not wait for it
  } catch (e) {
    dockerDfError.value = e?.message || 'Failed to prune Docker storage.';
  } finally {
    dockerPruneBusy.value = '';
  }
}
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.storage-measured {
  margin-right: auto;
  color: var(--text-mute);
  font-size: 0.8rem;
}

.storage-header-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-shrink: 0;
}

.btn-secondary-sm,
.btn-danger-sm {
  padding: 0.42rem 0.78rem;
  border-radius: 8px;
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid var(--border);
  transition: all 0.15s ease;
}

.btn-secondary-sm {
  background: var(--bg-input);
  color: var(--text-main);
}

.btn-secondary-sm:hover:not(:disabled) {
  border-color: var(--accent, #38bdf8);
}

.btn-danger-sm {
  background: rgba(239, 68, 68, 0.12);
  border-color: rgba(239, 68, 68, 0.35);
  color: #ef4444;
}

[data-theme="light"] .btn-danger-sm {
  background: rgba(220, 38, 38, 0.08);
  border-color: rgba(220, 38, 38, 0.35);
  color: #dc2626;
}

.btn-danger-sm:hover:not(:disabled) {
  background: rgba(239, 68, 68, 0.24);
}

.btn-secondary-sm:disabled,
.btn-danger-sm:disabled {
  opacity: 0.32;
  filter: grayscale(1);
  border-style: dashed;
  cursor: not-allowed;
}

.storage-alert {
  padding: 0.65rem 0.9rem;
  border-radius: 8px;
  font-size: 0.8rem;
  margin-bottom: 1rem;
}

.storage-alert.error {
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: var(--error);
}

.storage-alert.info {
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
  line-height: 1.5;
}

.storage-alert.info code {
  color: var(--text-main);
  overflow-wrap: anywhere;
}

.storage-alert.success {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.3);
  color: var(--success);
}

.storage-loading {
  padding: 1.5rem;
  text-align: center;
  color: var(--text-mute);
  font-size: 0.84rem;
}

.storage-summary-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
  margin-bottom: 1rem;
}

.storage-stat-card {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0.85rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.storage-stat-label {
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
}

.storage-stat-val {
  font-size: 1.15rem;
  font-weight: 700;
  color: var(--text-main);
}

.storage-stat-val.accent {
  color: #34d399;
}

.storage-rows {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.storage-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.8rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.storage-row-info {
  flex: 1;
  min-width: 0;
}

.storage-row-title {
  font-size: 0.86rem;
  font-weight: 600;
  color: var(--text-main);
}

.storage-row-meta {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.storage-row-metrics {
  text-align: right;
}

.storage-row-size {
  font-size: 0.84rem;
  font-weight: 700;
  color: var(--text-main);
}

.storage-row-reclaim {
  font-size: 0.7rem;
  color: var(--text-mute);
}

.storage-breakdown-bar {
  display: flex;
  height: 8px;
  border-radius: 999px;
  overflow: hidden;
  background: rgba(148, 163, 184, 0.14);
  margin-bottom: 1rem;
  gap: 2px;
}

.storage-breakdown-seg {
  height: 100%;
  transition: width 0.3s ease;
}

.seg-images {
  background: #38bdf8;
}

.seg-containers {
  background: #a78bfa;
}

.seg-volumes {
  background: #34d399;
}

.seg-build_cache {
  background: #fbbf24;
}

.storage-check-wrap {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}

.storage-check-wrap input[type='checkbox']:disabled {
  opacity: 0.28;
  cursor: not-allowed;
}

.storage-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.storage-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}

.storage-modal {
  width: 100%;
  max-width: 420px;
  background: var(--bg-card, #11151c);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 1.25rem;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.5);
}

.storage-modal h3 {
  margin: 0 0 0.5rem;
  font-size: 1rem;
  color: var(--text-main);
}

.storage-modal-desc {
  margin: 0 0 1.1rem;
  font-size: 0.84rem;
  line-height: 1.45;
  color: var(--text-mute);
}

.storage-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}

.storage-presets-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 1rem;
  padding: 0.7rem 0.9rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.storage-option-toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.78rem;
  color: var(--text-main);
  cursor: pointer;
}

.storage-option-toggle input[type='checkbox'] {
  accent-color: var(--accent, #38bdf8);
  cursor: pointer;
}

.storage-preset-btns {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}

.storage-history-card {
  margin-top: 1rem;
  padding: 0.75rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.storage-history-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  margin-bottom: 0.5rem;
}

.storage-history-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.32rem 0;
  font-size: 0.74rem;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.storage-history-target {
  color: var(--text-main);
  flex: 1;
}

.storage-history-reclaimed {
  color: #34d399;
  font-weight: 600;
}

.storage-history-time {
  color: var(--text-mute);
}

.explorer-card {
  margin-top: 1rem;
  padding: 0.85rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.explorer-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.65rem;
  margin-bottom: 0.75rem;
}

.explorer-tabs {
  display: flex;
  gap: 0.35rem;
}

.explorer-tab-btn {
  padding: 0.35rem 0.65rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-mute);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
}

.explorer-tab-btn.active {
  background: rgba(56, 189, 248, 0.14);
  border-color: var(--accent, #38bdf8);
  color: var(--text-main);
}

.explorer-search {
  padding: 0.35rem 0.65rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-card, #11151c);
  color: var(--text-main);
  font-size: 0.76rem;
  min-width: 180px;
}

.explorer-list {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
  height: 290px;
  overflow-y: auto;
}

.explorer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.55rem 0.7rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-card, #11151c);
}

.explorer-row-main {
  flex: 1;
  min-width: 0;
}

.explorer-row-title {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-main);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.explorer-row-sub {
  font-size: 0.68rem;
  color: var(--text-mute);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.explorer-row-size {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-main);
  flex-shrink: 0;
}
</style>
