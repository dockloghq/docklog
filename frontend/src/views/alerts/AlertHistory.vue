<template>
  <div v-if="historyLoading" class="loading-state">Loading alert history...</div>
  <div v-else-if="!filteredHistory.length" class="empty-state-wrap">
    <div class="empty-state-content">
      <div class="empty-icon">
        <BrandIcon name="notifications" :size="28" :colored="false" />
      </div>
      <h3>No alerts fired yet</h3>
      <p>When a rule triggers, the event will appear here with delivery status.</p>
    </div>
  </div>
  <div v-else class="history-list">
    <article v-for="item in paginatedHistory" :key="item.id" class="history-card">
      <div class="history-card-head">
        <span :class="['severity-badge', item.severity]">{{ item.severity }}</span>
        <div class="history-title-wrap">
          <strong>{{ item.rule_name || item.rule_id }}</strong>
          <span class="history-status" :class="item.status">{{ item.status }}</span>
        </div>
        <time class="history-time">{{ formatTimestamp(item.timestamp) }}</time>
      </div>
      <p class="history-message">{{ item.message }}</p>
      <div class="history-meta">
        <span v-if="item.container" class="meta-chip">
          <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
            <rect x="2" y="7" width="20" height="14" rx="2" />
            <path d="M16 7V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v2" />
          </svg>
          {{ item.container }}
        </span>
        <span class="meta-chip muted">{{ formatSourceType(item.source) }}</span>
      </div>
    </article>
  </div>
</template>

<script setup>
import { computed } from "vue";
import BrandIcon from "../../components/BrandIcon.vue";
import { formatSourceType } from "./helpers";

const { filteredHistory, currentPage, pageSize } = defineProps(["historyLoading", "filteredHistory", "currentPage", "pageSize"]);

const paginatedHistory = computed(() => {
  const start = (currentPage - 1) * pageSize;
  return filteredHistory.slice(start, start + pageSize);
});

function formatTimestamp(value) {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}
</script>

<style scoped src="./alerts.css"></style>

<style scoped>
.history-list {
  display: grid;
  gap: 0.75rem;
}

.history-card {
  padding: 1rem 1.1rem;
  border-radius: var(--radius-lg);
  border: 1px solid var(--border);
  background: var(--bg-input);
  transition: border-color 0.2s ease;
}

.history-card:hover {
  border-color: var(--border-active);
}

.history-card-head {
  display: flex;
  align-items: flex-start;
  gap: 0.65rem;
  flex-wrap: wrap;
  margin-bottom: 0.55rem;
}

.history-title-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  min-width: 0;
  flex: 1;
}

.history-title-wrap strong {
  font-size: 0.92rem;
  font-weight: 800;
  color: var(--text-main);
}

.history-status {
  font-size: 0.72rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-mute);
}

.history-status.sent,
.history-status.delivered {
  color: var(--success);
}

.history-status.failed,
.history-status.error {
  color: var(--error);
}

.history-time {
  margin-left: auto;
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-mute);
  white-space: nowrap;
}

.history-message {
  margin: 0;
  font-size: 0.86rem;
  line-height: 1.5;
  color: var(--text-dim);
}

.history-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.65rem;
}

.meta-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.25rem 0.55rem;
  border-radius: 999px;
  font-size: 0.75rem;
  font-weight: 700;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.meta-chip.muted {
  color: var(--text-mute);
}

@media (max-width: 900px) {

  .history-time {
    margin-left: 0;
    width: 100%;
  }
}
</style>
