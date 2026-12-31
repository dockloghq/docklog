<template>
  <section class="inspect-section">
    <div class="card section-card">
      <div class="section-card-header">
        <div class="section-title-left">
          <svg class="sec-ic sec-ic-amber" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
            <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
            <line x1="12" y1="22.08" x2="12" y2="12"></line>
          </svg>
          <span class="section-card-title">IMAGE &amp; UPDATES</span>
        </div>
        <span class="section-card-sub sub-amber mono">Registry Digest Check</span>
      </div>

      <div class="update-card">
        <div class="update-top-row">
          <div class="update-title-side">
            <span class="update-image-ref mono">{{ updateStatus?.image || container.image }}</span>
            <span class="update-status-pill" :class="updateBadgeClass">
              {{ updateBadgeLabel }}
            </span>
            <span v-if="updateStatus?.checked_at" class="update-checked-meta">
              Checked {{ formatTimeAgo(updateStatus.checked_at) }}{{ updateStatus.cached ? ' · cached' : '' }}
            </span>
          </div>
          <div class="update-actions-side">
            <button
              type="button"
              class="update-inline-btn"
              :disabled="checkingUpdate"
              @click="checkImageUpdate(Boolean(updateStatus && updateStatus.status !== 'unchecked'))"
            >
              <svg
                viewBox="0 0 24 24"
                width="13"
                height="13"
                fill="none"
                stroke="currentColor"
                stroke-width="2.4"
                :class="{ 'spin-icon': checkingUpdate }"
              >
                <polyline points="23 4 23 10 17 10"></polyline>
                <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
              </svg>
              <span>
                {{
                  checkingUpdate
                    ? 'Checking...'
                    : updateStatus && updateStatus.status !== 'unchecked'
                      ? 'Recheck'
                      : 'Check Update'
                }}
              </span>
            </button>
            <button
              v-if="updateStatus && updateStatus.update_available && canPullImage"
              type="button"
              class="btn-pull-update"
              :disabled="pullingImage || recreatingContainer"
              @click="pullContainerUpdate"
            >
              {{ pullingImage ? 'Pulling...' : 'Pull Image' }}
            </button>
            <button
              v-if="imagePulled && canRecreate"
              type="button"
              class="btn-recreate"
              :disabled="pullingImage || recreatingContainer"
              @click="recreateContainer"
            >
              {{ recreatingContainer ? 'Recreating...' : 'Recreate' }}
            </button>
          </div>
          <div v-if="pullImageMsg" class="pull-msg success">{{ pullImageMsg }}</div>
          <div v-if="pullImageError" class="pull-msg error">{{ pullImageError }}</div>
        </div>

        <p v-if="updateStatus?.error" class="update-message is-error">
          {{ updateStatus.error }}
        </p>
        <p v-else-if="updateStatus?.message" class="update-message">
          {{ updateStatus.message }}
        </p>
        <p v-else class="update-message">
          Run an on-demand check against the container registry to see if a newer image digest is available.
        </p>

        <div
          v-if="updateStatus && updateStatus.status !== 'unchecked' && (updateStatus.local_digest || updateStatus.remote_digest)"
          class="digest-compare-grid"
        >
          <div class="digest-cell">
            <div class="digest-cell-main">
              <span class="cell-label">Running Digest</span>
              <span
                v-if="updateStatus.local_digest"
                class="digest-val mono"
                :title="updateStatus.local_digest"
              >
                {{ formatShortDigest(updateStatus.local_digest) }}
              </span>
              <span v-else class="digest-na mono">Unavailable</span>
            </div>
            <button
              v-if="updateStatus.local_digest"
              type="button"
              class="row-copy-icon-btn"
              @click="copyText(updateStatus.local_digest, 'Running digest')"
              title="Copy running digest"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
          </div>

          <div class="digest-cell" :class="{ 'is-newer-box': updateStatus.update_available }">
            <div class="digest-cell-main">
              <span class="cell-label">Registry Digest</span>
              <span
                v-if="updateStatus.remote_digest"
                class="digest-val mono"
                :class="{ 'is-newer': updateStatus.update_available }"
                :title="updateStatus.remote_digest"
              >
                {{ formatShortDigest(updateStatus.remote_digest) }}
              </span>
              <span v-else class="digest-na mono">Unavailable</span>
            </div>
            <button
              v-if="updateStatus.remote_digest"
              type="button"
              class="row-copy-icon-btn"
              @click="copyText(updateStatus.remote_digest, 'Registry digest')"
              title="Copy registry digest"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
          </div>
        </div>

        <div v-if="updateStatus?.update_available && updateStatus?.pull_command" class="pull-cmd-wrap">
          <span class="command-label">Update Command</span>
          <div class="pull-cmd-box mono">
            <div class="pull-cmd-text">
              <span class="cmd-prompt">$</span>
              <code>{{ updateStatus.pull_command }}</code>
            </div>
            <button
              type="button"
              class="copy-cmd-btn"
              @click="copyText(updateStatus.pull_command, 'Pull command')"
              title="Copy pull command"
            >
              <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
              <span>Copy</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { apiFetch } from "../../utils/apiFetch";
import { secureStorage } from "../../utils/storage";
import { sharedState, showToast, userCanPullImage, userCanRecreate } from "../../utils/sharedState";
import { copyText } from "./helpers";

const { containerId } = defineProps([
  "container",
  "updateBadgeClass",
  "updateBadgeLabel",
  "formatTimeAgo",
  "containerId",
]);
const updateStatus = defineModel("updateStatus");
const route = useRoute();
const router = useRouter();

const checkingUpdate = ref(false);
const pullingImage = ref(false);
const recreatingContainer = ref(false);
const imagePulled = ref(false);
const pullImageMsg = ref("");
const pullImageError = ref("");

async function recreateContainer() {
  const id = route.params.id;
  if (!id) return;
  recreatingContainer.value = true;
  pullImageMsg.value = "";
  pullImageError.value = "";
  try {
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/recreate`, {
      method: "POST",
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Recreate failed (${res.status})`);
    }
    const data = await res.json();
    if (data.new_id) {
      router.replace(`/containers/${encodeURIComponent(data.new_id)}`);
    }
    pullImageMsg.value = `Container ${data.name || ""} recreated successfully.`;
  } catch (e) {
    pullImageError.value = e?.message || "Failed to recreate container.";
  } finally {
    recreatingContainer.value = false;
  }
}

async function pullContainerUpdate() {
  const id = route.params.id;
  if (!id) return;
  pullingImage.value = true;
  pullImageMsg.value = "";
  pullImageError.value = "";
  try {
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/pull-update`, {
      method: "POST",
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Pull failed (${res.status})`);
    }
    const data = await res.json();
    imagePulled.value = true;
    pullImageMsg.value = `Pulled latest ${data.image || "image"}.${canRecreate.value ? " Click Recreate to apply it." : ""}`;
  } catch (e) {
    pullImageError.value = e?.message || "Failed to pull image.";
  } finally {
    pullingImage.value = false;
  }
}

const canPullImage = computed(() => userCanPullImage(sharedState.currentUser));
const canRecreate = computed(() => userCanRecreate(sharedState.currentUser));

function formatShortDigest(digest) {
  if (!digest) return "";
  if (digest.startsWith("sha256:") && digest.length > 19) {
    return `${digest.slice(0, 19)}…`;
  }
  return digest.length > 22 ? `${digest.slice(0, 22)}…` : digest;
}

async function checkImageUpdate(force = false) {
  if (checkingUpdate.value || !containerId) return;
  checkingUpdate.value = true;
  try {
    const token = secureStorage.getItem("token");
    const suffix = force ? "?force=true" : "";
    const res = await apiFetch(
      `/api/containers/${encodeURIComponent(containerId)}/check-update${suffix}`,
      {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
      }
    );
    if (res.ok) {
      const data = await res.json();
      updateStatus.value = data;
      if (data.status === "update_available") {
        showToast("Update Available", `Newer digest found for ${data.image}.`, "warning");
      } else if (data.status === "up_to_date") {
        showToast("Up to Date", `${data.image} is running the latest digest.`, "success");
      } else if (data.status === "error") {
        showToast("Check Failed", data.error || "Could not contact image registry.", "error");
      }
    } else {
      const errBody = await res.json().catch(() => ({}));
      showToast("Error", errBody.error || "Failed to check image update.", "error");
    }
  } catch (err) {
    console.error("Image update check failed:", err);
    showToast("Error", "Failed to check container update.", "error");
  } finally {
    checkingUpdate.value = false;
  }
}
</script>

<style scoped src="./container.css"></style>

<style scoped>
.spin-icon {
  animation: spinRotate 0.9s linear infinite;
}
.sec-ic-amber { color: #f59e0b; }

.section-card-sub.sub-amber {
  color: #f59e0b;
}

/* Image & Updates Section */
.update-card {
  padding: 1.15rem 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.update-top-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.update-title-side {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.55rem;
  min-width: 0;
}

.update-image-ref {
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--text-main);
}

.update-status-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  border: 1px solid transparent;
}

.update-checked-meta {
  font-size: 0.75rem;
  color: var(--text-mute);
}

.update-inline-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.38rem 0.78rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.update-inline-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.update-inline-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.update-message {
  margin: 0;
  font-size: 0.82rem;
  color: var(--text-dim);
  line-height: 1.45;
}

.update-message.is-error {
  color: var(--error);
}

.digest-compare-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
}

.digest-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.7rem 0.9rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.digest-cell.is-newer-box {
  border-color: rgba(245, 158, 11, 0.38);
}

.digest-cell-main {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  min-width: 0;
}

.digest-val {
  color: var(--text-main);
  font-size: 0.8rem;
  font-weight: 600;
}

.digest-val.is-newer {
  color: #f59e0b;
}

.digest-na {
  font-size: 0.78rem;
  color: var(--text-mute);
}

.pull-cmd-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.pull-cmd-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.55rem 0.85rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid rgba(245, 158, 11, 0.35);
  font-size: 0.8rem;
  color: var(--text-main);
  overflow-x: auto;
}

.pull-cmd-text {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
}

.copy-cmd-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.28rem 0.65rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
  flex-shrink: 0;
}

.copy-cmd-btn:hover {
  color: var(--accent);
  border-color: var(--accent);
}

@media (max-width: 640px) {
  .digest-compare-grid {
    grid-template-columns: 1fr;
  }
}

.btn-pull-update {
  padding: 0.4rem 0.85rem;
  border-radius: 8px;
  border: 1px solid rgba(245, 158, 11, 0.45);
  background: rgba(245, 158, 11, 0.14);
  color: #fbbf24;
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  margin-left: 0.5rem;
  transition: all 0.15s ease;
}

.btn-pull-update:hover:not(:disabled) {
  background: rgba(245, 158, 11, 0.24);
}

.btn-pull-update:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pull-msg {
  margin-top: 0.65rem;
  padding: 0.5rem 0.75rem;
  border-radius: 8px;
  font-size: 0.78rem;
}

.pull-msg.success {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.3);
  color: #34d399;
}

.pull-msg.error {
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #f87171;
}

.update-available {
  background: rgba(245, 158, 11, 0.16);
  color: #f59e0b;
  border-color: rgba(245, 158, 11, 0.4);
}

.update-uptodate {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border-color: rgba(16, 185, 129, 0.35);
}

.update-pinned {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.35);
}

.update-error {
  background: rgba(239, 68, 68, 0.14);
  color: #ef4444;
  border-color: rgba(239, 68, 68, 0.35);
}

.update-muted {
  background: var(--bg-subtle);
  color: var(--text-mute);
  border-color: var(--border);
}

@keyframes spinRotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
