<template>
  <section class="settings-panel animate-fade-in">
    <div class="about-hero-card">
      <div class="about-meta-row">
        <div class="about-brand-group">
          <img :src="logoSrc" alt="DockLog" class="brand-logo-img" />
          <div class="about-brand-text">
            <div class="about-title-row">
              <h2 class="about-brand-title">DockLog</h2>
              <span class="version-tag">v{{ displayVersion }}</span>
            </div>
            <p class="about-brand-desc">Enterprise Container &amp; Cluster Log Aggregation Platform</p>
          </div>
        </div>

        <div class="about-link-row">
          <button
            v-if="isAdmin"
            type="button"
            class="link-btn"
            :disabled="checkingUpdate"
            @click="checkVersionUpdate"
          >
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" :class="{ 'animate-spin': checkingUpdate }">
              <path d="M21.5 2v6h-6M2.5 22v-6h6M2 11.5a10 10 0 0 1 18.8-4.3M22 12.5a10 10 0 0 1-18.8 4.2"/>
            </svg>
            <span>{{ versionStatusText }}</span>
          </button>
          <span v-if="updateAvailable && appVersionClean" class="ver-pill mono">V{{ appVersionClean }}</span>
          <span v-if="updateAvailable && latestVersionClean" class="ver-pill-update mono">
            V{{ latestVersionClean }} AVAILABLE
          </span>
          <button
            v-if="isAdmin && updateAvailable"
            type="button"
            class="btn-self-update"
            :disabled="selfUpdating"
            @click="runSelfUpdate"
          >
            {{ selfUpdating ? 'Updating...' : 'Update Latest' }}
          </button>
          <a href="https://github.com/dockloghq/docklog" target="_blank" rel="noopener noreferrer" class="link-btn">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
              <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
            </svg>
            <span>Repository</span>
          </a>
        </div>
      </div>
    </div>

    <div class="config-block mt-6">
      <div class="config-block-header">
        <span class="config-kicker">INFRASTRUCTURE &amp; DAEMON TELEMETRY</span>
      </div>

      <div v-if="canViewSystem" class="telemetry-strip">
        <div class="telemetry-cell">
          <span class="telemetry-lbl">DOCKER ENGINE</span>
          <span class="telemetry-val mono">{{ dbStats.docker_version ? `v${dbStats.docker_version}` : '—' }}</span>
        </div>
        <div class="telemetry-cell">
          <span class="telemetry-lbl">API VERSION</span>
          <span class="telemetry-val mono accent">{{ dbStats.api_version ? `v${dbStats.api_version}` : '—' }}</span>
        </div>
        <div class="telemetry-cell">
          <span class="telemetry-lbl">ARCHITECTURE</span>
          <span class="telemetry-val mono">{{ dbStats.architecture || '—' }}</span>
        </div>
        <div class="telemetry-cell">
          <span class="telemetry-lbl">SERVER UPTIME</span>
          <span class="telemetry-val mono success">{{ formatServerUptime(dbStats.uptime_seconds) }}</span>
        </div>
      </div>

      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Runtime Mode</span>
          <span class="setting-caption">Detected container runtime engine</span>
        </div>
        <span class="status-pill pill-neutral font-mono">{{ sharedState.runtimeMode.toUpperCase() }}</span>
      </div>

      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Docker Swarm Clustering</span>
          <span class="setting-caption">Multi-node Swarm orchestration status</span>
        </div>
        <span class="status-pill" :class="sharedState.swarmActive ? 'pill-success' : 'pill-neutral'">
          {{ sharedState.swarmActive ? "ACTIVE CLUSTER" : "STANDALONE" }}
        </span>
      </div>

      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Kubernetes Connectivity</span>
          <span class="setting-caption">In-cluster or kubeconfig bridge connection</span>
        </div>
        <span class="status-pill" :class="sharedState.k8sAvailable ? 'pill-success' : 'pill-neutral'">
          {{ sharedState.k8sAvailable ? "CONNECTED" : "NOT CONFIGURED" }}
        </span>
      </div>
    </div>

    <!-- Section: Database Storage Health -->
    <div v-if="canViewSystem" class="config-block mt-6">
      <div class="config-block-header">
        <span class="config-kicker">DATABASE &amp; STORAGE HEALTH</span>
      </div>

      <div class="config-row">
        <div class="setting-text-col" style="flex: 1; max-width: 72%;">
          <span class="setting-name">Database File (SQLite)</span>
          <span class="setting-caption">Storage footprint for accounts, configs, and metric rollups</span>
          <div class="db-usage-track">
            <div class="db-usage-fill" :style="{ width: `${dbBarWidth}%` }"></div>
          </div>
        </div>
        <span class="status-pill pill-neutral font-mono">{{ dbStats.db_size_human || '...' }}</span>
      </div>

      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Historical Stats Records</span>
          <span class="setting-caption">Aggregated hourly metric checkpoints across containers</span>
        </div>
        <span class="status-pill pill-neutral font-mono">{{ dbStats.stats_count !== undefined ? `${dbStats.stats_count} ROWS` : '...' }}</span>
      </div>

      <div v-if="isAdmin" class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Compact &amp; Vacuum Database</span>
          <span class="setting-caption">Release deleted SQLite pages and return unused disk blocks to OS</span>
        </div>
        <button
          type="button"
          class="action-sub-btn"
          :disabled="vacuuming"
          @click="triggerVacuum"
        >
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" :class="{ 'animate-spin': vacuuming }">
            <path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/>
            <path d="M3 3v5h5"/>
            <path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16"/>
            <path d="M16 21h5v-5"/>
          </svg>
          <span>{{ vacuuming ? 'Compacting...' : 'Vacuum Now' }}</span>
        </button>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed } from "vue";
import { sharedState, showToast } from "../../utils/sharedState";
import { apiFetch } from "../../utils/apiFetch";

const { latestVersion } = defineProps([
  "isAdmin",
  "checkingUpdate",
  "checkVersionUpdate",
  "versionStatusText",
  "updateAvailable",
  "canViewSystem",
  "latestVersion",
]);
const dbStats = defineModel("dbStats");

const logoSrc = computed(() =>
  sharedState.theme === "light" ? "/logo-icon-light.png" : "/logo-icon-dark.png"
);

const displayVersion = computed(() => {
  const v = sharedState.appVersion || "1.1.1";
  return v.startsWith("v") ? v.slice(1) : v;
});
const selfUpdating = ref(false);
const latestVersionClean = computed(() => {
  const v = latestVersion || "";
  return v.startsWith("v") ? v.slice(1) : v;
});
const vacuuming = ref(false);

const dbBarWidth = computed(() => {
  const bytes = Number(dbStats.value?.db_size_bytes || 0);
  if (bytes <= 0) return 4;
  // Scale cleanly against a 10 MB reference bar
  return Math.max(4, Math.min(100, Math.round((bytes / (10 * 1024 * 1024)) * 100)));
});

function formatServerUptime(secs) {
  const s = Number(secs);
  if (!Number.isFinite(s) || s <= 0) return "—";
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}d ${String(h).padStart(2, "0")}h`;
  if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m`;
  return `${Math.max(1, m)}m`;
}

async function runSelfUpdate() {
  selfUpdating.value = true;
  try {
    const res = await apiFetch("/api/system/self-update", { method: "POST" });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      showToast("Update Failed", data.error || `Failed (${res.status})`, "error", 5000);
      return;
    }
    showToast("Update Started", data.message || "DockLog is restarting on the latest image.", "success", 15000);
  } catch (err) {
    showToast("Update Failed", "Failed to start the DockLog update.", "error", 4000);
  } finally {
    selfUpdating.value = false;
  }
}

async function triggerVacuum() {
  vacuuming.value = true;
  try {
    const res = await apiFetch("/api/system/vacuum", { method: "POST" });
    if (res.ok) {
      const data = await res.json();
      dbStats.value.db_size_human = data.db_size_human;
      showToast("Storage Compacted", "Database successfully vacuumed and disk space reclaimed.", "success", 3500);
    } else {
      showToast("Vacuum Failed", "Could not complete database vacuum.", "error", 3500);
    }
  } catch (err) {
    showToast("Error", "Failed to request database vacuum.", "error", 3500);
  } finally {
    vacuuming.value = false;
  }
}
</script>

<style scoped src="./settings.css"></style>

<style scoped>
/* About tab */
.about-hero-card {
  padding: 1.5rem 1.75rem;
  border-radius: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border);
}

.about-meta-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1.5rem;
  flex-wrap: wrap;
}

.about-brand-group {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}

.about-brand-text {
  display: flex;
  flex-direction: column;
}

.about-title-row {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  line-height: 1;
}

.brand-logo-img {
  width: 48px;
  height: 48px;
  object-fit: contain;
  border-radius: 10px;
}

.about-brand-title {
  font-size: 1.35rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
  margin: 0;
}

.about-brand-desc {
  font-size: 0.78rem;
  color: var(--text-mute);
  margin: 0.15rem 0 0;
}

.version-tag {
  font-size: 0.72rem;
  font-family: var(--font-mono);
  font-weight: 800;
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.about-link-row {
  display: flex;
  gap: 0.5rem;
}

.link-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  padding: 0 0.85rem;
  height: 28px;
  border-radius: 9999px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 0.75rem;
  font-weight: 700;
  text-decoration: none;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.link-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
}

/* About Telemetry 4-Column Strip */
.telemetry-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border-bottom: 1px solid var(--border);
}

.telemetry-cell {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  padding: 0.9rem 1.15rem;
  border-right: 1px solid var(--border);
}

.telemetry-cell:last-child {
  border-right: none;
}

.telemetry-lbl {
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.07em;
  color: var(--text-mute);
}

.telemetry-val {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--text-main);
}

.telemetry-val.accent {
  color: #38bdf8;
}

.telemetry-val.success {
  color: #10b981;
}

@media (max-width: 720px) {
  .telemetry-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .telemetry-cell {
    border-bottom: 1px solid var(--border);
  }
}

.db-usage-track {
  margin-top: 0.5rem;
  height: 4px;
  width: 100%;
  max-width: 340px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.16);
  overflow: hidden;
}

.db-usage-fill {
  height: 100%;
  border-radius: 999px;
  background: #10b981;
  transition: width 0.3s ease;
}

.ver-pill,
.ver-pill-update {
  display: inline-flex;
  align-items: center;
  padding: 0.28rem 0.65rem;
  border-radius: 6px;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.ver-pill {
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
}

.ver-pill-update {
  background: rgba(245, 158, 11, 0.14);
  border: 1px solid rgba(245, 158, 11, 0.45);
  color: #fb923c;
}

.btn-self-update {
  padding: 0.32rem 0.75rem;
  border-radius: 7px;
  border: 1px solid rgba(245, 158, 11, 0.45);
  background: rgba(245, 158, 11, 0.18);
  color: #fbbf24;
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn-self-update:hover:not(:disabled) {
  background: rgba(245, 158, 11, 0.28);
}

.btn-self-update:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
