<template>
  <Teleport to="body">
    <Transition name="modal-bounce">
      <div v-if="editorOpen" class="modal-overlay editor-overlay" role="presentation" @click.self="closeEditor">
        <form class="alert-editor modal-card glass shadow-2xl" @submit.prevent="saveRule">
          <div class="modal-card-header">
            <div class="header-content">
              <div class="header-icon">
                <BrandIcon name="notifications" :size="22" :colored="false" />
              </div>
              <div class="header-copy">
                <div class="header-title-row">
                  <h3 class="modal-title">{{ editingId ? 'Edit alert rule' : 'Create alert rule' }}</h3>
                  <div
                    v-if="editingId"
                    class="premium-toggle header-toggle"
                    :class="{ active: form.enabled }"
                    role="switch"
                    :aria-checked="form.enabled"
                    tabindex="0"
                    @click.stop="form.enabled = !form.enabled"
                    @keydown.enter.space.prevent="form.enabled = !form.enabled"
                  >
                    <div class="toggle-rail">
                      <div class="toggle-handle"></div>
                    </div>
                    <span class="status-label">{{ form.enabled ? 'Enabled' : 'Disabled' }}</span>
                  </div>
                </div>
                <p class="modal-subtitle">
                  {{ editingId ? 'Update matching logic, scope, and destinations.' : 'Define what to watch and where to send alerts.' }}
                </p>
                <div v-if="editingId && form.rule_id" class="header-chips">
                  <code class="rule-id-chip">{{ form.rule_id }}</code>
                  <span :class="['severity-badge', form.severity]">{{ form.severity }}</span>
                  <span :class="['source-badge', sourceClass(form.source_type)]">
                    {{ formatSourceType(form.source_type) }}
                  </span>
                </div>
              </div>
            </div>
            <button type="button" class="close-btn" aria-label="Close" @click="closeEditor">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5">
                <line x1="18" y1="6" x2="6" y2="18" />
                <line x1="6" y1="6" x2="18" y2="18" />
              </svg>
            </button>
          </div>

          <div class="editor-shell">
            <nav class="editor-nav" aria-label="Rule sections">
              <button
                v-for="section in editorSections"
                :key="section.id"
                type="button"
                class="editor-nav-btn"
                :class="{ active: activeSection === section.id }"
                @click="scrollToSection(section.id)"
              >
                <span class="nav-step">{{ section.step }}</span>
                <span class="nav-copy">
                  <strong>{{ section.label }}</strong>
                  <span>{{ section.hint }}</span>
                </span>
              </button>
            </nav>

            <div ref="editorBodyRef" class="modal-card-body editor-body" @scroll="syncActiveSection">
              <section id="section-basics" class="editor-section">
                <div class="section-head">
                  <h4>Basics</h4>
                  <p>Name and severity for this rule.</p>
                </div>
                <div class="form-grid dual">
                  <div class="input-group">
                    <label class="label-caps" for="rule-id">Rule ID</label>
                    <input
                      id="rule-id"
                      v-model="form.rule_id"
                      class="premium-input"
                      required
                      pattern="[a-z0-9-]+"
                      placeholder="high-cpu"
                      :disabled="!!editingId"
                      :class="{ readonly: !!editingId }"
                    />
                    <p v-if="editingId" class="field-hint">Rule ID cannot be changed after creation.</p>
                  </div>
                  <div class="input-group">
                    <label class="label-caps" for="rule-name">Display name</label>
                    <input id="rule-name" v-model="form.name" class="premium-input" required placeholder="High CPU usage" />
                  </div>
                </div>
                <div class="input-group">
                  <label class="label-caps" for="rule-desc">Description</label>
                  <textarea id="rule-desc" v-model="form.description" class="premium-input textarea" rows="2" placeholder="Optional context for operators" />
                </div>
                <div class="input-group">
                  <label class="label-caps">Severity</label>
                  <div class="choice-row severity-row">
                    <button
                      v-for="option in severityOptions"
                      :key="option.value"
                      type="button"
                      class="choice-chip"
                      :class="[option.value, { active: form.severity === option.value }]"
                      @click="form.severity = option.value"
                    >
                      <strong>{{ option.label }}</strong>
                      <span>{{ option.hint }}</span>
                    </button>
                  </div>
                </div>
              </section>

              <section id="section-trigger" class="editor-section">
                <div class="section-head">
                  <h4>Trigger</h4>
                  <p>Choose what signal should fire this alert.</p>
                </div>
                <div class="input-group">
                  <label class="label-caps">Source type</label>
                  <div class="source-picker">
                    <button
                      v-for="option in sourceOptions"
                      :key="option.value"
                      type="button"
                      class="source-card"
                      :class="[sourceClass(option.value), { active: form.source_type === option.value }]"
                      @click="setSourceType(option.value)"
                    >
                      <span class="source-card-label">{{ option.label }}</span>
                      <span class="source-card-hint">{{ option.hint }}</span>
                    </button>
                  </div>
                </div>

                <div v-if="form.source_type === 'logs'" class="trigger-panel">
                  <div class="form-grid dual">
                    <div class="input-group">
                      <label class="label-caps">Log pattern</label>
                      <input v-model="logConfig.pattern" class="premium-input mono" placeholder="ERROR" />
                    </div>
                    <div class="input-group">
                      <label class="label-caps">Matches required</label>
                      <input v-model.number="logConfig.match_count" class="premium-input" type="number" min="1" />
                    </div>
                  </div>
                  <div class="form-grid dual align-end">
                    <div class="input-group">
                      <label class="label-caps">Window (seconds)</label>
                      <input v-model.number="logConfig.window_seconds" class="premium-input" type="number" min="1" />
                    </div>
                    <div
                      class="premium-toggle panel-toggle"
                      :class="{ active: logConfig.case_sensitive }"
                      role="switch"
                      :aria-checked="logConfig.case_sensitive"
                      tabindex="0"
                      @click="logConfig.case_sensitive = !logConfig.case_sensitive"
                      @keydown.enter.space.prevent="logConfig.case_sensitive = !logConfig.case_sensitive"
                    >
                      <div class="toggle-rail">
                        <div class="toggle-handle"></div>
                      </div>
                      <span class="toggle-copy">
                        <strong>Case sensitive</strong>
                        <span>Match pattern with exact casing</span>
                      </span>
                    </div>
                  </div>
                </div>

                <div v-else-if="form.source_type === 'events'" class="trigger-panel">
                  <div class="panel-toolbar">
                    <span class="label-caps">Docker events</span>
                    <button type="button" class="text-link" @click="selectAllEvents">Select all</button>
                  </div>
                  <div class="event-grid">
                    <label
                      v-for="event in eventOptions"
                      :key="event"
                      class="event-card"
                      :class="{ active: eventConfig.events.includes(event) }"
                    >
                      <input type="checkbox" :value="event" v-model="eventConfig.events" />
                      <span class="event-card-title">{{ eventOptionMeta[event].label }}</span>
                      <span class="event-card-desc">{{ eventOptionMeta[event].desc }}</span>
                    </label>
                  </div>
                  <div class="input-group">
                    <label class="label-caps">Min occurrences</label>
                    <input v-model.number="eventConfig.min_occurrences" class="premium-input" type="number" min="1" />
                  </div>
                </div>

                <div v-else-if="form.source_type === 'k8s_events'" class="trigger-panel">
                  <div class="panel-toolbar">
                    <span class="label-caps">Kubernetes warning events</span>
                    <button type="button" class="text-link" @click="selectAllK8sEvents">Select all</button>
                  </div>
                  <div class="event-grid">
                    <label
                      v-for="event in k8sEventOptions"
                      :key="event"
                      class="event-card"
                      :class="{ active: k8sEventConfig.events.includes(event) }"
                    >
                      <input type="checkbox" :value="event" v-model="k8sEventConfig.events" />
                      <span class="event-card-title">{{ k8sEventOptionMeta[event].label }}</span>
                      <span class="event-card-desc">{{ k8sEventOptionMeta[event].desc }}</span>
                    </label>
                  </div>
                  <div class="input-group">
                    <label class="label-caps">Min occurrences</label>
                    <input v-model.number="k8sEventConfig.min_occurrences" class="premium-input" type="number" min="1" />
                  </div>
                </div>

                <div v-else-if="form.source_type === 'host'" class="trigger-panel">
                  <div class="form-grid triple">
                    <div class="input-group">
                      <label class="label-caps" for="host-metric">Alert when</label>
                      <select id="host-metric" v-model="hostConfig.metric" class="premium-input">
                        <option value="unreachable">Host does not answer</option>
                        <option value="disk">Disk use is high</option>
                        <option value="cpu">CPU use is high</option>
                        <option value="memory">Memory use is high</option>
                      </select>
                    </div>
                    <div v-if="hostConfig.metric !== 'unreachable'" class="input-group">
                      <label class="label-caps" for="host-threshold">Above %</label>
                      <input id="host-threshold" v-model.number="hostConfig.threshold" class="premium-input" type="number" min="1" max="100" />
                    </div>
                    <div class="input-group">
                      <label class="label-caps" for="host-duration">For (min)</label>
                      <input id="host-duration" v-model.number="hostConfig.duration_minutes" class="premium-input" type="number" min="1" />
                    </div>
                  </div>
                  <p class="field-hint">This DockLog checks itself and every other host in Settings &gt; Hosts.</p>
                </div>

                <div v-else-if="form.source_type === 'metrics'" class="trigger-panel">
                  <div class="form-grid triple">
                    <div class="input-group">
                      <label class="label-caps">Metric</label>
                      <select v-model="metricConfig.metric" class="premium-input">
                        <option value="cpu">CPU %</option>
                        <option value="memory">Memory %</option>
                      </select>
                    </div>
                    <div class="input-group">
                      <label class="label-caps">Threshold %</label>
                      <input v-model.number="metricConfig.threshold" class="premium-input" type="number" min="1" max="100" />
                    </div>
                    <div class="input-group">
                      <label class="label-caps">Duration (min)</label>
                      <input v-model.number="metricConfig.duration_minutes" class="premium-input" type="number" min="1" />
                    </div>
                  </div>
                </div>
              </section>

              <section id="section-scope" class="editor-section">
                <div class="section-head">
                  <h4>Scope</h4>
                  <p>{{ `Limit which ${targets.many} this rule applies to.` }}</p>
                </div>
                <div class="input-group">
                  <label class="label-caps">{{ `Target ${targets.short}` }}</label>
                  <div class="scope-picker">
                    <button
                      v-for="option in scopeOptions"
                      :key="option.value"
                      type="button"
                      class="scope-choice"
                      :class="{ active: form.scope.type === option.value }"
                      @click="form.scope.type = option.value"
                    >
                      {{ option.label }}
                    </button>
                  </div>
                </div>
                <div v-if="form.scope.type === 'names'" class="input-group">
                  <label class="label-caps">{{ `${targets.one} names` }}</label>
                  <input v-model="scopeNames" class="premium-input" :placeholder="targets.names" />
                  <p class="field-hint">{{ targets.namesHint }}</p>
                </div>
                <div v-if="form.scope.type === 'patterns'" class="input-group">
                  <label class="label-caps">Name patterns</label>
                  <input v-model="scopePatterns" class="premium-input mono" :placeholder="targets.patterns" />
                  <p class="field-hint">{{ targets.patternsHint }}</p>
                </div>
                <div
                  v-if="canShare"
                  class="premium-toggle panel-toggle"
                  :class="{ active: form.all_hosts }"
                  role="switch"
                  :aria-checked="form.all_hosts"
                  tabindex="0"
                  @click="form.all_hosts = !form.all_hosts"
                  @keydown.enter.space.prevent="form.all_hosts = !form.all_hosts"
                >
                  <div class="toggle-rail">
                    <div class="toggle-handle"></div>
                  </div>
                  <span class="toggle-copy">
                    <strong>On all hosts</strong>
                    <span>Use this rule on every other host too. The alerts go to the channels chosen here.</span>
                  </span>
                </div>
              </section>

              <section id="section-destinations" class="editor-section">
                <div class="section-head">
                  <h4>Destinations</h4>
                  <p>Notification channels to deliver fired alerts.</p>
                </div>
                <p v-if="!channels.length" class="hint warn channel-warn">
                  No active notification channels. Configure channels on the Notifications page first.
                </p>
                <div v-else class="channel-grid">
                  <label
                    v-for="channel in channels"
                    :key="channel.id"
                    class="channel-card"
                    :class="{ active: form.channel_ids.includes(channel.id) }"
                  >
                    <input type="checkbox" :value="channel.id" v-model="form.channel_ids" />
                    <span class="channel-card-icon" :class="channel.type">
                      <ChannelIcon :type="channel.type" :size="20" />
                    </span>
                    <span class="channel-card-copy">
                      <strong>{{ channel.name }}</strong>
                      <span>{{ channel.type }}</span>
                    </span>
                  </label>
                </div>
              </section>

              <section id="section-throttle" class="editor-section">
                <div class="section-head">
                  <h4>Throttling</h4>
                  <p>Reduce noise from repeated or grouped alerts.</p>
                </div>
                <div class="form-grid triple">
                  <div class="input-group">
                    <label class="label-caps">Cooldown (min)</label>
                    <input v-model.number="form.cooldown_minutes" class="premium-input" type="number" min="0" />
                  </div>
                  <div class="input-group">
                    <label class="label-caps">Max per hour</label>
                    <input v-model.number="form.max_per_hour" class="premium-input" type="number" min="0" />
                  </div>
                  <div class="input-group">
                    <label class="label-caps">Group window (min)</label>
                    <input v-model.number="form.group_window_minutes" class="premium-input" type="number" min="0" />
                  </div>
                </div>
                <div
                  class="premium-toggle panel-toggle recovery-toggle"
                  :class="{ active: form.recovery_enabled }"
                  role="switch"
                  :aria-checked="form.recovery_enabled"
                  tabindex="0"
                  @click="form.recovery_enabled = !form.recovery_enabled"
                  @keydown.enter.space.prevent="form.recovery_enabled = !form.recovery_enabled"
                >
                  <div class="toggle-rail">
                    <div class="toggle-handle"></div>
                  </div>
                  <span class="toggle-copy">
                    <strong>Recovery notifications</strong>
                    <span>Send a follow-up when the condition clears</span>
                  </span>
                </div>
              </section>
            </div>
          </div>

          <div class="modal-card-footer">
            <button type="button" class="page-btn" @click="closeEditor">Cancel</button>
            <button type="submit" class="page-btn primary" :disabled="saving">
              {{ saving ? 'Saving...' : editingId ? 'Save changes' : 'Create rule' }}
            </button>
          </div>
        </form>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed, nextTick, reactive, ref, watch } from "vue";
import BrandIcon from "../../components/BrandIcon.vue";
import ChannelIcon from "../../components/ChannelIcon.vue";
import { hasSeveralHosts, hostState } from "../../utils/hosts";
import { showToast } from "../../utils/sharedState";
import { createAlertRule, updateAlertRule } from "../../services/alertService";
import { sourceClass, formatSourceType } from "./helpers";

const { editingId, load, editedRule } = defineProps(["editingId", "sourceOptions", "channels", "load", "editedRule"]);
const editorOpen = defineModel("editorOpen");

// Rules about hosts always cover all of them.
const canShare = computed(() => hasSeveralHosts() && hostState.active === hostState.local && form.source_type !== "host");

const saving = ref(false);
const activeSection = ref('basics');
const editorBodyRef = ref(null);

const eventOptions = ['start', 'stop', 'restart', 'exit_nonzero', 'unhealthy', 'oom'];

const k8sEventOptions = [
  'crash_loop_backoff',
  'image_pull_backoff',
  'failed_scheduling',
  'oom_killed',
  'backoff',
  'failed',
  'failed_mount',
  'evicted',
  'unhealthy',
];

const severityOptions = [
  { value: 'info', label: 'Info', hint: 'Awareness only' },
  { value: 'warning', label: 'Warning', hint: 'Needs attention' },
  { value: 'critical', label: 'Critical', hint: 'Immediate action' },
];

// How the form calls what a rule is about.
const TARGETS = {
  containers: {
    one: 'Container', short: 'containers', many: 'containers', names: 'api, worker', patterns: 'backend-*, *api*',
    namesHint: 'Comma-separated exact container names', patternsHint: 'Comma-separated glob patterns',
  },
  k8s_events: {
    one: 'Resource', short: 'resources', many: 'pods or namespaces', names: 'default/api, worker', patterns: 'default/*, *api*',
    namesHint: 'Comma-separated pod names or namespace/pod values', patternsHint: 'Comma-separated glob patterns against namespace/pod',
  },
  host: {
    one: 'Host', short: 'hosts', many: 'hosts', names: 'nas, vps', patterns: 'web-*',
    namesHint: 'Comma-separated names, as in the host list', patternsHint: 'Comma-separated glob patterns',
  },
};
const targets = computed(() => TARGETS[form.source_type] || TARGETS.containers);

const scopeOptions = computed(() => [
  { value: 'all', label: `All ${targets.value.short}` },
  { value: 'names', label: 'By name' },
  { value: 'patterns', label: 'By pattern' },
]);

const eventOptionMeta = {
  start: { label: 'Start', desc: 'Container started' },
  stop: { label: 'Stop', desc: 'Container stopped' },
  restart: { label: 'Restart', desc: 'Container restarted' },
  exit_nonzero: { label: 'Exit nonzero', desc: 'Exited with a failure code' },
  unhealthy: { label: 'Unhealthy', desc: 'Health check failed' },
  oom: { label: 'OOM', desc: 'Killed for out-of-memory' },
};

const k8sEventOptionMeta = {
  crash_loop_backoff: { label: 'Crash loop', desc: 'CrashLoopBackOff' },
  image_pull_backoff: { label: 'Image pull', desc: 'ImagePullBackOff or ErrImagePull' },
  failed_scheduling: { label: 'Scheduling', desc: 'FailedScheduling' },
  oom_killed: { label: 'OOM killed', desc: 'Container OOMKilled' },
  backoff: { label: 'Backoff', desc: 'Generic BackOff restarts' },
  failed: { label: 'Failed', desc: 'Container or pod failed' },
  failed_mount: { label: 'Mount failed', desc: 'Volume mount failed' },
  evicted: { label: 'Evicted', desc: 'Pod evicted from node' },
  unhealthy: { label: 'Unhealthy', desc: 'Probe or lifecycle hook failure' },
};

const editorSections = computed(() => [
  { id: 'basics', step: '1', label: 'Basics', hint: 'Name and severity' },
  { id: 'trigger', step: '2', label: 'Trigger', hint: 'What fires the alert' },
  {
    id: 'scope',
    step: '3',
    label: 'Scope',
    hint: `Which ${targets.value.many}`,
  },
  { id: 'destinations', step: '4', label: 'Destinations', hint: 'Where to send' },
  { id: 'throttle', step: '5', label: 'Throttling', hint: 'Noise control' },
]);

const form = reactive({
  rule_id: '',
  name: '',
  description: '',
  severity: 'warning',
  enabled: true,
  source_type: 'logs',
  scope: { type: 'all', containers: [], patterns: [] },
  channel_ids: [],
  cooldown_minutes: 15,
  max_per_hour: 20,
  group_window_minutes: 5,
  recovery_enabled: false,
  all_hosts: false,
});

const logConfig = reactive({ pattern: 'ERROR', match_count: 10, window_seconds: 120, case_sensitive: false });
const eventConfig = reactive({ events: ['restart'], min_occurrences: 1, window_seconds: 300 });
const k8sEventConfig = reactive({ events: ['crash_loop_backoff'], min_occurrences: 1, window_seconds: 300 });
const metricConfig = reactive({ metric: 'cpu', operator: 'gt', threshold: 90, duration_minutes: 5 });
const hostConfig = reactive({ metric: 'unreachable', operator: 'gt', threshold: 90, duration_minutes: 2 });
const scopeNames = ref('');
const scopePatterns = ref('');

function resetConfig() {
  if (form.source_type === 'logs') {
    logConfig.pattern = 'ERROR';
  }
}

function setSourceType(value) {
  form.source_type = value;
  resetConfig();
}

function selectAllEvents() {
  eventConfig.events = [...eventOptions];
}

function selectAllK8sEvents() {
  k8sEventConfig.events = [...k8sEventOptions];
}

function scrollToSection(id) {
  activeSection.value = id;
  const el = document.getElementById(`section-${id}`);
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
}

function syncActiveSection() {
  const container = editorBodyRef.value;
  if (!container) return;
  const offset = container.scrollTop + 120;
  const sections = editorSections.value;
  for (let i = sections.length - 1; i >= 0; i -= 1) {
    const section = sections[i];
    const el = document.getElementById(`section-${section.id}`);
    if (el && el.offsetTop <= offset) {
      activeSection.value = section.id;
      break;
    }
  }
}

function buildScope() {
  const scope = { type: form.scope.type };
  if (form.scope.type === 'names') {
    scope.containers = scopeNames.value.split(',').map((v) => v.trim()).filter(Boolean);
  }
  if (form.scope.type === 'patterns') {
    scope.patterns = scopePatterns.value.split(',').map((v) => v.trim()).filter(Boolean);
  }
  return scope;
}

function buildConfig() {
  if (form.source_type === 'logs') {
    return {
      patterns: [{ pattern: logConfig.pattern }],
      match_count: logConfig.match_count,
      window_seconds: logConfig.window_seconds,
      case_sensitive: logConfig.case_sensitive,
    };
  }
  if (form.source_type === 'events') {
    return { ...eventConfig };
  }
  if (form.source_type === 'k8s_events') {
    return { ...k8sEventConfig };
  }
  if (form.source_type === 'host') {
    return { ...hostConfig };
  }
  return { ...metricConfig };
}

function buildPayload() {
  return {
    rule_id: form.rule_id,
    name: form.name,
    description: form.description,
    severity: form.severity,
    enabled: form.enabled,
    source_type: form.source_type,
    config: buildConfig(),
    scope: buildScope(),
    channel_ids: form.channel_ids,
    cooldown_minutes: form.cooldown_minutes,
    max_per_hour: form.max_per_hour,
    group_window_minutes: form.group_window_minutes,
    recovery_enabled: form.recovery_enabled,
    all_hosts: form.all_hosts,
  };
}

function clearForm() {
  Object.assign(form, {
    rule_id: '', name: '', description: '', severity: 'warning', enabled: true,
    source_type: 'logs', channel_ids: [], cooldown_minutes: 15, max_per_hour: 20,
    group_window_minutes: 5, recovery_enabled: false, all_hosts: false,
  });
  form.scope = { type: 'all' };
  scopeNames.value = '';
  scopePatterns.value = '';
}

function fillForm(rule) {
  Object.assign(form, {
    rule_id: rule.rule_id,
    name: rule.name,
    description: rule.description,
    severity: rule.severity,
    enabled: rule.enabled,
    source_type: rule.source_type,
    channel_ids: [...(rule.channel_ids || [])],
    cooldown_minutes: rule.cooldown_minutes,
    max_per_hour: rule.max_per_hour,
    group_window_minutes: rule.group_window_minutes,
    recovery_enabled: rule.recovery_enabled,
    all_hosts: !!rule.all_hosts,
  });
  form.scope = { ...(rule.scope || { type: 'all' }) };
  scopeNames.value = (rule.scope?.containers || []).join(', ');
  scopePatterns.value = (rule.scope?.patterns || []).join(', ');
  if (rule.source_type === 'logs' && rule.config) {
    Object.assign(logConfig, {
      pattern: rule.config.patterns?.[0]?.pattern || 'ERROR',
      match_count: rule.config.match_count || 10,
      window_seconds: rule.config.window_seconds || 120,
      case_sensitive: !!rule.config.case_sensitive,
    });
  }
  if (rule.source_type === 'events' && rule.config) Object.assign(eventConfig, rule.config);
  if (rule.source_type === 'k8s_events' && rule.config) Object.assign(k8sEventConfig, rule.config);
  if (rule.source_type === 'host' && rule.config) Object.assign(hostConfig, rule.config);
  if (rule.source_type === 'metrics' && rule.config) Object.assign(metricConfig, rule.config);
}

watch(editorOpen, (open) => {
  if (!open) return;
  activeSection.value = 'basics';
  if (editedRule) fillForm(editedRule);
  else clearForm();
  nextTick(() => editorBodyRef.value?.scrollTo({ top: 0 }));
});

function closeEditor() {
  editorOpen.value = false;
}

async function saveRule() {
  saving.value = true;
  try {
    const payload = buildPayload();
    if (editingId) {
      await updateAlertRule(editingId, payload);
      showToast('Rule updated', 'Alert rule saved', 'success');
    } else {
      await createAlertRule(payload);
      showToast('Rule created', 'Alert rule saved', 'success');
    }
    closeEditor();
    await load();
  } catch (err) {
    showToast('Could not save rule', err.message || 'Failed to save rule', 'error');
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped src="./alerts.css"></style>

<style scoped>
.section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1rem;
}

.section-sub {
  margin: 0.2rem 0 0;
  font-size: 0.82rem;
  color: var(--text-mute);
}

.hint.warn {
  color: var(--warning);
}

/* Editor modal */
.editor-overlay {
  padding: 1rem;
}

.alert-editor {
  width: min(920px, 100%);
  max-height: min(92vh, 960px);
  display: flex;
  flex-direction: column;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 24px;
  overflow: hidden;
}

.modal-card-header {
  padding: 1.35rem 1.5rem;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.header-content {
  display: flex;
  gap: 0.85rem;
  align-items: flex-start;
  min-width: 0;
  flex: 1;
}

.header-copy {
  min-width: 0;
  flex: 1;
}

.header-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  flex-wrap: wrap;
}

.header-icon {
  width: 44px;
  height: 44px;
  background: var(--accent-soft);
  color: var(--accent);
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.modal-title {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 800;
  color: var(--text-main);
}

.modal-subtitle {
  margin: 0.2rem 0 0;
  font-size: 0.82rem;
  color: var(--text-mute);
  line-height: 1.45;
}

.header-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  margin-top: 0.65rem;
}

.rule-id-chip {
  font-family: var(--font-mono);
  font-size: 0.72rem;
  color: var(--text-mute);
  background: var(--bg-input);
  padding: 0.2rem 0.5rem;
  border-radius: 6px;
  border: 1px solid var(--border);
}

.header-toggle {
  flex-shrink: 0;
}

.close-btn {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--bg-input);
  color: var(--text-dim);
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease, border-color 0.2s ease;
}

.close-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
  background: var(--bg-subtle);
}

.editor-shell {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  min-height: 0;
  flex: 1 1 auto;
}

.editor-nav {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  padding: 1rem;
  border-right: 1px solid var(--border);
  background: var(--bg-subtle);
}

.editor-nav-btn {
  display: flex;
  align-items: flex-start;
  gap: 0.65rem;
  width: 100%;
  padding: 0.7rem 0.75rem;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background 0.2s ease, border-color 0.2s ease;
}

.editor-nav-btn:hover {
  background: var(--bg-card);
  border-color: var(--border);
}

.editor-nav-btn.active {
  background: var(--bg-card);
  border-color: rgba(var(--accent-rgb), 0.35);
  box-shadow: 0 8px 20px -14px var(--shadow);
}

.nav-step {
  width: 22px;
  height: 22px;
  border-radius: 999px;
  display: grid;
  place-items: center;
  font-size: 0.68rem;
  font-weight: 800;
  color: var(--text-mute);
  background: var(--bg-input);
  border: 1px solid var(--border);
  flex-shrink: 0;
}

.editor-nav-btn.active .nav-step {
  background: var(--accent);
  border-color: transparent;
  color: #fff;
}

.nav-copy {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
}

.nav-copy strong {
  font-size: 0.8rem;
  font-weight: 800;
  color: var(--text-main);
}

.nav-copy span {
  font-size: 0.72rem;
  color: var(--text-mute);
  line-height: 1.35;
}

.editor-body {
  padding: 1.25rem 1.5rem 1.5rem;
  overflow-y: auto;
  min-height: 0;
  display: grid;
  gap: 1rem;
  align-content: start;
  scroll-behavior: smooth;
}

.editor-section {
  display: grid;
  gap: 0.9rem;
  padding: 1rem 1.05rem;
  border-radius: var(--radius-lg);
  border: 1px solid var(--border);
  background: var(--bg-input);
  scroll-margin-top: 0.75rem;
}

.section-head h4 {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 800;
  color: var(--text-main);
}

.section-head p {
  margin: 0.2rem 0 0;
  font-size: 0.8rem;
  color: var(--text-mute);
  line-height: 1.45;
}

.form-grid {
  display: grid;
  gap: 0.75rem;
}

.form-grid.dual {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.form-grid.triple {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.form-grid.align-end {
  align-items: end;
}

.input-group {
  display: grid;
  gap: 0.45rem;
}

.label-caps {
  font-size: 0.68rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--text-mute);
}

.alert-editor .premium-input {
  width: 100%;
  padding: 0.75rem 0.95rem;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  color: var(--text-main);
  font-size: 0.86rem;
  font-weight: 600;
  transition: border-color 0.2s ease, box-shadow 0.2s ease, background 0.2s ease;
}

.alert-editor .premium-input:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 3px rgba(var(--accent-rgb), 0.12);
  background: var(--bg-subtle);
}

.alert-editor .premium-input.readonly,
.alert-editor .premium-input:disabled {
  opacity: 0.72;
  cursor: not-allowed;
}

.alert-editor .premium-input.mono {
  font-family: var(--font-mono);
  font-size: 0.82rem;
}

.alert-editor .premium-input.textarea {
  min-height: 76px;
  resize: vertical;
  font-family: inherit;
  line-height: 1.45;
}

.field-hint {
  margin: 0;
  font-size: 0.76rem;
  color: var(--text-mute);
}

.choice-row {
  display: grid;
  gap: 0.55rem;
}

.severity-row {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.choice-chip {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  padding: 0.75rem 0.85rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--bg-card);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s ease, background 0.2s ease, transform 0.2s ease;
}

.choice-chip strong {
  font-size: 0.82rem;
  font-weight: 800;
  color: var(--text-main);
}

.choice-chip span {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.choice-chip.info.active {
  border-color: rgba(8, 145, 178, 0.45);
  background: rgba(8, 145, 178, 0.1);
}

.choice-chip.warning.active {
  border-color: rgba(245, 158, 11, 0.45);
  background: rgba(245, 158, 11, 0.1);
}

.choice-chip.critical.active {
  border-color: rgba(239, 68, 68, 0.45);
  background: rgba(239, 68, 68, 0.1);
}

.source-picker {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 0.55rem;
}

.source-card {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  padding: 0.85rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--bg-card);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s ease, background 0.2s ease, transform 0.2s ease;
}

.source-card:hover {
  transform: translateY(-1px);
}

.source-card-label {
  font-size: 0.86rem;
  font-weight: 800;
  color: var(--text-main);
}

.source-card-hint {
  font-size: 0.72rem;
  line-height: 1.4;
  color: var(--text-mute);
}

.source-card.logs.active {
  border-color: rgba(8, 145, 178, 0.45);
  background: rgba(8, 145, 178, 0.08);
}

.source-card.events.active {
  border-color: rgba(139, 92, 246, 0.45);
  background: rgba(139, 92, 246, 0.08);
}

.source-card.k8s_events.active {
  border-color: rgba(59, 130, 246, 0.45);
  background: rgba(59, 130, 246, 0.08);
}

.source-card.metrics.active {
  border-color: rgba(245, 158, 11, 0.45);
  background: rgba(245, 158, 11, 0.08);
}

.trigger-panel {
  display: grid;
  gap: 0.85rem;
  padding-top: 0.15rem;
}

.text-link {
  padding: 0;
  border: none;
  background: none;
  color: var(--accent);
  font-size: 0.8rem;
  font-weight: 700;
  cursor: pointer;
  text-decoration: underline;
}

.event-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 0.65rem;
}

.event-card {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  padding: 0.85rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--bg-card);
  cursor: pointer;
  position: relative;
  transition: border-color 0.2s ease, background 0.2s ease;
}

.event-card input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}

.event-card.active {
  border-color: rgba(var(--accent-rgb), 0.45);
  background: var(--accent-soft);
}

.event-card-title {
  font-size: 0.82rem;
  font-weight: 800;
  color: var(--text-main);
}

.event-card-desc {
  font-size: 0.74rem;
  color: var(--text-mute);
  line-height: 1.35;
}

.scope-picker {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.45rem;
  padding: 0.35rem;
  border-radius: var(--radius-md);
  background: var(--bg-card);
  border: 1px solid var(--border);
}

.scope-choice {
  padding: 0.65rem 0.75rem;
  border: none;
  border-radius: calc(var(--radius-md) - 2px);
  background: transparent;
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-dim);
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;
}

.scope-choice.active {
  background: var(--bg-subtle);
  color: var(--accent);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.channel-warn {
  margin: 0;
}

.channel-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 0.65rem;
}

.channel-card {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 0.85rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--bg-card);
  cursor: pointer;
  transition: border-color 0.2s ease, background 0.2s ease;
}

.channel-card input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}

.channel-card.active {
  border-color: rgba(var(--accent-rgb), 0.45);
  background: var(--accent-soft);
}

.channel-card-icon {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: var(--bg-subtle);
  flex-shrink: 0;
}

.channel-card-icon.slack { background: rgba(224, 30, 90, 0.12); }
.channel-card-icon.teams { background: rgba(0, 120, 212, 0.12); }
.channel-card-icon.discord { background: rgba(88, 101, 242, 0.12); }
.channel-card-icon.custom { background: rgba(99, 102, 241, 0.12); }

.channel-card-copy {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
}

.channel-card-copy strong {
  font-size: 0.84rem;
  font-weight: 800;
  color: var(--text-main);
}

.channel-card-copy span {
  font-size: 0.72rem;
  font-weight: 700;
  color: var(--text-mute);
  text-transform: lowercase;
}

.panel-toggle {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  padding: 0.85rem 0.95rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--bg-card);
}

.recovery-toggle {
  margin-top: 0.15rem;
}

.toggle-copy {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.toggle-copy strong {
  font-size: 0.84rem;
  font-weight: 800;
  color: var(--text-main);
}

.toggle-copy span {
  font-size: 0.76rem;
  color: var(--text-mute);
  line-height: 1.4;
}

.modal-card-footer {
  padding: 1rem 1.5rem;
  border-top: 1px solid var(--border);
  display: flex;
  justify-content: flex-end;
  gap: 0.65rem;
  flex-shrink: 0;
  background: var(--bg-subtle);
}

.modal-bounce-enter-active,
.modal-bounce-leave-active {
  transition: opacity 0.25s ease;
}

.modal-bounce-enter-active .alert-editor,
.modal-bounce-leave-active .alert-editor {
  transition: transform 0.25s cubic-bezier(0.34, 1.56, 0.64, 1), opacity 0.25s ease;
}

.modal-bounce-enter-from,
.modal-bounce-leave-to {
  opacity: 0;
}

.modal-bounce-enter-from .alert-editor,
.modal-bounce-leave-to .alert-editor {
  transform: scale(0.96) translateY(8px);
  opacity: 0;
}

@media (max-width: 900px) {
  .form-grid.dual,
  .form-grid.triple,
  .severity-row,
  .source-picker,
  .scope-picker {
    grid-template-columns: 1fr;
  }

  .editor-shell {
    grid-template-columns: 1fr;
  }

  .editor-nav {
    flex-direction: row;
    overflow-x: auto;
    border-right: none;
    border-bottom: 1px solid var(--border);
    padding: 0.75rem;
  }

  .editor-nav-btn {
    min-width: 150px;
    flex-shrink: 0;
  }

  .nav-copy span {
    display: none;
  }

  .header-title-row {
    flex-direction: column;
    align-items: flex-start;
  }
}

.severity-badge,
.source-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem 0.55rem;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
</style>
