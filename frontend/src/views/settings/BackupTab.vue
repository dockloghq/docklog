<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header">
      <h2 class="panel-title">Backup</h2>
      <p class="panel-subtitle">Everything DockLog remembers in one encrypted file, for a new server or a bad day.</p>
    </div>

    <form class="config-block backup-block" @submit.prevent="download">
      <h3>Make a backup</h3>
      <p class="setting-caption">
        It contains users, alert rules, notification channels, hosts, registries, settings, history, the audit log and the files of stacks made in
        DockLog. It does not contain your containers, their volumes or saved logs.
      </p>
      <div class="backup-fields">
        <label>
          <span>Password for the file</span>
          <input v-model="newPassword" type="password" class="premium-input" minlength="10" maxlength="200" autocomplete="new-password" required />
        </label>
        <label>
          <span>Password again</span>
          <input v-model="repeated" type="password" class="premium-input" autocomplete="new-password" required />
        </label>
      </div>
      <p class="setting-caption">Keep this password somewhere safe. Without it, nobody can open the backup.</p>
      <p v-if="backupError" class="backup-error" role="alert">{{ backupError }}</p>
      <button type="submit" class="modal-btn confirm backup-btn" :disabled="!!busy">{{ busy === "backup" ? "Making the backup..." : "Download backup" }}</button>
    </form>

    <form class="config-block backup-block" @submit.prevent="confirming = true">
      <h3>Restore a backup</h3>
      <p class="setting-caption">
        This replaces all users and settings with those in the file. DockLog then restarts, and everybody has to sign in with the accounts from the
        backup. Your containers keep running.
      </p>
      <div class="backup-fields">
        <label>
          <span>Backup file</span>
          <input type="file" class="premium-input" accept=".dlbackup" required @change="chosen = $event.target.files[0]" />
        </label>
        <label>
          <span>Password of the file</span>
          <input v-model="oldPassword" type="password" class="premium-input" autocomplete="off" required />
        </label>
      </div>
      <p v-if="restoreError" class="backup-error" role="alert">{{ restoreError }}</p>
      <div v-if="confirming" class="backup-confirm">
        <span>Replace everything in this DockLog?</span>
        <button type="button" class="modal-btn confirm error backup-btn" :disabled="!!busy" @click="restore">{{ busy === "restore" ? "Restoring..." : "Yes, restore" }}</button>
        <button type="button" class="modal-btn cancel backup-btn" :disabled="!!busy" @click="confirming = false">Cancel</button>
      </div>
      <button v-else type="submit" class="modal-btn cancel backup-btn">Restore</button>
    </form>
  </section>
</template>

<script setup>
import { ref } from "vue";
import { apiFetch } from "../../utils/apiFetch";
import { readApiError } from "../../utils/authSession";
import { secureStorage } from "../../utils/storage";
import { showToast } from "../../utils/sharedState";

const newPassword = ref("");
const repeated = ref("");
const oldPassword = ref("");
const chosen = ref(null);
const confirming = ref(false);
const busy = ref("");
const backupError = ref("");
const restoreError = ref("");

async function download() {
  backupError.value = newPassword.value === repeated.value ? "" : "The two passwords are not the same.";
  if (backupError.value) return;
  busy.value = "backup";
  try {
    const res = await apiFetch("/api/admin/backup", { method: "POST", body: new URLSearchParams({ password: newPassword.value }) });
    if (!res.ok) throw await readApiError(res, "The backup could not be made.");
    const link = document.createElement("a");
    link.href = URL.createObjectURL(await res.blob());
    link.download = /filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") || "")?.[1] || "docklog.dlbackup";
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 60000);
    newPassword.value = repeated.value = "";
    showToast("Backup made", "Your browser is saving the file", "success");
  } catch (err) {
    backupError.value = err.message;
  } finally {
    busy.value = "";
  }
}

async function restore() {
  busy.value = "restore";
  restoreError.value = "";
  const body = new FormData();
  // The server reads the form in this order.
  body.append("password", oldPassword.value);
  body.append("file", chosen.value);
  try {
    const res = await apiFetch("/api/admin/backup/restore", { method: "POST", body });
    if (!res.ok) throw await readApiError(res, "The backup could not be restored.");
    await untilRestarted();
    secureStorage.removeItem("token");
    secureStorage.removeItem("refresh_token");
    window.location.assign("/login");
  } catch (err) {
    restoreError.value = err.message;
    confirming.value = false;
    busy.value = "";
  }
}

async function untilRestarted() {
  for (let i = 0; i < 60; i += 1) {
    await new Promise((resolve) => setTimeout(resolve, 1500));
    const res = await fetch("/healthz").catch(() => null);
    if (res?.ok) return;
  }
  throw new Error("The backup is restored, but DockLog has not come back. Look at its container log.");
}
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.backup-block {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.9rem;
  margin-bottom: 1.25rem;
  padding: 1.25rem;
}

h3 {
  margin: 0;
  font-size: 0.95rem;
}

.backup-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 1rem;
  width: 100%;
}

.backup-fields span {
  display: block;
  margin-bottom: 0.35rem;
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--text-dim);
}

.backup-fields input {
  width: 100%;
  min-width: 0;
}

.backup-btn {
  flex: none;
  padding: 0.6rem 1.25rem;
  box-shadow: none;
}

.backup-confirm {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
  font-size: 0.85rem;
  font-weight: 600;
}

.backup-error {
  margin: 0;
  font-size: 0.82rem;
  color: var(--error);
}
</style>
