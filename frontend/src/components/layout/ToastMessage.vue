<template>
  <Transition name="toast-slide">
    <div
      v-if="sharedState.toast.visible"
      :class="['toast-notification', sharedState.toast.type || 'info']"
      role="alert"
      aria-live="polite"
    >
      <div
        class="toast-indicator-bar"
        :style="{ animationDuration: `${sharedState.toast.duration || 3500}ms` }"
      ></div>
      <div class="toast-body-row">
        <div class="toast-icon">
          <!-- Info / Copied / Default -->
          <svg
            v-if="sharedState.toast.type === 'info' || !sharedState.toast.type || sharedState.toast.title === 'Copied'"
            viewBox="0 0 24 24"
            width="18"
            height="18"
            stroke="currentColor"
            stroke-width="2.2"
            fill="none"
          >
            <circle cx="12" cy="12" r="10"></circle>
            <line x1="12" y1="16" x2="12" y2="12"></line>
            <line x1="12" y1="8" x2="12.01" y2="8"></line>
          </svg>
          <!-- Success -->
          <svg
            v-else-if="sharedState.toast.type === 'success'"
            viewBox="0 0 24 24"
            width="18"
            height="18"
            stroke="currentColor"
            stroke-width="2.2"
            fill="none"
          >
            <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path>
            <polyline points="22 4 12 14.01 9 11.01"></polyline>
          </svg>
          <!-- Warning -->
          <svg
            v-else-if="sharedState.toast.type === 'warning'"
            viewBox="0 0 24 24"
            width="18"
            height="18"
            stroke="currentColor"
            stroke-width="2.2"
            fill="none"
          >
            <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
            <line x1="12" y1="9" x2="12" y2="13"></line>
            <line x1="12" y1="17" x2="12.01" y2="17"></line>
          </svg>
          <!-- Error -->
          <svg
            v-else
            viewBox="0 0 24 24"
            width="18"
            height="18"
            stroke="currentColor"
            stroke-width="2.2"
            fill="none"
          >
            <circle cx="12" cy="12" r="10"></circle>
            <line x1="15" y1="9" x2="9" y2="15"></line>
            <line x1="9" y1="9" x2="15" y2="15"></line>
          </svg>
        </div>
        <div class="toast-content">
          <h4>{{ sharedState.toast.title }}</h4>
          <p v-if="sharedState.toast.message">{{ sharedState.toast.message }}</p>
        </div>
        <button class="toast-close" @click="sharedState.toast.visible = false" aria-label="Close notification">
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            stroke="currentColor"
            stroke-width="2.4"
            fill="none"
          >
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { sharedState } from "../../utils/sharedState";
</script>

<style scoped src="./layout.css"></style>

<style scoped>
@media (max-width: 480px) {
  .toast-notification {
    bottom: 1.25rem;
    right: 1.25rem;
    left: 1.25rem;
    min-width: 0;
    max-width: none;
  }
}

/* Minimalist Modern Toast Notifications (bottom-right card with accent line) */
.toast-notification {
  position: fixed;
  bottom: 2rem;
  right: 2rem;
  display: flex;
  flex-direction: column;
  min-width: 280px;
  max-width: 380px;
  background: #111418;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.55), 0 0 1px rgba(255, 255, 255, 0.1);
  overflow: hidden;
  z-index: 9999;
}

[data-theme="light"] .toast-notification {
  background: #ffffff;
  border: 1px solid rgba(0, 0, 0, 0.08);
  box-shadow: 0 16px 36px rgba(15, 23, 42, 0.16), 0 0 1px rgba(0, 0, 0, 0.08);
}

.toast-indicator-bar {
  height: 3px;
  width: 100%;
  background: #06b6d4;
  border-radius: 3px 3px 0 0;
  margin: 0;
  transform-origin: left;
  animation: toastProgress linear forwards;
}

.toast-notification:hover .toast-indicator-bar {
  animation-play-state: paused;
}

.toast-notification.success .toast-indicator-bar {
  background: #10b981;
}

.toast-notification.info .toast-indicator-bar {
  background: #06b6d4;
}

.toast-notification.warning .toast-indicator-bar {
  background: #f59e0b;
}

.toast-notification.error .toast-indicator-bar {
  background: #ef4444;
}

.toast-body-row {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  padding: 0.85rem 1rem 0.95rem;
}

.toast-icon {
  margin-top: 0.15rem;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.toast-notification.info .toast-icon,
.toast-notification .toast-icon {
  color: #06b6d4;
}

.toast-notification.success .toast-icon {
  color: #10b981;
}

.toast-notification.warning .toast-icon {
  color: #f59e0b;
}

.toast-notification.error .toast-icon {
  color: #ef4444;
}

.toast-content {
  flex: 1;
  min-width: 0;
}

.toast-content h4 {
  margin: 0;
  font-size: 0.9rem;
  font-weight: 700;
  color: #f8fafc;
  letter-spacing: -0.01em;
  line-height: 1.35;
}

[data-theme="light"] .toast-content h4 {
  color: #0f172a;
}

.toast-content p {
  margin: 0.2rem 0 0;
  font-size: 0.8rem;
  font-weight: 500;
  color: #94a3b8;
  line-height: 1.4;
}

[data-theme="light"] .toast-content p {
  color: #64748b;
}

.toast-close {
  padding: 0.2rem;
  background: transparent;
  border: none;
  color: #64748b;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  transition: all 0.15s ease;
  flex-shrink: 0;
  margin-top: 0.1rem;
}

.toast-close:hover {
  color: #f8fafc;
  background: rgba(255, 255, 255, 0.08);
}

[data-theme="light"] .toast-close:hover {
  color: #0f172a;
  background: rgba(0, 0, 0, 0.05);
}

/* Toast Transitions: Bottom Slide + Fade */
.toast-slide-enter-active,
.toast-slide-leave-active {
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}

.toast-slide-enter-from {
  opacity: 0;
  transform: translateY(16px) scale(0.96);
}

.toast-slide-leave-to {
  opacity: 0;
  transform: translateY(12px) scale(0.96);
}

@keyframes toastProgress {
  from {
    transform: scaleX(1);
  }
  to {
    transform: scaleX(0);
  }
}
</style>
