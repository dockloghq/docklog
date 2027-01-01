<template>
  <div class="overview animate-fade-in">
    <h1 class="sr-text">Dashboard</h1>
    <header class="overview-head">
      <div class="overview-filters" role="group" aria-label="Filter by status">
        <button
          v-for="f in filters"
          :key="f.id"
          type="button"
          :class="{ active: f.id === filter }"
          :aria-pressed="f.id === filter"
          @click="filter = f.id"
        >
          <span v-if="f.mark" class="mark" :class="f.mark" aria-hidden="true"></span>
          <strong>{{ f.count }}</strong> {{ f.label }}
        </button>
      </div>
      <div v-if="tabs.length > 1" class="overview-tabs" role="group" aria-label="What to show">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          :class="{ active: tab.id === activeTab.id }"
          :aria-pressed="tab.id === activeTab.id"
          @click="openTab(tab.id)"
        >
          {{ tab.label }} {{ tab.items.length }}
        </button>
      </div>
    </header>

    <p v-if="activeTab.error" class="overview-error" role="alert">{{ activeTab.error }}</p>

    <section v-if="picked.total" class="tiles" :aria-label="activeTab.label">
      <article v-for="item in picked.shown" :key="item.key" class="tile" :class="item.level">
        <div class="tile-head">
          <span class="mark" :class="item.level" aria-hidden="true"></span>
          <div>
            <router-link :to="item.to" class="tile-name" :title="item.name">{{ item.name }}</router-link>
            <small v-if="item.group">{{ item.group }}</small>
          </div>
        </div>

        <div v-if="item.usage" class="tile-usage">
          <div>
            <strong>{{ item.cpu.toFixed(1) }}%</strong>
            <span class="meter" aria-hidden="true"><i :style="{ width: `${Math.min(100, item.cpu)}%` }"></i></span>
            <small>CPU</small>
          </div>
          <div>
            <strong>{{ formatCompactBytesSpace(item.memory) }}</strong>
            <span class="meter" aria-hidden="true"><i :style="{ width: `${memoryShare(item)}%` }"></i></span>
            <small>Memory</small>
          </div>
        </div>
        <div v-else class="tile-state">
          <strong>{{ item.title }}</strong>
          <span v-if="item.text">{{ item.text }}</span>
        </div>

        <div class="tile-foot">
          <span>{{ item.usage ? item.text : '' }}</span>
          <button
            v-if="canDo(item)"
            type="button"
            class="tile-btn"
            :aria-label="`${actionLabel(item)} ${item.name}`"
            :title="actionLabel(item)"
            @click="triggerConfirm(item.id, item.action)"
          >
            <AppIcon :name="item.action === 'start' ? 'play' : 'refresh'" :size="16" />
          </button>
          <router-link v-if="item.logs" :to="item.logs" class="tile-btn" :aria-label="`Logs of ${item.name}`" title="Logs">
            <AppIcon name="logs" :size="16" />
          </router-link>
        </div>
      </article>
    </section>
    <p v-else-if="!activeTab.error" class="overview-empty">{{ emptyText }}</p>

    <footer v-if="activeTab.items.length" class="overview-foot">
      <span>Showing {{ picked.shown.length }} of {{ picked.total }}{{ filter === 'all' ? ', problems first' : '' }}</span>
      <router-link :to="activeTab.all">View all {{ activeTab.noun }} <AppIcon name="chevronRight" :size="14" /></router-link>
    </footer>

    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showConfirm" class="modal-overlay" @click.self="closeConfirm">
          <div class="modal-content shadow-2xl" role="dialog" aria-modal="true" aria-labelledby="overview-confirm" :aria-busy="actionPending">
            <div :class="['modal-icon', actionClass]">
              <AppIcon :name="pendingAction === 'start' ? 'play' : 'refresh'" />
            </div>
            <div class="modal-text-center">
              <h3 id="overview-confirm">Confirm Operation</h3>
              <p>Are you sure you want to <strong>{{ pendingAction }}</strong> <strong>{{ pendingName || 'this container' }}</strong>?</p>
            </div>
            <div class="modal-divider"></div>
            <div class="modal-actions">
              <button type="button" class="modal-btn cancel" :disabled="actionPending" @click="closeConfirm">Cancel</button>
              <button type="button" :class="['modal-btn confirm', actionClass]" :disabled="actionPending" @click="executeAction">
                {{ actionPending ? `Working on ${pendingAction}...` : `Confirm ${pendingAction}` }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import AppIcon from '../../components/AppIcon.vue';
import { containersError, fetchContainers, useContainers } from '../../composables/useContainers';
import { fetchSwarmData, loading as swarmLoading, swarmServices } from '../../composables/useSwarm';
import {
  deployments,
  fetchError as k8sError,
  fetchKubernetesData,
  fetchNamespaces,
  loading as k8sLoading,
  pods,
} from '../../composables/useKubernetes';
import { containerItem, deploymentItem, FILTERS, pickItems, podItem, serviceItem } from '../../utils/dashboardItems';
import {
  dockerEnabled,
  formatCompactBytesSpace,
  kubernetesEnabled,
  sharedState,
  swarmEnabled,
  userCanRestart,
  userCanStart,
} from '../../utils/sharedState';

// Container events refresh the list at once. CPU and memory come from the last
// stored values: a live stream would make Docker measure every container.
const REFRESH_MS = 30000;

const {
  standaloneContainers,
  loading,
  showConfirm,
  pendingAction,
  pendingName,
  actionPending,
  actionClass,
  triggerConfirm,
  closeConfirm,
  executeAction,
} = useContainers();

const swarmActive = computed(() => swarmEnabled());
const k8sActive = computed(() => kubernetesEnabled() && sharedState.k8sAvailable);

const chosenTab = ref('');
const tabs = computed(() => {
  const list = [];
  if (dockerEnabled() || !k8sActive.value) {
    list.push({
      id: 'containers',
      label: 'Containers',
      noun: 'containers',
      degraded: 'Unhealthy',
      items: standaloneContainers.value.map(containerItem),
      loading: loading.value,
      error: containersError.value,
      all: '/containers',
    });
  }
  if (swarmActive.value) {
    list.push({
      id: 'services',
      label: 'Services',
      noun: 'services',
      degraded: 'Degraded',
      items: swarmServices.value.map(serviceItem),
      loading: swarmLoading.value,
      all: '/swarm',
    });
  }
  if (k8sActive.value) {
    const shared = { loading: k8sLoading.value, error: k8sError.value };
    list.push(
      { id: 'pods', label: 'Pods', noun: 'pods', degraded: 'Not ready', items: pods.value.map(podItem), all: '/kubernetes?tab=pods', ...shared },
      {
        id: 'deployments',
        label: 'Deployments',
        noun: 'deployments',
        degraded: 'Degraded',
        items: deployments.value.map(deploymentItem),
        all: '/kubernetes?tab=deployments',
        ...shared,
      },
    );
  }
  return list;
});

const activeTab = computed(
  () =>
    tabs.value.find((tab) => tab.id === chosenTab.value) ||
    tabs.value.find((tab) => tab.items.length) ||
    tabs.value[0],
);

const filter = ref('all');
const filters = computed(() => {
  const count = (id) => activeTab.value.items.filter(FILTERS[id]).length;
  return [
    { id: 'all', label: 'All' },
    { id: 'running', label: 'Running', mark: 'ok' },
    { id: 'degraded', label: activeTab.value.degraded, mark: 'warn' },
    { id: 'stopped', label: 'Stopped', mark: 'bad' },
  ].map((f) => ({ ...f, count: count(f.id) }));
});
const picked = computed(() => pickItems(activeTab.value.items, filter.value));

function openTab(id) {
  chosenTab.value = id;
  filter.value = 'all';
}

const emptyText = computed(() => {
  const { noun, items, loading: waiting } = activeTab.value;
  if (items.length) return `No ${noun} with this status.`;
  return waiting ? `Loading ${noun}...` : `No ${noun} yet.`;
});

const actionLabel = (item) => (item.action === 'start' ? 'Start' : 'Restart');

// Offered only where something is wrong or stopped.
function canDo(item) {
  if (item.level === 'ok') return false;
  const user = sharedState.currentUser;
  if (item.action === 'start') return userCanStart(user, item.host);
  return item.action === 'restart' && userCanRestart(user, item.host);
}

function memoryShare(item) {
  const limit = item.memoryLimit || Number(sharedState.systemStats?.total_memory) || 0;
  return limit ? Math.min(100, (item.memory / limit) * 100) : 0;
}

async function refreshClusters() {
  if (swarmActive.value) fetchSwarmData();
  if (k8sActive.value) {
    await fetchNamespaces();
    fetchKubernetesData();
  }
}

let refreshTimer = null;

onMounted(() => {
  // useContainers loads the containers itself.
  refreshClusters();
  refreshTimer = setInterval(() => {
    if (document.hidden) return;
    fetchContainers();
    refreshClusters();
  }, REFRESH_MS);
});

onUnmounted(() => clearInterval(refreshTimer));
</script>

<style scoped>
.overview {
  container-type: inline-size;
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
  min-height: 100%;
  color: var(--text-main);
  --bad-text: #fb8585;
  --warn-text: #fbbf24;
}

[data-theme="light"] .overview {
  --bad-text: #b91c1c;
  --warn-text: #92500a;
}

.overview small {
  font-size: 0.76rem;
  color: var(--text-dim);
  overflow-wrap: anywhere;
}

.sr-text {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

.overview-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.overview-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.overview-filters button {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  min-height: 44px;
  padding: 0 0.85rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 0.88rem;
  color: var(--text-main);
}

.overview-filters button.active {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.overview-tabs {
  display: flex;
  max-width: 100%;
  overflow-x: auto;
  gap: 0.25rem;
  padding: 0.25rem;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg-card);
}

.overview-tabs button {
  min-height: 36px;
  padding: 0 0.85rem;
  border-radius: 7px;
  font-size: 0.82rem;
  font-weight: 600;
  white-space: nowrap;
  color: var(--text-dim);
}

.overview-tabs button.active {
  background: var(--accent-soft);
  color: var(--text-main);
}

.overview-error,
.overview-empty {
  padding: 1rem 1.25rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  color: var(--text-dim);
}

.overview-error {
  border-color: rgba(var(--error-rgb), 0.4);
  color: var(--bad-text);
}

/* The shape differs as well as the colour, for those who can't tell them apart. */
.mark {
  flex: none;
  width: 9px;
  height: 9px;
  border-radius: 50%;
}

.mark.ok { background: var(--success); }
.mark.off { border: 2px solid var(--text-mute); }
.mark.warn { background: var(--warning); border-radius: 0; transform: rotate(45deg); }
.mark.bad { background: var(--error); border-radius: 2px; }

.tiles {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 0.85rem;
}

.tile {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 1rem;
  min-width: 0;
  min-height: 196px;
  padding: 1rem 1rem 0.5rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-card);
}

.tile.bad {
  border-color: rgba(var(--error-rgb), 0.45);
  background: color-mix(in srgb, var(--error) 8%, var(--bg-card));
}

.tile.warn {
  border-color: rgba(var(--warning-rgb), 0.45);
  background: color-mix(in srgb, var(--warning) 8%, var(--bg-card));
}

.tile-head {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.tile-head > div {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

/* Long names, such as those of pods, end after two lines. */
.tile-name {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  color: var(--text-main);
  font-size: 0.94rem;
  font-weight: 600;
  line-height: 1.3;
  text-decoration: none;
  overflow-wrap: anywhere;
}

.tile-name:hover { color: var(--accent); }

.tile-usage {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.9rem;
  font-variant-numeric: tabular-nums;
}

.tile-usage strong,
.tile-state strong {
  font-size: 1.3rem;
  font-weight: 600;
  line-height: 1.3;
  white-space: nowrap;
}

.tile-state {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  font-size: 0.82rem;
  color: var(--text-dim);
}

.tile-state strong { color: var(--text-main); }
.tile.off .tile-state strong { color: var(--text-dim); }
.tile.bad .tile-state strong { color: var(--bad-text); }
.tile.warn .tile-state strong,
.tile.warn .tile-foot span { color: var(--warn-text); }

.meter {
  display: block;
  height: 4px;
  margin: 0.25rem 0 0.3rem;
  overflow: hidden;
  border-radius: 2px;
  background: var(--border);
}

.meter i { display: block; height: 100%; background: var(--accent); }

.tile-foot {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  min-height: 44px;
  font-size: 0.8rem;
  color: var(--text-dim);
}

.tile-foot span { flex: 1 1 0; min-width: min-content; }

.tile-btn {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border: 1px solid var(--border);
  border-radius: 8px;
  color: var(--text-main);
}

.tile-btn:hover { border-color: var(--border-active); background: var(--accent-soft); }

.overview button:focus-visible,
.overview a:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

.overview-foot {
  /* At the bottom of the page, also when there are few tiles. */
  margin-top: auto;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0 1rem;
  padding: 0.35rem 1.25rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-card);
  font-size: 0.85rem;
  color: var(--text-dim);
}

.overview-foot a {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  min-height: 44px;
  font-weight: 600;
  color: var(--accent);
  text-decoration: none;
}

@container (max-width: 1050px) {
  .tiles { grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); }
}

@container (max-width: 480px) {
  .tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.6rem; }
  .tile { padding: 0.85rem 0.75rem 0.5rem; }
  .tile-usage { gap: 0.6rem; }
  .tile-usage strong, .tile-state strong { font-size: 1rem; }
  .tile-foot { flex-wrap: wrap; justify-content: flex-end; gap: 0.25rem; font-size: 0.74rem; }
  .tile-btn { width: 38px; }
}

@container (max-width: 310px) {
  .tiles { grid-template-columns: minmax(0, 1fr); }
}
</style>
