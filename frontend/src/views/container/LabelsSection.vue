<template>
  <section class="inspect-section">
    <div class="card section-card">
      <div class="section-card-header">
        <div class="section-title-left">
          <svg class="sec-ic sec-ic-indigo" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"></path>
            <line x1="7" y1="7" x2="7.01" y2="7"></line>
          </svg>
          <span class="section-card-title">LABELS</span>
          <span class="section-count-badge mono">{{ labelItems.length }}</span>
          <span v-if="composeConfigFile" class="compose-file-hint mono">
            {{ composeConfigFile }}
          </span>
        </div>
        <div class="section-header-tools">
          <div class="mini-filter-box">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"></polygon>
            </svg>
            <input
              v-model="labelSearch"
              type="text"
              class="mini-filter-input"
              placeholder="Filter labels..."
            />
          </div>
        </div>
      </div>

      <div v-if="filteredLabelItems.length > 0" class="kv-table">
        <div
          v-for="item in filteredLabelItems"
          :key="item.key"
          class="kv-row"
        >
          <div class="kv-key-side">
            <span class="row-dot dot-indigo"></span>
            <span class="kv-key mono">{{ item.key }}</span>
          </div>
          <div class="kv-val-side">
            <span v-if="item.value === ''" class="empty-val-pill mono">(empty)</span>
            <span v-else class="kv-val mono" :title="item.value">{{ item.value }}</span>
            <button
              type="button"
              class="row-copy-icon-btn"
              @click="copyText(`${item.key}=${item.value}`, 'Label')"
              title="Copy label"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
          </div>
        </div>
      </div>
      <div v-else class="empty-field-text mono">
        {{ labelItems.length ? 'No matching labels found.' : 'No labels configured.' }}
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from "vue";
import { copyText } from "./helpers";

const { labelItems, resolvedInspect } = defineProps(["labelItems", "resolvedInspect"]);
const labelSearch = defineModel("labelSearch");

const composeConfigFile = computed(() => {
  const labels = resolvedInspect?.Config?.Labels || {};
  const raw = labels["com.docker.compose.project.config_files"] || "";
  if (!raw) return "";
  const first = raw.split(",")[0].trim();
  const parts = first.split("/");
  return parts[parts.length - 1] || first;
});

const filteredLabelItems = computed(() => {
  const q = labelSearch.value.trim().toLowerCase();
  if (!q) return labelItems;
  return labelItems.filter(
    (item) => item.key.toLowerCase().includes(q) || item.value.toLowerCase().includes(q)
  );
});
</script>

<style scoped src="./container.css"></style>

<style scoped>
.sec-ic-indigo { color: #818cf8; }

.compose-file-hint {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.dot-indigo { background: #818cf8; }

.empty-val-pill {
  font-size: 0.72rem;
  padding: 0.12rem 0.48rem;
  border-radius: 5px;
  background: var(--bg-input);
  color: var(--text-mute);
  border: 1px solid var(--border);
}
</style>
