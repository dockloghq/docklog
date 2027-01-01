<template>
  <div class="page-view animate-fade-in">
    <section class="page-hero">
      <div class="page-hero-body">
        <div class="page-hero-copy">
          <span class="page-hero-eyebrow">Logs</span>
          <h1>Search several containers</h1>
          <p class="page-hero-sub">Searches the logs that Docker still has, also those of stopped containers{{ severalHosts ? ", on all hosts" : "" }}.</p>
        </div>
      </div>
    </section>

    <div class="search-layout">
      <fieldset class="page-panel flush container-list">
        <legend>Containers to search</legend>
        <input v-model="nameFilter" type="search" class="premium-input" placeholder="Filter by name or stack" aria-label="Filter by name or stack" />
        <label class="container-item all">
          <input type="checkbox" :checked="allListed" :indeterminate="!allListed && someListed" @change="selectListed($event.target.checked)" />
          <span>{{ nameFilter.trim() ? `All ${listed.length} shown` : `All ${containers.length} containers` }}</span>
        </label>
        <label v-for="item in listed" :key="item.key" class="container-item">
          <input v-model="selected" type="checkbox" :value="item.key" />
          <span>{{ item.name }}<small v-if="severalHosts">{{ item.host }}</small></span>
          <small v-if="counts[item.key]" class="hits" :title="`${counts[item.key]} matches`">{{ counts[item.key].toLocaleString() }}</small>
        </label>
        <p v-if="loadError" class="note" role="alert">{{ loadError }}</p>
      </fieldset>

      <section class="page-panel flush results">
        <header>
          <input
            ref="textField"
            v-model="filter.text"
            type="search"
            maxlength="512"
            class="premium-input"
            placeholder="Text to find, such as an order number"
            aria-label="Text to find"
            @keydown.enter="search"
          />
        </header>
        <LogFilterBar v-model:filter="filter" :result="result" :searching="searching" :error="error" clear-label="Clear" @search="search" @clear="clear" />
        <p v-if="result?.problems.length" class="note problem" role="alert">Could not search {{ result.problems.join(", ") }}.</p>
        <div ref="logBox" class="log-lines mono" tabindex="0" aria-label="Found lines">
          <div v-for="(entry, index) in entries" :key="index" class="line" :class="entry.level">
            <time>{{ entry.time }}</time>
            <router-link class="from" :style="{ color: entry.color }" :to="entry.link" :title="entry.from">{{ entry.from }}</router-link>
            <LogText :message="entry.message" :pattern="pattern" />
          </div>
          <p v-if="!entries.length" class="note">{{ emptyText }}</p>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, useTemplateRef } from "vue";
import { useRoute } from "vue-router";
import LogFilterBar from "../components/LogFilterBar.vue";
import LogText from "../components/LogText.vue";
import { apiFetch } from "../utils/apiFetch";
import { HOST_TIMEOUT, hasSeveralHosts, hostState, pageOnHost } from "../utils/hosts";
import { emptyFilter, filterPattern, hasFilter, logLevel, searchParams } from "../utils/logFilter";
import { mergeResults } from "../utils/logSearch";

const route = useRoute();

const containers = ref([]);
const selected = ref([]);
const nameFilter = ref("");
const loadError = ref("");
// A whole day is quick to read, all logs of all containers may not be.
const filter = ref({ ...emptyFilter(), range: "24h" });
const pattern = ref(null);
const result = ref(null);
const searching = ref(false);
const error = ref("");
const logBox = useTemplateRef("logBox");
const textField = useTemplateRef("textField");
let request = null;

const severalHosts = computed(hasSeveralHosts);
const keyOf = (host, name) => `${host}/${name}`;

const listed = computed(() => {
  const text = nameFilter.value.trim().toLowerCase();
  return containers.value.filter((item) => `${item.name} ${item.project} ${item.host}`.toLowerCase().includes(text));
});
const allListed = computed(() => listed.value.length > 0 && listed.value.every((item) => selected.value.includes(item.key)));
const someListed = computed(() => listed.value.some((item) => selected.value.includes(item.key)));
const counts = computed(() => result.value?.counts || {});

function selectListed(on) {
  const keys = new Set(listed.value.map((item) => item.key));
  const others = selected.value.filter((key) => !keys.has(key));
  selected.value = on ? [...others, ...keys] : others;
}

const emptyText = computed(() => {
  if (searching.value) return "Searching...";
  if (result.value) return "No lines match.";
  return "Enter a text or choose a level, then press Enter.";
});

// The same name always gets the same colour.
function colorOf(text) {
  let hash = 0;
  for (const char of text) hash = (hash * 31 + char.charCodeAt(0)) % 360;
  return `hsl(${hash} 60% 50%)`;
}

const entries = computed(() =>
  (result.value?.lines || []).map(({ host, container, at, message }) => {
    const item = containers.value.find((c) => c.key === keyOf(host, container));
    return {
      time: at ? at.toLocaleString([], { dateStyle: "short", timeStyle: "medium" }) : "",
      from: severalHosts.value ? `${container} (${host})` : container,
      color: colorOf(keyOf(host, container)),
      link: pageOnHost({ path: "/logs", query: { rt: "docker", c: item?.id } }, host),
      level: logLevel(message),
      message,
    };
  }),
);

async function load() {
  const hosts = severalHosts.value ? hostState.names : [hostState.active];
  const missing = [];
  const lists = await Promise.all(
    hosts.map(async (host) => {
      try {
        const res = await apiFetch("/api/containers", { host, signal: AbortSignal.timeout(HOST_TIMEOUT) });
        if (!res.ok) throw new Error();
        return (await res.json()).map((c) => ({ key: keyOf(host, c.name), id: c.id, name: c.name, project: c.compose_project || "", host }));
      } catch {
        missing.push(host);
        return [];
      }
    }),
  );
  containers.value = lists.flat().sort((a, b) => a.name.localeCompare(b.name) || a.host.localeCompare(b.host));
  selected.value = containers.value.map((item) => item.key);
  if (missing.length) loadError.value = severalHosts.value ? `No answer from ${missing.join(", ")}.` : "The containers could not be loaded.";
}

async function searchHost(host, signal) {
  const own = containers.value.filter((item) => item.host === host);
  const wanted = own.filter((item) => selected.value.includes(item.key));
  if (!wanted.length) return null;
  const params = searchParams(filter.value);
  params.set("limit", "1000");
  if (wanted.length < own.length) for (const item of wanted) params.append("container", item.name);
  try {
    const res = await apiFetch(`/api/containers/logs/search?${params}`, { host, signal });
    const data = await res.json().catch(() => ({}));
    if (res.ok) return { host, ...data };
    return { host, error: res.status === 404 ? "its DockLog is too old" : data.error || "no answer" };
  } catch {
    return { host, error: "no answer" };
  }
}

async function search() {
  if (!hasFilter(filter.value)) return;
  if (!selected.value.length) {
    error.value = "Choose at least one container.";
    return;
  }
  request?.abort();
  const current = new AbortController();
  request = current;
  searching.value = true;
  error.value = "";
  const hosts = [...new Set(containers.value.map((item) => item.host))];
  const answers = (await Promise.all(hosts.map((host) => searchHost(host, current.signal)))).filter(Boolean);
  if (current.signal.aborted) return;
  searching.value = false;
  if (answers.every((answer) => answer.error)) {
    result.value = null;
    error.value = answers[0].error;
    return;
  }
  try {
    pattern.value = filterPattern(filter.value, "g");
  } catch {
    pattern.value = null; // valid for the server, not for the browser
  }
  result.value = mergeResults(answers, severalHosts.value);
  await nextTick();
  if (logBox.value) logBox.value.scrollTop = logBox.value.scrollHeight;
}

function clear() {
  request?.abort();
  searching.value = false;
  error.value = "";
  result.value = null;
  filter.value = emptyFilter();
}

onMounted(async () => {
  filter.value.text = String(route.query.q || "");
  textField.value.focus();
  await load();
  if (filter.value.text) search();
});
onUnmounted(() => request?.abort());
</script>

<style scoped>
.note {
  margin: 0;
  color: var(--text-dim);
  font-size: 0.85rem;
}

.note.problem {
  padding: 0.5rem 1rem;
  color: var(--error);
}

.search-layout {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 1rem;
  align-items: start;
}

.container-list {
  display: grid;
  gap: 0.1rem;
  min-width: 0;
  max-height: 72vh;
  margin: 0;
  padding: 0.75rem;
  overflow-y: auto;
}

.container-list legend {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

.container-item {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.35rem 0.4rem;
  border-radius: var(--radius-sm);
  font-size: 0.82rem;
  cursor: pointer;
}

.container-item:hover {
  background: var(--bg-subtle);
}

.container-item.all {
  margin-top: 0.4rem;
  color: var(--text-dim);
}

.container-item span {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

.container-item small {
  margin-left: 0.4rem;
  color: var(--text-mute);
}

.container-item .hits {
  color: var(--accent);
  font-weight: 700;
}

.results header {
  padding: 0.85rem 1rem;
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
  min-width: 9.5rem;
  font-variant-numeric: tabular-nums;
  color: var(--text-dim);
}

.line .from {
  flex: none;
  width: 9rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-decoration: none;
}

.line .from:hover {
  text-decoration: underline;
}

.line > span {
  min-width: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.line.error {
  background: rgba(var(--error-rgb), 0.08);
}

@media (max-width: 860px) {
  .search-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .container-list {
    max-height: 220px;
  }

  .line {
    flex-wrap: wrap;
    gap: 0 0.6rem;
    margin-bottom: 0.35rem;
  }

  .line > span {
    flex-basis: 100%;
  }
}
</style>
