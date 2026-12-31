<template>
  <section class="settings-panel animate-fade-in">
    <div class="panel-header storage-panel-header">
      <div>
        <h2 class="panel-title">General Preferences</h2>
        <p class="panel-subtitle">Personalize your visual theme and workspace interaction habits.</p>
      </div>
    </div>

    <!-- Section: Appearance -->
    <div class="config-block">
      <div class="config-block-header">
        <span class="config-kicker">APPEARANCE</span>
        <span class="config-kicker-tag mono">theme.mode</span>
      </div>

      <!-- Visual Theme Cards -->
      <div class="config-row-stacked">
        <div class="setting-text-col">
          <span class="setting-name">Interface Theme</span>
          <span class="setting-caption">Select light, dark, or follow your operating system appearance.</span>
        </div>
        <div class="theme-card-picker">
          <button
            type="button"
            class="theme-card"
            :class="{ selected: sharedState.themePreference === 'light' }"
            @click="applyTheme('light')"
          >
            <div class="theme-preview-box preview-light">
              <div class="tp-header"></div>
              <div class="tp-lines">
                <div class="tp-line" style="width: 70%; background: #0284c7;"></div>
                <div class="tp-line" style="width: 45%; background: #94a3b8;"></div>
              </div>
            </div>
            <span class="theme-card-label">
              <span v-if="sharedState.themePreference === 'light'" class="theme-active-dot"></span>
              Light
            </span>
          </button>

          <button
            type="button"
            class="theme-card"
            :class="{ selected: sharedState.themePreference === 'dark' }"
            @click="applyTheme('dark')"
          >
            <div class="theme-preview-box preview-dark">
              <div class="tp-header"></div>
              <div class="tp-lines">
                <div class="tp-line" style="width: 70%; background: #38bdf8;"></div>
                <div class="tp-line" style="width: 45%; background: #64748b;"></div>
              </div>
            </div>
            <span class="theme-card-label">
              <span v-if="sharedState.themePreference === 'dark'" class="theme-active-dot"></span>
              Dark
            </span>
          </button>

          <button
            type="button"
            class="theme-card"
            :class="{ selected: sharedState.themePreference === 'auto' }"
            @click="applyTheme('auto')"
          >
            <div class="theme-preview-box preview-auto">
              <div class="tp-split-left">
                <div class="tp-line" style="width: 80%; background: #0284c7;"></div>
              </div>
              <div class="tp-split-right">
                <div class="tp-line" style="width: 80%; background: #38bdf8;"></div>
              </div>
            </div>
            <span class="theme-card-label">
              <span v-if="sharedState.themePreference === 'auto'" class="theme-active-dot"></span>
              Auto (System)
            </span>
          </button>
        </div>
      </div>
    </div>

    <!-- Section: Behavior -->
    <div class="config-block">
      <div class="config-block-header">
        <span class="config-kicker">BEHAVIOR &amp; WORKFLOW</span>
        <span class="config-kicker-tag mono">workspace.ux</span>
      </div>

      <div class="config-row">
        <div class="setting-text-col">
          <span class="setting-name">Follow recreated containers</span>
          <span class="setting-caption">When a container restarts or is redeployed with a new ID, seamlessly transition log view.</span>
        </div>
        <div class="custom-select-wrap">
          <select v-model="generalPrefs.followRecreated" @change="saveGeneralPrefs">
            <option value="delayed">Delayed (Smooth)</option>
            <option value="immediate">Immediate</option>
            <option value="never">Do not follow</option>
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
          <div class="inline-title-kbd">
            <span class="setting-name">Search logs with</span>
            <span class="kbd-badge"><span class="cmd-symbol">&#8984;</span> / Ctrl + F</span>
          </div>
          <span class="setting-caption">Intercept the default browser search dialog with DockLog's built-in log filter.</span>
        </div>
        <label class="dock-switch">
          <input
            type="checkbox"
            v-model="generalPrefs.searchIntercept"
            @change="saveGeneralPrefs"
          />
          <span class="dock-switch-slider"></span>
        </label>
      </div>
    </div>
  </section>
</template>

<script setup>
import { sharedState, applyTheme } from "../../utils/sharedState";

defineProps(["saveGeneralPrefs"]);
const generalPrefs = defineModel("generalPrefs");
</script>

<style scoped src="./settings.css"></style>

<style scoped>
.config-row-stacked {
  padding: 1.15rem 1.25rem;
  border-bottom: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 0.95rem;
}

.inline-title-kbd {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.kbd-badge {
  font-size: 0.7rem;
  font-family: var(--font-mono);
  font-weight: 700;
  padding: 0.15rem 0.45rem;
  border-radius: 5px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

/* Theme Card Picker */
.theme-card-picker {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 0.85rem;
}

@media (max-width: 600px) {
  .theme-card-picker {
    grid-template-columns: 1fr;
  }
}

.theme-card {
  padding: 0.75rem;
  border-radius: 10px;
  background: var(--bg-input);
  border: 2px solid var(--border);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.65rem;
  transition: all 0.15s ease;
}

.theme-card:hover {
  border-color: var(--border-active);
}

.theme-card.selected {
  border-color: var(--accent);
  background: var(--bg-card);
  box-shadow: 0 0 0 1px var(--accent), 0 4px 16px rgba(var(--accent-rgb, 14, 165, 233), 0.15);
}

.theme-preview-box {
  width: 100%;
  height: 52px;
  border-radius: 6px;
  border: 1px solid var(--border);
  position: relative;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 0 0.65rem;
  gap: 0.35rem;
}

.preview-light {
  background: #f8fafc;
}

.preview-dark {
  background: #090d16;
  border-color: rgba(56, 189, 248, 0.2);
}

.theme-card:hover .preview-dark {
  border-color: rgba(56, 189, 248, 0.4);
}

.preview-auto {
  display: flex;
  flex-direction: row;
  padding: 0;
}

.tp-split-left {
  flex: 1;
  background: #f8fafc;
  display: flex;
  align-items: center;
  padding-left: 0.4rem;
}

.tp-split-right {
  flex: 1;
  background: #090d16;
  display: flex;
  align-items: center;
  padding-left: 0.4rem;
}

.tp-line {
  height: 4px;
  border-radius: 2px;
}

.theme-card-label {
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text-main);
}

.theme-card-label {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}

.theme-active-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #38bdf8;
}
</style>
