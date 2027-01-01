<template>
  <div v-if="!filteredRules.length" class="empty-state-wrap">
    <div class="empty-state-content">
      <div class="empty-icon">
        <BrandIcon name="notifications" :size="28" :colored="false" />
      </div>
      <h3>{{ rules.length ? 'No matching rules' : 'No alert rules yet' }}</h3>
      <p>{{ rules.length ? 'Try adjusting your source filter or search query.' : 'Create a rule to start monitoring containers.' }}</p>
      <button v-if="!rules.length" type="button" class="new-rule-btn" @click="openCreate">Create rule</button>
    </div>
  </div>

  <!-- Table View -->
  <div v-else-if="viewMode === 'table'" class="table-scroll">
    <table class="alerts-table">
      <thead>
        <tr>
          <th>RULE</th>
          <th>SOURCE</th>
          <th>SEVERITY</th>
          <th>DESTINATIONS</th>
          <th>STATUS</th>
          <th class="col-actions">ACTIONS</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="rule in paginatedRules" :key="rule.id" class="rule-row">
          <td data-label="Rule">
            <div class="rule-name-cell">
              <strong class="rule-name">{{ rule.name }}</strong>
              <span v-if="rule.all_hosts" class="all-hosts">All hosts</span>
              <code class="rule-id">{{ rule.rule_id }}</code>
            </div>
          </td>
          <td data-label="Source">
            <span :class="['source-badge', sourceClass(rule.source_type)]">
              {{ formatSourceType(rule.source_type) }}
            </span>
          </td>
          <td data-label="Severity">
            <span :class="['severity-badge', rule.severity]">{{ rule.severity }}</span>
          </td>
          <td data-label="Destinations">
            <span class="dest-count" :class="{ muted: !rule.channel_ids?.length, warn: !rule.channel_ids?.length }">
              {{ rule.channel_ids?.length || 0 }}
              <span class="dest-label">
                {{ rule.channel_ids?.length ? `channel${rule.channel_ids.length === 1 ? '' : 's'}` : 'auto on enable' }}
              </span>
            </span>
          </td>
          <td data-label="Status">
            <div
              class="premium-toggle"
              :class="{ active: rule.enabled }"
              role="switch"
              :aria-checked="rule.enabled"
              tabindex="0"
              @click="toggleRule(rule)"
              @keydown.enter.space.prevent="toggleRule(rule)"
            >
              <div class="toggle-rail">
                <div class="toggle-handle"></div>
              </div>
              <span class="status-label">{{ rule.enabled ? 'ON' : 'OFF' }}</span>
            </div>
          </td>
          <td class="col-actions" data-label="Actions">
            <div class="action-group">
              <button
                type="button"
                class="action-link"
                :class="{ 'is-busy': testingRuleId === rule.id }"
                :disabled="testingRuleId === rule.id || deletingRuleId === rule.id"
                @click="testRule(rule)"
              >
                <span v-if="testingRuleId === rule.id" class="action-spinner" aria-hidden="true"></span>
                {{ testingRuleId === rule.id ? 'Sending…' : 'Test' }}
              </button>
              <button
                type="button"
                class="action-link"
                :class="{ 'is-active': editorOpen && editingId === rule.id }"
                :disabled="testingRuleId === rule.id || deletingRuleId === rule.id"
                @click="editRule(rule)"
              >
                Edit
              </button>
              <button
                type="button"
                class="action-link danger"
                :class="{ 'is-busy': deletingRuleId === rule.id }"
                :disabled="testingRuleId === rule.id || deletingRuleId === rule.id"
                @click="removeRule(rule)"
              >
                <span v-if="deletingRuleId === rule.id" class="action-spinner" aria-hidden="true"></span>
                {{ deletingRuleId === rule.id ? 'Deleting…' : 'Delete' }}
              </button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>

  <!-- Compact List View -->
  <div v-else class="compact-list-wrap">
    <div
      v-for="rule in paginatedRules"
      :key="'list-' + rule.id"
      class="compact-list-row"
    >
      <div class="list-row-left">
        <span class="list-dot" :class="rule.enabled ? 'is-on' : 'is-off'"></span>
        <strong class="list-rule-name">{{ rule.name }}</strong>
        <span v-if="rule.all_hosts" class="all-hosts">All hosts</span>
        <code class="rule-id">{{ rule.rule_id }}</code>
      </div>
      <div class="list-row-right">
        <span :class="['source-badge', sourceClass(rule.source_type)]">
          {{ formatSourceType(rule.source_type) }}
        </span>
        <span :class="['severity-badge', rule.severity]">{{ rule.severity }}</span>
        <button
          type="button"
          class="list-state-pill"
          :class="rule.enabled ? 'is-on' : 'is-off'"
          @click="toggleRule(rule)"
          title="Toggle rule"
        >
          {{ rule.enabled ? 'ON' : 'OFF' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from "vue";
import BrandIcon from "../../components/BrandIcon.vue";
import { showToast } from "../../utils/sharedState";
import { deleteAlertRule, testAlertRule, updateAlertRule } from "../../services/alertService";
import { sourceClass, formatSourceType } from "./helpers";

const { filteredRules, load, channels, currentPage, pageSize } = defineProps([
  "filteredRules",
  "rules",
  "openCreate",
  "viewMode",
  "editorOpen",
  "editingId",
  "editRule",
  "load",
  "channels",
  "currentPage",
  "pageSize",
]);

const paginatedRules = computed(() => {
  const start = (currentPage - 1) * pageSize;
  return filteredRules.slice(start, start + pageSize);
});
const testingRuleId = ref(0);
const deletingRuleId = ref(0);

function buildRuleUpdatePayload(rule, overrides = {}) {
  const channelIds = overrides.channel_ids ?? rule.channel_ids ?? [];
  return {
    rule_id: rule.rule_id,
    name: rule.name,
    description: rule.description || '',
    severity: rule.severity,
    enabled: overrides.enabled ?? rule.enabled,
    source_type: rule.source_type,
    config: rule.config,
    scope: rule.scope || { type: 'all' },
    channel_ids: channelIds,
    cooldown_minutes: rule.cooldown_minutes,
    max_per_hour: rule.max_per_hour,
    group_window_minutes: rule.group_window_minutes,
    recovery_enabled: rule.recovery_enabled,
  };
}

function configuredChannelIds() {
  return channels.map((channel) => channel.id);
}

async function toggleRule(rule) {
  const nextEnabled = !rule.enabled;
  let channelIds = [...(rule.channel_ids || [])];
  if (nextEnabled && channelIds.length === 0) {
    channelIds = configuredChannelIds();
    if (!channelIds.length) {
      showToast(
        'No notification channel',
        'Save a webhook on the Notifications page first, then try again.',
        'error',
      );
      return;
    }
  }
  try {
    await updateAlertRule(rule.id, buildRuleUpdatePayload(rule, { enabled: nextEnabled, channel_ids: channelIds }));
    await load();
    showToast(nextEnabled ? 'Rule enabled' : 'Rule disabled', rule.name, 'success');
  } catch (err) {
    showToast('Could not update rule', err.message || 'Failed to update rule', 'error');
  }
}

async function removeRule(rule) {
  if (!confirm(`Delete rule "${rule.name}"?`)) return;
  deletingRuleId.value = rule.id;
  try {
    await deleteAlertRule(rule.id);
    showToast('Rule deleted', rule.name, 'success');
    await load();
  } catch (err) {
    showToast('Could not delete rule', err.message || 'Failed to delete rule', 'error');
  } finally {
    deletingRuleId.value = 0;
  }
}

async function testRule(rule) {
  testingRuleId.value = rule.id;
  try {
    await testAlertRule(rule.id);
    showToast('Test sent', 'Check your notification channel', 'success');
  } catch (err) {
    showToast('Test failed', err.message || 'Failed to send test alert', 'error');
  } finally {
    testingRuleId.value = 0;
  }
}
</script>

<style scoped src="./alerts.css"></style>

<style scoped>
.table-scroll {
  width: 100%;
  overflow-x: auto;
}

.alerts-table {
  width: 100%;
  border-collapse: collapse;
}

.alerts-table thead th {
  padding: 0.68rem 1.1rem;
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  text-align: left;
  border-bottom: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.01);
}

.alerts-table thead th.col-actions {
  text-align: right;
}

.rule-row td {
  padding: 0.72rem 1.1rem;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

.rule-row:last-child td {
  border-bottom: none;
}

.rule-row:hover td {
  background: var(--card-hover);
}

.compact-list-wrap {
  display: flex;
  flex-direction: column;
}

.compact-list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.85rem;
  padding: 0.65rem 1.1rem;
  border-bottom: 1px solid var(--border);
  transition: background 0.15s ease;
}

.compact-list-row:last-child {
  border-bottom: none;
}

.compact-list-row:hover {
  background: var(--card-hover);
}

.list-row-left {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  min-width: 0;
  flex: 1;
}

.list-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.list-dot.is-on {
  background: #34d399;
}

.list-dot.is-off {
  background: var(--text-mute);
}

.all-hosts {
  align-self: flex-start;
  padding: 0.05rem 0.4rem;
  border: 1px solid var(--border);
  border-radius: 6px;
  font-size: 0.68rem;
  color: var(--text-dim);
}

.list-rule-name {
  font-size: 0.84rem;
  color: var(--text-main);
}

.list-row-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-shrink: 0;
}

.list-state-pill {
  padding: 0.18rem 0.52rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  color: var(--text-mute);
  font-size: 0.66rem;
  font-weight: 800;
  cursor: pointer;
}

.list-state-pill.is-on {
  color: #34d399;
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.3);
}

.rule-name-cell {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  min-width: 0;
}

.dest-count {
  display: inline-flex;
  align-items: baseline;
  gap: 0.25rem;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  color: var(--text-main);
}

.dest-count.muted {
  color: var(--text-mute);
}

.dest-count.warn .dest-label {
  color: var(--warning);
}

.dest-label {
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--text-mute);
}

.col-actions {
  text-align: right;
  white-space: nowrap;
}

.action-group {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
}

.action-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  min-width: 3.75rem;
  padding: 0.38rem 0.7rem;
  border-radius: 8px;
  border: 1px solid color-mix(in srgb, var(--accent) 32%, var(--border));
  background: color-mix(in srgb, var(--accent) 10%, var(--bg-input));
  font-size: 0.76rem;
  font-weight: 700;
  color: var(--accent);
  cursor: pointer;
  transition:
    background 0.15s ease,
    border-color 0.15s ease,
    transform 0.1s ease,
    box-shadow 0.15s ease,
    opacity 0.15s ease;
}

.action-link:hover:not(:disabled) {
  background: color-mix(in srgb, var(--accent) 18%, var(--bg-input));
  border-color: color-mix(in srgb, var(--accent) 48%, var(--border));
  box-shadow: 0 0 0 1px color-mix(in srgb, var(--accent) 12%, transparent);
}

.action-link:active:not(:disabled) {
  transform: scale(0.96);
}

.action-link:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--accent) 55%, transparent);
  outline-offset: 2px;
}

.action-link.is-active {
  background: color-mix(in srgb, var(--accent) 22%, var(--bg-input));
  border-color: var(--accent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--accent) 25%, transparent);
}

.action-link:disabled {
  opacity: 0.72;
  cursor: wait;
}

.action-link.is-busy {
  opacity: 0.9;
}

.action-link.danger {
  color: var(--error);
  border-color: color-mix(in srgb, var(--error) 35%, var(--border));
  background: color-mix(in srgb, var(--error) 10%, var(--bg-input));
}

.action-link.danger:hover:not(:disabled) {
  background: color-mix(in srgb, var(--error) 18%, var(--bg-input));
  border-color: color-mix(in srgb, var(--error) 50%, var(--border));
  box-shadow: 0 0 0 1px color-mix(in srgb, var(--error) 12%, transparent);
}

.action-link.danger:focus-visible {
  outline-color: color-mix(in srgb, var(--error) 55%, transparent);
}

.action-spinner {
  width: 0.72rem;
  height: 0.72rem;
  border: 2px solid color-mix(in srgb, currentColor 28%, transparent);
  border-top-color: currentColor;
  border-radius: 50%;
  animation: action-spin 0.7s linear infinite;
  flex-shrink: 0;
}

@media (max-width: 900px) {

  .alerts-table thead {
    display: none;
  }

  .alerts-table tr {
    display: grid;
    gap: 0.5rem;
    padding: 1rem;
    border-bottom: 1px solid var(--border);
  }

  .alerts-table td {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0;
    border: none;
  }

  .alerts-table td::before {
    content: attr(data-label);
    font-size: 0.68rem;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-mute);
    flex-shrink: 0;
  }

  .col-actions {
    justify-content: flex-start;
  }

  .col-actions::before {
    display: none;
  }
}

@keyframes action-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
