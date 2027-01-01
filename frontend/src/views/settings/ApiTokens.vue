<template>
  <div class="config-block">
    <div class="config-block-header">
      <span class="config-kicker">API TOKENS</span>
    </div>

    <div v-for="token in tokens" :key="token.id" class="config-row token-row">
      <div class="setting-text-col">
        <span class="setting-name">{{ token.name }}</span>
        <span class="setting-caption">{{ describe(token) }}</span>
      </div>
      <div class="token-actions">
        <template v-if="removing === token.id">
          <span class="setting-caption">Scripts with this token will stop working.</span>
          <button type="button" class="action-sub-btn" @click="remove(token.id)">Yes, delete</button>
          <button type="button" class="action-sub-btn" @click="removing = 0">Keep</button>
        </template>
        <button v-else type="button" class="action-sub-btn" @click="removing = token.id">Delete</button>
      </div>
    </div>

    <div v-if="created" class="token-form">
      <p><strong>Copy the token now.</strong> It is not shown again.</p>
      <code class="token-text">{{ created }}</code>
      <div class="token-fields">
        <button type="button" class="action-sub-btn" @click="copy">Copy</button>
        <button type="button" class="action-sub-btn" @click="created = ''">I have saved it</button>
      </div>
    </div>

    <form v-else class="token-form" @submit.prevent="create">
      <p>For scripts and monitoring. A token sees the same containers as you. Prometheus can read <code>{{ metricsAddress }}</code> with one.</p>
      <div class="token-fields">
        <input v-model="form.name" class="premium-input" aria-label="Name of the token" placeholder="Name, such as Prometheus" maxlength="60" required />
        <div class="custom-select-wrap">
          <select v-model="form.read_only" aria-label="What the token may do">
            <option v-for="option in RIGHTS" :key="option.value" :value="option.value">{{ option.label }}</option>
          </select>
        </div>
        <div class="custom-select-wrap">
          <select v-model="form.days" aria-label="How long the token is valid">
            <option v-for="option in DURATIONS" :key="option.value" :value="option.value">{{ option.label }}</option>
          </select>
        </div>
        <input v-if="!sharedState.currentUser?.sso_only" v-model="form.password" type="password" class="premium-input" aria-label="Your password" placeholder="Your password" autocomplete="current-password" required />
        <button class="action-sub-btn" :disabled="busy">Create token</button>
      </div>
      <p v-if="error" class="token-error" role="alert">{{ error }}</p>
    </form>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import { apiFetch } from "../../utils/apiFetch";
import { readApiError } from "../../utils/authSession";
import { copyText } from "../../utils/clipboard";
import { sharedState, showToast } from "../../utils/sharedState";

const RIGHTS = [
  { value: "true", label: "Read only" },
  { value: "false", label: "Everything I may do" },
];
const DURATIONS = [
  { value: "30", label: "30 days" },
  { value: "90", label: "90 days" },
  { value: "365", label: "1 year" },
  { value: "0", label: "No end date" },
];
const metricsAddress = `${location.origin}/metrics`;

const tokens = ref([]);
const created = ref("");
const error = ref("");
const busy = ref(false);
const removing = ref(0);
const form = reactive({ name: "", read_only: "true", days: "90", password: "" });

const day = (seconds) => new Date(seconds * 1000).toLocaleDateString(undefined, { dateStyle: "medium" });

function describe(token) {
  const parts = [token.read_only ? "Read only" : "Everything you may do"];
  if (!token.expires_at) parts.push("no end date");
  else parts.push(`${token.expires_at * 1000 < Date.now() ? "expired" : "valid until"} ${day(token.expires_at)}`);
  parts.push(token.last_used ? `last used ${day(token.last_used)}` : "never used");
  return parts.join(" · ");
}

async function load() {
  const res = await apiFetch("/api/user/tokens");
  if (!res.ok) throw await readApiError(res, "The API tokens could not be loaded.");
  tokens.value = (await res.json()).tokens;
}

async function run(task) {
  busy.value = true;
  error.value = "";
  try {
    await task();
  } catch (problem) {
    error.value = problem.message;
  } finally {
    busy.value = false;
  }
}

const create = () =>
  run(async () => {
    const body = new FormData();
    for (const [name, value] of Object.entries(form)) body.append(name, value);
    const res = await apiFetch("/api/user/tokens", { method: "POST", body });
    if (!res.ok) throw await readApiError(res, "The token could not be created.");
    created.value = (await res.json()).token;
    form.name = form.password = "";
    await load();
  });

const remove = (id) =>
  run(async () => {
    removing.value = 0;
    const res = await apiFetch(`/api/user/tokens/${id}`, { method: "DELETE" });
    if (!res.ok && res.status !== 404) throw await readApiError(res, "The token could not be deleted.");
    await load();
  });

async function copy() {
  await copyText(created.value);
  showToast("Copied", "The token is in the clipboard.", "success");
}

onMounted(() => run(load));
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.token-form {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.85rem;
  padding: 1rem 1.25rem;
  font-size: 0.82rem;
}

.token-form p {
  margin: 0;
}

.token-text {
  overflow-wrap: anywhere;
  user-select: all;
}

.token-fields,
.token-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}

.token-fields .premium-input {
  width: 14rem;
}

.token-error {
  color: var(--error);
}

@media (max-width: 600px) {
  .token-row {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
