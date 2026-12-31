<template>
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="showConfirm"
        class="modal-overlay"
        @click.self="closeConfirm"
      >
        <div
          class="modal-content shadow-2xl"
          :class="{ 'modal-content-working': actionPending }"
          :aria-busy="actionPending"
        >
          <div :class="['modal-icon', actionClass]">
            <svg v-if="pendingAction === 'start'" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
              <polygon points="5 3 19 12 5 21 5 3"></polygon>
            </svg>
            <svg v-else-if="pendingAction === 'stop'" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
              <rect x="5" y="5" width="14" height="14" rx="2" ry="2"></rect>
            </svg>
            <svg v-else-if="pendingAction === 'restart'" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
              <polyline points="23 4 23 10 17 10"></polyline>
              <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
            </svg>
            <svg v-else viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
              <polyline points="3 6 5 6 21 6"></polyline>
              <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
            </svg>
          </div>
          <div class="modal-text-center">
            <h3>Confirm {{ pendingAction }}</h3>
            <p>Are you sure you want to <strong>{{ pendingAction }}</strong> this container?</p>
          </div>
          <div class="modal-actions">
            <button
              type="button"
              class="modal-btn cancel"
              :disabled="actionPending"
              @click="closeConfirm"
            >
              Cancel
            </button>
            <button
              type="button"
              :class="['modal-btn confirm', actionClass, { 'is-working': actionPending }]"
              :disabled="actionPending"
              @click="confirmAction"
            >
              {{ actionPending ? `Working...` : `Confirm ${pendingAction}` }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { useRouter } from "vue-router";

const { pendingAction, executeAction, fetchContainers, fetchInspect, fetchCachedUpdateStatus } = defineProps([
  "showConfirm",
  "closeConfirm",
  "actionPending",
  "actionClass",
  "pendingAction",
  "executeAction",
  "fetchContainers",
  "fetchInspect",
  "fetchCachedUpdateStatus",
]);
const router = useRouter();

const confirmAction = async () => {
  const action = pendingAction;
  await executeAction();
  if (action === "remove") {
    router.push("/containers");
  } else {
    await fetchContainers();
    await fetchInspect();
    await fetchCachedUpdateStatus();
  }
};
</script>

<style scoped src="./container.css"></style>

<style scoped>
/* Modal styles */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(2, 6, 23, 0.65);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: 1rem;
}

.modal-content {
  width: min(400px, 100%);
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 20px 25px -5px var(--shadow);
}

.modal-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 1rem;
  background: var(--bg-input);
}

.modal-icon.success {
  color: var(--success);
}

.modal-icon.warning {
  color: var(--warning);
}

.modal-icon.error {
  color: var(--error);
}

.modal-text-center {
  text-align: center;
  margin-bottom: 1.25rem;
}

.modal-text-center h3 {
  font-size: 1.1rem;
  font-weight: 700;
  margin: 0 0 0.35rem;
  color: var(--text-main);
  text-transform: capitalize;
}

.modal-text-center p {
  font-size: 0.85rem;
  color: var(--text-dim);
  margin: 0;
}

.modal-actions {
  display: flex;
  gap: 0.65rem;
}

.modal-btn {
  flex: 1;
  padding: 0.65rem 1rem;
  border-radius: 8px;
  font-size: 0.85rem;
  font-weight: 700;
  cursor: pointer;
  border: 1px solid transparent;
  transition: all 0.15s ease;
}

.modal-btn.cancel {
  background: var(--bg-input);
  color: var(--text-main);
  border-color: var(--border);
}

.modal-btn.cancel:hover {
  background: var(--bg-subtle);
}

.modal-btn.confirm {
  color: #fff;
}

.modal-btn.confirm.success {
  background: var(--success);
}

.modal-btn.confirm.warning {
  background: var(--warning);
}

.modal-btn.confirm.error {
  background: var(--error);
}
</style>
