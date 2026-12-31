<template>
  <section class="inspect-section">
    <div class="card section-card">
      <div class="section-card-header">
        <h3>Running Processes</h3>
        <button
          type="button"
          class="btn-recreate"
          :disabled="topLoading || container.state !== 'running'"
          @click="loadContainerTop"
        >
          {{ topLoading ? 'Refreshing...' : 'Refresh' }}
        </button>
      </div>
      <div v-if="container.state !== 'running'" class="text-mute" style="padding: 1rem 1.25rem;">
        Container is not running. Start the container to inspect live processes.
      </div>
      <div v-else-if="topError" class="text-mute" style="color: #fca5a5; padding: 1rem 1.25rem;">
        {{ topError }}
      </div>
      <div v-else-if="topProcesses.length === 0 && !topLoading" class="text-mute" style="padding: 1rem 1.25rem;">
        No process data available.
      </div>
      <div v-else class="top-table-wrap">
        <table class="top-table mono">
          <thead>
            <tr>
              <th v-for="(t, i) in topTitles" :key="i">{{ t }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(row, rIdx) in topProcesses" :key="rIdx">
              <td v-for="(cell, cIdx) in row" :key="cIdx">{{ cell }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<script setup>
defineProps([
  "topLoading",
  "container",
  "loadContainerTop",
  "topError",
  "topProcesses",
  "topTitles",
]);
</script>

<style scoped src="./container.css"></style>

<style scoped>
.top-table-wrap {
  overflow-x: auto;
  padding: 0.75rem 1.25rem 1.1rem;
}

.top-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.76rem;
}

.top-table th,
.top-table td {
  padding: 0.45rem 0.6rem;
  text-align: left;
  border-bottom: 1px solid rgba(148, 163, 184, 0.12);
  white-space: nowrap;
}

.top-table th {
  font-size: 0.68rem;
  font-weight: 700;
  color: var(--text-mute);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.top-table td:last-child {
  white-space: normal;
  word-break: break-all;
}
</style>
