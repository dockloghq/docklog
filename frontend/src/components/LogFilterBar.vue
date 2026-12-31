<template>
  <div class="filter-bar" role="search">
    <button type="button" class="filter-toggle mono" :class="{ on: filter.regex }" :aria-pressed="filter.regex"
      title="Use a regular expression" @click="update({ regex: !filter.regex })">.*</button>
    <button type="button" class="filter-toggle" :class="{ on: filter.caseSensitive }" :aria-pressed="filter.caseSensitive"
      title="Match upper and lower case" @click="update({ caseSensitive: !filter.caseSensitive })">Aa</button>
    <select :value="filter.level" aria-label="Level" @change="update({ level: $event.target.value })">
      <option value="">All levels</option>
      <option value="error">Errors</option>
      <option value="warn">Warnings</option>
      <option value="info">Info</option>
      <option value="debug">Debug</option>
    </select>
    <select :value="filter.range" aria-label="Time range" @change="update({ range: $event.target.value })">
      <option v-for="range in RANGES" :key="range.value" :value="range.value">{{ range.label }}</option>
    </select>
    <button type="button" class="filter-search" :disabled="searching || !hasFilter(filter)" @click="$emit('search')">
      {{ searching ? "Searching..." : "Search whole log" }}
    </button>
    <span class="filter-status" :class="{ failed: error }" role="status">{{ status }}</span>
    <button v-if="result || hasFilter(filter)" type="button" class="filter-clear" @click="$emit('clear')">
      {{ result ? clearLabel : "Clear" }}
    </button>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { RANGES, hasFilter } from "../utils/logFilter";

const props = defineProps({
  filter: { type: Object, required: true },
  result: { type: Object, default: null },
  searching: Boolean,
  error: { type: String, default: "" },
  loadedMatches: { type: Number, default: null },
  clearLabel: { type: String, default: "Back to live" },
});
const emit = defineEmits(["update:filter", "search", "clear"]);

const update = (change) => emit("update:filter", { ...props.filter, ...change });

const count = (value) => Number(value || 0).toLocaleString();

const status = computed(() => {
  if (props.error) return props.error;
  if (props.searching) return "";
  if (props.result) {
    const { matched, scanned, lines, partial } = props.result;
    const shown = lines.length < matched ? `, newest ${count(lines.length)} shown` : "";
    const stopped = partial ? " Stopped after 60 seconds, so newer lines may be missing. Choose a shorter time range." : "";
    return `${count(matched)} matches in ${count(scanned)} lines${shown}.${stopped}`;
  }
  return hasFilter(props.filter) && props.loadedMatches !== null ? `${count(props.loadedMatches)} matches in the loaded lines` : "";
});
</script>

<style scoped>
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1.25rem;
  border-bottom: 1px solid var(--border);
  background: var(--bg-subtle);
  font-size: 0.72rem;
}

.filter-bar button,
.filter-bar select {
  height: 28px;
  padding: 0 0.6rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.72rem;
  font-weight: 600;
  cursor: pointer;
}

.filter-bar .filter-toggle.on {
  border-color: var(--accent);
  color: var(--accent);
}

.filter-bar .filter-search {
  border-color: var(--accent);
}

.filter-bar button:disabled {
  opacity: 0.5;
  cursor: default;
}

.filter-status {
  flex: 1;
  min-width: 8rem;
  color: var(--text-mute);
}

.filter-status.failed {
  color: var(--error);
}
</style>
