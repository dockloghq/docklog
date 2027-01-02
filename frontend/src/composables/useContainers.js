import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import { sharedState, showToast, formatBytes, normalizeContainerStats } from '../utils/sharedState';
import { apiFetch } from '../utils/apiFetch';
import { logsRouteForContainer } from '../utils/logRoutes';
import { createAuthenticatedWebSocket } from '../utils/wsAuth';
import { actionsAllowed, hasSeveralHosts, HOST_TIMEOUT, hostState, pageOnHost, showAllHosts } from '../utils/hosts';

const containers = ref([]);
const loading = ref(true);
// Hosts that gave no answer, with the reason.
const hostErrors = ref({});
let allHostsWanted = false;
// Open streams by "path host", with their timer while they wait to reconnect.
const streams = new Map();
let refreshDebounceTimer = null;
let subscriberCount = 0;

const activeLiveId = ref(null);
const liveStats = ref(normalizeContainerStats());
let liveStatsWs = null;

const showsAllHosts = () => allHostsWanted && showAllHosts.value && hasSeveralHosts();
const shownHosts = () => (showsAllHosts() ? hostState.names : [hostState.active]);
// Why the shown list may be missing or old, or an empty text.
export const containersError = computed(() => Object.values(hostErrors.value)[0] || '');
const hostOf = (id) => containers.value.find((c) => c.id === id)?.host;

async function fetchHostContainers(host, signal) {
  const res = await apiFetch('/api/containers', { host, signal });
  const data = await res.json().catch(() => null);
  if (!res.ok) throw new Error(data?.error || `The host ${host} gave no answer.`);
  if (host !== hostState.active && !hostState.allowed[host]) {
    const config = await apiFetch('/api/config', { host, signal });
    if (config.ok) hostState.allowed[host] = actionsAllowed(await config.json());
  }
  return (Array.isArray(data) ? data : []).map((c) => ({ ...c, host }));
}

let latestFetch = null;

export async function fetchContainers() {
  // An older request is of no use any more, and a browser keeps only a few open.
  latestFetch?.abort();
  const current = new AbortController();
  latestFetch = current;
  const names = shownHosts();
  const several = names.length > 1;
  const answers = {};
  const errors = {};

  // Shows each host as soon as it answers, so that one that is slow or down
  // does not hold up the others. Until then, its old rows and error stay.
  const show = () => {
    const rows = names.flatMap((host) => {
      if (answers[host]) return answers[host];
      // Without an answer, what was there before is still the best guess.
      return several && errors[host] ? [] : containers.value.filter((c) => c.host === host);
    });
    const waiting = names.filter((host) => !answers[host] && !errors[host]);
    const oldErrors = waiting.filter((host) => hostErrors.value[host]).map((host) => [host, hostErrors.value[host]]);
    hostErrors.value = { ...Object.fromEntries(oldErrors), ...errors };
    containers.value = several ? rows.sort((a, b) => a.name.localeCompare(b.name)) : rows;
    if (rows.length || !waiting.length) loading.value = false;
  };

  await Promise.all(names.map(async (host) => {
    let late = false;
    const request = new AbortController();
    const stop = () => request.abort();
    current.signal.addEventListener('abort', stop);
    const timer = host === hostState.local ? null : setTimeout(() => {
      late = true;
      stop();
    }, HOST_TIMEOUT);
    try {
      answers[host] = await fetchHostContainers(host, request.signal);
    } catch (error) {
      if (current.signal.aborted) return;
      console.error(error);
      errors[host] = late ? `The host ${host} did not answer in time.` : error.message;
    } finally {
      clearTimeout(timer);
    }
    if (!current.signal.aborted) show();
  }));
  if (current.signal.aborted) return;

  // Nothing reports that a host is back, so keep asking while a page shows it.
  if (Object.keys(errors).length && subscriberCount > 0) scheduleRefresh(10000);
  if (sharedState.hostError && !errors[hostState.active]) await leaveHostError();
}

// The host was unreachable when the page opened, so its settings are missing.
// Once it answers again, start afresh to load them.
async function leaveHostError() {
  const config = await apiFetch('/api/config').catch(() => null);
  if (config?.ok) window.location.reload();
}

function scheduleRefresh(delay = 300) {
  if (refreshDebounceTimer) clearTimeout(refreshDebounceTimer);
  refreshDebounceTimer = setTimeout(() => {
    fetchContainers();
  }, delay);
}

function openStream(path, host, onMessage) {
  const key = `${path} ${host}`;
  if (streams.has(key)) return;
  const stream = { ws: null, timer: null, wait: 5000 };
  streams.set(key, stream);
  const retry = () => {
    if (streams.get(key) === stream) stream.timer = setTimeout(connect, stream.wait);
    // A host can be down for days, so ask less and less often.
    stream.wait = Math.min(stream.wait * 2, 60000);
  };
  const connect = () => {
    try {
      stream.ws = createAuthenticatedWebSocket(path, host);
    } catch {
      retry();
      return;
    }
    stream.ws.onopen = () => {
      stream.wait = 5000;
    };
    stream.ws.onmessage = (event) => {
      try {
        onMessage(JSON.parse(event.data));
      } catch {
        // ignore malformed frames
      }
    };
    stream.ws.onclose = retry;
    stream.ws.onerror = () => stream.ws.close();
  };
  connect();
}

// The events that change the container list. Health checks send others all the time.
const LIFECYCLE_ACTIONS = new Set([
  'create', 'start', 'restart', 'stop', 'kill', 'die', 'destroy', 'rename', 'pause', 'unpause', 'oom',
]);

export function changesContainerList(msg) {
  const action = String(msg.Action || msg.status || '').toLowerCase();
  return msg.Type === 'container' && LIFECYCLE_ACTIONS.has(action);
}

function onContainerEvent(msg) {
  if (changesContainerList(msg)) scheduleRefresh(300);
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

let liveStatsWanted = false;

// Live readings cost Docker work for every container, so a tab that nobody
// looks at does not ask for them.
function onVisibilityChange() {
  if (document.hidden) {
    stopRealtimeSync();
  } else {
    startRealtimeSync(false);
    fetchContainers();
  }
}

function startRealtimeSync(liveStats) {
  if (liveStats) liveStatsWanted = true;
  if (document.hidden) return;
  for (const host of shownHosts()) {
    openStream('/ws/events', host, onContainerEvent);
    if (liveStatsWanted) openStream('/ws/containers-stats', host, applyFleetStatsMap);
  }
}

function stopRealtimeSync() {
  for (const { ws, timer } of streams.values()) {
    clearTimeout(timer);
    if (ws) {
      ws.onclose = null;
      ws.close();
    }
  }
  streams.clear();
  clearTimeout(refreshDebounceTimer);
}

function changeHosts() {
  stopRealtimeSync();
  startRealtimeSync(false);
  loading.value = true;
  return fetchContainers();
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
  const pendingName = computed(() => containers.value.find((c) => c.id === pendingId.value)?.name || '');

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
      liveStatsWs = createAuthenticatedWebSocket(`/ws/containers/${id}/stats`, hostOf(id));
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
    router.push(pageOnHost(logsRouteForContainer(id), hostOf(id)));
  };

  const goToShell = (id) => {
    router.push(pageOnHost({ path: '/shell', query: { c: id } }, hostOf(id)));
  };

  const goToDetail = (id) => {
    router.push(pageOnHost(`/containers/${id}`, hostOf(id)));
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
      const formData = new FormData();
      formData.append('action', action);
      const res = await apiFetch(`/api/containers/${id}/action`, {
        method: 'POST',
        host: hostOf(id),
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

  if (options.allHosts) watch(showAllHosts, changeHosts);

  onMounted(() => {
    if (!autoPoll) return;
    subscriberCount += 1;
    if (options.allHosts) {
      allHostsWanted = true;
      if (showsAllHosts()) changeHosts();
    }
    if (subscriberCount === 1) {
      document.addEventListener('visibilitychange', onVisibilityChange);
      fetchContainers();
    }
    startRealtimeSync(!!options.liveStats);
  });

  onUnmounted(() => {
    if (!autoPoll) return;
    subscriberCount = Math.max(0, subscriberCount - 1);
    if (options.allHosts) {
      const shown = showsAllHosts();
      allHostsWanted = false;
      if (shown && subscriberCount > 0) changeHosts();
    }
    if (subscriberCount === 0) {
      document.removeEventListener('visibilitychange', onVisibilityChange);
      stopRealtimeSync();
      stopLiveStats();
      liveStatsWanted = false;
    }
  });

  return {
    containers,
    hostErrors,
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
    pendingName,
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
