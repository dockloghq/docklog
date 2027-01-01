<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="showResetModal" class="modal-overlay">
        <div class="modal-content shadow-2xl">
          <div class="modal-icon warning">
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
          <div class="modal-text-center">
            <h3>Reset Password</h3>
            <p>Update credentials for <strong>{{ resetTargetUser?.username }}</strong></p>
          </div>

          <div class="modal-body">
            <div class="input-group">
              <label class="label-caps">New Secure Password</label>
              <input
                type="password"
                v-model="resetPassword"
                class="premium-input"
                placeholder="••••••••"
                @keyup.enter="confirmResetPassword"
              />
              <p class="hint-text mt-2 text-center">
                User will be forced to change this upon login.
              </p>
            </div>

            <div class="account-help">
              <button v-if="resetTargetUser?.two_factor" type="button" class="modal-btn cancel" @click="turnOffTwoFactor">
                Turn off two-factor sign-in
              </button>
              <button type="button" class="modal-btn cancel" @click="endSessions">Sign out everywhere</button>
            </div>
          </div>

          <div class="modal-divider"></div>

          <div class="modal-actions">
            <button @click="closeAllModals" class="modal-btn cancel">
              Cancel
            </button>
            <button @click="confirmResetPassword" class="modal-btn confirm warning">
              Update Password
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { showToast } from "../../utils/sharedState";
import { apiFetch } from "../../utils/apiFetch";

const { resetTargetUser, closeAllModals } = defineProps(["showResetModal", "resetTargetUser", "closeAllModals"]);
const resetPassword = defineModel("resetPassword");

const emit = defineEmits(["two-factor-off"]);

async function change(path, method, message) {
  try {
    const res = await apiFetch(`/api/admin/users/${resetTargetUser.id}/${path}`, { method });
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || "That did not work.");
    showToast("Success", message, "success");
    return true;
  } catch (error) {
    showToast("Error", error.message, "error");
    return false;
  }
}

const endSessions = () => change("sign-out", "POST", `${resetTargetUser.username} is signed out everywhere.`);

async function turnOffTwoFactor() {
  if (await change("two-factor", "DELETE", `${resetTargetUser.username} can sign in with the password alone.`)) emit("two-factor-off");
}

const confirmResetPassword = async () => {
  if (!resetPassword.value) {
    showToast("Warning", "Please enter a password", "warning");
    return;
  }
  if (!resetTargetUser) return;

  try {
    const formData = new FormData();
    formData.append("password", resetPassword.value);

    const res = await apiFetch(
      `/api/admin/users/${resetTargetUser.id}/password`,
      {
        method: "PUT",
        body: formData,
      },
    );

    if (res.ok) {
      showToast("Success", "Password reset successfully", "success");
      closeAllModals();
    } else {
      const errorData = await res.json().catch(() => ({}));
      showToast(
        "Error",
        errorData.error || "Failed to reset password",
        "error",
      );
    }
  } catch (err) {
    console.error(err);
    showToast("Error", "Network error", "error");
  }
};
</script>

<style scoped src="./users.css"></style>

<style scoped>
.account-help {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 1rem;
}

.hint-text {
  font-size: 0.75rem;
  color: var(--text-mute);
  font-weight: 500;
}
</style>
