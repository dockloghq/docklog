<template>
  <div class="audit-view animate-fade-in">
    <AuditManager :token="token" embedded @update-count="logCount = $event" />
  </div>
</template>

<script setup>
import { ref } from "vue";
import AuditManager from "../components/AuditManager.vue";
import { secureStorage } from "../utils/storage";

const token = secureStorage.getItem("token");
const logCount = ref(0);
</script>

<style scoped>
.audit-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 0;
}
</style>
