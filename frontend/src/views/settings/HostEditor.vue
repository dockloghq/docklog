<template>
  <Teleport to="body">
    <div class="modal-overlay" @keydown.esc="emit('close')">
      <form class="modal-content host-editor" role="dialog" aria-modal="true" aria-labelledby="host-editor-title" @submit.prevent="save">
        <h3 id="host-editor-title">{{ host.id ? `Edit ${host.name}` : "Add host" }}</h3>

        <div class="step">
          <h4 v-if="!host.id">1. Name the other server</h4>
          <div class="fields">
            <label>
              <span>Name</span>
              <input ref="nameField" v-model="form.name" class="premium-input" placeholder="nas" maxlength="63" autocomplete="off" required />
            </label>
            <label>
              <span>Address of its agent</span>
              <input v-model="form.url" class="premium-input" placeholder="http://10.0.0.5:8000" inputmode="url" autocomplete="off" autocapitalize="off" spellcheck="false" required />
            </label>
          </div>
          <p class="hint">
            Use the address at which this server reaches the other one.
            <template v-if="form.url.trim().startsWith('http://')">Plain http:// is fine in a private network or VPN. Over the internet, use https://.</template>
          </p>
        </div>

        <div class="step">
          <h4 v-if="!host.id">2. Start the agent there</h4>
          <label>
            <span>Secret</span>
            <div class="secret-row">
              <input
                v-model="form.secret"
                :type="secretShown ? 'text' : 'password'"
                class="premium-input mono"
                :placeholder="host.id ? 'Saved. Leave empty to keep it.' : ''"
                autocomplete="new-password"
                spellcheck="false"
                :required="!host.id"
              />
              <button v-if="form.secret" type="button" class="small-btn" @click="secretShown = !secretShown">{{ secretShown ? "Hide" : "Show" }}</button>
              <button v-if="host.id" type="button" class="small-btn" @click="form.secret = newSecret()">New secret</button>
            </div>
          </label>
          <p class="hint">
            {{ host.id
              ? "The saved secret is never shown. A new one works only after you also set it on the other server."
              : "Made for this host. If an agent already runs there, enter its DOCKLOG_AGENT_SECRET instead and skip to step 3." }}
          </p>

          <template v-if="form.secret">
            <fieldset class="allowed">
              <legend>What may be done on that server</legend>
              <label v-for="action in AGENT_ACTIONS" :key="action">
                <input v-model="allowed" type="checkbox" :value="action" /> {{ action }}
              </label>
            </fieldset>
            <div class="setup-bar">
              <div role="group" aria-label="Format">
                <button type="button" class="small-btn" :class="{ active: format === 'command' }" :aria-pressed="format === 'command'" @click="format = 'command'">Command</button>
                <button type="button" class="small-btn" :class="{ active: format === 'compose' }" :aria-pressed="format === 'compose'" @click="format = 'compose'">Compose file</button>
              </div>
              <button type="button" class="small-btn" @click="copy">Copy</button>
            </div>
            <pre class="setup mono" tabindex="0" @copy="copySelection">{{ shownSetup }}</pre>
            <p class="hint">
              {{ format === "command"
                ? "Run this on the other server. It needs Docker, and nothing else."
                : "Save this as docker-compose.yml on the other server and run docker compose up -d." }}
              <template v-if="host.id && format === 'command'">Remove the old agent first with <code>docker rm -f docklog-agent</code>.</template>
              Keep the secret private: whoever has it controls Docker on that server.
            </p>
          </template>
        </div>

        <div class="step">
          <h4 v-if="!host.id">3. Test and save</h4>
          <p v-if="result" class="result" :class="result.ok && !result.warning ? 'good' : 'bad'" role="status">
            {{ result.error || result.warning || `Connected. DockLog ${result.version} answers and accepts the secret.` }}
          </p>
          <p v-else class="hint">Saving tests the connection first.</p>
        </div>

        <div class="modal-actions">
          <button type="button" class="modal-btn cancel" @click="emit('close')">Cancel</button>
          <button type="button" class="modal-btn cancel" :disabled="!!busy" @click="test">{{ busy === "test" ? "Testing" : "Test" }}</button>
          <button type="submit" class="modal-btn confirm" :disabled="!!busy">
            {{ busy === "save" ? "Saving" : failedTest ? "Save anyway" : "Save" }}
          </button>
        </div>
      </form>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from "vue";
import { AGENT_ACTIONS, agentSetup, newSecret } from "../../utils/agentSetup";
import { apiFetch } from "../../utils/apiFetch";
import { readApiError } from "../../utils/authSession";
import { copyText } from "../../utils/clipboard";
import { sharedState, showToast } from "../../utils/sharedState";

const { host } = defineProps({ host: { type: Object, required: true } });
const emit = defineEmits(["close", "saved"]);

const form = reactive({ name: host.name || "", url: host.url || "", secret: host.id ? "" : newSecret() });
const nameField = ref(null);
const secretShown = ref(false);
const allowed = ref(host.allowed || []);
const format = ref("command");
const busy = ref("");
const result = ref(null);
// Set when the test of exactly these values failed, so that they can still be
// saved, for example while the other server is off.
const failedTest = ref(false);

const setup = (secret) => agentSetup({ address: form.url, secret, version: sharedState.appVersion, allowed: allowed.value })[format.value];
const shownSetup = computed(() => setup(secretShown.value ? form.secret : "••••••••"));

watch(form, () => {
  result.value = null;
  failedTest.value = false;
});

async function copy() {
  try {
    await copyText(setup(form.secret));
    showToast("Copied", "It contains the secret", "success");
  } catch {
    secretShown.value = true;
    showToast("Not copied", "Select the text and copy it yourself", "error");
  }
}

// Selecting the text by hand would otherwise copy the dots.
function copySelection(event) {
  if (secretShown.value) return;
  event.preventDefault();
  event.clipboardData.setData("text/plain", setup(form.secret));
}

async function send(method, path) {
  const res = await apiFetch(`/api/admin/hosts${path}`, {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id: host.id || 0, ...form }),
  });
  if (!res.ok) throw await readApiError(res, "DockLog did not accept this.");
  return res.json();
}

async function runTest() {
  const answer = await send("POST", "/test");
  result.value = answer;
  failedTest.value = !answer.ok;
  return answer.ok;
}

async function during(name, work) {
  if (busy.value) return;
  busy.value = name;
  try {
    await work();
  } catch (err) {
    result.value = { error: err.message };
  } finally {
    busy.value = "";
  }
}

const test = () => during("test", runTest);

const save = () => during("save", async () => {
  if (!failedTest.value && !(await runTest())) return;
  const { name } = await send(host.id ? "PUT" : "POST", host.id ? `/${host.id}` : "");
  emit("saved", name);
});

onMounted(() => nameField.value?.focus());
</script>

<style scoped>
.modal-overlay {
  align-items: flex-start;
  overflow-y: auto;
}

.host-editor {
  max-width: 680px;
  margin: auto;
  border-radius: 16px;
}

h3 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 800;
}

h4 {
  margin: 0 0 0.75rem;
  font-size: 0.9rem;
  font-weight: 700;
}

.step {
  margin-top: 1.5rem;
}

.fields {
  display: grid;
  grid-template-columns: 1fr 2fr;
  gap: 1rem;
}

.step label > span,
legend {
  display: block;
  margin-bottom: 0.35rem;
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--text-dim);
}

.premium-input {
  width: 100%;
  min-width: 0;
}

.secret-row,
.setup-bar,
.setup-bar > div {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.setup-bar {
  justify-content: space-between;
  margin-bottom: 0.5rem;
}

.hint {
  margin: 0.5rem 0 0;
  font-size: 0.8rem;
  line-height: 1.5;
  color: var(--text-mute);
}

.small-btn {
  flex-shrink: 0;
  padding: 0.45rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
}

.small-btn:hover,
.small-btn.active {
  border-color: var(--accent);
}

.small-btn.active {
  color: var(--accent);
}

.allowed {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.25rem;
  margin: 1rem 0;
  padding: 0;
  border: 0;
}

.allowed label {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.85rem;
  text-transform: capitalize;
  cursor: pointer;
}

.setup {
  margin: 0;
  padding: 0.85rem 1rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  font-size: 0.75rem;
  line-height: 1.6;
  overflow-x: auto;
}

.result {
  margin: 0;
  padding: 0.7rem 0.9rem;
  border-radius: 10px;
  font-size: 0.85rem;
  line-height: 1.5;
}

.result.good {
  background: rgba(var(--success-rgb), 0.1);
  color: var(--success);
}

.result.bad {
  background: rgba(var(--error-rgb), 0.1);
  color: var(--error);
}

.modal-actions {
  margin-top: 1.5rem;
  flex-wrap: wrap;
}

@media (max-width: 600px) {
  .modal-overlay {
    padding: 0.75rem;
  }

  .host-editor {
    padding: 1.25rem;
  }

  .fields {
    grid-template-columns: 1fr;
  }

  .modal-actions {
    gap: 0.5rem;
  }

  .modal-btn {
    flex: 1;
    padding: 0.75rem 0.5rem;
  }
}
</style>
