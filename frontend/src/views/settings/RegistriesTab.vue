<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header">
      <h2 class="panel-title">Registries</h2>
      <p class="panel-subtitle">Sign-ins for private images. DockLog uses them to pull images, to look for newer ones and for Compose stacks.</p>
    </div>

    <div class="config-block">
      <div v-for="entry in entries" :key="entry.server" class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">{{ entry.server === "docker.io" ? "Docker Hub" : entry.server }}</span>
          <span class="setting-caption">Signs in as {{ entry.username }}</span>
          <span v-if="entry.problem" class="registry-error">{{ entry.problem }}</span>
        </div>
        <div class="registry-actions">
          <template v-if="removing === entry.server">
            <span class="setting-caption">Forget this sign-in?</span>
            <button type="button" class="action-sub-btn" @click="remove(entry.server)">Yes, remove</button>
            <button type="button" class="action-sub-btn" @click="removing = ''">Keep</button>
          </template>
          <template v-else>
            <button type="button" class="action-sub-btn" @click="change(entry)">Change</button>
            <button type="button" class="action-sub-btn" @click="removing = entry.server">Remove</button>
          </template>
        </div>
      </div>
      <div v-if="loadError" class="config-row">
        <span class="registry-error">{{ loadError }}</span>
        <button type="button" class="action-sub-btn" @click="load">Try again</button>
      </div>
      <div v-else-if="loaded && !entries.length" class="config-row">
        <span class="setting-caption">No sign-ins yet. Public images work without one.</span>
      </div>
    </div>

    <form class="registry-form" @submit.prevent="save">
      <h3>Add or change a sign-in</h3>
      <div class="registry-fields">
        <label>
          <span>Registry</span>
          <input v-model="form.server" class="premium-input" placeholder="ghcr.io" autocomplete="off" autocapitalize="off" spellcheck="false" required />
        </label>
        <label>
          <span>User name</span>
          <input v-model="form.username" class="premium-input" autocomplete="off" autocapitalize="off" spellcheck="false" required />
        </label>
        <label>
          <span>Password or access token</span>
          <input ref="passwordField" v-model="form.password" type="password" class="premium-input" autocomplete="new-password" required />
        </label>
      </div>
      <p class="setting-caption">
        For Docker Hub, enter docker.io. An access token that may only read images is safer than your password. It is saved encrypted and never shown again.
      </p>
      <p v-if="saveError" class="registry-error" role="alert">{{ saveError }}</p>
      <button type="submit" class="modal-btn confirm registry-save" :disabled="busy">{{ busy ? "Signing in..." : "Test and save" }}</button>
    </form>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import { apiFetch } from "../../utils/apiFetch";
import { readApiError } from "../../utils/authSession";
import { showToast } from "../../utils/sharedState";

const entries = ref([]);
const loaded = ref(false);
const loadError = ref("");
const saveError = ref("");
const removing = ref("");
const busy = ref(false);
const form = reactive({ server: "", username: "", password: "" });
const passwordField = ref(null);

async function load() {
  loadError.value = "";
  try {
    const res = await apiFetch("/api/admin/registries");
    if (!res.ok) throw await readApiError(res, "The registries could not be loaded.");
    entries.value = (await res.json()).registries;
    loaded.value = true;
  } catch (err) {
    loadError.value = err.message;
  }
}

function change(entry) {
  Object.assign(form, { server: entry.server, username: entry.username, password: "" });
  passwordField.value.focus();
}

async function save() {
  busy.value = true;
  saveError.value = "";
  try {
    const res = await apiFetch("/api/admin/registries", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(form),
    });
    if (!res.ok) throw await readApiError(res, "The sign-in could not be saved.");
    const { server } = await res.json();
    Object.assign(form, { server: "", username: "", password: "" });
    showToast("Saved", `DockLog now signs in to ${server}`, "success");
    await load();
  } catch (err) {
    saveError.value = err.message;
  } finally {
    busy.value = false;
  }
}

async function remove(server) {
  removing.value = "";
  const res = await apiFetch(`/api/admin/registries/${encodeURIComponent(server)}`, { method: "DELETE" });
  if (!res.ok && res.status !== 404) {
    showToast("Error", (await readApiError(res, "The sign-in could not be removed.")).message, "error");
  }
  await load();
}

onMounted(load);
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.registry-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;
}

.registry-error {
  margin: 0;
  color: var(--error);
  font-size: 0.8rem;
}

.registry-form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-top: 1.5rem;
}

.registry-form h3 {
  margin: 0;
  font-size: 0.95rem;
}

.registry-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
  gap: 1rem;
}

.registry-fields span {
  display: block;
  margin-bottom: 0.35rem;
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--text-dim);
}

.registry-fields input {
  width: 100%;
  min-width: 0;
}

.registry-save {
  align-self: flex-start;
  flex: none;
  padding: 0.6rem 1.25rem;
  box-shadow: none;
}
</style>
