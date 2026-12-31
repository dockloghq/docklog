<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="sharedState.showPasswordModal" class="modal-overlay" role="presentation">
        <div
          :class="[
            'modal-content',
            'shadow-2xl',
            { 'security-modal': sharedState.forcePasswordChange },
          ]"
          role="dialog"
          aria-modal="true"
          aria-labelledby="password-modal-title"
        >
          <div class="modal-icon">
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
            </svg>
          </div>
          <h3 id="password-modal-title">
            {{
              sharedState.forcePasswordChange
                ? "Welcome to DockLog"
                : "Update Security"
            }}
          </h3>
          <p v-if="sharedState.forcePasswordChange" class="force-text-new">
            For security, please set a new password for your account to
            continue.
          </p>
          <div v-if="!sharedState.forcePasswordChange" class="input-group">
            <input
              type="password"
              v-model="currentPassword"
              placeholder="Current password"
              class="premium-input"
              @input="passwordError = ''"
            />
          </div>
          <div class="input-group">
            <input
              type="password"
              v-model="newPassword"
              placeholder="Enter new password"
              class="premium-input"
              @input="passwordError = ''"
            />
          </div>
          <div class="input-group">
            <input
              type="password"
              v-model="confirmPassword"
              placeholder="Confirm new password"
              class="premium-input"
              @input="passwordError = ''"
            />
            <p v-if="passwordError" class="input-error">
              {{ passwordError }}
            </p>
          </div>
          <div class="modal-actions">
            <button
              v-if="!sharedState.forcePasswordChange"
              @click="sharedState.showPasswordModal = false"
              class="modal-btn cancel"
            >
              Cancel
            </button>
            <button @click="updatePassword" class="modal-btn confirm">
              Update Password
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, watch } from "vue";
import { useRouter } from "vue-router";
import { clearSession, sharedState } from "../../utils/sharedState";
import { secureStorage } from "../../utils/storage";
import { apiFetch } from "../../utils/apiFetch";

const router = useRouter();
const newPassword = ref("");
const confirmPassword = ref("");
const currentPassword = ref("");
const passwordError = ref("");

// Never show what was typed the last time.
watch(
  () => sharedState.showPasswordModal,
  () => {
    newPassword.value = "";
    confirmPassword.value = "";
    currentPassword.value = "";
    passwordError.value = "";
  },
);

const updatePassword = async () => {
  if (newPassword.value.length < 8) {
    passwordError.value = "Password must be at least 8 characters";
    return;
  }
  if (newPassword.value !== confirmPassword.value) {
    passwordError.value = "Passwords do not match";
    return;
  }
  if (!sharedState.forcePasswordChange && !currentPassword.value) {
    passwordError.value = "Current password is required";
    return;
  }

  try {
    const token = secureStorage.getItem("token");
    const formData = new FormData();
    formData.append("password", newPassword.value);
    if (!sharedState.forcePasswordChange) {
      formData.append("current_password", currentPassword.value);
    }
    const res = await apiFetch("/api/user/change-password", {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: formData,
    });
    if (res.ok) {
      // The server ends every session of the account when its password changes.
      clearSession();
      router.push({ path: "/login", query: { password: "changed" } });
    } else {
      const data = await res.json();
      passwordError.value = data.error || "Failed to update password";
    }
  } catch (err) {
    passwordError.value = "Connection error";
  }
};
</script>

<style scoped src="./layout.css"></style>

<style scoped>
.modal-content h3 {
  text-align: center;
  margin-bottom: 0.5rem;
}

.force-text-new {
  text-align: center;
  color: var(--text-mute);
  font-size: 0.9rem;
  margin-bottom: 2rem;
  line-height: 1.5;
}

.input-group {
  margin-bottom: 1.25rem;
}

.security-modal .modal-actions {
  justify-content: center;
  margin-top: 1.5rem;
}

/* Transitions */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.3s cubic-bezier(0.23, 1, 0.32, 1);
}
.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(10px) scale(0.95);
}
.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(10px) scale(0.95);
}
</style>
