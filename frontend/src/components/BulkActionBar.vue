<template>
  <div class="bulk-bar" role="region" aria-label="Actions for the selected containers">
    <strong>{{ selected.length }} selected</strong>
    <template v-if="!pending">
      <button
        v-for="choice in choices"
        :key="choice.key"
        type="button"
        class="bulk-btn"
        :class="{ danger: choice.key === 'remove' }"
        @click="pending = choice"
      >
        {{ choice.label }} {{ choice.containers.length }}
      </button>
      <span v-if="!choices.length" class="bulk-note">You have no permission for actions on these.</span>
      <button type="button" class="bulk-link" @click="$emit('clear')">Clear selection</button>
    </template>
    <template v-else>
      <span class="bulk-note bulk-names">
        {{ pending.label }} {{ names }}?
        <template v-if="pending.key === 'remove'"> This can't be undone.</template>
      </span>
      <button type="button" class="bulk-btn" :class="{ danger: pending.key !== 'start' }" :disabled="busy" @click="run">
        {{ busy ? `${done} of ${pending.containers.length} done` : `Yes, ${pending.label.toLowerCase()}` }}
      </button>
      <button type="button" class="bulk-link" :disabled="busy" @click="pending = null">Cancel</button>
    </template>
  </div>
</template>

<script setup>
import { computed, ref, watch } from "vue";
import { fetchContainers } from "../composables/useContainers";
import { bulkChoices, runBulk } from "../utils/bulkActions";
import { sharedState, showToast } from "../utils/sharedState";

const props = defineProps({ selected: { type: Array, required: true } });
const emit = defineEmits(["clear"]);

// Keeps the containers that were shown when the button was pressed.
const pending = ref(null);
const busy = ref(false);
const done = ref(0);

const choices = computed(() => bulkChoices(props.selected, sharedState.currentUser));
const names = computed(() => pending.value.containers.map((c) => c.name).join(", "));

// What is asked must always match what is ticked.
watch(
  () => props.selected.map((c) => c.id).join(),
  () => {
    if (!busy.value) pending.value = null;
  },
);

async function run() {
  const { key, label, containers } = pending.value;
  busy.value = true;
  done.value = 0;
  const failed = await runBulk(containers, key, (count) => (done.value = count));
  busy.value = false;
  pending.value = null;
  const worked = containers.length - failed.length;
  if (failed.length) {
    const reasons = failed.map((f) => `${f.container.name}: ${f.reason}`).join(" ");
    showToast(`${label}: ${worked} of ${containers.length} worked`, reasons, "error", 9000);
  } else {
    showToast(label, `Done for ${worked} container${worked === 1 ? "" : "s"}.`, "success");
  }
  emit("clear");
  await fetchContainers();
}
</script>

<style scoped>
.bulk-bar {
  position: sticky;
  top: 0;
  z-index: 5;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
  padding: 0.6rem 1.1rem;
  font-size: 0.82rem;
  color: var(--text-main);
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border);
}

.bulk-btn {
  padding: 0.38rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-main);
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}

.bulk-btn.danger {
  color: var(--error);
  border-color: rgba(var(--error-rgb), 0.4);
}

.bulk-link {
  border: none;
  background: none;
  color: var(--text-dim);
  font: inherit;
  text-decoration: underline;
  cursor: pointer;
}

.bulk-note {
  color: var(--text-dim);
}

.bulk-names {
  overflow-wrap: anywhere;
}
</style>
