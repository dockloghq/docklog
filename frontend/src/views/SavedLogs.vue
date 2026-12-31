<template>
  <div class="page-view animate-fade-in">
    <section class="page-hero">
      <div class="page-hero-body">
        <div class="page-hero-copy">
          <span class="page-hero-eyebrow">Logs</span>
          <h1>Removed containers</h1>
          <p class="page-hero-sub">
            Logs of containers that were recreated or removed.
            <template v-if="enabled">Kept for {{ days }} days, up to {{ maxMb }} MB in total.</template>
          </p>
        </div>
      </div>
    </section>

    <div v-if="loading" class="page-panel note">Loading saved logs...</div>
    <div v-else-if="loadError" class="page-panel note" role="alert">{{ loadError }}</div>
    <div v-else-if="!enabled" class="page-panel note">
      <strong>Saving logs is turned off.</strong>
      <p>Set <code>LOG_ARCHIVE=true</code> for the DockLog container and restart it. DockLog then keeps a copy of every Docker container's log.</p>
    </div>
    <div v-else-if="containers.length === 0" class="page-panel note">
      No container has been removed since saving was turned on.
    </div>

    <div v-else class="saved-layout">
      <nav class="page-panel flush saved-list" aria-label="Removed containers">
        <input v-model="nameFilter" type="search" class="premium-input" placeholder="Filter by name or image" aria-label="Filter by name or image" />
        <button
          v-for="c in listed"
          :key="c.id"
          type="button"
          class="saved-item"
          :class="{ active: c.id === selected?.id }"
          :aria-current="c.id === selected?.id"
          @click="select(c)"
        >
          <strong>{{ c.name }}</strong>
          <span class="mono">{{ c.id.slice(0, 12) }} · {{ formatCompactBytesSpace(c.bytes) }}</span>
          <span>Removed {{ formatTime(c.removed_at) }}</span>
        </button>
        <p v-if="listed.length === 0" class="note">No match.</p>
      </nav>

      <section v-if="selected" class="page-panel flush saved-log">
        <header>
          <div>
            <h2>{{ selected.name }}</h2>
            <span class="mono">{{ selected.image }}</span>
          </div>
          <input
            v-model="filter.text"
            type="search"
            maxlength="512"
            class="premium-input"
            placeholder="Search this log"
            aria-label="Search this log"
            @keydown.enter="search"
          />
          <button type="button" class="page-btn secondary" :disabled="downloading" @click="download">
            {{ downloading ? "Downloading..." : "Download" }}
          </button>
        </header>
        <LogFilterBar
          v-model:filter="filter"
          :result="filtered ? result : null"
          :searching="searching"
          :error="error"
          clear-label="Show all"
          @search="search"
          @clear="clear"
        />
        <div ref="logBox" class="log-lines mono" tabindex="0" aria-label="Log lines">
          <p v-if="result && !filtered && result.lines.length < result.matched" class="note">
            Newest {{ result.lines.length.toLocaleString() }} of {{ result.matched.toLocaleString() }} lines. Search or download to see the rest.
          </p>
          <div v-for="(entry, index) in entries" :key="index" class="line" :class="entry.level">
            <time>{{ entry.time }}</time>
            <!-- highlightLog escapes the text -->
            <span v-html="entry.html"></span>
          </div>
          <p v-if="result && entries.length === 0" class="note">No lines match.</p>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import LogFilterBar from "../components/LogFilterBar.vue";
import { apiFetch } from "../utils/apiFetch";
import { emptyFilter, filterPattern, hasFilter, logLevel, searchParams } from "../utils/logFilter";
import { highlightLog } from "../utils/logHighlight";
import { formatCompactBytesSpace, showToast } from "../utils/sharedState";

const route = useRoute();
const router = useRouter();

const loading = ref(true);
const loadError = ref("");
const enabled = ref(false);
const days = ref(0);
const maxMb = ref(0);
const containers = ref([]);
const nameFilter = ref("");
const selected = ref(null);

const filter = ref(emptyFilter());
const filtered = ref(false);
const pattern = ref(null);
const result = ref(null);
const searching = ref(false);
const downloading = ref(false);
const error = ref("");
const logBox = ref(null);
let request = null;

const listed = computed(() => {
  const text = nameFilter.value.trim().toLowerCase();
  return containers.value.filter((c) => `${c.name} ${c.image} ${c.compose_project || ""}`.toLowerCase().includes(text));
});

const formatTime = (value) => new Date(value).toLocaleString([], { dateStyle: "medium", timeStyle: "short" });

const entries = computed(() =>
  (result.value?.lines || []).map((line) => {
    const space = line.indexOf(" ");
    const at = new Date(line.slice(0, space));
    const known = !Number.isNaN(at.getTime());
    const message = known ? line.slice(space + 1) : line;
    return {
      time: known ? at.toLocaleString([], { dateStyle: "short", timeStyle: "medium" }) : "",
      level: logLevel(message),
      html: highlightLog(message, pattern.value),
    };
  }),
);

const load = async () => {
  try {
    const res = await apiFetch("/api/log-archive");
    const data = await res.json();
    if (!res.ok) throw new Error(data.error);
    enabled.value = data.enabled;
    days.value = data.days;
    maxMb.value = data.max_mb;
    containers.value = data.containers;
    // ?name= comes from the page of the container that replaced it
    nameFilter.value = String(route.query.name || "");
    const first = containers.value.find((c) => c.id === route.query.c) || listed.value[0];
    if (first) select(first);
  } catch (err) {
    loadError.value = err.message || "Saved logs could not be loaded.";
  } finally {
    loading.value = false;
  }
};

const read = async () => {
  request?.abort();
  const current = new AbortController();
  request = current;
  searching.value = true;
  error.value = "";
  try {
    const params = searchParams(filter.value);
    params.set("limit", "2000");
    const res = await apiFetch(`/api/log-archive/${selected.value.id}/logs/search?${params}`, { signal: current.signal });
    const data = await res.json().catch(() => ({}));
    if (current.signal.aborted) return;
    if (!res.ok) throw new Error(data.error || "The log could not be read");
    pattern.value = safePattern();
    filtered.value = hasFilter(filter.value);
    result.value = data;
    await nextTick();
    if (logBox.value) logBox.value.scrollTop = logBox.value.scrollHeight;
  } catch (err) {
    if (!current.signal.aborted) error.value = err.message;
  } finally {
    if (request === current) searching.value = false;
  }
};

const safePattern = () => {
  try {
    return filterPattern(filter.value, "g");
  } catch {
    return null; // valid for the server, not for the browser
  }
};

const select = (container) => {
  selected.value = container;
  result.value = null;
  router.replace({ query: { ...route.query, c: container.id } });
  read();
};
const search = () => read();
const clear = () => {
  filter.value = emptyFilter();
  read();
};

const download = async () => {
  downloading.value = true;
  try {
    const res = await apiFetch(`/api/log-archive/${selected.value.id}/logs/download`);
    if (!res.ok) throw new Error();
    const url = URL.createObjectURL(await res.blob());
    const link = document.createElement("a");
    link.href = url;
    link.download = `${selected.value.name}_${selected.value.id.slice(0, 12)}.log`;
    link.click();
    URL.revokeObjectURL(url);
  } catch {
    showToast("Download failed", "The saved log could not be downloaded.", "error");
  } finally {
    downloading.value = false;
  }
};

onMounted(load);
</script>

<style scoped>
.note {
  color: var(--text-dim);
  font-size: 0.85rem;
}
.note strong {
  color: var(--text-main);
}
.saved-layout {
  display: grid;
  grid-template-columns: 280px minmax(0, 1fr);
  gap: 1rem;
  align-items: start;
}
.saved-list {
  display: grid;
  gap: 0.35rem;
  max-height: 70vh;
  padding: 0.75rem;
  overflow-y: auto;
}
.saved-item {
  display: grid;
  gap: 0.2rem;
  padding: 0.6rem 0.75rem;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  background: none;
  color: var(--text-dim);
  font-family: inherit;
  font-size: 0.72rem;
  text-align: left;
  overflow-wrap: anywhere;
  cursor: pointer;
}
.saved-item strong {
  color: var(--text-main);
  font-size: 0.85rem;
}
.saved-item:hover {
  background: var(--bg-subtle);
}
.saved-item.active {
  border-color: var(--border-active);
  background: var(--accent-soft);
}
.saved-log header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  padding: 0.85rem 1rem;
}
.saved-log header > div {
  flex: 1 1 200px;
  min-width: 0;
  color: var(--text-dim);
  font-size: 0.75rem;
  overflow-wrap: anywhere;
}
.saved-log h2 {
  margin: 0;
  color: var(--text-main);
  font-size: 1rem;
}
.saved-log header .premium-input {
  flex: 1 1 200px;
  width: auto;
}
.log-lines {
  height: 58vh;
  padding: 0.75rem 1rem;
  overflow: auto;
  background: var(--log-bg);
  font-size: 0.78rem;
  line-height: 1.55;
}
.line {
  display: flex;
  gap: 0.85rem;
}
.line time {
  flex: none;
  color: var(--text-dim);
}
.line span {
  min-width: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.line.error {
  background: rgba(var(--error-rgb), 0.08);
}
@media (max-width: 860px) {
  .saved-layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .saved-list {
    max-height: 240px;
  }
}
</style>
