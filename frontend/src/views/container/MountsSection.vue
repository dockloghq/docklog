<template>
  <section class="inspect-section">
    <div class="card section-card">
      <div class="section-card-header">
        <div class="section-title-left">
          <svg class="sec-ic sec-ic-purple" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
            <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
            <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
            <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
          </svg>
          <span class="section-card-title">MOUNTS</span>
          <span class="section-count-badge mono">{{ mountsList.length }}</span>
        </div>
        <span class="section-card-sub mono">Volumes &amp; Bind Paths</span>
      </div>

      <div v-if="mountsList.length > 0" class="mounts-table">
        <div
          v-for="(m, idx) in mountsList"
          :key="'mount-' + idx"
          class="mount-row"
        >
          <div class="mount-main">
            <div class="mount-path-row">
              <span class="row-dot dot-purple"></span>
              <span class="mount-dest mono">{{ m.destination }}</span>
              <span v-if="m.type" class="mount-type-tag mono" :class="`type-${m.type}`">{{ m.type }}</span>
              <span v-if="m.mode" class="mount-mode-tag mono" :class="m.mode === 'ro' ? 'mode-ro' : 'mode-rw'">{{ m.mode }}</span>
              <span v-if="m.driver" class="mount-driver-tag mono">{{ m.driver }}</span>
            </div>
            <div class="mount-source-row mono" v-if="m.source">
              <span class="source-label">Source:</span>
              <span class="source-val">{{ m.source }}</span>
            </div>
          </div>
          <button
            type="button"
            class="row-copy-icon-btn"
            @click="copyText(m.source ? `${m.source}:${m.destination}` : m.destination, 'Mount')"
            title="Copy mount specification"
          >
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
              <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
            </svg>
          </button>
        </div>
      </div>
      <div v-else class="empty-field-text mono">
        No volume or bind mounts configured.
      </div>
    </div>
  </section>
</template>

<script setup>
import { copyText } from "./helpers";

defineProps(["mountsList"]);
</script>

<style scoped src="./container.css"></style>

<style scoped>
.sec-ic-purple { color: #a78bfa; }

/* MOUNTS CARD */
.mounts-table {
  display: flex;
  flex-direction: column;
}

.mount-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.8rem 1.25rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.82rem;
}
.mount-row:last-child {
  border-bottom: none;
}

.mount-main {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 0;
  flex: 1;
}

.mount-path-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.mount-dest {
  color: var(--text-main);
  font-weight: 700;
  font-size: 0.84rem;
}

.mount-type-tag,
.mount-mode-tag,
.mount-driver-tag {
  font-size: 0.65rem;
  font-weight: 700;
  text-transform: uppercase;
  padding: 0.12rem 0.45rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--accent);
}

.mount-mode-tag.mode-rw { color: #10b981; border-color: rgba(16, 185, 129, 0.3); }
.mount-mode-tag.mode-ro { color: #f59e0b; border-color: rgba(245, 158, 11, 0.3); }
.mount-driver-tag { color: var(--text-mute); }

.mount-source-row {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.76rem;
  color: var(--text-dim);
  padding-left: 0.85rem;
  word-break: break-all;
}

.source-label {
  color: var(--text-mute);
  font-weight: 600;
}

.source-val {
  color: var(--text-dim);
}
.dot-purple { background: #a78bfa; }
</style>
