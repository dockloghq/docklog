import { ref, computed, onMounted, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import { secureStorage } from '../utils/storage';
import { sharedState, showToast, formatBytes, normalizeContainerStats } from '../utils/sharedState';
import { apiFetch } from '../utils/apiFetch';
import { logsRouteForContainer } from '../utils/logRoutes';
import { createAuthenticatedWebSocket } from '../utils/wsAuth';

const containers = ref([]);
const loading = ref(true);
let eventsWs = null;
let fleetStatsWs = null;
let reconnectTimer = null;
let fleetStatsReconnectTimer = null;
let refreshDebounceTimer = null;
let fallbackInterval = null;
let subscriberCount = 0;

const activeLiveId = ref(null);
const liveStats = ref(normalizeContainerStats());
let liveStatsWs = null;

export async function fetchContainers() {
  try {
    const token = secureStorage.getItem('token');
    const res = await apiFetch('/api/containers', {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok) {
      const data = await res.json();
      containers.value = Array.isArray(data) ? data : [];
    }
  } catch (err) {
    console.error(err);
  } finally {
    loading.value = false;
  }
}

function scheduleRefresh(delay = 300) {
  if (refreshDebounceTimer) clearTimeout(refreshDebounceTimer);
  refreshDebounceTimer = setTimeout(() => {
    fetchContainers();
  }, delay);
}

function connectEventsWebSocket() {
  if (eventsWs) return;
  try {
    eventsWs = createAuthenticatedWebSocket('/ws/events');
    eventsWs.onopen = () => {
      if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
    };
    eventsWs.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        const action = String(msg.Action || msg.status || '').toLowerCase();
        const lifecycleActions = new Set([
          'create', 'start', 'restart', 'stop', 'kill', 'die', 'destroy', 'rename', 'pause', 'unpause', 'oom',
        ]);
        if (msg.Type === 'container' && lifecycleActions.has(action)) {
          scheduleRefresh(300);
        }
      } catch (e) {
        scheduleRefresh(500);
      }
    };
    eventsWs.onclose = () => {
      eventsWs = null;
      if (subscriberCount > 0 && !reconnectTimer) {
        reconnectTimer = setTimeout(connectEventsWebSocket, 5000);
      }
    };
    eventsWs.onerror = () => {
      if (eventsWs) {
        eventsWs.close();
      }
    };
  } catch (err) {
    eventsWs = null;
  }
}

function applyFleetStatsMap(statsMap) {
  if (!statsMap || typeof statsMap !== 'object') return;
  let changed = false;
  const next = containers.value.map((c) => {
    if (c.state !== 'running') return c;
    const stat = statsMap[c.id] || statsMap[String(c.id).slice(0, 12)];
    if (!stat) return c;
    const nextCpu = Number(stat.cpu) || 0;
    const nextMem = Number(stat.memory) || 0;
    const nextNetRx = Number(stat.net_rx ?? stat.netRx ?? c.net_rx ?? 0);
    const nextNetTx = Number(stat.net_tx ?? stat.netTx ?? c.net_tx ?? 0);
    const nextNetRxRate = Number(stat.net_rx_rate ?? stat.netRxRate ?? c.net_rx_rate ?? 0);
    const nextNetTxRate = Number(stat.net_tx_rate ?? stat.netTxRate ?? c.net_tx_rate ?? 0);
    const nextBlkRead = Number(stat.blk_read ?? stat.blkRead ?? c.blk_read ?? 0);
    const nextBlkWrite = Number(stat.blk_write ?? stat.blkWrite ?? c.blk_write ?? 0);
    const nextBlkReadRate = Number(stat.blk_read_rate ?? stat.blkReadRate ?? c.blk_read_rate ?? 0);
    const nextBlkWriteRate = Number(stat.blk_write_rate ?? stat.blkWriteRate ?? c.blk_write_rate ?? 0);
    if (
      c.cpu === nextCpu &&
      c.memory === nextMem &&
      c.net_rx === nextNetRx &&
      c.net_tx === nextNetTx &&
      c.net_rx_rate === nextNetRxRate &&
      c.net_tx_rate === nextNetTxRate &&
      c.blk_read === nextBlkRead &&
      c.blk_write === nextBlkWrite &&
      c.blk_read_rate === nextBlkReadRate &&
      c.blk_write_rate === nextBlkWriteRate
    ) return c;
    changed = true;
    return {
      ...c,
      cpu: nextCpu,
      memory: nextMem,
      net_rx: nextNetRx,
      net_tx: nextNetTx,
      net_rx_rate: nextNetRxRate,
      net_tx_rate: nextNetTxRate,
      blk_read: nextBlkRead,
      blk_write: nextBlkWrite,
      blk_read_rate: nextBlkReadRate,
      blk_write_rate: nextBlkWriteRate,
    };
  });
  if (changed) {
    containers.value = next;
  }
}

function connectFleetStatsWebSocket() {
  if (fleetStatsWs) return;
  try {
    fleetStatsWs = createAuthenticatedWebSocket('/ws/containers-stats');
    fleetStatsWs.onopen = () => {
      if (fleetStatsReconnectTimer) {
        clearTimeout(fleetStatsReconnectTimer);
        fleetStatsReconnectTimer = null;
      }
    };
    fleetStatsWs.onmessage = (event) => {
      try {
        const statsMap = JSON.parse(event.data);
        applyFleetStatsMap(statsMap);
      } catch (e) {
        // ignore malformed frame
      }
    };
    fleetStatsWs.onclose = () => {
      fleetStatsWs = null;
      if (subscriberCount > 0 && !fleetStatsReconnectTimer) {
        fleetStatsReconnectTimer = setTimeout(connectFleetStatsWebSocket, 5000);
      }
    };
    fleetStatsWs.onerror = () => {
      if (fleetStatsWs) {
        fleetStatsWs.close();
      }
    };
  } catch (err) {
    fleetStatsWs = null;
  }
}

function startRealtimeSync(liveStats = false) {
  fetchContainers();
  connectEventsWebSocket();
  if (liveStats) {
    connectFleetStatsWebSocket();
  }
}

function stopRealtimeSync() {
  if (eventsWs) {
    eventsWs.onclose = null;
    eventsWs.close();
    eventsWs = null;
  }
  if (fleetStatsWs) {
    fleetStatsWs.onclose = null;
    fleetStatsWs.close();
    fleetStatsWs = null;
  }
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (fleetStatsReconnectTimer) {
    clearTimeout(fleetStatsReconnectTimer);
    fleetStatsReconnectTimer = null;
  }
  if (refreshDebounceTimer) {
    clearTimeout(refreshDebounceTimer);
    refreshDebounceTimer = null;
  }
  if (fallbackInterval) {
    clearInterval(fallbackInterval);
    fallbackInterval = null;
  }
}

export function formatContainerDate(unix) {
  if (!unix) return 'N/A';
  return new Date(unix * 1000).toLocaleString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export function useContainers(options = {}) {
  const { autoPoll = true } = options;
  const router = useRouter();

  const showConfirm = ref(false);
  const pendingId = ref(null);
  const pendingAction = ref('');
  const actionPending = ref(false);

  const actionClass = computed(() => {
    if (pendingAction.value === 'start') return 'success';
    if (pendingAction.value === 'restart') return 'warning';
    if (pendingAction.value === 'stop' || pendingAction.value === 'remove') return 'error';
    return '';
  });

  const standaloneContainers = computed(() =>
    containers.value.filter((c) => !c.is_swarm),
  );

  const standaloneCount = computed(() => standaloneContainers.value.length);

  const filteredContainers = computed(() =>
    standaloneContainers.value.filter(
      (c) =>
        c.name.toLowerCase().includes(sharedState.searchQuery.toLowerCase()) ||
        c.image.toLowerCase().includes(sharedState.searchQuery.toLowerCase()),
    ),
  );

  const runningCount = computed(
    () => standaloneContainers.value.filter((c) => c.state === 'running').length,
  );

  const stoppedCount = computed(
    () => standaloneContainers.value.filter((c) => c.state !== 'running').length,
  );

  const startLiveStats = (id) => {
    activeLiveId.value = id;
    stopLiveStats();
    activeLiveId.value = id;
    const cached = containers.value.find((c) => c.id === id);
    liveStats.value = normalizeContainerStats(cached);
    try {
      liveStatsWs = createAuthenticatedWebSocket(`/ws/containers/${id}/stats`);
      liveStatsWs.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          const normalized = normalizeContainerStats(data);
          liveStats.value = normalized;
          applyFleetStatsMap({
            [id]: { cpu: normalized.cpu, memory: normalized.memory },
          });
        } catch (e) {}
      };
      liveStatsWs.onerror = () => {
        stopLiveStats();
      };
    } catch (e) {
      liveStatsWs = null;
    }
  };

  const stopLiveStats = () => {
    activeLiveId.value = null;
    if (liveStatsWs) {
      liveStatsWs.onclose = null;
      liveStatsWs.close();
      liveStatsWs = null;
    }
  };

  const goToLogs = (id) => {
    router.push(logsRouteForContainer(id));
  };

  const goToShell = (id) => {
    router.push({ path: '/shell', query: { c: id } });
  };

  const goToDetail = (id) => {
    router.push({ path: `/containers/${id}` });
  };

  const triggerConfirm = (id, action) => {
    if (actionPending.value) return;
    pendingId.value = id;
    pendingAction.value = action;
    showConfirm.value = true;
  };

  const closeConfirm = () => {
    if (actionPending.value) return;
    showConfirm.value = false;
  };

  const executeAction = async () => {
    if (!pendingId.value || !pendingAction.value || actionPending.value) return;

    const id = pendingId.value;
    const action = pendingAction.value;
    actionPending.value = true;

    try {
      const token = secureStorage.getItem('token');
      const formData = new FormData();
      formData.append('action', action);
      const res = await apiFetch(`/api/containers/${id}/action`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}` },
        body: formData,
      });
      if (res.ok) {
        showToast('Success', `${action} completed for container.`, 'success');
        await fetchContainers();
      } else {
        let message = 'Action failed.';
        try {
          const body = await res.json();
          if (body?.error) message = body.error;
        } catch {
          // ignore parse errors
        }
        showToast('Error', message, 'error');
      }
    } catch (err) {
      console.error(err);
      showToast('Error', 'Action failed. Check your connection and try again.', 'error');
    } finally {
      actionPending.value = false;
      showConfirm.value = false;
      pendingId.value = null;
      pendingAction.value = '';
    }
  };

  onMounted(() => {
    if (!autoPoll) return;
    subscriberCount += 1;
    if (subscriberCount === 1) startRealtimeSync(!!options?.liveStats);
    else if (options?.liveStats) connectFleetStatsWebSocket();
  });

  onUnmounted(() => {
    if (!autoPoll) return;
    subscriberCount = Math.max(0, subscriberCount - 1);
    if (subscriberCount === 0) {
      stopRealtimeSync();
      stopLiveStats();
    }
  });

  return {
    containers,
    standaloneContainers,
    standaloneCount,
    loading,
    filteredContainers,
    runningCount,
    stoppedCount,
    activeLiveId,
    liveStats,
    showConfirm,
    pendingAction,
    actionPending,
    actionClass,
    fetchContainers,
    startLiveStats,
    stopLiveStats,
    goToLogs,
    goToShell,
    goToDetail,
    triggerConfirm,
    closeConfirm,
    executeAction,
    formatBytes,
    formatDate: formatContainerDate,
  };
}
