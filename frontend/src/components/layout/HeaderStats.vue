<template>
  <div class="header-stats" role="group" :aria-label="label" :title="label">
    <div v-for="stat in stats" :key="stat.name" class="h-stat">
      <span class="h-label">{{ stat.name }}</span>
      <span class="h-value" :style="{ color: live ? levelColor(stat.percent) : undefined }">
        {{ live ? `${stat.percent.toFixed(stat.digits)}%` : "–" }}
        <small v-if="live && stat.detail">{{ stat.detail }}</small>
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { formatBytes, sharedState } from "../../utils/sharedState";
import { hasSeveralHosts, hostState } from "../../utils/hosts";

const props = defineProps({
  // False until the first reading, and while the host does not answer.
  connected: { type: Boolean, default: false },
});

const live = computed(() => props.connected && Number(sharedState.systemStats?.total_memory) > 0);

const label = computed(() =>
  hasSeveralHosts() ? `System stats of ${hostState.active}` : "System stats",
);

const stats = computed(() => {
  const { cpu, cores, memory, total_memory: total, disk_percent: disk } = sharedState.systemStats || {};
  return [
    {
      name: "CPU",
      percent: Number(cpu) || 0,
      digits: 1,
      detail: cores ? `${cores} core${cores > 1 ? "s" : ""}` : "",
    },
    {
      name: "MEM",
      percent: total ? (Number(memory) / total) * 100 : 0,
      digits: 0,
      detail: `${formatBytes(memory)} / ${formatBytes(total)}`,
    },
    { name: "DISK", percent: Number(disk) || 0, digits: 0 },
  ];
});

const levelColor = (percent) => {
  if (percent > 90) return "var(--error)";
  if (percent > 75) return "var(--warning)";
  return "var(--text-main)";
};
</script>

<style scoped>
.header-stats {
  display: flex;
  gap: 1.5rem;
  white-space: nowrap;
}

.h-stat {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.h-label {
  font-size: 0.65rem;
  font-weight: 900;
  color: var(--text-mute);
  letter-spacing: 0.05em;
}

.h-value {
  font-size: 0.85rem;
  font-weight: 800;
  color: var(--text-main);
  font-family: "JetBrains Mono", monospace;
  font-variant-numeric: tabular-nums;
}

.h-value small {
  margin-left: 0.25rem;
  color: var(--text-mute);
  font-weight: 600;
}

/* The header has room for the percentages only. */
@media (max-width: 1450px) {
  .h-value small {
    display: none;
  }
}

/* A line of its own below the header. */
@media (max-width: 1024px) {
  .header-stats {
    justify-content: center;
    padding: 0.35rem 1rem;
    border-bottom: 1px solid var(--border);
    background: var(--glass-bg);
  }

  .h-stat {
    flex-direction: row;
    align-items: baseline;
    gap: 0.4rem;
  }

  .h-value {
    font-size: 0.78rem;
  }
}
</style>
