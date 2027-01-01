<template>
  <div class="mutes">
    <form class="mute-form" @submit.prevent="save">
      <p class="hint">
        Alerts about a muted container are kept in the history but not sent. Use it for updates and maintenance.
      </p>
      <div class="mute-fields">
        <label class="mute-field wide">
          <span>Container</span>
          <input v-model="target" list="mute-containers" placeholder="shop-db, shop-* or * for all" required autocomplete="off" />
          <datalist id="mute-containers">
            <option v-for="name in names" :key="name" :value="name" />
          </datalist>
        </label>
        <label class="mute-field">
          <span>How long</span>
          <select v-model="period">
            <option v-for="option in PERIODS" :key="option.value" :value="option.value">{{ option.label }}</option>
          </select>
        </label>
        <template v-if="period === 'custom'">
          <label class="mute-field">
            <span>From</span>
            <input v-model="from" type="datetime-local" required />
          </label>
          <label class="mute-field">
            <span>To</span>
            <input v-model="to" type="datetime-local" required />
          </label>
        </template>
        <label class="mute-field wide">
          <span>Reason (optional)</span>
          <input v-model="reason" maxlength="500" placeholder="Database update" autocomplete="off" />
        </label>
        <button type="submit" class="new-rule-btn" :disabled="busy">Mute</button>
      </div>
    </form>

    <p v-if="!mutes.length" class="loading-state">Nothing is muted.</p>
    <div v-for="mute in mutes" v-else :key="mute.id" class="mute-row">
      <div>
        <strong class="rule-name">{{ mute.target === '*' ? 'All containers' : mute.target }}</strong>
        <p class="hint">{{ describeMute(mute) }}{{ mute.reason ? ` · ${mute.reason}` : '' }} · by {{ mute.created_by }}</p>
      </div>
      <button type="button" class="page-btn" :disabled="busy" @click="remove(mute)">Unmute</button>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from "vue";
import { createMute, deleteMute } from "../../services/alertService";
import { apiFetch } from "../../utils/apiFetch";
import { showToast } from "../../utils/sharedState";
import { describeMute, muteTimes } from "./mutes";

defineProps(["mutes"]);
const emit = defineEmits(["changed"]);

const PERIODS = [
  { value: 30, label: "30 minutes" },
  { value: 60, label: "1 hour" },
  { value: 240, label: "4 hours" },
  { value: 1440, label: "1 day" },
  { value: 10080, label: "1 week" },
  { value: 0, label: "Until I unmute it" },
  { value: "custom", label: "Choose dates" },
];

const names = ref([]);
const target = ref("");
const period = ref(60);
const from = ref("");
const to = ref("");
const reason = ref("");
const busy = ref(false);

async function save() {
  busy.value = true;
  try {
    const mute = await createMute({
      target: target.value,
      reason: reason.value,
      ...muteTimes(period.value, from.value, to.value),
    });
    showToast("Alerts muted", mute.target === "*" ? "All containers" : mute.target, "success");
    target.value = "";
    reason.value = "";
    emit("changed");
  } catch (err) {
    showToast("Could not mute", err.message, "error");
  } finally {
    busy.value = false;
  }
}

async function remove(mute) {
  busy.value = true;
  try {
    await deleteMute(mute.id);
  } catch (err) {
    showToast("Could not unmute", err.message, "error");
  } finally {
    busy.value = false;
    emit("changed");
  }
}

onMounted(async () => {
  const res = await apiFetch("/api/containers").catch(() => null);
  if (res?.ok) names.value = (await res.json()).map((c) => c.name).sort();
});
</script>

<style scoped src="./alerts.css"></style>

<style scoped>
.mute-form {
  padding: 1rem 1.1rem;
  border-bottom: 1px solid var(--border);
}

.hint {
  margin: 0;
}

.mute-fields {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.75rem;
  margin-top: 0.85rem;
}

.mute-field {
  display: grid;
  gap: 0.3rem;
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--text-dim);
}

.mute-field.wide {
  flex: 1 1 200px;
}

.mute-field input,
.mute-field select {
  min-width: 0;
  padding: 0.45rem 0.65rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-family: var(--font-main);
  font-size: 0.82rem;
}

.mute-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.85rem 1.1rem;
  border-bottom: 1px solid var(--border);
}
</style>
