<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header storage-panel-header">
      <div>
        <h2 class="panel-title">Hosts</h2>
        <p class="panel-subtitle">Show the containers of other servers in this DockLog. Each of them runs a small DockLog agent.</p>
      </div>
      <button type="button" class="modal-btn confirm add-host-btn" @click="edit({})">Add host</button>
    </div>

    <div class="config-block">
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">{{ local }}</span>
          <span class="setting-caption">The server this DockLog runs on.</span>
        </div>
        <span class="status-pill pill-success">This server</span>
      </div>

      <div v-for="host in hosts" :key="host.id || host.name" class="config-row host-row">
        <div class="setting-text-col host-text">
          <span class="setting-name">{{ host.name }}</span>
          <span class="setting-caption mono host-address">{{ host.url }}</span>
          <span v-if="problemOf(host)" class="setting-caption host-problem">{{ problemOf(host) }}</span>
          <span v-else-if="tests[host.name]?.ok" class="setting-caption">
            DockLog {{ tests[host.name].version }} · {{ allowedText(tests[host.name].allowed) }}
          </span>
          <span v-if="!host.id" class="setting-caption">Set with DOCKLOG_HOSTS, so change it there.</span>
        </div>
        <div class="host-actions">
          <span class="status-pill" :class="statusOf(host).style">{{ statusOf(host).text }}</span>
          <button type="button" class="action-sub-btn" :disabled="!!host.problem || tests[host.name]?.running" @click="test(host)">Test</button>
          <template v-if="host.id">
            <button type="button" class="action-sub-btn" @click="edit(host)">Edit</button>
            <button type="button" class="action-sub-btn" @click="removing = host">Remove</button>
          </template>
        </div>
      </div>

      <div v-if="loadError" class="config-row">
        <span class="host-problem">{{ loadError }}</span>
        <button type="button" class="action-sub-btn" @click="load">Try again</button>
      </div>
      <div v-else-if="loaded && !hosts.length" class="config-row">
        <span class="setting-caption">No other hosts yet. "Add host" gives you the command to run on the other server.</span>
      </div>
    </div>

    <p class="setting-caption">
      Every user sees all hosts, with the permissions and container patterns they have here. An action also has to be allowed on the host itself.
    </p>

    <HostEditor v-if="editing" :host="editing" @close="editing = null" @saved="onSaved" />

    <Teleport to="body">
      <Transition name="fade">
        <div v-if="removing" class="modal-overlay" @keydown.esc="removing = null">
          <div class="modal-content" role="dialog" aria-modal="true" aria-labelledby="remove-host-title">
            <div class="modal-text-center">
              <h3 id="remove-host-title">Remove {{ removing.name }}?</h3>
              <p>DockLog stops showing this host and forgets its secret. Its containers and its agent keep running.</p>
            </div>
            <div class="modal-actions">
              <button type="button" class="modal-btn cancel" @click="removing = null">Keep</button>
              <button type="button" class="modal-btn confirm error" :disabled="busy" @click="remove">Remove</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import HostEditor from "./HostEditor.vue";
import { apiFetch } from "../../utils/apiFetch";
import { readApiError } from "../../utils/authSession";
import { hostState } from "../../utils/hosts";
import { showToast } from "../../utils/sharedState";

const local = ref(hostState.local);
const hosts = ref([]);
const loaded = ref(false);
const loadError = ref("");
const tests = reactive({});
const editing = ref(null);
const removing = ref(null);
const busy = ref(false);

const problemOf = (host) => host.problem || tests[host.name]?.error || tests[host.name]?.warning;

function statusOf(host) {
  const result = tests[host.name];
  if (host.problem) return { text: "Not in use", style: "pill-error" };
  if (!result || result.running) return { text: "Checking", style: "pill-neutral" };
  return result.ok ? { text: "Connected", style: "pill-success" } : { text: "Not connected", style: "pill-error" };
}

function allowedText(allowed = {}) {
  const actions = Object.keys(allowed).filter((action) => allowed[action]);
  return actions.length ? `allows ${actions.join(", ")}` : "view only";
}

async function load() {
  loadError.value = "";
  try {
    const res = await apiFetch("/api/admin/hosts");
    if (!res.ok) throw await readApiError(res, "The hosts could not be loaded.");
    const data = await res.json();
    local.value = data.local;
    hosts.value = data.hosts;
    loaded.value = true;
    hosts.value.filter((host) => !host.problem).forEach(test);
  } catch (err) {
    loadError.value = err.message;
  }
}

async function test(host) {
  tests[host.name] = { running: true };
  try {
    const res = await apiFetch("/api/admin/hosts/test", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: host.name }),
    });
    if (!res.ok) throw await readApiError(res, "The test did not run.");
    tests[host.name] = await res.json();
  } catch (err) {
    tests[host.name] = { error: err.message };
  }
}

function edit(host) {
  const allowed = tests[host.name]?.allowed || {};
  editing.value = { ...host, allowed: Object.keys(allowed).filter((action) => allowed[action]) };
}

// The header and the container list use this list of names.
async function refreshNames() {
  const res = await apiFetch("/api/hosts");
  if (!res.ok) return;
  hostState.names = (await res.json()).hosts;
  hostState.allowed = {};
  if (!hostState.names.includes(hostState.active)) {
    // The page showed a host that is gone. Start afresh on this server.
    window.location.assign(`/settings?tab=hosts&host=${encodeURIComponent(hostState.local)}`);
  }
}

async function onSaved(name) {
  editing.value = null;
  showToast("Saved", `${name} is now one of your hosts`, "success");
  await Promise.all([load(), refreshNames()]);
}

async function remove() {
  busy.value = true;
  const { id, name } = removing.value;
  try {
    const res = await apiFetch(`/api/admin/hosts/${id}`, { method: "DELETE" });
    if (!res.ok && res.status !== 404) throw await readApiError(res, "The host could not be removed.");
    showToast("Removed", `${name} is no longer shown`, "success");
    removing.value = null;
    await Promise.all([load(), refreshNames()]);
  } catch (err) {
    showToast("Error", err.message, "error");
  } finally {
    busy.value = false;
  }
}

onMounted(load);
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.add-host-btn {
  padding: 0.6rem 1.25rem;
  box-shadow: none;
}

.host-text {
  min-width: 0;
}

.status-pill {
  flex-shrink: 0;
  white-space: nowrap;
}

.host-address {
  overflow-wrap: anywhere;
}

.host-problem {
  color: var(--error);
  font-size: 0.78rem;
}

.host-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;
  flex-shrink: 0;
}

.action-sub-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pill-error {
  background: rgba(var(--error-rgb), 0.1);
  color: var(--error);
  border: 1px solid rgba(var(--error-rgb), 0.3);
}

@media (max-width: 700px) {
  .host-row {
    flex-direction: column;
    align-items: stretch;
    gap: 0.75rem;
  }

  .host-actions {
    justify-content: flex-start;
  }
}
</style>
