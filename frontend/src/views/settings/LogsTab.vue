<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header panel-header-flex">
      <div>
        <h2 class="panel-title">Log Stream Customization</h2>
        <p class="panel-subtitle">Configure real-time terminal font, row spacing, line wraps, and error highlighting.</p>
      </div>
      <button type="button" class="copy-sample-btn" @click="copySampleLogs">
        <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
          <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
          <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
        </svg>
        <span>Copy sample</span>
      </button>
    </div>

    <!-- Interactive Live Preview Box -->
    <div class="log-preview-envelope">
      <div class="preview-toolbar">
        <div class="preview-pill-wrap">
          <span class="live-preview-dot"></span>
          <span class="preview-pill">Interactive Live Preview</span>
        </div>
        <div class="preview-toolbar-actions">
          <input
            type="text"
            v-model="previewFilter"
            class="preview-filter-input"
            :placeholder="generalPrefs.searchIntercept ? 'Filter preview (⌘F)...' : 'Filter preview...'"
          />
          <button type="button" class="emit-sample-btn" @click="emitSampleLog">
            + Emit sample
          </button>
        </div>
      </div>
      <div
        ref="previewConsoleRef"
        class="live-log-console"
        :class="[
          `font-${logPrefs.fontSize}`,
          {
            'compact-mode': logPrefs.compactMode,
            'no-soft-wrap': !logPrefs.softWrap,
          }
        ]"
      >
        <div v-if="filteredPreviewLines.length === 0" class="preview-empty-row">
          No preview lines match "{{ previewFilter }}"
        </div>
        <div
          v-for="(line, idx) in filteredPreviewLines"
          :key="line.id"
          class="preview-line"
          :class="{
            'multiline-error': line.level === 'error',
            'is-highlighted-error': line.level === 'error' && logPrefs.highlightErrors,
          }"
        >
          <span v-if="logPrefs.showLineNumbers" class="line-number-preview">{{ idx + 1 }}</span>
          <span v-if="logPrefs.showStreamLabels" class="stream-tag" :class="line.stream">{{ line.stream.toUpperCase() }}</span>
          <span v-if="logPrefs.showTimestamps" class="preview-time">{{ formatSampleTime(line.date) }}</span>
          <span class="preview-dot" :class="line.dot"></span>
          <span class="preview-text">
            <template v-if="line.level === 'warn'">
              <span class="text-warning">{{ line.text }}</span>
            </template>
            <template v-else-if="line.level === 'error'">
              <span class="text-error">{{ line.text }}</span>
              <template v-if="line.extraLines && line.extraLines.length">
                <template v-for="(extra, eIdx) in line.extraLines" :key="eIdx">
                  <br />&nbsp;&nbsp;{{ extra }}
                </template>
              </template>
            </template>
            <template v-else>{{ line.text }}</template>
          </span>
        </div>
      </div>
    </div>

    <!-- Controls List -->
    <div class="config-block">
      <div class="config-block-header">
        <span class="config-kicker">TYPOGRAPHY &amp; SPACING</span>
      </div>

      <!-- Font Size -->
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Font size</span>
          <span class="setting-caption">Scale log terminal font for optimal readability.</span>
        </div>
        <div class="dock-segmented">
          <button
            type="button"
            class="dock-seg-btn"
            :class="{ active: logPrefs.fontSize === 'small' }"
            @click="updateLogPref('fontSize', 'small')"
          >
            Small
          </button>
          <button
            type="button"
            class="dock-seg-btn"
            :class="{ active: logPrefs.fontSize === 'medium' }"
            @click="updateLogPref('fontSize', 'medium')"
          >
            Medium
          </button>
          <button
            type="button"
            class="dock-seg-btn"
            :class="{ active: logPrefs.fontSize === 'large' }"
            @click="updateLogPref('fontSize', 'large')"
          >
            Large
          </button>
        </div>
      </div>

      <!-- Compact Mode -->
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Compact mode</span>
          <span class="setting-caption">Tighter vertical line height so more log lines fit into view.</span>
        </div>
        <label class="dock-switch">
          <input
            type="checkbox"
            v-model="logPrefs.compactMode"
            @change="updateLogPref('compactMode', logPrefs.compactMode)"
          />
          <span class="dock-switch-slider"></span>
        </label>
      </div>

      <!-- Show Timestamps -->
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Show timestamps</span>
          <span class="setting-caption">Prefix each log line with the RFC timestamp recorded by the daemon.</span>
        </div>
        <label class="dock-switch">
          <input
            type="checkbox"
            v-model="logPrefs.showTimestamps"
            @change="updateLogPref('showTimestamps', logPrefs.showTimestamps)"
          />
          <span class="dock-switch-slider"></span>
        </label>
      </div>

      <!-- Soft Wrap -->
        <div class="config-row">
          <div class="setting-text-col">
            <span class="setting-name">Make JSON logs readable</span>
            <span class="setting-caption">Show level, message and fields instead of the raw JSON. Copies and downloads keep the original.</span>
          </div>
          <label class="dock-switch">
            <input
              type="checkbox"
              v-model="logPrefs.formatJson"
              @change="updateLogPref('formatJson', logPrefs.formatJson)"
            />
            <span class="dock-switch-slider"></span>
          </label>
        </div>

      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Soft wrap</span>
          <span class="setting-caption">Wrap wide terminal messages onto new lines rather than overflowing horizontally.</span>
        </div>
        <label class="dock-switch">
          <input
            type="checkbox"
            v-model="logPrefs.softWrap"
            @change="updateLogPref('softWrap', logPrefs.softWrap)"
          />
          <span class="dock-switch-slider"></span>
        </label>
      </div>

      <!-- Highlight Error Rows -->
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Highlight error rows</span>
          <span class="setting-caption">Apply distinct colored background and indicator bars to fatal/error rows.</span>
        </div>
        <label class="dock-switch">
          <input
            type="checkbox"
            v-model="logPrefs.highlightErrors"
            @change="updateLogPref('highlightErrors', logPrefs.highlightErrors)"
          />
          <span class="dock-switch-slider"></span>
        </label>
      </div>

      <!-- Time Format -->
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Time format</span>
          <span class="setting-caption">Format timestamps using 12-hour AM/PM notation or standard 24-hour.</span>
        </div>
        <div class="custom-select-wrap">
          <select v-model="logPrefs.timeFormat" @change="updateLogPref('timeFormat', logPrefs.timeFormat)">
            <option value="auto">Auto (24-hour)</option>
            <option value="12-hour">12-hour (hh:mm:ss AM/PM)</option>
            <option value="24-hour">24-hour (HH:mm:ss)</option>
          </select>
          <div class="select-chevron">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5">
              <polyline points="6 9 12 15 18 9"></polyline>
            </svg>
          </div>
        </div>
      </div>

      <!-- Date Format -->
      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Date format</span>
          <span class="setting-caption">Customize year, month, and day ordering for log timestamps.</span>
        </div>
        <div class="custom-select-wrap">
          <select v-model="logPrefs.dateFormat" @change="updateLogPref('dateFormat', logPrefs.dateFormat)">
            <option value="YYYY-MM-DD">YYYY-MM-DD (ISO / Default)</option>
            <option value="YYYY/MM/DD">YYYY/MM/DD</option>
            <option value="YYYY/DD/MM">YYYY/DD/MM</option>
            <option value="DD/MM/YYYY">DD/MM/YYYY (UK / EU / IN)</option>
            <option value="DD-MM-YYYY">DD-MM-YYYY</option>
            <option value="MM/DD/YYYY">MM/DD/YYYY (US)</option>
          </select>
          <div class="select-chevron">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5">
              <polyline points="6 9 12 15 18 9"></polyline>
            </svg>
          </div>
        </div>
      </div>
    </div>

    <!-- Collapsible: Advanced Display in Logs Stream -->
    <div class="config-block">
      <button
        type="button"
        class="accordion-toggle"
        @click="showAdvancedLogs = !showAdvancedLogs"
      >
        <div class="flex items-center gap-2">
          <span class="config-kicker">ADVANCED STREAM CONTROLS</span>
          <span class="badge badge-dim text-xs">4 options</span>
        </div>
        <svg
          viewBox="0 0 24 24"
          width="16"
          height="16"
          fill="none"
          stroke="currentColor"
          stroke-width="2.5"
          class="transition-transform duration-200"
          :style="{ transform: showAdvancedLogs ? 'rotate(180deg)' : 'rotate(0)' }"
        >
          <polyline points="6 9 12 15 18 9"></polyline>
        </svg>
      </button>

      <div v-if="showAdvancedLogs" class="accordion-body">
        <div class="config-row">
          <div class="setting-text-col">
            <span class="setting-name">Show stdout and stderr labels</span>
            <span class="setting-caption">Explicitly tag each log entry with its stream origin.</span>
          </div>
          <label class="dock-switch">
            <input
              type="checkbox"
              v-model="logPrefs.showStreamLabels"
              @change="updateLogPref('showStreamLabels', logPrefs.showStreamLabels)"
            />
            <span class="dock-switch-slider"></span>
          </label>
        </div>

        <div class="config-row">
          <div class="setting-text-col">
            <span class="setting-name">Show line numbers</span>
            <span class="setting-caption">Display line index gutter for referencing specific log rows.</span>
          </div>
          <label class="dock-switch">
            <input
              type="checkbox"
              v-model="logPrefs.showLineNumbers"
              @change="updateLogPref('showLineNumbers', logPrefs.showLineNumbers)"
            />
            <span class="dock-switch-slider"></span>
          </label>
        </div>

        <div class="config-row">
          <div class="setting-text-col">
            <span class="setting-name">Auto-scroll behavior</span>
            <span class="setting-caption">How new incoming live logs interact with your terminal scroll position.</span>
          </div>
          <div class="custom-select-wrap">
            <select v-model="logPrefs.autoScrollMode" @change="updateLogPref('autoScrollMode', logPrefs.autoScrollMode)">
              <option value="smart">Smart Resume (pauses when inspecting, resumes at bottom)</option>
              <option value="always">Always Stick to Bottom</option>
              <option value="manual">Manual Only</option>
            </select>
            <div class="select-chevron">
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="6 9 12 15 18 9"></polyline>
              </svg>
            </div>
          </div>
        </div>

        <div class="config-row">
          <div class="setting-text-col">
            <span class="setting-name">Initial log buffer</span>
            <span class="setting-caption">Number of recent lines to load on initial stream connection.</span>
          </div>
          <div class="custom-select-wrap">
            <select v-model="logPrefs.defaultTail" @change="updateLogPref('defaultTail', logPrefs.defaultTail)">
              <option value="50">50 lines (Fastest)</option>
              <option value="100">100 lines (Standard)</option>
              <option value="250">250 lines</option>
              <option value="500">500 lines</option>
            </select>
            <div class="select-chevron">
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="6 9 12 15 18 9"></polyline>
              </svg>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed, nextTick } from "vue";
import { showToast } from "../../utils/sharedState";

defineProps(["generalPrefs", "updateLogPref"]);
const logPrefs = defineModel("logPrefs");

const showAdvancedLogs = ref(true);

// Sample lines & dynamic emit/filter for Interactive Live Preview
const now = new Date();
const previewFilter = ref("");
const previewConsoleRef = ref(null);
let nextEmitFrame = 6;

const previewLines = ref([
  {
    id: "base-1",
    stream: "stdout",
    level: "info",
    dot: "normal",
    date: new Date(now.getTime() - 4 * 60 * 60 * 1000),
    text: "DockLog daemon connection established (client: interactive-web)",
  },
  {
    id: "base-2",
    stream: "stdout",
    level: "warn",
    dot: "warn",
    date: new Date(now.getTime() - 3 * 60 * 60 * 1000),
    text: "[WARN] Container buffer memory utilization elevated (74%)",
  },
  {
    id: "base-3",
    stream: "stderr",
    level: "error",
    dot: "error",
    date: new Date(now.getTime() - 2 * 60 * 60 * 1000),
    text: "[ERROR] Handshake timeout: remote peer aborted connection",
    extraLines: [
      "at socket.stream.connect (network/socket.go:142)",
      "with retries exhausted (3 attempts).",
    ],
  },
  {
    id: "base-4",
    stream: "stdout",
    level: "info",
    dot: "normal",
    date: new Date(now.getTime() - 1 * 60 * 60 * 1000),
    text: '{"level":"info","event":"heartbeat","latency_ms":1.42,"replica":"web.1"}',
  },
  {
    id: "base-5",
    stream: "stdout",
    level: "info",
    dot: "purple",
    date: new Date(now.getTime()),
    text: "[SYSTEM] Soft wrap preview message with long payload string. When soft wrap is active, long outputs wrap naturally without requiring tedious horizontal navigation.",
  },
]);

const filteredPreviewLines = computed(() => {
  const q = previewFilter.value.trim().toLowerCase();
  if (!q) return previewLines.value;
  return previewLines.value.filter((line) => {
    const body = [line.text, ...(line.extraLines || [])].join(" ").toLowerCase();
    return body.includes(q) || line.stream.toLowerCase().includes(q);
  });
});

const EMIT_TEMPLATES = [
  (n) => ({
    stream: "stdout",
    level: "info",
    dot: "normal",
    text: `[STREAM] Live sample frame #${n} dispatched to client buffer`,
  }),
  (n) => ({
    stream: "stdout",
    level: "info",
    dot: "normal",
    text: `{"level":"info","frame":${n},"event":"metrics_flush","duration_ms":2.4}`,
  }),
  (n) => ({
    stream: "stdout",
    level: "warn",
    dot: "warn",
    text: `[WARN] Frame #${n}: upstream queue depth reached 82% watermark`,
  }),
  (n) => ({
    stream: "stderr",
    level: "error",
    dot: "error",
    text: `[ERROR] Frame #${n}: transient read timeout on stream pipe`,
  }),
];

async function emitSampleLog() {
  const frameNum = nextEmitFrame++;
  const template = EMIT_TEMPLATES[(frameNum - 6) % EMIT_TEMPLATES.length](frameNum);
  previewLines.value.push({
    id: `emit-${frameNum}-${Date.now()}`,
    date: new Date(),
    ...template,
  });
  await nextTick();
  if (previewConsoleRef.value) {
    previewConsoleRef.value.scrollTop = previewConsoleRef.value.scrollHeight;
  }
}

async function copySampleLogs() {
  const payload = filteredPreviewLines.value
    .map((line, idx) => {
      const parts = [];
      if (logPrefs.value.showLineNumbers) parts.push(`${idx + 1}`);
      if (logPrefs.value.showStreamLabels) parts.push(`[${line.stream.toUpperCase()}]`);
      if (logPrefs.value.showTimestamps) parts.push(formatSampleTime(line.date));
      parts.push(line.text);
      if (line.extraLines && line.extraLines.length) {
        parts.push(...line.extraLines.map((e) => `  ${e}`));
      }
      return parts.join(" ");
    })
    .join("\n");
  try {
    await navigator.clipboard.writeText(payload);
    showToast("Copied", "Sample log preview copied to clipboard", "info");
  } catch {
    showToast("Copy failed", "Clipboard unavailable", "warning");
  }
}

const pad = (n) => String(n).padStart(2, "0");

function formatSampleTime(date) {
  const yyyy = date.getFullYear();
  const mm = pad(date.getMonth() + 1);
  const dd = pad(date.getDate());

  let datePart = `${yyyy}-${mm}-${dd}`;
  const fmt = logPrefs.value.dateFormat || "YYYY-MM-DD";
  if (fmt === "YYYY/MM/DD") {
    datePart = `${yyyy}/${mm}/${dd}`;
  } else if (fmt === "YYYY/DD/MM") {
    datePart = `${yyyy}/${dd}/${mm}`;
  } else if (fmt === "DD/MM/YYYY") {
    datePart = `${dd}/${mm}/${yyyy}`;
  } else if (fmt === "DD-MM-YYYY") {
    datePart = `${dd}-${mm}-${yyyy}`;
  } else if (fmt === "MM/DD/YYYY") {
    datePart = `${mm}/${dd}/${yyyy}`;
  }

  if (logPrefs.value.timeFormat === "12-hour") {
    let hh = date.getHours();
    const ampm = hh >= 12 ? "PM" : "AM";
    hh = hh % 12;
    hh = hh ? hh : 12;
    return `${datePart} ${pad(hh)}:${pad(date.getMinutes())}:${pad(date.getSeconds())} ${ampm}`;
  }
  return `${datePart} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}
</script>

<style scoped src="./settings.css"></style>

<style scoped>
/* Accordion */
.accordion-toggle {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.85rem 1.25rem;
  background: var(--bg-subtle);
  border: none;
  cursor: pointer;
  color: var(--text-main);
  text-align: left;
}

.accordion-body {
  border-top: 1px solid var(--border);
}

/* Segmented Buttons */
.dock-segmented {
  display: inline-flex;
  padding: 3px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 8px;
}

.dock-seg-btn {
  padding: 0.35rem 0.8rem;
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-mute);
  background: transparent;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.dock-seg-btn:hover {
  color: var(--text-main);
}

.dock-seg-btn.active {
  background: var(--bg-card);
  color: var(--text-main);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
}

/* Log Envelope */
.log-preview-envelope {
  position: static;
  background: #090d16;
  border: 1px solid #1e293b;
  border-radius: 12px;
  margin-bottom: 1.5rem;
  overflow: hidden;
  font-family: var(--font-mono);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.25);
}

[data-theme="light"] .log-preview-envelope {
  background: #0f172a;
}

.preview-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
  padding: 0.6rem 1rem;
  background: #030712;
  border-bottom: 1px solid #1e293b;
}

.preview-pill-wrap {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
}

.live-preview-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #38bdf8;
  box-shadow: 0 0 6px rgba(56, 189, 248, 0.7);
}

.preview-pill {
  font-size: 0.68rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: #38bdf8;
}

.preview-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.preview-filter-input {
  width: 170px;
  padding: 0.28rem 0.6rem;
  border-radius: 6px;
  border: 1px solid #1e293b;
  background: #0f172a;
  color: #e2e8f0;
  font-family: var(--font-mono);
  font-size: 0.72rem;
  outline: none;
}

.preview-filter-input:focus {
  border-color: #38bdf8;
}

.emit-sample-btn {
  padding: 0.28rem 0.62rem;
  border-radius: 6px;
  border: 1px solid #334155;
  background: #1e293b;
  color: #e2e8f0;
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.emit-sample-btn:hover {
  border-color: #38bdf8;
  color: #38bdf8;
}

.preview-empty-row {
  color: #64748b;
  font-size: 0.76rem;
  padding: 0.5rem 0;
}

.live-log-console {
  padding: 1.05rem 1.15rem;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  line-height: 1.5;
  color: #f1f5f9;
  max-height: 230px;
  overflow-y: auto;
}

.live-log-console.font-small { font-size: 0.72rem; }
.live-log-console.font-medium { font-size: 0.84rem; }
.live-log-console.font-large { font-size: 0.96rem; }

.live-log-console.compact-mode {
  gap: 0.15rem;
  line-height: 1.3;
}

.live-log-console.no-soft-wrap {
  overflow-x: auto;
  white-space: pre !important;
}

.preview-line {
  display: flex;
  align-items: baseline;
  gap: 0.75rem;
  padding: 0.15rem 0.5rem;
  border-left: 3px solid transparent;
  border-radius: 2px;
}

.line-number-preview {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  color: #64748b;
  min-width: 1.4rem;
  text-align: right;
  user-select: none;
  opacity: 0.7;
}

.stream-tag {
  font-family: var(--font-mono);
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  padding: 0.08rem 0.35rem;
  border-radius: 4px;
  flex-shrink: 0;
  user-select: none;
  line-height: 1.25;
}

.stream-tag.stdout {
  color: #38bdf8;
  background: rgba(56, 189, 248, 0.12);
  border: 1px solid rgba(56, 189, 248, 0.25);
}

.stream-tag.stderr {
  color: #f87171;
  background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(239, 68, 68, 0.3);
}

.preview-time {
  color: #64748b;
  font-size: 0.7rem;
  flex-shrink: 0;
  user-select: none;
}

.preview-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}
.preview-dot.normal { background: #10b981; }
.preview-dot.warn { background: #f59e0b; }
.preview-dot.purple { background: #a855f7; }
.preview-dot.error { background: #ef4444; }

.multiline-error.is-highlighted-error {
  background: rgba(239, 68, 68, 0.12);
  border-left-color: #ef4444;
}

.preview-text {
  flex: 1;
  min-width: 0;
}

.text-error { color: #f87171; }
.text-warning { color: #fbbf24; }

.panel-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  flex-wrap: wrap;
}

.copy-sample-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.42rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.copy-sample-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
  background: var(--bg-subtle);
}
</style>
