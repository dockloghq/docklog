<template>
  <div class="animate-fade-in">
    <section class="updates-panel">
      <div class="updates-toolbar">
        <div>
          <h1>Image updates</h1>
          <p>{{ summary }}</p>
        </div>
        <label class="only-updates">
          <input v-model="showAll" type="checkbox" />
          Show all containers
        </label>
        <button type="button" class="updates-btn" :disabled="checking" @click="check">
          {{ checking ? "Checking the registries..." : "Check now" }}
        </button>
      </div>

      <p v-for="(message, host) in errors" :key="host" class="updates-error" role="alert">{{ message }}</p>

      <div class="updates-scroll">
        <table v-if="shown.length" class="updates-table card-table">
          <thead>
            <tr>
              <th>Container</th>
              <th>Image</th>
              <th>Status</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in shown" :key="row.host + row.container_id">
              <td>
                <router-link :to="pageOnHost(`/containers/${row.container_id}`, row.host)">{{ row.name }}</router-link>
                <small v-if="hasSeveralHosts() || row.project">
                  {{ [hasSeveralHosts() && row.host, row.project].filter(Boolean).join(" · ") }}
                </small>
              </td>
              <td data-label="Image" class="mono">{{ row.image }}</td>
              <td data-label="Status">
                <span class="update-state" :class="row.status" :title="row.error || row.message">{{ LABELS[row.status] || row.status }}</span>
                <small v-if="row.status === 'error'">{{ row.error }}</small>
              </td>
              <td class="update-action">
                <template v-if="row.update_available && mayUpdate(row)">
                  <template v-if="asked === row.container_id">
                    <small>The container restarts.</small>
                    <button type="button" class="updates-btn primary" @click="update(row)">Yes, update</button>
                    <button type="button" class="updates-btn" @click="asked = null">Cancel</button>
                  </template>
                  <button v-else type="button" class="updates-btn" :disabled="working.has(row.container_id)" @click="asked = row.container_id">
                    {{ working.has(row.container_id) ? "Updating..." : "Update" }}
                  </button>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-else class="updates-empty">{{ emptyText }}</p>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from "vue";
import { apiFetch } from "../utils/apiFetch";
import { actionsAllowed, hasSeveralHosts, HOST_TIMEOUT, hostState, pageOnHost } from "../utils/hosts";
import { sharedState, showToast, userCanDelete, userCanStart } from "../utils/sharedState";

const LABELS = {
  update_available: "Newer image",
  up_to_date: "Up to date",
  pinned: "Fixed version",
  local_only: "Built here",
  unknown: "Not known",
  error: "Check failed",
};

const answers = ref({});
const errors = ref({});
const showAll = ref(false);
const asked = ref(null);
const working = ref(new Set());
let timer = null;
let left = false;

const rows = computed(() => Object.entries(answers.value).flatMap(([host, a]) => a.containers.map((c) => ({ ...c, host }))));
const withUpdate = computed(() => rows.value.filter((r) => r.update_available));
const shown = computed(() => {
  const order = (r) => (r.update_available ? 0 : r.status === "error" ? 1 : 2);
  const list = showAll.value ? rows.value : rows.value.filter((r) => order(r) < 2);
  return [...list].sort((a, b) => order(a) - order(b) || a.name.localeCompare(b.name));
});
const checking = computed(() => Object.values(answers.value).some((a) => a.running));
const checkedAt = computed(() => Object.values(answers.value).map((a) => a.checked_at).filter(Boolean).sort()[0]);
const summary = computed(() => {
  if (!checkedAt.value) return "The registries are asked whether the images of your containers have changed.";
  const count = withUpdate.value.length;
  const news = count ? `${count} container${count === 1 ? " has" : "s have"} a newer image.` : "No newer images found.";
  return `${news} Last checked ${new Date(checkedAt.value).toLocaleString()}.`;
});
const emptyText = computed(() => {
  if (checking.value) return "Checking...";
  return rows.value.length ? "Everything is up to date." : "There are no containers to check.";
});

const mayUpdate = (row) => userCanStart(sharedState.currentUser, row.host) && userCanDelete(sharedState.currentUser, row.host);

async function ask(host, path, method = "GET") {
  const signal = host === hostState.local ? undefined : AbortSignal.timeout(HOST_TIMEOUT);
  const res = await apiFetch(path, { host, method, signal });
  const data = await res.json().catch(() => null);
  if (!res.ok) throw new Error(res.status === 404 ? `The DockLog on ${host} is too old for this list.` : data?.error || "No answer.");
  return data;
}

async function load(start = false) {
  clearTimeout(timer);
  const names = hostState.names.length ? hostState.names : [hostState.local];
  await Promise.all(
    names.map(async (host) => {
      try {
        let answer = await ask(host, start ? "/api/containers/updates/check" : "/api/containers/updates", start ? "POST" : "GET");
        if (!start && !answer.checked_at && !answer.running) answer = await ask(host, "/api/containers/updates/check", "POST");
        // A check that was just started may not say so yet.
        if (!answer.checked_at) answer.running = true;
        if (host !== hostState.active && !hostState.allowed[host]) hostState.allowed[host] = actionsAllowed(await ask(host, "/api/config"));
        answers.value = { ...answers.value, [host]: answer };
        errors.value = Object.fromEntries(Object.entries(errors.value).filter(([name]) => name !== host));
      } catch (err) {
        errors.value = { ...errors.value, [host]: err.name === "TimeoutError" ? `The host ${host} did not answer in time.` : err.message };
        answers.value = Object.fromEntries(Object.entries(answers.value).filter(([name]) => name !== host));
      }
    }),
  );
  if (checking.value && !left) timer = setTimeout(load, 1500);
}

async function check() {
  await load(true);
  if (!checking.value) timer = setTimeout(load, 700);
}

async function update(row) {
  asked.value = null;
  working.value = new Set(working.value).add(row.container_id);
  try {
    for (const step of ["pull-update", "recreate"]) {
      const res = await apiFetch(`/api/containers/${row.container_id}/${step}`, { method: "POST", host: row.host });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || "The update failed.");
      if (data.warning) showToast(row.name, data.warning, "warning", 9000);
    }
    const answer = answers.value[row.host];
    if (answer) answer.containers = answer.containers.filter((c) => c.container_id !== row.container_id);
    showToast("Updated", `${row.name} runs the newer image now.`, "success");
  } catch (err) {
    showToast(row.name, err.message, "error", 9000);
  } finally {
    const rest = new Set(working.value);
    rest.delete(row.container_id);
    working.value = rest;
  }
}

onMounted(() => load());
onUnmounted(() => {
  left = true;
  clearTimeout(timer);
});
</script>

<style scoped>
.updates-panel {
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  overflow: hidden;
}

.updates-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.9rem;
  padding: 0.9rem 1.1rem;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border);
}

.updates-toolbar > div {
  flex: 1 1 260px;
}

h1 {
  margin: 0;
  font-size: 1rem;
  color: var(--text-main);
}

.updates-toolbar p,
small {
  margin: 0.2rem 0 0;
  font-size: 0.78rem;
  color: var(--text-dim);
}

td small {
  display: block;
}

.only-updates {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.8rem;
  color: var(--text-dim);
}

.updates-btn {
  padding: 0.42rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
}

.updates-btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}

.updates-btn:disabled {
  opacity: 0.65;
  cursor: default;
}

.updates-scroll {
  overflow-x: auto;
}

.updates-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.84rem;
}

.updates-table th,
.updates-table td {
  padding: 0.7rem 1.1rem;
  text-align: left;
  border-bottom: 1px solid var(--border);
}

.updates-table th {
  font-size: 0.7rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-dim);
}

.updates-table a {
  font-weight: 700;
  color: var(--text-main);
  text-decoration: none;
}

.updates-table a:hover {
  color: var(--accent);
}

.updates-table .update-action {
  text-align: right;
}

.update-action small {
  display: inline;
}

.update-action > * + * {
  margin-left: 0.4rem;
}

.update-state {
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-dim);
}

.update-state.update_available {
  color: var(--accent);
}

.update-state.error {
  color: var(--error);
}

.mono {
  font-family: var(--font-mono);
  font-size: 0.78rem;
  overflow-wrap: anywhere;
}

.updates-error {
  margin: 0;
  padding: 0.6rem 1.1rem;
  font-size: 0.82rem;
  color: var(--error);
  border-bottom: 1px solid var(--border);
}

.updates-empty {
  padding: 2.5rem 1rem;
  text-align: center;
  color: var(--text-dim);
}
</style>
