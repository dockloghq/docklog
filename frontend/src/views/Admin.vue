<template>
  <div class="admin-view animate-fade-in">
    <UserManager
      ref="userManagerRef"
      :token="token"
      :audit-count="auditLogsCount"
      :alerts-count="alertsCount"
      embedded
      @update-count="handleStaffCountUpdate"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import UserManager from "../components/UserManager.vue";
import { apiFetch } from "../utils/apiFetch";
import { secureStorage } from "../utils/storage";

const userManagerRef = ref(null);
const token = secureStorage.getItem("token");
const staffUsersCount = ref(0);
const auditLogsCount = ref(null);
const alertsCount = ref(0);

const handleStaffCountUpdate = (count) => {
  staffUsersCount.value = count;
};

onMounted(async () => {
  try {
    const [auditRes, alertsRes] = await Promise.all([
      apiFetch("/api/admin/audit?page=1&limit=1").catch(() => null),
      apiFetch("/api/admin/alerts/history?limit=100").catch(() => null),
    ]);
    if (auditRes && auditRes.ok) {
      const data = await auditRes.json();
      if (typeof data.total === "number") {
        auditLogsCount.value = data.total;
      }
    }
    if (alertsRes && alertsRes.ok) {
      const data = await alertsRes.json();
      if (typeof data.total === "number") {
        alertsCount.value = data.total;
      } else if (Array.isArray(data.history)) {
        alertsCount.value = data.history.length;
      }
    }
  } catch {
    // Non-critical summary pills
  }
});
</script>

<style scoped>
.admin-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 0;
}
</style>
