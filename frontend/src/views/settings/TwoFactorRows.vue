<template>
  <div class="config-row auth-status-row">
    <div class="setting-text-col">
      <span class="setting-name">Two-factor sign-in</span>
      <span class="setting-caption">{{ caption }}</span>
    </div>
    <div class="row-actions">
      <span class="status-pill" :class="state.enabled ? 'pill-success' : 'pill-neutral'">{{ state.enabled ? "ON" : "OFF" }}</span>
      <button v-if="!step && !user?.sso_only && loaded" type="button" class="action-sub-btn" @click="open">
        {{ state.enabled ? "Turn off" : "Turn on" }}
      </button>
    </div>
  </div>

  <form v-if="step === 'on'" class="two-factor-form" @submit.prevent="turnOn">
    <p>Scan this with an authenticator app, such as Google Authenticator, 1Password or Aegis. Then enter the code that it shows.</p>
    <img :src="qrCode" alt="QR code for the authenticator app" width="180" height="180" />
    <p>No camera? Enter this key in the app: <code class="two-factor-key">{{ groupedSecret }}</code></p>
    <div class="two-factor-fields">
      <input v-model="code" class="premium-input" aria-label="Code from the app" placeholder="Code from the app" inputmode="numeric" autocomplete="one-time-code" required />
      <input v-model="password" class="premium-input" type="password" aria-label="Your password" placeholder="Your password" autocomplete="current-password" required />
      <button class="action-sub-btn" :disabled="busy">Turn on</button>
      <button type="button" class="action-sub-btn" @click="close">Cancel</button>
    </div>
    <p v-if="error" class="two-factor-error" role="alert">{{ error }}</p>
  </form>

  <form v-else-if="step === 'off'" class="two-factor-form" @submit.prevent="turnOff">
    <p>After this, your password alone is enough to sign in.</p>
    <div class="two-factor-fields">
      <input v-model="password" class="premium-input" type="password" aria-label="Your password" placeholder="Your password" autocomplete="current-password" required />
      <button class="action-sub-btn" :disabled="busy">Turn off</button>
      <button type="button" class="action-sub-btn" @click="close">Cancel</button>
    </div>
    <p v-if="error" class="two-factor-error" role="alert">{{ error }}</p>
  </form>

  <div v-else-if="step === 'codes'" class="two-factor-form">
    <p><strong>Save these recovery codes now.</strong> Each one signs you in once if you lose your phone. They are not shown again.</p>
    <pre class="recovery-codes">{{ codes.join("\n") }}</pre>
    <div class="two-factor-fields">
      <button type="button" class="action-sub-btn" @click="copyCodes">Copy</button>
      <button type="button" class="action-sub-btn" @click="close">I have saved them</button>
    </div>
  </div>

  <div class="config-row auth-status-row">
    <div class="setting-text-col">
      <span class="setting-name">Sign out everywhere</span>
      <span class="setting-caption">Ends your sessions in all other browsers. You stay signed in here, and API tokens keep working.</span>
    </div>
    <button type="button" class="action-sub-btn" :disabled="busy" @click="signOutEverywhere">Sign out everywhere</button>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from "vue";
import { renderSVG } from "uqr";
import { apiFetch } from "../../utils/apiFetch";
import { copyText } from "../../utils/clipboard";
import { sharedState, showToast } from "../../utils/sharedState";
import { secureStorage } from "../../utils/storage";

const state = reactive({ enabled: false, recovery_codes_left: 0 });
const loaded = ref(false);
const step = ref("");
const secret = ref("");
const uri = ref("");
const code = ref("");
const password = ref("");
const codes = ref([]);
const error = ref("");
const busy = ref(false);

const user = computed(() => sharedState.currentUser);
const caption = computed(() => {
  if (user.value?.sso_only) return "Your single sign-on provider takes care of this.";
  if (!state.enabled) return "Ask for a code from your phone in addition to your password.";
  return `Recovery codes left: ${state.recovery_codes_left}. For new ones, turn this off and on again.`;
});
const qrCode = computed(() => uri.value && `data:image/svg+xml,${encodeURIComponent(renderSVG(uri.value, { border: 3 }))}`);
const groupedSecret = computed(() => secret.value.replace(/(.{4})(?=.)/g, "$1 "));

async function request(address, options) {
  const response = await apiFetch(address, options);
  const data = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(data.error || "That did not work. Please try again.");
  return data;
}

async function run(task) {
  busy.value = true;
  error.value = "";
  try {
    await task();
  } catch (problem) {
    error.value = problem.message;
    if (!step.value) showToast("Error", problem.message, "error");
  } finally {
    busy.value = false;
  }
}

function form(values) {
  const body = new FormData();
  for (const [name, value] of Object.entries(values)) body.append(name, value);
  return { method: "POST", body };
}

async function load() {
  Object.assign(state, await request("/api/user/two-factor"));
  loaded.value = true;
}

function close() {
  step.value = "";
  secret.value = uri.value = code.value = password.value = error.value = "";
  codes.value = [];
}

const open = () =>
  run(async () => {
    if (!state.enabled) {
      const answer = await request("/api/user/two-factor/new", { method: "POST" });
      secret.value = answer.secret;
      uri.value = answer.uri;
    }
    step.value = state.enabled ? "off" : "on";
  });

const turnOn = () =>
  run(async () => {
    const answer = await request("/api/user/two-factor", form({ secret: secret.value, code: code.value, password: password.value }));
    close();
    codes.value = answer.recovery_codes;
    step.value = "codes";
    await load();
  });

const turnOff = () =>
  run(async () => {
    await request("/api/user/two-factor/off", form({ password: password.value }));
    close();
    showToast("Success", "Two-factor sign-in is off.", "success");
    await load();
  });

const signOutEverywhere = () =>
  run(async () => {
    const answer = await request("/api/user/sign-out-everywhere", { method: "POST" });
    secureStorage.setItem("token", answer.access_token);
    showToast("Success", "All your other sessions have ended.", "success");
  });

async function copyCodes() {
  await copyText(codes.value.join("\n"));
  showToast("Copied", "The recovery codes are in the clipboard.", "success");
}

onMounted(() => run(load));
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.row-actions,
.two-factor-fields {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}

.two-factor-form {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.85rem;
  padding: 1rem 1.25rem;
  border-top: 1px solid var(--border);
  font-size: 0.82rem;
}

.two-factor-form p {
  margin: 0;
}

.two-factor-form img {
  border-radius: 8px;
}

.two-factor-key {
  user-select: all;
  overflow-wrap: anywhere;
}

.two-factor-fields .premium-input {
  width: 12rem;
}

.two-factor-error {
  color: var(--error);
}

.recovery-codes {
  margin: 0;
  padding: 0.75rem 1rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-subtle);
  columns: 2;
  column-gap: 2rem;
}

@media (max-width: 600px) {
  .auth-status-row {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
