<template>
  <button type="button" class="project-header" :aria-expanded="!collapsed" @click="$emit('toggle')">
    <svg class="chevron" :class="{ collapsed }" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
      <polyline points="6 9 12 15 18 9"></polyline>
    </svg>
    <span class="project-name">{{ group.project || "Not in a Compose project" }}</span>
    <span class="project-meta mono">{{ group.running }}/{{ group.containers.length }} running</span>
    <span v-if="group.running" class="project-meta mono">
      CPU {{ formatCpuMetric(group.cpu) }} · MEM {{ formatCompactBytesSpace(group.memory) }}
    </span>
  </button>
</template>

<script setup>
import { formatCompactBytesSpace, formatCpuMetric } from "../utils/sharedState";

defineProps({
  group: { type: Object, required: true },
  collapsed: { type: Boolean, default: false },
});
defineEmits(["toggle"]);
</script>

<style scoped>
.project-header {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.35rem 0.75rem;
  width: 100%;
  padding: 0.6rem 1.1rem;
  border: 0;
  background: var(--bg-subtle);
  color: var(--text-main);
  font-family: inherit;
  text-align: left;
  cursor: pointer;
}
.project-header:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
.chevron {
  color: var(--text-mute);
  transition: transform 0.15s ease;
}
.chevron.collapsed {
  transform: rotate(-90deg);
}
.project-name {
  font-size: 0.85rem;
  font-weight: 700;
}
.project-meta {
  color: var(--text-mute);
  font-size: 0.72rem;
}
</style>
