<template>
  <Teleport to="body">
    <div class="modal-overlay" @click.self="close" @keydown.esc="close">
      <div class="modal-content shadow-2xl compose-config-modal" role="dialog" aria-modal="true" :aria-label="title" :aria-busy="Boolean(saving)">
        <div class="compose-modal-head">
          <div>
            <div class="compose-head-title-row">
              <h3>{{ title }}</h3>
              <span v-if="data" class="compose-source-badge mono" :class="`src-${data.source}`">{{ SOURCES[data.source] }}</span>
            </div>
            <span class="compose-modal-sub mono">{{ current || "docker-compose.yml" }}<template v-if="hasSeveralHosts()"> · {{ targetHost }}</template></span>
          </div>
          <div class="compose-modal-head-actions">
            <input ref="filePicker" type="file" accept=".yml,.yaml" hidden @change="loadLocalFile" />
            <button v-if="editable" type="button" class="head-btn" :disabled="Boolean(saving)" @click="filePicker.click()">Load File</button>
            <button type="button" class="head-btn" :disabled="!yaml" @click="copyYaml">Copy</button>
            <button type="button" class="head-btn" :disabled="Boolean(saving)" @click="close">Close</button>
          </div>
        </div>

        <div v-if="loading" class="compose-config-loading">Loading Compose configuration...</div>
        <div v-else class="compose-config-body">
          <template v-if="!current">
            <div class="compose-field-row">
              <label class="compose-field-label" for="compose-project-input">Project Name</label>
              <input id="compose-project-input" v-model.trim="name" type="text" class="compose-project-input mono" placeholder="my-stack" autocapitalize="none" autocomplete="off" :disabled="Boolean(saving)" />
            </div>
            <div v-if="hosts.length > 1" class="compose-field-row">
              <label class="compose-field-label" for="compose-host-input">Host</label>
              <select id="compose-host-input" v-model="targetHost" class="compose-project-input" :disabled="Boolean(saving)">
                <option v-for="h in hosts" :key="h" :value="h">{{ h }}</option>
              </select>
            </div>
          </template>

          <div v-else-if="data" class="compose-meta-grid">
            <div class="compose-meta-item">
              <span class="meta-lbl">Working Directory</span>
              <span class="meta-val mono">{{ data.working_dir || "—" }}</span>
            </div>
            <div class="compose-meta-item">
              <label class="meta-lbl" for="compose-file-select">Config File</label>
              <select v-if="editable && data.files.length > 1" id="compose-file-select" class="rows-select mono" :value="data.file" :disabled="Boolean(saving)" @change="switchFile">
                <option v-for="f in data.files" :key="f" :value="f">{{ f }}</option>
              </select>
              <span v-else class="meta-val mono">{{ data.file || data.files?.join(", ") || "—" }}</span>
            </div>
          </div>

          <div v-if="data && !editable" class="compose-info-banner">
            This is made from the settings of the running containers. It is not the Compose file itself.
            <template v-if="data.reason && userIsAdmin(sharedState.currentUser)">{{ data.reason }}</template>
          </div>

          <textarea
            v-if="editable || data"
            v-model="yaml"
            class="compose-yaml-editor mono"
            aria-label="Compose file"
            spellcheck="false"
            autocapitalize="none"
            wrap="off"
            rows="16"
            :readonly="!editable"
            :disabled="Boolean(saving)"
          ></textarea>

          <div v-if="error" class="compose-error-box mono" role="alert">{{ error }}</div>
          <pre v-if="output" class="compose-output-box mono">{{ output }}</pre>

          <div v-if="editable" class="compose-editor-footer">
            <div class="compose-editor-btns">
              <button type="button" class="head-btn" :disabled="Boolean(saving)" @click="save(false)">{{ saving === "save" ? "Saving..." : "Save" }}</button>
              <button type="button" class="new-stack-btn" :disabled="Boolean(saving)" @click="save(true)">{{ saving === "deploy" ? "Deploying..." : "Save & Deploy" }}</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, onMounted, ref } from "vue";
import { apiFetch } from "../../utils/apiFetch";
import { copyText } from "../../utils/clipboard";
import { hasSeveralHosts } from "../../utils/hosts";
import { sharedState, showToast, userIsAdmin } from "../../utils/sharedState";

const props = defineProps({
  // Empty for a new stack.
  project: { type: String, default: "" },
  host: { type: String, required: true },
  // Where a new stack can go.
  hosts: { type: Array, default: () => [] },
});
const emit = defineEmits(["saved", "close"]);

const SOURCES = { host_file: "Host File", managed: "Managed File", reconstructed: "Generated from Containers" };
const EXAMPLE = `services:
  app:
    image: nginx:alpine
    ports:
      - "8080:80"
    restart: unless-stopped
`;

// The project that is open. A new stack gets one with its first save.
const current = ref(props.project);
const name = ref("");
const targetHost = ref(props.host);
const data = ref(null);
const yaml = ref(props.project ? "" : EXAMPLE);
const opened = ref(yaml.value);
const loading = ref(Boolean(props.project));
const saving = ref("");
const error = ref("");
const output = ref("");
const filePicker = ref(null);

const editable = computed(() => !current.value || data.value?.editable === true);
const title = computed(() => {
  if (!current.value) return "New Compose Stack";
  return editable.value ? "Compose File" : "Compose Config";
});

const addressOf = (project) => `/api/compose/${encodeURIComponent(project)}`;
const mayDiscard = () => yaml.value === opened.value || window.confirm("Discard your changes to this file?");

function close() {
  if (!saving.value && mayDiscard()) emit("close");
}

async function open(file = "") {
  loading.value = true;
  error.value = "";
  try {
    const query = file ? `?file=${encodeURIComponent(file)}` : "";
    const res = await apiFetch(addressOf(current.value) + query, { host: targetHost.value });
    const body = await res.json().catch(() => ({}));
    if (res.ok) {
      data.value = body;
      yaml.value = opened.value = body.content;
    } else {
      error.value = body.error || "The Compose file could not be loaded.";
    }
  } catch {
    error.value = "The Compose file could not be loaded. Check your connection.";
  } finally {
    loading.value = false;
  }
}

function switchFile(event) {
  const file = event.target.value;
  event.target.value = data.value.file;
  if (mayDiscard()) open(file);
}

async function save(deploy) {
  if (saving.value) return;
  error.value = output.value = "";
  const isNew = !current.value;
  const project = current.value || name.value;
  if (!project) {
    error.value = "Give the project a name.";
    return;
  }
  saving.value = deploy ? "deploy" : "save";
  try {
    const res = await apiFetch(addressOf(project), {
      method: isNew ? "POST" : "PUT",
      host: targetHost.value,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ yaml: yaml.value, deploy, file: data.value?.file, version: data.value?.version }),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      error.value = body.error || "The Compose file could not be saved.";
      if (body.saved) {
        // The file is on the server now, so the next save needs its new version.
        error.value = `The file is saved, but the deploy failed.
${error.value}`;
        emit("saved");
        await refreshVersion(project);
      }
      return;
    }
    showToast("Success", deploy ? `Deployed ${project}.` : `Saved ${project}.`, "success");
    opened.value = yaml.value;
    emit("saved");
    if (deploy || isNew) emit("close");
    else {
      output.value = body.output || "";
      await refreshVersion(project);
    }
  } catch {
    error.value = "No answer from the server. It may still be working: check the stack before you try again.";
  } finally {
    saving.value = "";
  }
}

// Takes the new version of the file, and keeps the messages of the save.
async function refreshVersion(project) {
  const query = data.value ? `?file=${encodeURIComponent(data.value.file)}` : "";
  const res = await apiFetch(addressOf(project) + query, { host: targetHost.value });
  if (!res.ok) return;
  const body = await res.json();
  if (body.editable && body.content === yaml.value) {
    data.value = body;
    opened.value = body.content;
    current.value = project;
  }
}

async function loadLocalFile(event) {
  const file = event.target.files?.[0];
  event.target.value = "";
  if (!file) return;
  try {
    yaml.value = await file.text();
    error.value = "";
  } catch {
    error.value = "The selected file could not be read.";
  }
}

async function copyYaml() {
  try {
    await copyText(yaml.value);
    showToast("Copied", "Compose YAML copied to clipboard", "info");
  } catch {
    showToast("Copy failed", "Clipboard unavailable", "warning");
  }
}

onMounted(() => {
  if (props.project) open();
});
</script>

<style scoped>
.compose-config-modal {
  max-width: 760px;
  width: 92vw;
  padding: 1.35rem;
  border-radius: 16px;
}

.compose-modal-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  margin-bottom: 1rem;
}

.compose-modal-head h3 {
  margin: 0;
  font-size: 1.05rem;
  font-weight: 800;
  color: var(--text-main);
}

.compose-head-title-row {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.compose-source-badge {
  font-size: 0.65rem;
  font-weight: 700;
  padding: 0.14rem 0.45rem;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
}

.compose-source-badge.src-host_file {
  color: #10b981;
  border-color: rgba(16, 185, 129, 0.3);
  background: rgba(16, 185, 129, 0.12);
}

.compose-source-badge.src-managed {
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.3);
  background: rgba(14, 165, 233, 0.12);
}

.compose-source-badge.src-reconstructed {
  color: #f59e0b;
  border-color: rgba(245, 158, 11, 0.3);
  background: rgba(245, 158, 11, 0.12);
}

.compose-modal-sub {
  font-size: 0.76rem;
  color: #38bdf8;
}

.compose-modal-head-actions {
  display: flex;
  gap: 0.45rem;
}

.compose-config-loading {
  padding: 2rem;
  text-align: center;
  color: var(--text-mute);
  font-size: 0.84rem;
}

.compose-meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
  margin-bottom: 0.9rem;
}

.compose-meta-item {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  padding: 0.65rem 0.85rem;
  border-radius: 9px;
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.meta-lbl {
  font-size: 0.64rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--text-mute);
}

.meta-val {
  font-size: 0.76rem;
  color: var(--text-main);
  word-break: break-all;
}

@media (max-width: 640px) {
  .compose-meta-grid {
    grid-template-columns: 1fr;
  }
}

.new-stack-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.42rem 0.85rem;
  border-radius: 8px;
  border: 1px solid #0284c7;
  background: #0284c7;
  color: #ffffff;
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.new-stack-btn:hover:not(:disabled) {
  background: #0369a1;
  border-color: #0369a1;
}

.new-stack-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.compose-field-row {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 0.9rem;
}

.compose-field-label {
  font-size: 0.7rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--text-mute);
}

.compose-project-input {
  padding: 0.5rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  font-size: 0.82rem;
  outline: none;
}

.compose-project-input:focus {
  border-color: #38bdf8;
}

.compose-info-banner {
  margin-bottom: 0.75rem;
  padding: 0.65rem 0.85rem;
  border-radius: 8px;
  background: rgba(14, 165, 233, 0.1);
  border: 1px solid rgba(56, 189, 248, 0.25);
  color: #38bdf8;
  font-size: 0.76rem;
}

.compose-yaml-editor {
  width: 100%;
  box-sizing: border-box;
  padding: 0.9rem 1rem;
  border-radius: 10px;
  background: #090d16;
  border: 1px solid #1e293b;
  color: #e2e8f0;
  font-size: 0.77rem;
  line-height: 1.55;
  resize: vertical;
  outline: none;
}

.compose-yaml-editor:focus {
  border-color: #38bdf8;
}

.compose-error-box {
  max-height: 160px;
  overflow: auto;
  margin-top: 0.7rem;
  padding: 0.65rem 0.85rem;
  border-radius: 8px;
  background: rgba(var(--error-rgb), 0.12);
  border: 1px solid rgba(var(--error-rgb), 0.35);
  color: var(--error);
  font-size: 0.75rem;
  white-space: pre-wrap;
}

.compose-output-box {
  margin-top: 0.7rem;
  padding: 0.65rem 0.85rem;
  border-radius: 8px;
  background: #030712;
  border: 1px solid #1e293b;
  color: #94a3b8;
  font-size: 0.72rem;
  max-height: 130px;
  overflow: auto;
  white-space: pre-wrap;
}

.compose-editor-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  margin-top: 0.95rem;
}

.compose-editor-btns {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-left: auto;
}
.head-btn {
  padding: 0.3rem 0.7rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 0.74rem;
  font-weight: 700;
  cursor: pointer;
}

.head-btn:hover:not(:disabled) {
  border-color: var(--border-active);
  color: var(--text-main);
}

.head-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.mono {
  font-family: var(--font-mono);
}

.compose-config-modal {
  max-height: calc(100dvh - 2rem);
  overflow-y: auto;
}

@media (max-width: 640px) {
  .compose-config-modal {
    width: 100%;
    padding: 1rem;
  }
  .compose-modal-head {
    flex-direction: column;
  }
  .compose-editor-btns {
    width: 100%;
  }
  .compose-editor-btns > * {
    flex: 1;
    justify-content: center;
  }
}
</style>
