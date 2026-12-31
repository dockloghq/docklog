<template>
  <section class="inspect-section">
    <div class="card section-card">
      <div class="section-card-header">
        <div class="section-title-left">
          <span class="sec-braces mono">{}</span>
          <span class="section-card-title">ENVIRONMENT</span>
          <span class="section-count-badge mono">{{ envItems.length }}</span>
        </div>
        <div class="section-header-tools">
          <button
            type="button"
            class="mask-toggle-btn"
            :class="{ active: maskHashes }"
            @click="maskHashes = !maskHashes"
            title="Mask or reveal keys and hashes"
          >
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24"></path>
              <line x1="1" y1="1" x2="23" y2="23"></line>
            </svg>
            <span>{{ maskHashes ? 'Show Hashes' : 'Mask Hashes' }}</span>
          </button>
          <div class="mini-filter-box">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              v-model="envSearch"
              type="text"
              class="mini-filter-input"
              placeholder="Filter environment..."
            />
          </div>
        </div>
      </div>

      <div v-if="filteredEnvItems.length > 0" class="kv-table">
        <div
          v-for="item in filteredEnvItems"
          :key="item.key"
          class="kv-row"
        >
          <div class="kv-key-side">
            <span class="row-dot" :class="item.isSensitive ? 'dot-amber' : 'dot-green'"></span>
            <span class="kv-key mono">{{ item.key }}</span>
            <span v-if="item.isSensitive" class="sha-key-badge mono">SHA/KEY</span>
          </div>
          <div class="kv-val-side">
            <span
              class="kv-val mono"
              :class="{ 'is-masked': item.value === '••••••••••••' || (maskHashes && item.isSensitive) }"
              :title="maskHashes && item.isSensitive ? 'Masked' : item.value"
            >
              {{ maskHashes && item.isSensitive ? '••••••••••••••••' : item.value }}
            </span>
            <button
              type="button"
              class="row-copy-icon-btn"
              @click="copyText(`${item.key}=${item.value}`, 'Environment variable')"
              title="Copy variable"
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
        {{ envItems.length ? 'No matching environment variables found.' : 'No environment variables configured.' }}
      </div>
    </div>
    <p v-if="hasMaskedEnv" class="env-disclaimer">
      Environment variables are hidden. Reading them requires shell access.
    </p>
  </section>
</template>

<script setup>
import { ref, computed } from "vue";
import { copyText } from "./helpers";

const { envItems } = defineProps(["envItems"]);
const envSearch = defineModel("envSearch");

const maskHashes = ref(false);

const hasMaskedEnv = computed(() => {
  return envItems.some((item) => item.value === "••••••••••••");
});

const filteredEnvItems = computed(() => {
  const q = envSearch.value.trim().toLowerCase();
  if (!q) return envItems;
  return envItems.filter(
    (item) => item.key.toLowerCase().includes(q) || item.value.toLowerCase().includes(q)
  );
});
</script>

<style scoped src="./container.css"></style>

<style scoped>
.sec-braces {
  font-size: 0.85rem;
  font-weight: 800;
  color: #10b981;
}

.mask-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.34rem 0.7rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.mask-toggle-btn:hover,
.mask-toggle-btn.active {
  border-color: var(--accent);
  color: var(--accent);
}
.dot-green { background: #10b981; }
.dot-amber { background: #f59e0b; }

.sha-key-badge {
  font-size: 0.62rem;
  font-weight: 800;
  padding: 0.1rem 0.42rem;
  border-radius: 5px;
  background: rgba(245, 158, 11, 0.14);
  color: #f59e0b;
  border: 1px solid rgba(245, 158, 11, 0.35);
  flex-shrink: 0;
}

.kv-val.is-masked {
  letter-spacing: 0.15em;
  color: var(--text-mute);
}

.env-disclaimer {
  margin-top: 0.65rem;
  font-size: 0.75rem;
  color: var(--text-mute);
}
</style>
