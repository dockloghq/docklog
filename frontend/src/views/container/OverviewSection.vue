<template>
  <section class="inspect-section">
    <div class="card section-card">
      <div class="section-card-header">
        <div class="section-title-left">
          <svg class="sec-ic sec-ic-blue" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="4" y1="21" x2="4" y2="14"></line>
            <line x1="4" y1="10" x2="4" y2="3"></line>
            <line x1="12" y1="21" x2="12" y2="12"></line>
            <line x1="12" y1="8" x2="12" y2="3"></line>
            <line x1="20" y1="21" x2="20" y2="16"></line>
            <line x1="20" y1="12" x2="20" y2="3"></line>
            <line x1="1" y1="14" x2="7" y2="14"></line>
            <line x1="9" y1="8" x2="15" y2="8"></line>
            <line x1="17" y1="16" x2="23" y2="16"></line>
          </svg>
          <span class="section-card-title">OVERVIEW</span>
        </div>
        <span class="section-card-sub mono">Runtime Specification</span>
      </div>

      <div class="overview-card-body">
        <div class="overview-grid">
          <div class="overview-cell">
            <span class="cell-label">Started</span>
            <span class="cell-value">{{ overviewData.startedAgo }}</span>
          </div>
          <div class="overview-cell">
            <span class="cell-label">Created</span>
            <span class="cell-value">{{ overviewData.createdAgo }}</span>
          </div>
          <div class="overview-cell">
            <span class="cell-label">ID</span>
            <button
              type="button"
              class="cell-value mono clickable-id-btn"
              @click="copyText(container.id, 'Container ID')"
              title="Click to copy full container ID"
            >
              <span>{{ container.id.substring(0, 12) }}</span>
              <svg class="copy-mini-ic" viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
          </div>
          <div class="overview-cell">
            <span class="cell-label">Restart policy</span>
            <span class="cell-value mono">{{ overviewData.restartPolicy }}</span>
          </div>
          <div class="overview-cell">
            <span class="cell-label">Memory limit</span>
            <span class="cell-value mono">{{ overviewData.memoryLimit }}</span>
          </div>
          <div class="overview-cell">
            <span class="cell-label">CPU limit</span>
            <span class="cell-value mono">{{ overviewData.cpuLimit }}</span>
          </div>
        </div>

        <div v-if="canSeeCommands" class="command-block">
          <div class="command-head-row">
            <span class="command-label">&gt;_ Command</span>
            <button
              type="button"
              class="inline-copy-btn"
              @click="copyText(overviewData.command, 'Command')"
              title="Copy command"
            >
              <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
              <span>Copy</span>
            </button>
          </div>
          <div class="command-box mono">
            <span class="cmd-prompt">$</span>
            <code>{{ overviewData.command }}</code>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from "vue";
import { copyText } from "./helpers";

const { container, resolvedInspect, formatTimeAgo } = defineProps([
  "container",
  "canSeeCommands",
  "resolvedInspect",
  "formatTimeAgo",
]);

const overviewData = computed(() => {
  const cfg = resolvedInspect?.Config || {};
  const state = resolvedInspect?.State || {};
  const host = resolvedInspect?.HostConfig || {};

  let cmd = "-";
  if (Array.isArray(cfg.Cmd) && cfg.Cmd.length > 0) {
    cmd = cfg.Cmd.join(" ");
  } else if (typeof cfg.Cmd === "string") {
    cmd = cfg.Cmd;
  } else if (Array.isArray(cfg.Entrypoint) && cfg.Entrypoint.length > 0) {
    cmd = cfg.Entrypoint.join(" ");
  }

  // Memory Limit
  let memLimitStr = "Unlimited";
  const mem = host.Memory || 0;
  if (mem > 0) {
    const mb = mem / (1024 * 1024);
    memLimitStr = mb >= 1024 ? `${(mb / 1024).toFixed(1)} GB` : `${mb.toFixed(0)} MB`;
  }

  // CPU Limit
  let cpuLimitStr = "Unlimited";
  const nano = host.NanoCpus || 0;
  if (nano > 0) {
    const cpus = nano / 1e9;
    cpuLimitStr = `${cpus} CPU${cpus === 1 ? "" : "s"}`;
  }

  return {
    startedAgo: formatTimeAgo(state.StartedAt),
    createdAgo: formatTimeAgo(resolvedInspect?.Created || container?.created),
    restartPolicy: host.RestartPolicy?.Name || "no",
    memoryLimit: memLimitStr,
    cpuLimit: cpuLimitStr,
    command: cmd,
  };
});
</script>

<style scoped src="./container.css"></style>

<style scoped>
/* OVERVIEW CARD */
.overview-card-body {
  padding: 1.25rem;
}

.overview-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 1.15rem;
  margin-bottom: 1.25rem;
}

@media (max-width: 1024px) {
  .overview-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .overview-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.overview-cell {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 0;
}

.clickable-id-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  color: var(--text-main);
  text-align: left;
}

.clickable-id-btn:hover {
  color: var(--accent);
}

.command-block {
  border-top: 1px solid var(--border);
  padding-top: 1rem;
}

.command-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.45rem;
}

.inline-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.74rem;
  font-weight: 600;
  cursor: pointer;
}

.inline-copy-btn:hover {
  color: var(--accent);
}

.command-box {
  display: flex;
  align-items: flex-start;
  gap: 0.55rem;
  background: var(--bg-input);
  border-radius: 8px;
  padding: 0.7rem 0.9rem;
  color: var(--text-main);
  font-size: 0.8rem;
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-all;
  border: 1px solid var(--border-subtle);
}
</style>
