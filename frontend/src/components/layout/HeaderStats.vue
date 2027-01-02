<template>
  <div class="header-stats" role="group" :aria-label="label" :title="label">
    <div v-for="stat in stats" :key="stat.name" class="h-stat" :class="live && usageLevel(stat.percent)">
      <div class="h-line">
        <span class="h-label">{{ stat.name }}</span>
        <span class="h-value">{{ live ? `${stat.percent}%` : "–" }}</span>
      </div>
      <div class="h-bar" aria-hidden="true">
        <div class="h-fill" :style="{ width: live ? `${Math.min(stat.percent, 100)}%` : 0 }"></div>
      </div>
      <small class="h-detail">{{ live ? stat.detail : "" }}</small>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { sharedState } from "../../utils/sharedState";
import { hasSeveralHosts, hostState } from "../../utils/hosts";
import { usageLevel, usedOfTotal } from "../../utils/usage";

const props = defineProps({
  // False until the first reading, and while the host does not answer.
  connected: { type: Boolean, default: false },
});

const live = computed(() => props.connected && Number(sharedState.systemStats?.total_memory) > 0);

const label = computed(() =>
  hasSeveralHosts() ? `System stats of ${hostState.active}` : "System stats",
);

// Rounded first, so that the color always fits the number on the screen.
const round = (percent, digits) => Number((Number(percent) || 0).toFixed(digits));

const stats = computed(() => {
  const { cpu, cores, memory, total_memory: total, disk_percent: disk } = sharedState.systemStats || {};
  return [
    {
      name: "CPU",
      percent: round(cpu, 1),
      detail: cores ? `${cores} core${cores > 1 ? "s" : ""}` : "",
    },
    {
      name: "MEM",
      percent: total ? round((Number(memory) / total) * 100, 0) : 0,
      detail: usedOfTotal(memory, total),
    },
    { name: "DISK", percent: round(disk, 0), detail: "Used space" },
  ];
});
</script>

<style scoped>
.header-stats {
  --yellow-text: #facc15;
  display: flex;
  gap: 1.5rem;
  white-space: nowrap;
}

/* Yellow text cannot be read on white, so it is darker there. The bar stays yellow. */
[data-theme="light"] .header-stats {
  --yellow-text: #a16207;
}

.h-stat {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  width: 6.75rem;
}

.h-line {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  line-height: 1.1;
}

.h-label {
  font-size: 0.65rem;
  font-weight: 800;
  color: var(--text-mute);
  letter-spacing: 0.05em;
}

.h-value {
  font-size: 0.82rem;
  font-weight: 800;
  color: var(--text-main);
  font-family: "JetBrains Mono", monospace;
  font-variant-numeric: tabular-nums;
}

.warning .h-value {
  color: var(--yellow-text);
}

.danger .h-value {
  color: var(--error);
}

.h-bar {
  height: 4px;
  border-radius: 2px;
  background: var(--border);
  overflow: hidden;
}

.h-fill {
  height: 100%;
  border-radius: 2px;
  background: var(--accent);
  transition: width 0.4s ease, background-color 0.4s ease;
}

.warning .h-fill {
  background: #facc15;
}

.danger .h-fill {
  background: var(--error);
}

.h-detail {
  min-height: 0.7rem;
  font-size: 0.65rem;
  line-height: 0.7rem;
  font-weight: 500;
  color: var(--text-mute);
}

@media (prefers-reduced-motion: reduce) {
  .h-fill {
    transition: none;
  }
}

@media (max-width: 1250px) {
  .header-stats {
    gap: 1rem;
  }

  .h-stat {
    width: 5.75rem;
  }
}

/* A line of its own below the header, without the details. */
@media (max-width: 1024px) {
  .header-stats {
    padding: 0.5rem 1rem;
    border-bottom: 1px solid var(--border);
    background: var(--glass-bg);
  }

  .h-stat {
    flex: 1;
    width: auto;
    min-width: 0;
  }

  .h-detail {
    display: none;
  }
}
</style>
