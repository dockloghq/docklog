<template>
  <div class="swarm-content-area">
    <div v-if="filteredTasks.length === 0" class="empty-state">
      <p>No tasks matching current filter.</p>
    </div>

    <div v-else-if="viewMode === 'table'" class="table-scroll">
      <table class="premium-table card-table">
        <thead>
          <tr>
            <th>Service / Slot</th>
            <th>Task ID</th>
            <th>Node</th>
            <th>Desired State</th>
            <th>Current State</th>
            <th class="text-right">Updated</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="task in paginatedTasks" :key="task.id">
            <td data-label="Service / Slot" class="name-cell">
              <div class="container-title">{{ task.service_name }}</div>
              <div class="sub-text">Slot {{ task.slot || 1 }}</div>
            </td>
            <td data-label="Task ID" class="mono-text text-muted">
              <button
                type="button"
                class="id-copy-btn text-muted mono"
                @click="copyId(task.id, 'Task ID')"
                title="Copy task ID"
              >
                {{ task.id.substring(0, 12) }}
              </button>
            </td>
            <td data-label="Node" class="node-host-text">
              {{ task.node_hostname || (task.node_id ? task.node_id.substring(0, 8) : '—') }}
            </td>
            <td data-label="Desired">
              <span class="state-pill">{{ task.desired_state }}</span>
            </td>
            <td data-label="Current">
              <span
                class="state-pill"
                :class="{
                  'state-running': task.current_state === 'running',
                  'state-failed': task.current_state === 'failed' || task.current_state === 'rejected',
                  'state-shutdown': task.current_state === 'shutdown' || task.current_state === 'complete'
                }"
              >
                {{ task.current_state }}
              </span>
              <span v-if="task.error" class="task-err" :title="task.error">⚠️ {{ task.error }}</span>
            </td>
            <td data-label="Updated" class="date-cell text-right">
              <span class="date-label mono">{{ formatSwarmDate(task.updated_at) }}</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Tasks Compact List View -->
    <div v-else class="compact-list-wrap">
      <div v-for="task in paginatedTasks" :key="'task-list-' + task.id" class="compact-list-row static-row">
        <div class="list-row-left">
          <span class="list-name">{{ task.service_name }}</span>
          <span class="list-slot-text mono">(Slot {{ task.slot || 1 }})</span>
          <button
            type="button"
            class="id-copy-btn text-muted mono"
            @click="copyId(task.id, 'Task ID')"
            title="Copy task ID"
          >
            {{ task.id.substring(0, 12) }}
          </button>
          <span v-if="task.error" class="task-err-inline" :title="task.error">⚠️ {{ task.error }}</span>
        </div>

        <div class="list-row-right">
          <span class="list-ports-meta mono">{{ task.node_hostname || (task.node_id ? task.node_id.substring(0, 8) : '—') }}</span>
          <span class="task-state-text" :class="taskStateTextClass(task.current_state)">
            {{ task.current_state }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { formatSwarmDate } from "../../composables/useSwarm";
import { copyId } from "./helpers";

const { filteredTasks, currentPage, pageSize } = defineProps(["filteredTasks", "viewMode", "currentPage", "pageSize"]);

function taskStateTextClass(state) {
  if (state === 'running') return 'is-running';
  if (state === 'failed' || state === 'rejected') return 'is-failed';
  return 'is-muted';
}

const paginatedTasks = computed(() => {
  const start = (currentPage - 1) * pageSize;
  return filteredTasks.slice(start, start + pageSize);
});
</script>

<style scoped src="./swarm.css"></style>

<style scoped>
.node-host-text {
  font-weight: 700;
  font-size: 0.82rem;
  color: var(--text-main);
}

.list-slot-text {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.task-state-text {
  font-size: 0.76rem;
  font-weight: 700;
}

.task-state-text.is-running {
  color: #10b981;
}

.task-state-text.is-failed {
  color: #f43f5e;
}

.task-state-text.is-muted {
  color: var(--text-mute);
}

.task-err-inline {
  font-size: 0.72rem;
  color: var(--error);
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.state-pill {
  font-size: 0.75rem;
  padding: 0.2rem 0.5rem;
  border-radius: var(--radius-sm, 4px);
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.state-running { background: rgba(var(--success-rgb), 0.15); border-color: rgba(var(--success-rgb), 0.3); color: var(--success); }
.state-failed { background: rgba(var(--error-rgb), 0.15); border-color: rgba(var(--error-rgb), 0.3); color: var(--error); }
.state-shutdown { color: var(--text-mute); }

.task-err {
  display: block;
  font-size: 0.72rem;
  color: var(--error);
  margin-top: 0.2rem;
}

.sub-text {
  font-size: 0.72rem;
  color: var(--text-mute);
  font-weight: 600;
}
</style>
