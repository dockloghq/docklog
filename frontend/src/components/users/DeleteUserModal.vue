<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="showDeleteModal" class="modal-overlay">
        <div class="modal-content shadow-2xl">
          <div class="modal-icon error">
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <path
                d="M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"
              ></path>
            </svg>
          </div>
          <div class="modal-text-center">
            <h3>Delete Account?</h3>
            <p>Permanently remove <strong>{{ userToDelete?.username }}</strong>?</p>
          </div>
          <div class="modal-divider"></div>
          <div class="modal-actions">
            <button
              @click="closeAllModals"
              class="modal-btn cancel flex-1"
            >
              Keep User
            </button>
            <button @click="confirmDelete" class="modal-btn confirm error flex-1">
              Yes, Delete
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

const { userToDelete, closeAllModals, fetchStaff } = defineProps(["showDeleteModal", "userToDelete", "closeAllModals", "fetchStaff"]);

const confirmDelete = async () => {
  if (!userToDelete) return;
  try {
    const res = await apiFetch(`/api/admin/users/${userToDelete.id}`, {
      method: "DELETE",
    });
    if (res.ok) {
      showToast("Deleted", "User account removed", "success");
      fetchStaff();
      closeAllModals();
    }
  } catch (err) {
    console.error(err);
  }
};
</script>

<style scoped src="./users.css"></style>
