<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="scalingService" class="modal-overlay" @click.self="scalingService = null">
        <div class="modal-content shadow-2xl scale-modal-content">
          <div class="scale-modal-header">
            <div class="scale-header-icon">
              <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2.2">
                <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                <polyline points="2 17 12 22 22 17"></polyline>
                <polyline points="2 12 12 17 22 12"></polyline>
              </svg>
            </div>
            <div class="scale-header-title">
              <h3>Scale Service</h3>
              <span class="scale-service-chip">{{ scalingService.name }}</span>
            </div>
            <button class="scale-close-btn" @click="scalingService = null">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>

          <p class="scale-modal-sub">
            Set the desired number of running replicas for this Swarm service. Tasks will automatically be rebalanced across available cluster nodes.
          </p>

          <div class="scale-stepper-wrap">
            <label for="replicas-input" class="scale-input-label">Target Replicas</label>
            <div class="scale-counter-box">
              <button
                type="button"
                class="stepper-btn"
                @click="targetReplicas = Math.max(0, targetReplicas - 1)"
                :disabled="targetReplicas <= 0 || scaleLoading"
              >
                −
              </button>
              <input
                id="replicas-input"
                type="number"
                min="0"
                max="1000"
                v-model.number="targetReplicas"
                class="scale-input-number"
                :disabled="scaleLoading"
              />
              <button
                type="button"
                class="stepper-btn"
                @click="targetReplicas = targetReplicas + 1"
                :disabled="scaleLoading"
              >
                +
              </button>
            </div>
          </div>

          <div class="scale-actions">
            <button class="scale-btn-cancel" @click="scalingService = null" :disabled="scaleLoading">
              Cancel
            </button>
            <button class="scale-btn-submit" @click="applyScale" :disabled="scaleLoading">
              {{ scaleLoading ? 'Scaling Service...' : 'Apply Scale' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref } from "vue";
import { showToast } from "../../utils/sharedState";

const { scaleService } = defineProps(["scaleService"]);
const scalingService = defineModel("scalingService");
const targetReplicas = defineModel("targetReplicas");

const scaleLoading = ref(false);

async function applyScale() {
  if (!scalingService.value) return;
  scaleLoading.value = true;
  try {
    await scaleService(scalingService.value.id, targetReplicas.value);
    showToast('Success', `Scaled ${scalingService.value.name} to ${targetReplicas.value} replicas`, 'success');
    scalingService.value = null;
  } catch (err) {
    showToast('Scale Failed', err.message, 'error');
  } finally {
    scaleLoading.value = false;
  }
}
</script>

<style scoped src="./swarm.css"></style>

<style scoped>
/* Scale & Logs Modern Modals matching DockLog design system */
.scale-modal-content {
  max-width: 460px;
  border-radius: 20px;
  padding: 1.75rem;
  background: var(--bg-card);
  border: 1px solid var(--border);
  box-shadow: 0 25px 60px -15px var(--shadow);
}

.scale-modal-header {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  position: relative;
  margin-bottom: 0.75rem;
}

.scale-header-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgba(var(--accent-rgb), 0.12);
  color: var(--accent);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.scale-header-title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.scale-header-title h3 {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 800;
  color: var(--text-main);
  letter-spacing: -0.01em;
}

.scale-service-chip {
  font-family: var(--font-mono, monospace);
  font-size: 0.75rem;
  color: var(--accent);
  background: var(--bg-input);
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  display: inline-block;
  max-width: 260px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.scale-modal-sub {
  color: var(--text-mute);
  font-size: 0.82rem;
  line-height: 1.5;
  margin: 0 0 1.5rem;
}

.scale-stepper-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-bottom: 1.75rem;
}

.scale-input-label {
  font-size: 0.72rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-mute);
}

.scale-counter-box {
  display: flex;
  align-items: center;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 0.3rem;
  gap: 0.35rem;
}

.stepper-btn {
  width: 44px;
  height: 44px;
  border-radius: 8px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  color: var(--text-main);
  font-size: 1.25rem;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
  user-select: none;
}

.stepper-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.08);
}

.stepper-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.scale-input-number {
  flex: 1;
  background: transparent;
  border: none;
  text-align: center;
  font-family: var(--font-mono, monospace);
  font-size: 1.4rem;
  font-weight: 800;
  color: var(--text-main);
  outline: none;
  -moz-appearance: textfield;
}

.scale-input-number::-webkit-outer-spin-button,
.scale-input-number::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.scale-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}

.scale-btn-cancel {
  padding: 0.65rem 1.15rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  border-radius: 10px;
  cursor: pointer;
  font-size: 0.85rem;
  font-weight: 700;
  transition: all 0.15s ease;
}

.scale-btn-cancel:hover {
  background: var(--bg-subtle);
  color: var(--text-main);
}

.scale-btn-submit {
  padding: 0.65rem 1.35rem;
  background: var(--accent);
  border: 1px solid var(--accent);
  color: #fff;
  border-radius: 10px;
  font-size: 0.85rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
  box-shadow: 0 4px 14px rgba(var(--accent-rgb), 0.35);
}

.scale-btn-submit:hover:not(:disabled) {
  background: var(--accent-hover);
  transform: translateY(-1px);
}

.scale-btn-submit:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
