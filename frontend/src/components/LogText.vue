<template>
  <span class="log-text">
    <template v-if="json">
      <button type="button" class="json-toggle" :aria-expanded="open" :aria-label="open ? 'Hide the JSON' : 'Show the JSON'" @click="open = !open">
        {{ open ? "▾" : "▸" }}
      </button>
      <span v-if="json.level" class="json-level" :class="json.level">{{ json.level }}</span>
      <!-- highlightLog escapes the text -->
      <span v-if="json.message" class="json-message" v-html="mark(json.message)"></span>
      <template v-if="!open">
        <span v-for="[name, value] in json.fields" :key="name" class="json-field"><span class="json-key">{{ name }}=</span><span v-html="mark(value)"></span></span>
      </template>
      <span v-else class="json-pretty" v-html="mark(json.pretty)"></span>
    </template>
    <span v-else v-html="highlightLog(message, pattern)"></span>
  </span>
</template>

<script setup>
import { computed, ref } from "vue";
import { readJsonLog } from "../utils/jsonLog";
import { highlightLog } from "../utils/logHighlight";
import { stripColors } from "../utils/logFilter";
import { sharedState } from "../utils/sharedState";

const { message, pattern = null } = defineProps({ message: String, pattern: RegExp });

const open = ref(false);
const json = computed(() => (sharedState.logSettings?.formatJson === false ? null : readJsonLog(stripColors(message))));

const mark = (text) => highlightLog(text, pattern);
</script>

<style scoped>
.json-toggle {
  padding: 0 0.3rem 0 0;
  border: 0;
  background: none;
  color: var(--text-mute);
  font: inherit;
  cursor: pointer;
}

.json-level {
  margin-right: 0.6em;
  font-weight: 700;
  text-transform: uppercase;
  color: #10b981;
}

.json-level.error {
  color: #f87171;
}

.json-level.warn {
  color: #f59e0b;
}

.json-level.debug {
  color: var(--text-mute);
}

.json-message {
  margin-right: 0.8em;
}

.json-field {
  margin-right: 0.8em;
  opacity: 0.85;
}

.json-key {
  color: #38bdf8;
}

[data-theme="light"] .json-key {
  color: #0369a1;
}

.json-pretty {
  display: block;
  margin: 0.25rem 0 0.25rem 1.1rem;
  white-space: pre-wrap;
}
</style>
