<template>
  <div
    :class="[
      'log-viewer',
      'glass',
      'animate-fade-in',
      { fullscreen: isFullScreen },
    ]"
  >
    <LogViewerHeader
      :container="container"
      :compact-header="compactHeader"
      :show-close="showClose"
      @close="emit('close')"
      :resource-state="resourceState"
      :resource-name="resourceName"
      :resource-subtitle="resourceSubtitle"
      :is-reconnecting="isReconnecting"
      :connect="connect"
      :is-pod="isPod"
      :is-service="isService"
      :stats="stats"
      :search-whole-log="searchWholeLog"
      :clear-logs="clearLogs"
      v-model:log-search-input-ref="logSearchInputRef"
      v-model:filter="filter"
      v-model:filter-open="filterOpen"
      v-model:is-full-screen="isFullScreen"
      v-model:show-download-modal="showDownloadModal"
    />

    <LogFilterBar
      v-if="filterOpen || hasFilter(filter) || searchResult"
      v-model:filter="filter"
      :result="searchResult"
      :searching="isSearching"
      :error="searchError"
      :loaded-matches="loadedMatches.length"
      @search="searchWholeLog"
      @clear="clearSearch"
    />

    <div class="viewer-body">
      <!-- Download Modal -->
      <LogDownloadModal
        :resource-name="resourceName"
        :logs-download-path="logsDownloadPath"
        :download-filename="downloadFilename"
        v-model:show-download-modal="showDownloadModal"
      />

      <div
        ref="logContainer"
        class="log-content"
        :class="[
          `font-${sharedState.logSettings?.fontSize || 'small'}`,
          {
            'compact-mode': sharedState.logSettings?.compactMode,
            'no-soft-wrap': sharedState.logSettings?.softWrap === false,
          }
        ]"
        @scroll="handleScroll"
      >
        <!-- Sentinel for IntersectionObserver -->
        <div
          ref="scrollSentinel"
          class="scroll-sentinel"
          style="height: 50px; width: 100%"
        ></div>

        <!-- Manual Load Trigger -->
        <div v-if="hasMoreHistory && !searchResult" class="history-trigger-container">
          <button
            v-if="!isLoadingHistory"
            @click="fetchHistoricalLogs"
            class="history-btn-manual"
          >
            <svg
              viewBox="0 0 24 24"
              width="16"
              height="16"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <polyline points="18 15 12 9 6 15"></polyline>
            </svg>
            <span>Load more history</span>
          </button>
          <div v-else class="history-loading-indicator">
            <div class="mini-spinner"></div>
            <span>Fetching history...</span>
          </div>
        </div>
        <div v-else-if="logs.length > 0 && !searchResult" class="history-end-msg">
          Beginning of history reached
        </div>

        <div
          v-for="(log, i) in displayLogs"
          :key="logLineKey(log, i)"
          class="log-line"
          :class="{
            'is-error-line': sharedState.logSettings?.highlightErrors && isErrorLog(log)
          }"
        >
          <span v-if="sharedState.logSettings?.showLineNumbers" class="line-number">
            {{ i + 1 }}
          </span>
          <span v-if="getLogTask(log)" class="task-badge" :style="getTaskBadgeStyle(getLogTask(log))">
            {{ getLogTask(log) }}
          </span>
          <span
            v-if="sharedState.logSettings?.showStreamLabels && getLogStreamLabel(log)"
            class="stream-tag"
            :class="getLogStreamLabel(log).toLowerCase()"
          >
            {{ getLogStreamLabel(log) }}
          </span>
          <span v-if="sharedState.logSettings?.showTimestamps !== false" class="line-time">
            {{ formatLogLineTime(log) }}
          </span>
          <span class="line-dot" :class="getLogLevelDot(log)"></span>
          <LogText class="line-text" :message="parseLogLine(log).message" :pattern="highlightPattern" />
        </div>
        <div v-if="displayLogs.length === 0" class="log-empty">
          <p class="text-mute">{{ emptyMessage }}</p>
        </div>
      </div>

      <button
        v-if="!autoScroll"
        @click="scrollToBottom"
        class="resume-scroll-btn glass"
      >
        <svg
          viewBox="0 0 24 24"
          width="14"
          height="14"
          stroke="currentColor"
          stroke-width="3"
          fill="none"
        >
          <polyline points="7 13 12 18 17 13"></polyline>
          <polyline points="7 6 12 11 17 6"></polyline>
        </svg>
        Resume Scroll
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick, watch, computed } from "vue";
import { sharedState } from "../utils/sharedState";
import { secureStorage } from "../utils/storage";
import { createAuthenticatedWebSocket } from "../utils/wsAuth";
import { apiFetch } from "../utils/apiFetch";
import {
  emptyFilter,
  filterPattern,
  hasFilter,
  lineMatcher,
  logLevel,
  searchParams,
  stripColors,
} from "../utils/logFilter";
import { createStreamLabels } from "../utils/logStreams";
import LogFilterBar from "./LogFilterBar.vue";
import LogText from "./LogText.vue";
import LogViewerHeader from "./logviewer/LogViewerHeader.vue";
import LogDownloadModal from "./logviewer/LogDownloadModal.vue";

const props = defineProps({
  container: Object,
  pod: Object,
  service: Object,
  showClose: Boolean,
  compactHeader: Boolean,
});

const emit = defineEmits(["close", "stats"]);

const isPod = computed(() => !!props.pod);
const isService = computed(() => !!props.service);
const resourceName = computed(() => {
  if (isPod.value) return props.pod.name;
  if (isService.value) return props.service.name;
  return props.container?.name;
});
const resourceSubtitle = computed(() => {
  if (isPod.value) return `${props.pod.namespace} · pod`;
  if (isService.value) {
    const running = props.service.running ?? props.service.replicas ?? 0;
    const total = props.service.replicas ?? 1;
    return `${props.service.id?.substring(0, 12) || ''} · swarm service (${running}/${total} replicas)`;
  }
  return props.container?.id?.substring(0, 12) || "";
});
const resourceState = computed(() => {
  if (isPod.value) return (props.pod.phase || "unknown").toLowerCase();
  if (isService.value) {
    const running = props.service.running ?? 0;
    const total = props.service.replicas ?? 0;
    if (running > 0 && running >= total) return "running";
    if (running > 0) return "running";
    return "stopped";
  }
  return props.container?.state || "stopped";
});
const resourceKey = computed(() => {
  if (isPod.value) return `${props.pod.namespace}/${props.pod.name}`;
  if (isService.value) return `swarm:${props.service.id}`;
  return props.container?.id || "";
});
const logsBasePath = computed(() => {
  if (isPod.value) {
    return `/api/namespaces/${encodeURIComponent(props.pod.namespace)}/pods/${encodeURIComponent(props.pod.name)}/logs`;
  }
  if (isService.value) {
    return `/api/swarm/services/${props.service.id}/logs`;
  }
  return `/api/containers/${props.container.id}/logs`;
});
const logsDownloadPath = computed(() => {
  if (isPod.value) {
    return `/api/namespaces/${encodeURIComponent(props.pod.namespace)}/pods/${encodeURIComponent(props.pod.name)}/logs/download`;
  }
  if (isService.value) {
    return `/api/swarm/services/${props.service.id}/logs/download`;
  }
  return `/api/containers/${props.container.id}/logs/download`;
});
const wsPath = computed(() => {
  const tail = sharedState.logSettings?.defaultTail;
  const tailParam = `?streams=1${tail ? `&tail=${tail}` : ""}`;
  if (isPod.value) {
    return `/ws/pod-logs/${encodeURIComponent(props.pod.namespace)}/${encodeURIComponent(props.pod.name)}${tailParam}`;
  }
  if (isService.value) {
    return `/ws/swarm/services/${props.service.id}/logs${tailParam}`;
  }
  return `/ws/logs/${props.container.id}${tailParam}`;
});
const downloadFilename = computed(() => {
  if (isPod.value) return `${props.pod.name}_${props.pod.namespace}`;
  if (isService.value) return `${props.service.name || 'service'}_swarm`;
  return props.container?.name || "container";
});

const streamLabels = createStreamLabels();
const logs = ref([]);
// Typing filters the loaded lines. "Search whole log" asks the server to read everything.
const filter = ref(emptyFilter());
const appliedFilter = ref(emptyFilter());
const filterOpen = ref(false);
const searchResult = ref(null);
const searchError = ref("");
const isSearching = ref(false);
let searchDebounceTimer = null;
let searchRequest = null;

watch(filter, (value) => {
  cancelSearch();
  searchDebounceTimer = setTimeout(() => {
    appliedFilter.value = { ...value };
  }, 150);
}, { deep: true });

const cancelSearch = () => {
  clearTimeout(searchDebounceTimer);
  searchRequest?.abort();
  searchRequest = null;
  searchResult.value = null;
  searchError.value = "";
  isSearching.value = false;
};

const clearSearch = () => {
  cancelSearch();
  filter.value = emptyFilter();
  appliedFilter.value = emptyFilter();
  filterOpen.value = false;
  scrollToBottom();
};

const searchWholeLog = async () => {
  if (!hasFilter(filter.value)) return;
  cancelSearch();
  appliedFilter.value = { ...filter.value };
  const request = new AbortController();
  searchRequest = request;
  isSearching.value = true;
  try {
    const res = await apiFetch(`${logsBasePath.value}/search?${searchParams(filter.value)}`, { signal: request.signal });
    const data = await res.json().catch(() => ({}));
    if (request.signal.aborted) return;
    if (!res.ok) throw new Error(data.error || "The search failed");
    searchResult.value = data;
    scrollToBottom();
  } catch (err) {
    if (!request.signal.aborted) searchError.value = err.message || "The search failed";
  } finally {
    if (searchRequest === request) isSearching.value = false;
  }
};

const logSearchInputRef = ref(null);
const logContainer = ref(null);
const scrollSentinel = ref(null);
const autoScroll = ref(true);
const showDownloadModal = ref(false);
const isFullScreen = ref(false);
const stats = ref({
  cpu: "0.00",
  memory: "0B / 0B",
  memUsedShort: "0B",
  memLimitShort: "",
  memPercent: 0,
  netRxRateShort: "0B/s",
  netTxRateShort: "0B/s",
  networkTooltip: "Total RX 0B / TX 0B",
  blkReadShort: "0B",
  blkWriteShort: "0B",
  diskTooltip: "Rate R 0B/s · W 0B/s",
});
const isLoadingHistory = ref(false);
const hasMoreHistory = ref(true);
const isReconnecting = ref(false);
let lastFetchedUntil = null;
let historyUntilOverride = null;
let duplicateStepCount = 0;
let socket = null;
let statsSocket = null;
let statsRetryTimer = null;
let observer = null;
let reconnectTimer = null;
let reconnectAttempts = 0;
let batchBuffer = [];
let rafPending = false;
let historyFetchId = 0;
let viewerMounted = false;

const LOG_TIMESTAMP_RE =
  /^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z)\s?(.*)$/s;

const LOG_MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

const SWARM_TASK_COLORS = [
  "#38bdf8", // Sky blue
  "#4ade80", // Emerald green
  "#fb923c", // Warm orange
  "#a78bfa", // Purple
  "#f472b6", // Pink
  "#facc15", // Amber yellow
  "#2dd4bf", // Teal
  "#e879f9", // Fuchsia
];

const getTaskBadgeStyle = (taskLabel) => {
  if (!taskLabel) return {};
  let hash = 0;
  for (let i = 0; i < taskLabel.length; i++) {
    hash = (hash << 5) - hash + taskLabel.charCodeAt(i);
    hash |= 0;
  }
  const color = SWARM_TASK_COLORS[Math.abs(hash) % SWARM_TASK_COLORS.length];
  return {
    color: '#0f172a',
    backgroundColor: color,
    borderColor: color,
  };
};

const parseLogLine = (text) => {
  let str = String(text);
  let task = null;

  // 1. Docker Swarm service log format:
  // "adminer.1 | 2026-11-18T... log line"
  // or "service_name.slot.task_id@node_name | 2026-11-18T... log line"
  const swarmPrefixMatch = str.match(/^([a-zA-Z0-9_\-\.]+?)(?:\.[0-9a-z]{10,})?(?:@[a-zA-Z0-9_\-\.]+)?\s*\|\s*(.*)$/s);
  if (swarmPrefixMatch) {
    let rawTask = swarmPrefixMatch[1];
    const parts = rawTask.split('.');
    if (parts.length >= 2) {
      task = `${parts[0].split('_').pop()}.${parts[1]}`;
    } else {
      task = rawTask.split('_').pop();
    }
    str = swarmPrefixMatch[2];
  }

  // 2. Also handle if swarm details appear without pipe:
  // "2026-11-18T... com.docker.swarm.node.id=...,com.docker.swarm.task.id=... message"
  const detailsMatch = str.match(/^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z)\s+com\.docker\.swarm\.[^\s]+\s+(.*)$/s);
  if (detailsMatch) {
    const timestamp = new Date(detailsMatch[1]);
    const message = detailsMatch[2];
    if (!task) {
      task = props.service?.name ? `${props.service.name.split('_').pop()}.1` : "service.1";
    }
    return {
      timestamp: Number.isNaN(timestamp.getTime()) ? null : timestamp,
      message,
      task,
    };
  }

  const match = str.match(LOG_TIMESTAMP_RE);
  if (!match) {
    return { timestamp: null, message: str, task };
  }

  const timestamp = new Date(match[1]);
  if (Number.isNaN(timestamp.getTime())) {
    return { timestamp: null, message: str, task };
  }

  return { timestamp, message: match[2], task };
};

const formatLogTimestamp = (date) => {
  const pad = (value) => String(value).padStart(2, "0");
  const timeFormat = sharedState.logSettings?.timeFormat || 'auto';
  const dateFormat = sharedState.logSettings?.dateFormat || 'YYYY-MM-DD';

  const yyyy = date.getFullYear();
  const mm = pad(date.getMonth() + 1);
  const dd = pad(date.getDate());

  let datePart = `${yyyy}-${mm}-${dd}`;
  if (dateFormat === 'YYYY/MM/DD') {
    datePart = `${yyyy}/${mm}/${dd}`;
  } else if (dateFormat === 'YYYY/DD/MM') {
    datePart = `${yyyy}/${dd}/${mm}`;
  } else if (dateFormat === 'DD/MM/YYYY') {
    datePart = `${dd}/${mm}/${yyyy}`;
  } else if (dateFormat === 'DD-MM-YYYY') {
    datePart = `${dd}-${mm}-${yyyy}`;
  } else if (dateFormat === 'MM/DD/YYYY') {
    datePart = `${mm}/${dd}/${yyyy}`;
  }

  let timePart = '';
  if (timeFormat === '12-hour') {
    let hours = date.getHours();
    const ampm = hours >= 12 ? 'PM' : 'AM';
    hours = hours % 12;
    hours = hours ? hours : 12; // 0 becomes 12
    timePart = `${pad(hours)}:${pad(date.getMinutes())}:${pad(date.getSeconds())} ${ampm}`;
  } else {
    // 24-hour (default / auto)
    timePart = `${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
  }

  return `${datePart} ${timePart}`;
};

const formatLogLineTime = (text) => {
  // If the log line starts with an ISO timestamp, extract and format it quickly
  if (typeof text === 'string') {
    const rawTs = text.length >= 20 && text[4] === '-' && text[7] === '-' && text[10] === 'T'
      ? text.substring(0, text.indexOf(' ', 19) !== -1 ? text.indexOf(' ', 19) : 20)
      : null;
    if (rawTs) {
      const d = new Date(rawTs);
      if (!Number.isNaN(d.getTime())) {
        return formatLogTimestamp(d);
      }
    }
  }
  const { timestamp } = parseLogLine(text);
  return timestamp ? formatLogTimestamp(timestamp) : "";
};

const getLogStreamLabel = (text) => streamLabels.get(text) || '';

const getLogTask = (text) => {
  const { task } = parseLogLine(text);
  return task;
};

const lineLevel = (text) => logLevel(stripColors(parseLogLine(text).message));

const getLogLevelDot = (text) => {
  const level = lineLevel(text);
  if (level === 'error') return 'dot-error';
  return level === 'warn' ? 'dot-warn' : 'dot-normal';
};

const isErrorLog = (text) => lineLevel(text) === 'error';

const MAX_RENDERED_LOGS = 2000;

const highlightPattern = computed(() => {
  try {
    return filterPattern(appliedFilter.value, "g");
  } catch {
    return null;
  }
});

const loadedMatches = computed(() => {
  if (!hasFilter(appliedFilter.value)) return logs.value;
  const matches = lineMatcher(appliedFilter.value);
  return logs.value.filter((line) => matches(parseLogLine(line)));
});

const emptyMessage = computed(() => {
  if (searchResult.value) return "No lines match in the whole log.";
  if (hasFilter(appliedFilter.value)) return "No loaded lines match. Press Enter to search the whole log.";
  return "Waiting for stream...";
});

const displayLogs = computed(() => {
  if (searchResult.value) return searchResult.value.lines;
  const source = loadedMatches.value;
  if (source.length > MAX_RENDERED_LOGS) {
    // When scrolled up inspecting history, preserve the oldest loaded lines at the top;
    // when tailing live logs, keep the newest lines at the bottom.
    return autoScroll.value
      ? source.slice(-MAX_RENDERED_LOGS)
      : source.slice(0, MAX_RENDERED_LOGS);
  }
  return source;
});

const logLineKey = (log, index) => {
  const { timestamp } = parseLogLine(log);
  if (timestamp) {
    return `${timestamp.toISOString()}-${log.length}-${log.slice(-12)}`;
  }
  return `${index}-${log.length}-${log.slice(0, 24)}-${log.slice(-12)}`;
};

let isProgrammaticScroll = false;

const scrollToBottom = () => {
  if (logContainer.value) {
    nextTick(() => {
      if (logContainer.value) {
        isProgrammaticScroll = true;
        logContainer.value.scrollTop = logContainer.value.scrollHeight;
        autoScroll.value = true;
        requestAnimationFrame(() => {
          isProgrammaticScroll = false;
        });
      }
    });
  }
};

const fetchHistoricalLogs = async () => {
  if (isLoadingHistory.value || !hasMoreHistory.value) return;

  let until = "";
  if (historyUntilOverride) {
    until = historyUntilOverride;
    historyUntilOverride = null;
  } else {
    const earliestLog = logs.value[0];
    if (!earliestLog) return;

    // Extract raw timestamp from earliest log line (preserving nanoseconds if present)
    const match = earliestLog.match(/(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z)/);
    if (match) {
      until = match[1];
    } else {
      const { timestamp: parsedTs } = parseLogLine(earliestLog);
      if (parsedTs && !Number.isNaN(parsedTs.getTime())) {
        until = parsedTs.toISOString();
      }
    }
  }

  if (!until) {
    console.warn(
      "No timestamp found in earliest log:",
      logs.value[0] ? logs.value[0].substring(0, 50) : "empty",
    );
    return;
  }

  if (until === lastFetchedUntil) return;

  const fetchId = ++historyFetchId;
  console.log("[LogViewer] Fetching history until:", until);
  lastFetchedUntil = until;
  isLoadingHistory.value = true;

  try {
    const token = secureStorage.getItem("token");
    const pageSize = parseInt(sharedState.logSettings?.defaultTail, 10) || 100;
    const res = await apiFetch(
      `${logsBasePath.value}?streams=1&tail=${pageSize}&until=${encodeURIComponent(until)}`,
      {
        headers: { Authorization: `Bearer ${token}` },
      },
    );
    if (res.ok) {
      if (fetchId !== historyFetchId) return;

      const answer = await res.json();
      const newLogs = Array.isArray(answer) ? answer.map(streamLabels.read) : answer;
      const logsCount = Array.isArray(newLogs) ? newLogs.length : 0;
      console.log(`[LogViewer] Received ${logsCount} lines from backend`);

      if (!Array.isArray(newLogs) || logsCount === 0) {
        console.log(
          "[LogViewer] No historical logs returned from backend, reached beginning of history",
        );
        hasMoreHistory.value = false;
        return;
      }

      // Filter out duplicates (Docker's Until is inclusive of the boundary timestamp)
      const headSlice = logs.value.slice(0, Math.max(pageSize * 2, 200));
      const existingLogs = new Set(headSlice.map((l) => l.trim()));
      const filtered = newLogs.filter(
        (nl) => nl && !existingLogs.has(nl.trim()),
      );

      console.log(
        `[LogViewer] ${filtered.length} new lines after filtering duplicates`,
      );

      if (filtered.length === 0) {
        if (logsCount < pageSize) {
          console.log("[LogViewer] Fewer than pageSize lines returned with no new entries, reached start of history");
          hasMoreHistory.value = false;
          duplicateStepCount = 0;
          return;
        }
        duplicateStepCount++;
        if (duplicateStepCount >= 3) {
          console.log("[LogViewer] Reached duplicate step threshold, assuming start reached");
          hasMoreHistory.value = false;
          duplicateStepCount = 0;
          return;
        }
        // If all returned lines were already present (e.g. multiple lines share the exact same timestamp),
        // we step backwards by 1ms to jump past the duplicate timestamp window rather than prematurely
        // stopping with "Beginning of history reached".
        const earliestDate = new Date(until);
        if (!Number.isNaN(earliestDate.getTime())) {
          earliestDate.setMilliseconds(earliestDate.getMilliseconds() - 1);
          historyUntilOverride = earliestDate.toISOString();
          console.log("[LogViewer] Stepping back 1ms to continue search:", historyUntilOverride);
          nextTick(() => {
            if (hasMoreHistory.value && !isLoadingHistory.value) {
              fetchHistoricalLogs();
            }
          });
        } else {
          hasMoreHistory.value = false;
        }
      } else {
        duplicateStepCount = 0;
        const container = logContainer.value;
        const oldScrollHeight = container ? container.scrollHeight : 0;

        logs.value = [...filtered, ...logs.value];

        nextTick(() => {
          if (container) {
            container.scrollTop = container.scrollHeight - oldScrollHeight;
          }
        });
      }
    }
  } catch (err) {
    console.error("Failed to fetch historical logs:", err);
  } finally {
    if (fetchId === historyFetchId) {
      isLoadingHistory.value = false;
    }
  }
};

const handleScroll = () => {
  if (!logContainer.value || isProgrammaticScroll) return;
  const { scrollTop, scrollHeight, clientHeight } = logContainer.value;

  const mode = sharedState.logSettings?.autoScrollMode || 'always';
  if (mode === 'always') {
    autoScroll.value = true;
    return;
  }
  if (mode === 'manual') {
    // Only user clicks on scroll to bottom can set autoScroll = true
    return;
  }

  // Smart mode (default): automatically re-engage auto-scroll when user scrolls near the bottom (within 150px)
  autoScroll.value = scrollHeight - scrollTop - clientHeight < 150;
};

const setupObserver = () => {
  if (observer) observer.disconnect();

  observer = new IntersectionObserver(
    (entries) => {
      if (entries[0].isIntersecting) {
        if (
          !isLoadingHistory.value &&
          hasMoreHistory.value &&
          !searchResult.value &&
          logs.value.length > 0
        ) {
          console.log("[LogViewer] Sentinel triggered history fetch");
          fetchHistoricalLogs();
        }
      }
    },
    {
      root: logContainer.value,
      rootMargin: "200px 0px 0px 0px", // Start loading 200px before reaching top
      threshold: 0,
    },
  );

  if (scrollSentinel.value) {
    observer.observe(scrollSentinel.value);
  }
};

const clearLogs = () => {
  logs.value = [];
  streamLabels.clear();
  lastFetchedUntil = null;
  historyUntilOverride = null;
  duplicateStepCount = 0;
  hasMoreHistory.value = true;
};

const formatBytes = (bytes) => {
  if (bytes === 0) return "0B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + sizes[i];
};

const formatShortBytes = (bytes) => {
  const b = Number(bytes) || 0;
  if (b <= 0) return "0B";
  const k = 1024;
  const units = ["B", "K", "M", "G", "T"];
  const i = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(k)));
  const val = b / Math.pow(k, i);
  return `${i === 0 ? Math.round(val) : val.toFixed(1)}${units[i]}`;
};

const stopStatsStream = () => {
  if (statsRetryTimer) {
    clearTimeout(statsRetryTimer);
    statsRetryTimer = null;
  }
  if (statsSocket) {
    statsSocket.onclose = null;
    statsSocket.onerror = null;
    statsSocket.close();
    statsSocket = null;
  }
};

const fetchStats = () => {
  if (isPod.value || isService.value || !props.container?.id) return;
  if (props.container?.state && props.container.state !== "running") {
    stopStatsStream();
    return;
  }
  if (typeof document !== "undefined" && document.hidden) return;
  stopStatsStream();

  try {
    statsSocket = createAuthenticatedWebSocket(
      `/ws/containers/${props.container.id}/stats`,
    );

    statsSocket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        const cpuVal = Number(data.cpu || 0);
        const memUsed = Number(data.memory || 0);
        const memLimit = Number(
          data.memory_limit ||
            props.container?.memory_limit ||
            sharedState.systemStats?.total_memory ||
            0,
        );
        const coresVal =
          props.container?.cpu_limit ||
          data.cores ||
          sharedState.systemStats?.cores ||
          1;
        const assignedCores =
          typeof coresVal === "number" ? coresVal.toFixed(1) : String(coresVal);

        const netRx = Number(data.net_rx || 0);
        const netTx = Number(data.net_tx || 0);
        const netRxRate = Number(data.net_rx_rate || 0);
        const netTxRate = Number(data.net_tx_rate || 0);
        const blkRead = Number(data.blk_read || 0);
        const blkWrite = Number(data.blk_write || 0);
        const blkReadRate = Number(data.blk_read_rate || 0);
        const blkWriteRate = Number(data.blk_write_rate || 0);

        const memPercent = memLimit > 0 ? (memUsed / memLimit) * 100 : 0;

        stats.value = {
          cpu: cpuVal.toFixed(2),
          cores: coresVal,
          assignedCores,
          memory:
            memLimit > 0
              ? `${formatBytes(memUsed)} / ${formatBytes(memLimit)}`
              : formatBytes(memUsed),
          memUsedShort: formatShortBytes(memUsed),
          memLimitShort: memLimit > 0 ? formatShortBytes(memLimit) : "",
          memPercent,
          netRxRateShort: `${formatShortBytes(netRxRate)}/s`,
          netTxRateShort: `${formatShortBytes(netTxRate)}/s`,
          networkTooltip: `Total RX ${formatBytes(netRx)} / TX ${formatBytes(netTx)}`,
          blkReadShort: formatShortBytes(blkRead),
          blkWriteShort: formatShortBytes(blkWrite),
          diskTooltip: `Rate R ${formatBytes(blkReadRate)}/s · W ${formatBytes(blkWriteRate)}/s`,
        };
        emit("stats", {
          id: props.container.id,
          cpu: parseFloat(cpuVal.toFixed(2)),
          memory: memUsed,
          netRx,
          netTx,
          netRxRate,
          netTxRate,
          blkRead,
          blkWrite,
          blkReadRate,
          blkWriteRate,
        });
      } catch (e) {}
    };

    statsSocket.onclose = () => {
      statsSocket = null;
      if (
        !viewerMounted ||
        (typeof document !== "undefined" && document.hidden)
      ) {
        return;
      }
      statsRetryTimer = setTimeout(fetchStats, 5000);
    };

    statsSocket.onerror = () => {
      if (statsSocket) {
        statsSocket.close();
      }
    };
  } catch (e) {
    if (viewerMounted && (typeof document === "undefined" || !document.hidden)) {
      statsRetryTimer = setTimeout(fetchStats, 5000);
    }
  }
};

const handleViewerVisibilityChange = () => {
  if (!viewerMounted) return;
  if (document.hidden) {
    stopStatsStream();
  } else {
    fetchStats();
  }
};

const connect = (immediate = false) => {
  if (immediate) reconnectAttempts = 0;
  if (socket) {
    socket.onclose = null;
    socket.close();
    socket = null;
  }
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (!wsPath.value) return;

  socket = createAuthenticatedWebSocket(wsPath.value);

  socket.onopen = () => {
    isReconnecting.value = false;
    reconnectAttempts = 0;
  };

  socket.onmessage = (e) => {
    batchBuffer.push(streamLabels.read(e.data));
    if (!rafPending) {
      rafPending = true;
      requestAnimationFrame(() => {
        if (batchBuffer.length > 0) {
          if (logs.value.length === 0) {
            logs.value.push(...batchBuffer);
          } else {
            // Deduplicate only against the recent tail of logs without allocating a massive Set
            const checkCount = Math.min(logs.value.length, 150);
            const recentTail = logs.value.slice(-checkCount);
            const recentSet = new Set(recentTail);

            for (let i = 0; i < batchBuffer.length; i++) {
              const item = batchBuffer[i];
              if (!recentSet.has(item)) {
                logs.value.push(item);
                recentSet.add(item);
              }
            }
          }
          batchBuffer = [];

          // Enforce bounds to prevent high CPU / RAM leaks:
          // In autoScroll mode, keep last 5,000 lines.
          // Even when paused / scrolled up, cap at 10,000 lines so long-running tabs don't bloat memory.
          const maxBufferLimit = autoScroll.value ? 5000 : 10000;
          if (logs.value.length > maxBufferLimit) {
            logs.value.splice(0, logs.value.length - maxBufferLimit);
            streamLabels.keepOnly(logs.value);
          }

          if (autoScroll.value && !searchResult.value) {
            scrollToBottom();
          }
        }
        rafPending = false;
      });
    }
  };
  socket.onclose = () => {
    socket = null;
    if (!viewerMounted) return;
    if (resourceState.value !== "running") {
      isReconnecting.value = false;
      return;
    }
    isReconnecting.value = true;
    reconnectAttempts++;
    // Exponential backoff with jitter: 1.5s -> 3s -> 6s -> max 10s
    const delay = Math.min(10000, 1500 * Math.pow(1.5, Math.min(reconnectAttempts, 5)));
    reconnectTimer = setTimeout(() => {
      if (viewerMounted && resourceKey.value) connect();
    }, delay);
  };
};

const handleSearchShortcut = (e) => {
  if ((e.metaKey || e.ctrlKey) && (e.key === "f" || e.key === "F")) {
    if (sharedState.generalSettings?.searchIntercept !== false) {
      e.preventDefault();
      if (logSearchInputRef.value) {
        logSearchInputRef.value.focus();
        logSearchInputRef.value.select();
      }
    }
  }
};

onMounted(() => {
  viewerMounted = true;
  window.addEventListener("keydown", handleSearchShortcut);
  document.addEventListener("visibilitychange", handleViewerVisibilityChange);
  connect();
  fetchStats();
  nextTick(setupObserver);
});
onUnmounted(() => {
  viewerMounted = false;
  window.removeEventListener("keydown", handleSearchShortcut);
  document.removeEventListener("visibilitychange", handleViewerVisibilityChange);
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (socket) {
    socket.onclose = null;
    socket.close();
  }
  stopStatsStream();
  if (observer) observer.disconnect();
  cancelSearch();
});
watch(
  () => resourceKey.value,
  () => {
    cancelSearch();
    historyFetchId++;
    lastFetchedUntil = null;
    historyUntilOverride = null;
    duplicateStepCount = 0;
    hasMoreHistory.value = true;
    logs.value = [];
    streamLabels.clear();
    connect();
    fetchStats();
  },
);
</script>

<style scoped>
.log-viewer {
  display: flex;
  flex-direction: column;
  background: var(--log-bg);
  border-radius: 20px;
  overflow: hidden;
  height: 100%;
  min-height: 0;
  container-type: inline-size;
}

.viewer-body {
  flex: 1;
  min-height: 0;
  position: relative;
  overflow: hidden;
}

.log-content {
  height: 100%;
  overflow-y: auto;
  padding: 1.5rem 1.5rem 1.5rem 1rem;
  font-family: "JetBrains Mono", monospace;
  font-size: 0.75rem;
  line-height: 1.6;
  color: var(--text-main);
  position: relative;
}

.scroll-sentinel {
  height: 1px;
  width: 100%;
  position: absolute;
  top: 0;
  pointer-events: none;
}

.log-content.font-small {
  font-size: 0.72rem;
}

.log-content.font-medium {
  font-size: 0.85rem;
}

.log-content.font-large {
  font-size: 1rem;
}

.log-content.compact-mode .log-line {
  margin-bottom: 0.08rem;
  line-height: 1.35;
}

.log-content.no-soft-wrap .line-text {
  white-space: pre !important;
  word-break: normal !important;
}

.log-content.no-soft-wrap {
  overflow-x: auto;
}

.log-line {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  margin-bottom: 0.25rem;
  padding: 0.15rem 0.5rem;
  border-left: 3px solid transparent;
  border-radius: 2px;
  content-visibility: auto;
  contain-intrinsic-size: 0 24px;
}

.log-line.is-error-line {
  background: rgba(239, 68, 68, 0.12);
  border-left-color: #ef4444;
}

.line-number {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  color: #64748b;
  min-width: 2.2rem;
  text-align: right;
  user-select: none;
  flex-shrink: 0;
  opacity: 0.7;
}

.task-badge {
  font-size: 0.62rem;
  font-weight: 800;
  font-family: var(--font-mono);
  padding: 0.12rem 0.5rem;
  border-radius: 999px;
  flex-shrink: 0;
  display: inline-block;
  line-height: 1.3;
  letter-spacing: 0.02em;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
}

.stream-tag {
  font-family: var(--font-mono);
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  padding: 0.08rem 0.35rem;
  border-radius: 4px;
  flex-shrink: 0;
  user-select: none;
  line-height: 1.25;
}

.stream-tag.stdout {
  color: #38bdf8;
  background: rgba(56, 189, 248, 0.12);
  border: 1px solid rgba(56, 189, 248, 0.25);
}

.stream-tag.stderr {
  color: #f87171;
  background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(239, 68, 68, 0.3);
}

.log-content.thin-scrollbars::-webkit-scrollbar {
  width: 5px;
  height: 5px;
}

.log-content.thin-scrollbars::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.3);
  border-radius: 4px;
}

.line-time {
  color: #64748b;
  width: auto;
  min-width: 9.5rem;
  flex-shrink: 0;
  user-select: none;
  font-size: 0.72rem;
  white-space: nowrap;
  font-family: var(--font-mono);
}

.line-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
  margin-top: 0.42rem;
}

.line-dot.dot-normal {
  background: #10b981;
}

.line-dot.dot-warn {
  background: #f59e0b;
}

.line-dot.dot-error {
  background: #ef4444;
}

.line-text {
  flex: 1;
  min-width: 0;
  word-break: break-word;
  white-space: pre-wrap;
}

.history-trigger-container {
  display: flex;
  justify-content: center;
  padding: 1rem 0;
  margin-bottom: 1rem;
  border-bottom: 1px solid var(--border-light);
}

.history-btn-manual {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 1.2rem;
  background: var(--accent-soft);
  border: 1px solid rgba(var(--accent-rgb), 0.35);
  border-radius: 8px;
  color: var(--text-main);
  font-size: 0.8rem;
  cursor: pointer;
  transition: all 0.2s ease;
}

.history-btn-manual:hover {
  background: var(--accent);
  color: white;
  transform: translateY(-2px);
}

.history-loading-indicator {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  color: var(--text-mute);
  font-size: 0.8rem;
}

.history-end-msg {
  text-align: center;
  padding: 1rem;
  color: var(--text-mute);
  font-size: 0.8rem;
  font-style: italic;
  opacity: 0.7;
}

.mini-spinner {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.1);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

.resume-scroll-btn {
  position: absolute;
  bottom: 1.5rem;
  left: 50%;
  transform: translateX(-50%);
  padding: 0.6rem 1rem;
  border-radius: 10px;
  font-size: 0.75rem;
  font-weight: 800;
  color: #fff;
  background: var(--accent);
  border: none;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.4);
}

.log-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
}
.log-viewer.fullscreen {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  height: 100dvh;
  z-index: 9999;
  border-radius: 0;
  background: var(--log-bg);
}

.log-viewer.fullscreen .viewer-body {
  height: calc(100dvh - 70px);
}

@media (max-width: 600px) {
  .log-content {
    padding: 1rem;
  }
  .log-line {
    gap: 0.75rem;
  }
  .log-line {
    flex-wrap: wrap;
    row-gap: 0;
  }
  .line-time {
    width: 100%;
    font-size: 0.6rem;
  }
  .line-text {
    font-size: 0.7rem;
  }
}

@media (max-width: 400px) {
  .log-content {
    padding: 0.75rem;
  }
  .line-text {
    font-size: 0.65rem;
  }
  .log-line {
    gap: 0.5rem;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
