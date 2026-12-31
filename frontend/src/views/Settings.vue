<template>
  <div class="settings-page animate-fade-in">
    <!-- Compact Top Bar -->
    <header class="settings-top-bar">
      <div class="top-bar-left">
        <span class="platform-badge">PLATFORM</span>
        <span class="breadcrumb-separator">/</span>
        <h1 class="top-bar-title">Workspace &amp; System Settings</h1>
        <span class="top-bar-sub"> {{ headerSubtitle }}</span>
      </div>

      <div class="top-bar-actions">
        <button
          type="button"
          class="reset-btn"
          @click="resetToDefaults"
          title="Reset personal preferences to default"
        >
          <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"></path>
            <path d="M3 3v5h5"></path>
          </svg>
          <span>Reset</span>
        </button>
      </div>
    </header>

    <!-- Main Container -->
    <div class="settings-layout">
      <!-- Sidebar Navigation -->
      <aside class="settings-sidebar">
        <div class="sidebar-category-label">PERSONAL PREFERENCES</div>
        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'general' }"
          @click="selectTab('general')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="3"></circle>
              <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">General</span>
            <span class="tab-desc">Theme &amp; shortcuts</span>
          </div>
        </button>

        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'logs' }"
          @click="selectTab('logs')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="4" y1="6" x2="20" y2="6"></line>
              <line x1="4" y1="12" x2="14" y2="12"></line>
              <line x1="4" y1="18" x2="18" y2="18"></line>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Logs Stream</span>
            <span class="tab-desc">Font, wrap, time format</span>
          </div>
        </button>

        <div class="sidebar-category-label mt-5">SYSTEM &amp; INSTANCE</div>
        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'security' }"
          @click="selectTab('security')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Security &amp; Auth</span>
            <span class="tab-desc">Permissions, shell, password</span>
          </div>
        </button>

        <button
          v-if="canViewSystem"
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'storage' }"
          @click="selectTab('storage')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
              <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
              <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">Docker Storage</span>
            <span class="tab-desc">Images, volumes &amp; build cache</span>
          </div>
        </button>

        <div class="sidebar-category-label mt-5">SYSTEM INFO</div>
        <button
          type="button"
          class="nav-tab-btn"
          :class="{ active: currentTab === 'about' }"
          @click="selectTab('about')"
        >
          <span class="tab-icon">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="10"></circle>
              <line x1="12" y1="16" x2="12" y2="12"></line>
              <line x1="12" y1="8" x2="12.01" y2="8"></line>
            </svg>
          </span>
          <div class="tab-label-group">
            <span class="tab-title">About DockLog</span>
            <span class="tab-desc">Version, Swarm &amp; K8s status</span>
          </div>
        </button>

        <!-- Quick Shortcuts Card -->
        <div class="shortcuts-card">
          <div class="shortcuts-card-title">QUICK SHORTCUTS</div>
          <div class="shortcut-row">
            <span>Global Search</span>
            <kbd class="shortcut-kbd">⌘ K</kbd>
          </div>
          <div v-if="generalPrefs.searchIntercept" class="shortcut-row">
            <span>Log Stream Filter</span>
            <kbd class="shortcut-kbd">⌘ F</kbd>
          </div>
        </div>
      </aside>

      <!-- Main Content Area -->
      <main class="settings-content">
        <!-- ================= TAB: GENERAL ================= -->
        <section v-if="currentTab === 'general'" class="settings-panel animate-fade-in">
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

        <!-- ================= TAB: LOGS ================= -->
        <section v-else-if="currentTab === 'logs'" class="settings-panel animate-fade-in">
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

        <!-- ================= TAB: SECURITY ================= -->
        <section v-else-if="currentTab === 'security'" class="settings-panel animate-fade-in">
          <div class="panel-header storage-panel-header">
            <div>
              <h2 class="panel-title">Security &amp; Access Controls</h2>
              <p class="panel-subtitle">Instance authentication status, container execution permissions, and account password updates.</p>
            </div>
          </div>

          <!-- Auth Status Banner -->
          <div class="status-banner" :class="sharedState.isAuthDisabled ? 'banner-warn' : 'banner-success'">
            <div class="banner-icon-col">
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="10"></circle>
                <line x1="12" y1="16" x2="12" y2="12"></line>
                <line x1="12" y1="8" x2="12.01" y2="8"></line>
              </svg>
            </div>
            <div class="banner-body">
              <span class="banner-title">
                {{ sharedState.isAuthDisabled ? "Authentication Disabled (Open Mode)" : "Role-Based Authentication Active" }}
              </span>
              <span class="banner-desc">
                {{ sharedState.isAuthDisabled
                  ? "Without authentication enabled, any network client with access to this port can view container logs."
                  : "Signed JWT sessions with granular container permissions are strictly enforced." }}
              </span>
            </div>
          </div>

          <!-- Authentication Overview -->
          <div class="config-block">
            <div class="config-block-header">
              <span class="config-kicker">AUTHENTICATION MODE</span>
            </div>

            <div class="config-row">
              <div class="flex items-center gap-3">
                <div class="shield-badge" :class="sharedState.isAuthDisabled ? 'open' : 'locked'">
                  <svg v-if="sharedState.isAuthDisabled" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                    <path d="M7 11V7a5 5 0 0 1 9.9-1"></path>
                  </svg>
                  <svg v-else viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                    <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
                  </svg>
                </div>
                <div class="setting-text-col">
                  <span class="setting-name">{{ sharedState.isAuthDisabled ? "No Authentication" : "Password / JWT Session" }}</span>
                  <span class="setting-caption">Provider: {{ sharedState.isAuthDisabled ? "none" : "built-in bcrypt / HMAC-SHA256" }}</span>
                </div>
              </div>
              <div class="auth-action-group">
                <span class="status-pill" :class="sharedState.isAuthDisabled ? 'pill-warn' : 'pill-success'">
                  {{ sharedState.isAuthDisabled ? "NO LOGIN" : "ENFORCED" }}
                </span>
                <button
                  v-if="!sharedState.isAuthDisabled && !sharedState.currentUser?.sso_only"
                  type="button"
                  class="action-sub-btn"
                  @click="openChangePasswordModal"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                    <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
                  </svg>
                  <span>Update password</span>
                </button>
              </div>
            </div>
          </div>

          <!-- Actions & Shell Controls -->
          <div class="config-block">
            <div class="config-block-header">
              <span class="config-kicker">YOUR PERMISSIONS</span>
              <span class="config-kicker-tag mono">RBAC.POLICY</span>
            </div>

            <div v-for="permission in myPermissions" :key="permission.name" class="config-row">
              <div class="setting-text-col">
                <span class="setting-name">{{ permission.name }}</span>
                <span class="setting-caption">{{ permission.caption }}</span>
              </div>
              <span class="status-pill" :class="permission.allowed ? 'pill-success' : 'pill-neutral'">
                {{ permission.allowed ? "ALLOWED" : permission.serverEnabled ? "NOT ALLOWED" : "OFF ON THIS SERVER" }}
              </span>
            </div>

            <div class="notice-callout">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="4 17 10 11 4 5"></polyline>
                <line x1="12" y1="19" x2="20" y2="19"></line>
              </svg>
              <span>Container shell access grants direct command execution. Disable in unauthenticated setups.</span>
            </div>
          </div>
        </section>

        <!-- ================= TAB: USERS ================= -->
        <section v-else-if="currentTab === 'users'" class="settings-panel animate-fade-in">
          <div class="panel-header flex justify-between items-center">
            <div>
              <h2 class="panel-title">User Management</h2>
              <p class="panel-subtitle">Manage staff accounts, privileges, shell permissions, and container access scopes.</p>
            </div>
            <button @click="userManagerRef?.openCreateModal()" class="dock-btn-primary">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="3">
                <line x1="12" y1="5" x2="12" y2="19"></line>
                <line x1="5" y1="12" x2="19" y2="12"></line>
              </svg>
              <span>Add User</span>
            </button>
          </div>

          <div class="embedded-manager-card">
            <UserManager ref="userManagerRef" :token="token" embedded />
          </div>
        </section>

        <!-- ================= TAB: AUDIT ================= -->
        <section v-else-if="currentTab === 'audit'" class="settings-panel animate-fade-in">
          <div class="panel-header storage-panel-header">
            <div>
              <h2 class="panel-title">Security &amp; Audit Logs</h2>
              <p class="panel-subtitle">Chronological record of administrative operations, container lifecycle actions, and security events.</p>
            </div>
          </div>

          <div class="embedded-manager-card">
            <AuditManager :token="token" embedded />
          </div>
        </section>

        <!-- ================= TAB: NOTIFICATIONS ================= -->
        <section v-else-if="currentTab === 'notifications'" class="settings-panel animate-fade-in">
          <div class="embedded-manager-card">
            <NotificationsView />
          </div>
        </section>

        <!-- ================= TAB: ALERTS ================= -->
        <section v-else-if="currentTab === 'alerts'" class="settings-panel animate-fade-in">
          <div class="embedded-manager-card">
            <AlertsView />
          </div>
        </section>

        <!-- ================= TAB: ABOUT ================= -->
        <section v-else-if="currentTab === 'storage'" class="settings-panel animate-fade-in">
          <div class="panel-header">
            <h2>Docker Storage</h2>
            <p class="panel-subtitle">Inspect Docker disk usage across images, containers, volumes, and build cache{{ canManageStorage ? ", and reclaim unused space" : "" }}.</p>
          </div>

          <div v-if="dockerDfError" class="storage-alert error">
            {{ dockerDfError }}
          </div>
          <div v-if="dockerPruneResult" class="storage-alert success">
            {{ dockerPruneResult }}
          </div>

          <div v-if="dockerDfLoading && !dockerDf" class="storage-loading">
            Loading Docker storage usage...
          </div>

          <template v-else-if="dockerDf">
            <div class="storage-summary-grid">
              <div class="storage-stat-card">
                <span class="storage-stat-label">TOTAL USED</span>
                <span class="storage-stat-val mono">{{ formatStorageBytes(dockerDf.total_size) }}</span>
              </div>
              <div class="storage-stat-card">
                <span class="storage-stat-label">RECLAIMABLE</span>
                <span class="storage-stat-val mono accent">{{ formatStorageBytes(totalReclaimableBytes) }}</span>
              </div>
            </div>

            <div class="storage-header-actions" style="margin-bottom: 0.85rem; justify-content: flex-end;">
              <button type="button" class="btn-secondary-sm" :disabled="dockerDfLoading" @click="loadDockerDf(true)">
                {{ dockerDfLoading ? 'Refreshing...' : 'Refresh' }}
              </button>
              <button
                v-if="canManageStorage && selectedPruneTargets.length > 0"
                type="button"
                class="btn-secondary-sm"
                :disabled="!!dockerPruneBusy"
                @click="requestPrune('selected')"
              >
                Prune Selected ({{ selectedPruneTargets.length }})
              </button>
              <button
                v-if="canManageStorage"
                type="button"
                class="btn-danger-sm"
                :disabled="!!dockerPruneBusy || !dockerDf || totalReclaimableBytes <= 0"
                @click="requestPrune('all')"
              >
                {{ dockerPruneBusy === 'all' ? 'Pruning...' : 'Prune All Unused' }}
              </button>
            </div>

            <div v-if="(dockerDf.total_size || 0) > 0" class="storage-breakdown-bar" title="Storage breakdown by category">
              <div
                v-for="item in dockerStorageItems"
                :key="`bar-${item.key}`"
                class="storage-breakdown-seg"
                :class="`seg-${item.key}`"
                :style="{ width: `${Math.max(item.size > 0 ? 2 : 0, (item.size / dockerDf.total_size) * 100)}%` }"
                :title="`${item.label}: ${formatStorageBytes(item.size)}`"
              ></div>
            </div>

            <div v-if="canManageStorage" class="storage-presets-bar">
              <label class="storage-option-toggle">
                <input type="checkbox" v-model="includeUnusedImages" :disabled="!!dockerPruneBusy" />
                <span>Include all unused images (not just dangling)</span>
              </label>
              <div class="storage-preset-btns">
                <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('safe')">
                  Safe Cleanup (No Volumes)
                </button>
                <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('images')">
                  Images Only
                </button>
                <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('volumes')">
                  Volumes Only
                </button>
                <button type="button" class="btn-secondary-sm" :disabled="!!dockerPruneBusy" @click="requestPrune('networks')">
                  Unused Networks
                </button>
              </div>
            </div>

            <div class="storage-rows">
              <div v-for="item in dockerStorageItems" :key="item.key" class="storage-row">
                <label v-if="canManageStorage" class="storage-check-wrap">
                  <input
                    type="checkbox"
                    :value="item.key"
                    v-model="selectedPruneTargets"
                    :disabled="item.reclaimable <= 0 || !!dockerPruneBusy"
                  />
                </label>
                <span class="storage-dot" :class="`seg-${item.key}`"></span>
                <div class="storage-row-info">
                  <div class="storage-row-title">{{ item.label }}</div>
                  <div class="storage-row-meta mono">{{ item.meta }}</div>
                </div>
                <div class="storage-row-metrics mono">
                  <div class="storage-row-size">{{ formatStorageBytes(item.size) }}</div>
                  <div class="storage-row-reclaim">Reclaimable: {{ formatStorageBytes(item.reclaimable) }}</div>
                </div>
                <button
                  v-if="canManageStorage"
                  type="button"
                  class="btn-secondary-sm"
                  :disabled="!!dockerPruneBusy || item.reclaimable <= 0"
                  @click="requestPrune(item.key)"
                >
                  {{ dockerPruneBusy === item.key ? 'Pruning...' : 'Prune' }}
                </button>
              </div>
            </div>

            <div v-if="canManageStorage && pruneHistory.length > 0" class="storage-history-card">
              <div class="storage-history-head">
                <span>RECENT CLEANUPS</span>
                <button type="button" class="col-reset-btn" @click="clearPruneHistory">Clear</button>
              </div>
              <div v-for="(entry, idx) in pruneHistory" :key="idx" class="storage-history-row mono">
                <span class="storage-history-target">{{ entry.target }}</span>
                <span class="storage-history-reclaimed">+{{ formatStorageBytes(entry.reclaimed) }}</span>
                <span class="storage-history-time">{{ entry.time }}</span>
              </div>
            </div>

            <div class="explorer-card">
              <div class="explorer-header">
                <div class="explorer-tabs">
                  <button
                    type="button"
                    class="explorer-tab-btn"
                    :class="{ active: explorerTab === 'images' }"
                    @click="explorerTab = 'images'"
                  >
                    Images ({{ dockerResources.images.length }})
                  </button>
                  <button
                    type="button"
                    class="explorer-tab-btn"
                    :class="{ active: explorerTab === 'volumes' }"
                    @click="explorerTab = 'volumes'"
                  >
                    Volumes ({{ dockerResources.volumes.length }})
                  </button>
                  <button
                    type="button"
                    class="explorer-tab-btn"
                    :class="{ active: explorerTab === 'networks' }"
                    @click="explorerTab = 'networks'"
                  >
                    Networks ({{ dockerResources.networks.length }})
                  </button>
                </div>
                <input
                  v-model="explorerQuery"
                  type="text"
                  class="explorer-search"
                  placeholder="Filter..."
                />
              </div>

              <div v-if="explorerLoading" class="storage-loading">Loading resources...</div>
              <div v-else-if="filteredExplorerItems.length === 0" class="storage-loading">No matching items.</div>
              <div v-else class="explorer-list">
                <div v-for="item in filteredExplorerItems" :key="item.key" class="explorer-row">
                  <div class="explorer-row-main">
                    <div class="explorer-row-title mono">{{ item.title }}</div>
                    <div class="explorer-row-sub mono">{{ item.subtitle }}</div>
                  </div>
                  <div v-if="item.size !== null" class="explorer-row-size mono">
                    {{ formatStorageBytes(item.size) }}
                  </div>
                  <button
                    v-if="canManageStorage"
                    type="button"
                    class="btn-danger-sm"
                    :disabled="item.locked || deletingResourceId === item.deleteId"
                    @click="requestDeleteResource(explorerTab, item.deleteId, item.title)"
                  >
                    {{ deletingResourceId === item.deleteId ? 'Deleting...' : 'Delete' }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Delete Resource Confirmation Modal -->
            <Teleport to="body">
              <div v-if="pendingDeleteResource" class="storage-modal-backdrop" @click.self="pendingDeleteResource = null">
                <div class="storage-modal">
                  <h3>Confirm Delete</h3>
                  <p class="storage-modal-desc">
                    Permanently delete {{ pendingDeleteResource.typeLabel }}
                    <strong class="mono">{{ pendingDeleteResource.title }}</strong>?
                  </p>
                  <div class="storage-modal-actions">
                    <button type="button" class="btn-secondary-sm" @click="pendingDeleteResource = null">Cancel</button>
                    <button type="button" class="btn-danger-sm" @click="confirmDeleteResource">Confirm Delete</button>
                  </div>
                </div>
              </div>
            </Teleport>

            <!-- Prune Confirmation Modal -->
            <Teleport to="body">
              <div v-if="pendingPruneTarget" class="storage-modal-backdrop" @click.self="pendingPruneTarget = ''">
                <div class="storage-modal">
                  <h3>Confirm Docker Prune</h3>
                  <p class="storage-modal-desc">
                    This will permanently remove unused
                    <strong>{{ pendingPruneLabel }}</strong>
                    (estimated reclaimable: <strong class="mono">{{ formatStorageBytes(pendingPruneReclaimable) }}</strong>).
                  </p>
                  <div class="storage-modal-actions">
                    <button type="button" class="btn-secondary-sm" @click="pendingPruneTarget = ''">Cancel</button>
                    <button type="button" class="btn-danger-sm" @click="confirmPrune">Confirm Prune</button>
                  </div>
                </div>
              </div>
            </Teleport>
          </template>
        </section>

        <section v-else-if="currentTab === 'about'" class="settings-panel animate-fade-in">
          <div class="about-hero-card">
            <div class="about-meta-row">
              <div class="about-brand-group">
                <img :src="logoSrc" alt="DockLog" class="brand-logo-img" />
                <div class="about-brand-text">
                  <div class="about-title-row">
                    <h2 class="about-brand-title">DockLog</h2>
                    <span class="version-tag">v{{ displayVersion }}</span>
                  </div>
                  <p class="about-brand-desc">Enterprise Container &amp; Cluster Log Aggregation Platform</p>
                </div>
              </div>

              <div class="about-link-row">
                <button
                  v-if="isAdmin"
                  type="button"
                  class="link-btn"
                  :disabled="checkingUpdate"
                  @click="checkVersionUpdate"
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" :class="{ 'animate-spin': checkingUpdate }">
                    <path d="M21.5 2v6h-6M2.5 22v-6h6M2 11.5a10 10 0 0 1 18.8-4.3M22 12.5a10 10 0 0 1-18.8 4.2"/>
                  </svg>
                  <span>{{ versionStatusText }}</span>
                </button>
                <span v-if="updateAvailable && appVersionClean" class="ver-pill mono">V{{ appVersionClean }}</span>
                <span v-if="updateAvailable && latestVersionClean" class="ver-pill-update mono">
                  V{{ latestVersionClean }} AVAILABLE
                </span>
                <button
                  v-if="isAdmin && updateAvailable"
                  type="button"
                  class="btn-self-update"
                  :disabled="selfUpdating"
                  @click="runSelfUpdate"
                >
                  {{ selfUpdating ? 'Updating...' : 'Update Latest' }}
                </button>
                <a href="https://github.com/dockloghq/docklog" target="_blank" rel="noopener noreferrer" class="link-btn">
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
                    <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
                  </svg>
                  <span>Repository</span>
                </a>
              </div>
            </div>
          </div>

          <div class="config-block mt-6">
            <div class="config-block-header">
              <span class="config-kicker">INFRASTRUCTURE &amp; DAEMON TELEMETRY</span>
            </div>

            <div v-if="canViewSystem" class="telemetry-strip">
              <div class="telemetry-cell">
                <span class="telemetry-lbl">DOCKER ENGINE</span>
                <span class="telemetry-val mono">{{ dbStats.docker_version ? `v${dbStats.docker_version}` : '—' }}</span>
              </div>
              <div class="telemetry-cell">
                <span class="telemetry-lbl">API VERSION</span>
                <span class="telemetry-val mono accent">{{ dbStats.api_version ? `v${dbStats.api_version}` : '—' }}</span>
              </div>
              <div class="telemetry-cell">
                <span class="telemetry-lbl">ARCHITECTURE</span>
                <span class="telemetry-val mono">{{ dbStats.architecture || '—' }}</span>
              </div>
              <div class="telemetry-cell">
                <span class="telemetry-lbl">SERVER UPTIME</span>
                <span class="telemetry-val mono success">{{ formatServerUptime(dbStats.uptime_seconds) }}</span>
              </div>
            </div>

            <div class="config-row">
              <div class="setting-text-col">
                <span class="setting-name">Runtime Mode</span>
                <span class="setting-caption">Detected container runtime engine</span>
              </div>
              <span class="status-pill pill-neutral font-mono">{{ sharedState.runtimeMode.toUpperCase() }}</span>
            </div>

            <div class="config-row">
              <div class="setting-text-col">
                <span class="setting-name">Docker Swarm Clustering</span>
                <span class="setting-caption">Multi-node Swarm orchestration status</span>
              </div>
              <span class="status-pill" :class="sharedState.swarmActive ? 'pill-success' : 'pill-neutral'">
                {{ sharedState.swarmActive ? "ACTIVE CLUSTER" : "STANDALONE" }}
              </span>
            </div>

            <div class="config-row">
              <div class="setting-text-col">
                <span class="setting-name">Kubernetes Connectivity</span>
                <span class="setting-caption">In-cluster or kubeconfig bridge connection</span>
              </div>
              <span class="status-pill" :class="sharedState.k8sAvailable ? 'pill-success' : 'pill-neutral'">
                {{ sharedState.k8sAvailable ? "CONNECTED" : "NOT CONFIGURED" }}
              </span>
            </div>
          </div>

          <!-- Section: Database Storage Health -->
          <div v-if="canViewSystem" class="config-block mt-6">
            <div class="config-block-header">
              <span class="config-kicker">DATABASE &amp; STORAGE HEALTH</span>
            </div>

            <div class="config-row">
              <div class="setting-text-col" style="flex: 1; max-width: 72%;">
                <span class="setting-name">Database File (SQLite)</span>
                <span class="setting-caption">Storage footprint for accounts, configs, and metric rollups</span>
                <div class="db-usage-track">
                  <div class="db-usage-fill" :style="{ width: `${dbBarWidth}%` }"></div>
                </div>
              </div>
              <span class="status-pill pill-neutral font-mono">{{ dbStats.db_size_human || '...' }}</span>
            </div>

            <div class="config-row">
              <div class="setting-text-col">
                <span class="setting-name">Historical Stats Records</span>
                <span class="setting-caption">Aggregated hourly metric checkpoints across containers</span>
              </div>
              <span class="status-pill pill-neutral font-mono">{{ dbStats.stats_count !== undefined ? `${dbStats.stats_count} ROWS` : '...' }}</span>
            </div>

            <div v-if="isAdmin" class="config-row">
              <div class="setting-text-col">
                <span class="setting-name">Compact &amp; Vacuum Database</span>
                <span class="setting-caption">Release deleted SQLite pages and return unused disk blocks to OS</span>
              </div>
              <button
                type="button"
                class="action-sub-btn"
                :disabled="vacuuming"
                @click="triggerVacuum"
              >
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.5" :class="{ 'animate-spin': vacuuming }">
                  <path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/>
                  <path d="M3 3v5h5"/>
                  <path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16"/>
                  <path d="M16 21h5v-5"/>
                </svg>
                <span>{{ vacuuming ? 'Compacting...' : 'Vacuum Now' }}</span>
              </button>
            </div>
          </div>
        </section>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch, nextTick } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  sharedState,
  saveLogSettings,
  fetchLogcConfig,
  fetchGeneralConfig,
  saveGeneralConfig,
  applyTheme,
  showToast,
  userIsAdmin,
  userCanViewSystem,
  userCanManageStorage,
  userCanStart,
  userCanStop,
  userCanRestart,
  userCanDelete,
  userCanShell,
} from "../utils/sharedState";
import { secureStorage } from "../utils/storage";
import { apiFetch } from "../utils/apiFetch";
import UserManager from "../components/UserManager.vue";
import AuditManager from "../components/AuditManager.vue";
import NotificationsView from "./Notifications.vue";
import AlertsView from "./Alerts.vue";

const route = useRoute();
const router = useRouter();

const token = secureStorage.getItem("token");
const userManagerRef = ref(null);

const logoSrc = computed(() =>
  sharedState.theme === "light" ? "/logo-icon-light.png" : "/logo-icon-dark.png"
);

const isAdmin = computed(() => userIsAdmin(sharedState.currentUser));
const canViewSystem = computed(() => userCanViewSystem(sharedState.currentUser));
const canManageStorage = computed(() => userCanManageStorage(sharedState.currentUser));

const ADMIN_TABS = ["users", "audit", "notifications", "alerts"];
function canOpenTab(tab) {
  if (ADMIN_TABS.includes(tab)) return isAdmin.value;
  if (tab === "storage") return canViewSystem.value;
  return true;
}

const myPermissions = computed(() => {
  const user = sharedState.currentUser;
  return [
    { name: "Start", caption: "Start stopped containers and pull newer images.", allowed: userCanStart(user), serverEnabled: sharedState.envStartPermission },
    { name: "Stop", caption: "Stop running containers.", allowed: userCanStop(user), serverEnabled: sharedState.envStopPermission },
    { name: "Restart", caption: "Restart containers and scale Swarm services.", allowed: userCanRestart(user), serverEnabled: sharedState.envRestartPermission },
    { name: "Delete", caption: "Remove containers, pods and Swarm services.", allowed: userCanDelete(user), serverEnabled: sharedState.envDeletePermission },
    { name: "Shell", caption: "Open a terminal inside running containers.", allowed: userCanShell(user), serverEnabled: sharedState.envShellPermission },
    { name: "System stats", caption: "View host stats, Docker storage and Swarm nodes.", allowed: canViewSystem.value, serverEnabled: true },
  ];
});

const requestedTab = ref(route.query.tab || "general");
// A link to a tab this user may not open falls back to General.
const currentTab = computed({
  get: () => (canOpenTab(requestedTab.value) ? requestedTab.value : "general"),
  set: (tab) => {
    requestedTab.value = tab;
  },
});
const showAdvanced = ref(true);
const showAdvancedLogs = ref(true);

const displayVersion = computed(() => {
  const v = sharedState.appVersion || "1.1.1";
  return v.startsWith("v") ? v.slice(1) : v;
});

const checkingUpdate = ref(false);
const selfUpdating = ref(false);
const versionStatusText = ref("Check for Updates");
const updateAvailable = ref(false);
const latestVersion = ref("");
const latestVersionClean = computed(() => {
  const v = latestVersion.value || "";
  return v.startsWith("v") ? v.slice(1) : v;
});
const dbStats = ref({
  db_size_human: "",
  db_size_bytes: 0,
  stats_count: 0,
  system_stats_count: 0,
  docker_version: "",
  api_version: "",
  architecture: "",
  uptime_seconds: 0,
});
const vacuuming = ref(false);

const dbBarWidth = computed(() => {
  const bytes = Number(dbStats.value?.db_size_bytes || 0);
  if (bytes <= 0) return 4;
  // Scale cleanly against a 10 MB reference bar
  return Math.max(4, Math.min(100, Math.round((bytes / (10 * 1024 * 1024)) * 100)));
});

function formatServerUptime(secs) {
  const s = Number(secs);
  if (!Number.isFinite(s) || s <= 0) return "—";
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}d ${String(h).padStart(2, "0")}h`;
  if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m`;
  return `${Math.max(1, m)}m`;
}

async function checkVersionUpdate(silent = false) {
  checkingUpdate.value = true;
  if (!silent) versionStatusText.value = "Checking...";
  try {
    const res = await apiFetch("/api/system/version");
    if (res.ok) {
      const data = await res.json();
      updateAvailable.value = !!data.update_available;
      latestVersion.value = data.latest || "";
      if (data.update_available) {
        versionStatusText.value = `Update Available (${data.latest})`;
        if (!silent) showToast("Update Available", `New version ${data.latest} is available on Docker Hub!`, "info", 5000);
      } else {
        versionStatusText.value = "Up to date";
        if (!silent) showToast("Up to date", "DockLog is running the latest available build.", "success", 3000);
      }
    } else {
      versionStatusText.value = "Check for Updates";
      if (!silent) showToast("Error", `Failed to check for updates (${res.status}).`, "error", 4000);
    }
  } catch (err) {
    versionStatusText.value = "Check for Updates";
    if (!silent) showToast("Error", "Failed to check Docker Hub for updates.", "error", 4000);
  } finally {
    checkingUpdate.value = false;
  }
}

async function runSelfUpdate() {
  selfUpdating.value = true;
  try {
    const res = await apiFetch("/api/system/self-update", { method: "POST" });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      showToast("Update Failed", data.error || `Failed (${res.status})`, "error", 5000);
      return;
    }
    showToast("Update Started", data.message || "DockLog is restarting on the latest image.", "success", 15000);
  } catch (err) {
    showToast("Update Failed", "Failed to start the DockLog update.", "error", 4000);
  } finally {
    selfUpdating.value = false;
  }
}

onMounted(() => {
  if (isAdmin.value) checkVersionUpdate(true);
});

async function fetchDbStats() {
  if (!canViewSystem.value) return;
  try {
    const res = await apiFetch("/api/system/db-stats");
    if (res.ok) {
      dbStats.value = await res.json();
    }
  } catch (err) {
    console.error("Failed to load db stats:", err);
  }
}

async function triggerVacuum() {
  vacuuming.value = true;
  try {
    const res = await apiFetch("/api/system/vacuum", { method: "POST" });
    if (res.ok) {
      const data = await res.json();
      dbStats.value.db_size_human = data.db_size_human;
      showToast("Storage Compacted", "Database successfully vacuumed and disk space reclaimed.", "success", 3500);
    } else {
      showToast("Vacuum Failed", "Could not complete database vacuum.", "error", 3500);
    }
  } catch (err) {
    showToast("Error", "Failed to request database vacuum.", "error", 3500);
  } finally {
    vacuuming.value = false;
  }
}

function selectTab(tab) {
  currentTab.value = tab;
  router.replace({ query: { ...route.query, tab } });
  nextTick(() => {
    window.scrollTo({ top: 0, behavior: 'instant' });
    document.documentElement.scrollTop = 0;
    document.body.scrollTop = 0;
    document.querySelectorAll('.main-content, .page-content, .content-wrapper, .settings-content, .settings-layout').forEach((el) => {
      el.scrollTop = 0;
    });
  });
}

watch(
  currentTab,
  (tab) => {
    if (tab === 'storage' && !dockerDf.value && !dockerDfLoading.value) {
      loadDockerDf();
    }
  }
);

onMounted(() => {
  if (currentTab.value === 'storage' && !dockerDf.value && !dockerDfLoading.value) {
    loadDockerDf();
  }
});

const dockerDf = ref(null);
const dockerDfLoading = ref(false);
const dockerDfError = ref('');
const dockerPruneBusy = ref('');
const dockerPruneResult = ref('');
const selectedPruneTargets = ref([]);
const pendingPruneTarget = ref('');
const includeUnusedImages = ref(false);
const PRUNE_HISTORY_KEY = 'docklog_docker_prune_history_v1';

function loadPruneHistory() {
  try {
    const raw = localStorage.getItem(PRUNE_HISTORY_KEY);
    return raw ? JSON.parse(raw) : [];
  } catch {
    return [];
  }
}

const pruneHistory = ref(loadPruneHistory());

function recordPruneHistory(targetLabel, reclaimed) {
  const next = [
    {
      target: targetLabel,
      reclaimed: Number(reclaimed || 0),
      time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
    },
    ...pruneHistory.value,
  ].slice(0, 5);
  pruneHistory.value = next;
  try {
    localStorage.setItem(PRUNE_HISTORY_KEY, JSON.stringify(next));
  } catch {
    // ignore storage errors
  }
}

function clearPruneHistory() {
  pruneHistory.value = [];
  try {
    localStorage.removeItem(PRUNE_HISTORY_KEY);
  } catch {
    // ignore storage errors
  }
}

const pendingPruneLabel = computed(() => {
  if (pendingPruneTarget.value === 'all') return 'Images, Containers, Volumes & Build Cache';
  if (pendingPruneTarget.value === 'safe') return 'Stopped Containers, Unused Images & Build Cache (Volumes preserved)';
  if (pendingPruneTarget.value === 'networks') return 'Unused Docker Networks';
  if (pendingPruneTarget.value === 'selected') {
    return dockerStorageItems.value
      .filter((i) => selectedPruneTargets.value.includes(i.key))
      .map((i) => i.label)
      .join(', ');
  }
  const found = dockerStorageItems.value.find((i) => i.key === pendingPruneTarget.value);
  return found ? found.label : pendingPruneTarget.value;
});

const totalReclaimableBytes = computed(() => {
  const raw = Number(dockerDf.value?.reclaimable_bytes || 0);
  if (raw > 0) return raw;
  return dockerStorageItems.value.reduce((sum, i) => sum + i.reclaimable, 0);
});

const pendingPruneReclaimable = computed(() => {
  if (pendingPruneTarget.value === 'all') return totalReclaimableBytes.value;
  if (pendingPruneTarget.value === 'safe') {
    return dockerStorageItems.value
      .filter((i) => ['containers', 'images', 'build_cache'].includes(i.key))
      .reduce((sum, i) => sum + i.reclaimable, 0);
  }
  if (pendingPruneTarget.value === 'networks') return 0;
  if (pendingPruneTarget.value === 'selected') {
    return dockerStorageItems.value
      .filter((i) => selectedPruneTargets.value.includes(i.key))
      .reduce((sum, i) => sum + i.reclaimable, 0);
  }
  const found = dockerStorageItems.value.find((i) => i.key === pendingPruneTarget.value);
  return found ? found.reclaimable : 0;
});

function requestPrune(target) {
  pendingPruneTarget.value = target;
}

async function confirmPrune() {
  const target = pendingPruneTarget.value;
  pendingPruneTarget.value = '';
  if (!target) return;
  if (target === 'selected' || target === 'safe') {
    const targets = target === 'safe' ? ['containers', 'images', 'build_cache'] : [...selectedPruneTargets.value];
    if (target === 'selected') selectedPruneTargets.value = [];
    let totalReclaimed = 0;
    dockerPruneBusy.value = target;
    dockerDfError.value = '';
    dockerPruneResult.value = '';
    try {
      for (const t of targets) {
        const res = await apiFetch('/api/system/docker-prune', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ target: t, include_unused_images: includeUnusedImages.value }),
        });
        if (!res.ok) {
          const err = await res.json().catch(() => ({}));
          throw new Error(err.error || `Prune failed for ${t} (${res.status})`);
        }
        const data = await res.json();
        totalReclaimed += Number(data.reclaimed_bytes || 0);
      }
      dockerPruneResult.value = `Reclaimed ${formatStorageBytes(totalReclaimed)}.`;
      recordPruneHistory(target === 'safe' ? 'Safe Cleanup' : targets.join(', '), totalReclaimed);
      await loadDockerDf(true);
    } catch (e) {
      dockerDfError.value = e?.message || 'Failed to prune selected Docker storage.';
    } finally {
      dockerPruneBusy.value = '';
    }
    return;
  }
  await pruneDockerStorage(target);
}

function formatStorageBytes(bytes) {
  const b = Number(bytes) || 0;
  if (b <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(1024)));
  const val = b / Math.pow(1024, idx);
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(val >= 10 ? 1 : 2)} ${units[idx]}`;
}

const dockerStorageItems = computed(() => {
  const df = dockerDf.value;
  if (!df) return [];
  const make = (key, label, obj, metaFn) => ({
    key,
    label,
    size: Number(obj?.size || 0),
    reclaimable: Number(obj?.reclaimable || 0),
    meta: metaFn(obj || {}),
  });
  return [
    make('images', 'Images', df.images, (o) => `${o.total || 0} total · ${o.active || 0} active`),
    make('containers', 'Containers', df.containers, (o) => `${o.total || 0} total · ${o.active || 0} running`),
    make('volumes', 'Volumes', df.volumes, (o) => `${o.total || 0} total · ${o.active || 0} active`),
    make('build_cache', 'Build Cache', df.build_cache, (o) => `${o.total || 0} entries`),
  ];
});

const dockerResources = ref({ images: [], volumes: [], networks: [] });
const explorerTab = ref('images');
const explorerQuery = ref('');
const explorerLoading = ref(false);
const deletingResourceId = ref('');
const pendingDeleteResource = ref(null);

function requestDeleteResource(type, id, title) {
  const typeLabel = type === 'images' ? 'image' : type === 'volumes' ? 'volume' : 'network';
  pendingDeleteResource.value = { type, id, title, typeLabel };
}

async function confirmDeleteResource() {
  const target = pendingDeleteResource.value;
  pendingDeleteResource.value = null;
  if (!target) return;
  await deleteDockerResource(target.type, target.id);
}

const filteredExplorerItems = computed(() => {
  const q = explorerQuery.value.trim().toLowerCase();
  if (explorerTab.value === 'images') {
    return dockerResources.value.images
      .map((img) => ({
        key: img.id,
        deleteId: img.id,
        title: (img.tags && img.tags[0]) || '<none>:<none>',
        subtitle: `${img.short_id}${img.tags && img.tags.length > 1 ? ` (+${img.tags.length - 1} tags)` : ''}`,
        size: img.size,
        locked: false,
      }))
      .filter((i) => !q || i.title.toLowerCase().includes(q) || i.subtitle.toLowerCase().includes(q));
  }
  if (explorerTab.value === 'volumes') {
    return dockerResources.value.volumes
      .map((v) => ({
        key: v.name,
        deleteId: v.name,
        title: v.name,
        subtitle: `${v.driver} · ${v.mountpoint}`,
        size: null,
        locked: false,
      }))
      .filter((i) => !q || i.title.toLowerCase().includes(q) || i.subtitle.toLowerCase().includes(q));
  }
  return dockerResources.value.networks
    .map((n) => ({
      key: n.id,
      deleteId: n.id,
      title: n.name,
      subtitle: `${n.driver} · ${n.scope} · ${n.short_id}`,
      size: null,
      locked: ['bridge', 'host', 'none'].includes(n.name),
    }))
    .filter((i) => !q || i.title.toLowerCase().includes(q) || i.subtitle.toLowerCase().includes(q));
});

async function loadDockerResources() {
  explorerLoading.value = true;
  try {
    const res = await apiFetch('/api/system/docker-resources');
    if (res.ok) {
      const data = await res.json();
      dockerResources.value = {
        images: Array.isArray(data.images) ? data.images : [],
        volumes: Array.isArray(data.volumes) ? data.volumes : [],
        networks: Array.isArray(data.networks) ? data.networks : [],
      };
    }
  } catch {
    // ignore
  } finally {
    explorerLoading.value = false;
  }
}

async function deleteDockerResource(type, id) {
  deletingResourceId.value = id;
  dockerDfError.value = '';
  try {
    const res = await apiFetch(`/api/system/docker-resources/${encodeURIComponent(type)}/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Failed to delete ${type}`);
    }
    await Promise.all([loadDockerDf(true), loadDockerResources()]);
  } catch (e) {
    dockerDfError.value = e?.message || `Failed to delete ${type}.`;
  } finally {
    deletingResourceId.value = '';
  }
}

async function loadDockerDf(force = false) {
  dockerDfLoading.value = true;
  dockerDfError.value = '';
  try {
    const res = await apiFetch(force ? '/api/system/docker-df?refresh=1' : '/api/system/docker-df');
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Failed to load Docker storage (${res.status})`);
    }
    dockerDf.value = await res.json();
    loadDockerResources();
  } catch (e) {
    dockerDfError.value = e?.message || 'Unable to load Docker storage usage.';
  } finally {
    dockerDfLoading.value = false;
  }
}

async function pruneDockerStorage(target) {
  dockerPruneBusy.value = target;
  dockerDfError.value = '';
  dockerPruneResult.value = '';
  try {
    const res = await apiFetch('/api/system/docker-prune', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ target, include_unused_images: includeUnusedImages.value }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Prune failed (${res.status})`);
    }
    const data = await res.json();
    dockerPruneResult.value = `Reclaimed ${formatStorageBytes(data.reclaimed_bytes || 0)}.`;
    recordPruneHistory(target, data.reclaimed_bytes || 0);
    await loadDockerDf(true);
  } catch (e) {
    dockerDfError.value = e?.message || 'Failed to prune Docker storage.';
  } finally {
    dockerPruneBusy.value = '';
  }
}

watch(
  () => route.query.tab,
  (newTab) => {
    if (newTab && newTab !== currentTab.value) {
      currentTab.value = newTab;
    }
  }
);

const headerSubtitle = computed(() => {
  if (currentTab.value === "general") {
    return "Theme, shortcuts, and UI defaults.";
  }
  if (currentTab.value === "logs") {
    return "Log viewer font, wrapping, and timestamp format.";
  }
  if (currentTab.value === "security") {
    return "Permissions, shell access, and password.";
  }
  if (currentTab.value === "users") {
    return "User accounts, roles, and container access.";
  }
  if (currentTab.value === "audit") {
    return "Activity logs and login events.";
  }
  if (currentTab.value === "notifications") {
    return "Alert webhooks (Slack, Teams, Discord, HTTP).";
  }
  if (currentTab.value === "alerts") {
    return "Log pattern and resource threshold alerts.";
  }
  if (currentTab.value === "storage") {
    return canManageStorage.value
      ? "Docker disk usage, prune, and resource cleanup."
      : "Docker disk usage.";
  }
  if (currentTab.value === "about") {
    return "Version info, updates, and engine status.";
  }
  return "Display and system settings.";
});

// General preferences (stored in secureStorage)
const generalPrefs = reactive({
  language: secureStorage.getItem("docklog_language") || "auto",
  followRecreated: secureStorage.getItem("docklog_follow_recreated") || "delayed",
  searchIntercept: secureStorage.getItem("docklog_search_intercept") !== "false", // default true
});

function saveGeneralPrefs() {
  saveGeneralConfig(generalPrefs);
}

// Log stream reactive preferences
const logPrefs = reactive({
  fontSize: sharedState.logSettings?.fontSize || "small",
  compactMode: sharedState.logSettings?.compactMode ?? false,
  showTimestamps: sharedState.logSettings?.showTimestamps ?? true,
  softWrap: sharedState.logSettings?.softWrap ?? true,
  highlightErrors: sharedState.logSettings?.highlightErrors ?? true,
  timeFormat: sharedState.logSettings?.timeFormat || "auto",
  dateFormat: sharedState.logSettings?.dateFormat || "YYYY-MM-DD",
  showStreamLabels: sharedState.logSettings?.showStreamLabels ?? false,
  showLineNumbers: sharedState.logSettings?.showLineNumbers ?? false,
  autoScrollMode: sharedState.logSettings?.autoScrollMode || "smart",
  defaultTail: sharedState.logSettings?.defaultTail || "100",
});

watch(
  () => sharedState.logSettings,
  (newSettings) => {
    if (newSettings) {
      logPrefs.fontSize = newSettings.fontSize;
      logPrefs.compactMode = newSettings.compactMode;
      logPrefs.showTimestamps = newSettings.showTimestamps;
      logPrefs.softWrap = newSettings.softWrap;
      logPrefs.highlightErrors = newSettings.highlightErrors;
      logPrefs.timeFormat = newSettings.timeFormat;
      if (newSettings.dateFormat !== undefined) logPrefs.dateFormat = newSettings.dateFormat;
      if (newSettings.showStreamLabels !== undefined) logPrefs.showStreamLabels = newSettings.showStreamLabels;
      if (newSettings.showLineNumbers !== undefined) logPrefs.showLineNumbers = newSettings.showLineNumbers;
      if (newSettings.autoScrollMode !== undefined) logPrefs.autoScrollMode = newSettings.autoScrollMode;
      if (newSettings.defaultTail !== undefined) logPrefs.defaultTail = newSettings.defaultTail;
    }
  },
  { deep: true }
);

watch(
  () => sharedState.generalSettings,
  (newGeneral) => {
    if (newGeneral) {
      if (newGeneral.language) generalPrefs.language = newGeneral.language;
      if (newGeneral.followRecreated) generalPrefs.followRecreated = newGeneral.followRecreated;
      if (newGeneral.searchIntercept !== undefined) generalPrefs.searchIntercept = newGeneral.searchIntercept;
    }
  },
  { deep: true }
);

function updateLogPref(key, value) {
  logPrefs[key] = value;
  saveLogSettings({ [key]: value });
}

onMounted(async () => {
  await Promise.all([fetchLogcConfig(), fetchGeneralConfig()]);
  fetchDbStats();
  const lang = secureStorage.getItem("docklog_language");
  if (lang) generalPrefs.language = lang;
  const follow = secureStorage.getItem("docklog_follow_recreated");
  if (follow) generalPrefs.followRecreated = follow;
  const intercept = secureStorage.getItem("docklog_search_intercept");
  if (intercept !== null) generalPrefs.searchIntercept = intercept === true || intercept === "true";
  const dateFormat = secureStorage.getItem("docklog_log_date_format");
  if (dateFormat) logPrefs.dateFormat = dateFormat;
  const streamLabels = secureStorage.getItem("docklog_stream_labels");
  if (streamLabels !== null) logPrefs.showStreamLabels = streamLabels === true || streamLabels === "true";
  const lineNumbers = secureStorage.getItem("docklog_line_numbers");
  if (lineNumbers !== null) logPrefs.showLineNumbers = lineNumbers === true || lineNumbers === "true";
  const autoScroll = secureStorage.getItem("docklog_autoscroll_mode");
  if (autoScroll) logPrefs.autoScrollMode = autoScroll;
  const defTail = secureStorage.getItem("docklog_default_tail");
  if (defTail) logPrefs.defaultTail = defTail;
});

// Reset to defaults
function resetToDefaults() {
  applyTheme("auto");
  updateLogPref("fontSize", "small");
  updateLogPref("compactMode", false);
  updateLogPref("showTimestamps", true);
  updateLogPref("softWrap", true);
  updateLogPref("highlightErrors", true);
  updateLogPref("timeFormat", "auto");
  updateLogPref("dateFormat", "YYYY-MM-DD");
  updateLogPref("showStreamLabels", false);
  updateLogPref("showLineNumbers", false);
  updateLogPref("autoScrollMode", "smart");
  generalPrefs.language = "auto";
  generalPrefs.followRecreated = "delayed";
  generalPrefs.searchIntercept = true;
  saveGeneralPrefs();
  showToast("Reset", "Preferences reset to defaults", "info");
}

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
      if (logPrefs.showLineNumbers) parts.push(`${idx + 1}`);
      if (logPrefs.showStreamLabels) parts.push(`[${line.stream.toUpperCase()}]`);
      if (logPrefs.showTimestamps) parts.push(formatSampleTime(line.date));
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
  const fmt = logPrefs.dateFormat || "YYYY-MM-DD";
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

  if (logPrefs.timeFormat === "12-hour") {
    let hh = date.getHours();
    const ampm = hh >= 12 ? "PM" : "AM";
    hh = hh % 12;
    hh = hh ? hh : 12;
    return `${datePart} ${pad(hh)}:${pad(date.getMinutes())}:${pad(date.getSeconds())} ${ampm}`;
  }
  return `${datePart} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

// Password update form
const newPassword = ref("");
const confirmPassword = ref("");
const currentPassword = ref("");
const loading = ref(false);
const pwdError = ref("");

const handlePasswordUpdate = async () => {
  if (newPassword.value !== confirmPassword.value) {
    pwdError.value = "Passwords do not match";
    return;
  }
  if (newPassword.value.length < 8) {
    pwdError.value = "Password must be at least 8 characters";
    return;
  }

  const mustProvideCurrent =
    sharedState.currentUser?.password_changed !== false &&
    !sharedState.forcePasswordChange;

  if (mustProvideCurrent && !currentPassword.value) {
    pwdError.value = "Current password is required";
    return;
  }

  loading.value = true;
  pwdError.value = "";

  try {
    const formData = new FormData();
    formData.append("password", newPassword.value);
    if (mustProvideCurrent) {
      formData.append("current_password", currentPassword.value);
    }

    const res = await apiFetch("/api/user/change-password", {
      method: "POST",
      body: formData,
    });

    if (res.ok) {
      showToast("Success", "Password updated successfully", "success");
      newPassword.value = "";
      confirmPassword.value = "";
      currentPassword.value = "";
      sharedState.forcePasswordChange = false;
      sharedState.showPasswordModal = false;
      if (sharedState.currentUser) {
        sharedState.currentUser.password_changed = true;
      }
    } else {
      const data = await res.json().catch(() => ({}));
      pwdError.value = data.error || "Failed to update password";
    }
  } catch (err) {
    pwdError.value = "System connection failed";
  } finally {
    loading.value = false;
  }
};

function openChangePasswordModal() {
  newPassword.value = "";
  confirmPassword.value = "";
  currentPassword.value = "";
  pwdError.value = "";
  sharedState.showPasswordModal = true;
}
</script>

<style scoped>
.settings-page {
  max-width: 1220px;
  margin: 0 auto;
  padding: 1.1rem 1.5rem 3rem;
  font-family: var(--font-main);
  color: var(--text-main);
}

/* Top bar */
.settings-top-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  flex-wrap: wrap;
  margin-bottom: 1.5rem;
  padding: 0.72rem 1rem;
  border-radius: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border);
}

.top-bar-left {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
  min-width: 0;
}

.platform-badge {
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  padding: 0.22rem 0.52rem;
  border-radius: 6px;
  background: rgba(14, 165, 233, 0.14);
  border: 1px solid rgba(56, 189, 248, 0.28);
  color: #38bdf8;
}

.breadcrumb-separator {
  color: var(--text-mute);
  opacity: 0.5;
}

.top-bar-title {
  margin: 0;
  font-size: 0.92rem;
  font-weight: 800;
  color: var(--text-main);
  letter-spacing: -0.01em;
}

.top-bar-sub {
  font-size: 0.8rem;
  color: var(--text-mute);
}

.top-bar-actions {
  display: flex;
  align-items: center;
  gap: 0.55rem;
}

.reset-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.36rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.reset-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
  background: var(--bg-subtle);
}

/* Main Layout */
.settings-layout {
  display: flex;
  gap: 2.25rem;
  align-items: flex-start;
}

@media (max-width: 900px) {
  .settings-layout {
    flex-direction: column;
  }
}

/* Sidebar Navigation */
.settings-sidebar {
  width: 250px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  position: sticky;
  top: 1rem;
  max-height: calc(100vh - 120px);
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}

@media (max-width: 900px) {
  .settings-sidebar {
    position: static;
    max-height: none;
    width: 100%;
    flex-direction: row;
    overflow-x: auto;
    padding-bottom: 0.75rem;
  }
}

.sidebar-category-label {
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--text-mute);
  padding: 0.4rem 0.65rem;
}

.nav-tab-btn {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.65rem 0.85rem;
  border-radius: 10px;
  background: transparent;
  border: 1px solid transparent;
  cursor: pointer;
  text-align: left;
  transition: all 0.15s ease;
}

.nav-tab-btn:hover {
  background: var(--bg-card);
  border-color: var(--border);
}

.nav-tab-btn.active {
  background: var(--bg-card);
  border-color: var(--accent);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.tab-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-input);
  color: var(--text-dim);
  flex-shrink: 0;
  transition: all 0.15s ease;
}

.nav-tab-btn.active .tab-icon {
  background: var(--accent-soft);
  color: var(--accent);
}

.tab-label-group {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
}

.tab-title {
  font-size: 0.85rem;
  font-weight: 700;
  color: var(--text-main);
}

.tab-desc {
  font-size: 0.72rem;
  color: var(--text-mute);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* Content Area */
.settings-content {
  flex: 1;
  min-width: 0;
}

.panel-header {
  margin-bottom: 1.5rem;
}

.panel-title {
  font-size: 1.35rem;
  font-weight: 800;
  letter-spacing: -0.015em;
  color: var(--text-main);
  margin: 0 0 0.25rem;
}

.panel-subtitle {
  font-size: 0.85rem;
  color: var(--text-mute);
  margin: 0;
}

/* Config Blocks */
.config-block {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  margin-bottom: 1.5rem;
  overflow: hidden;
}

.config-block-header {
  padding: 0.85rem 1.25rem;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border);
}

.config-kicker {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--text-mute);
  text-transform: uppercase;
}

.config-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.05rem 1.25rem;
  border-bottom: 1px solid var(--border);
  gap: 1.5rem;
}

.config-row:last-child {
  border-bottom: none;
}

.config-row-stacked {
  padding: 1.15rem 1.25rem;
  border-bottom: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 0.95rem;
}

.setting-text-col {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.setting-name {
  font-size: 0.88rem;
  font-weight: 700;
  color: var(--text-main);
}

.setting-caption {
  font-size: 0.78rem;
  color: var(--text-mute);
  line-height: 1.4;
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

/* Custom Select Wrap */
.custom-select-wrap {
  position: relative;
  min-width: 220px;
  max-width: 100%;
}

.custom-select-wrap select {
  width: 100%;
  appearance: none;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  padding: 0.45rem 2.2rem 0.45rem 0.85rem;
  border-radius: 8px;
  font-size: 0.82rem;
  font-weight: 600;
  cursor: pointer;
  outline: none;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.custom-select-wrap select:focus {
  border-color: var(--accent);
}

.select-chevron {
  position: absolute;
  right: 0.65rem;
  top: 50%;
  transform: translateY(-50%);
  pointer-events: none;
  color: var(--text-mute);
}

/* Switch */
.dock-switch {
  position: relative;
  display: inline-block;
  width: 44px;
  height: 24px;
  flex-shrink: 0;
}

.dock-switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.dock-switch-slider {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background-color: var(--bg-input);
  border: 1px solid var(--border);
  transition: 0.2s;
  border-radius: 24px;
}

.dock-switch-slider:before {
  position: absolute;
  content: "";
  height: 18px;
  width: 18px;
  left: 2px;
  bottom: 2px;
  background-color: var(--text-mute);
  transition: 0.2s;
  border-radius: 50%;
}

.dock-switch input:checked + .dock-switch-slider {
  background-color: var(--accent);
  border-color: var(--accent);
}

.dock-switch input:checked + .dock-switch-slider:before {
  transform: translateX(20px);
  background-color: #ffffff;
}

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

/* Status Banners */
.status-banner {
  display: flex;
  align-items: flex-start;
  gap: 0.85rem;
  padding: 1rem 1.25rem;
  border-radius: 10px;
  margin-bottom: 1.5rem;
  border: 1px solid var(--border);
}

.banner-success {
  background: rgba(16, 185, 129, 0.08);
  border-color: rgba(16, 185, 129, 0.25);
  color: #10b981;
}

[data-theme="light"] .banner-success {
  background: #ecfdf5;
  border-color: #a7f3d0;
  color: #065f46;
}

.banner-warn {
  background: rgba(245, 158, 11, 0.08);
  border-color: rgba(245, 158, 11, 0.25);
  color: #f59e0b;
}

[data-theme="light"] .banner-warn {
  background: #fffbeb;
  border-color: #fde68a;
  color: #92400e;
}

.banner-body {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.banner-title {
  font-size: 0.85rem;
  font-weight: 800;
  color: var(--text-main);
}

.banner-desc {
  font-size: 0.78rem;
  color: var(--text-dim);
  line-height: 1.4;
}

.shield-badge {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.shield-badge.locked {
  color: #10b981;
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.2);
}

.status-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 0.72rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  padding: 0 0.65rem;
  height: 28px;
  border-radius: 9999px;
  line-height: 1;
  box-sizing: border-box;
}

.pill-success {
  background: rgba(16, 185, 129, 0.15);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.3);
}

.pill-warn {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
  border: 1px solid rgba(245, 158, 11, 0.3);
}

.pill-neutral {
  background: rgba(148, 163, 184, 0.1);
  color: #94a3b8;
  border: 1px solid rgba(148, 163, 184, 0.2);
}

[data-theme="light"] .pill-neutral {
  background: #f1f5f9;
  color: #475569;
  border: 1px solid #cbd5e1;
}

.auth-action-group {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.action-sub-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  padding: 0.25rem 0.75rem;
  height: 28px;
  border-radius: 9999px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-main);
  font-size: 0.75rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.action-sub-btn:hover {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.2);
  color: #ffffff;
  transform: translateY(-1px);
}

[data-theme="light"] .action-sub-btn:hover {
  background: rgba(0, 0, 0, 0.06);
  border-color: rgba(0, 0, 0, 0.2);
  color: #000000;
}

.notice-callout {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.85rem 1.25rem;
  background: rgba(245, 158, 11, 0.06);
  border-top: 1px solid rgba(245, 158, 11, 0.15);
  color: #f59e0b;
  font-size: 0.78rem;
  font-weight: 600;
}

[data-theme="light"] .notice-callout {
  background: #fffbeb;
  border-top-color: #fde68a;
  color: #b45309;
}

/* Forms */
.dock-form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  max-width: 540px;
}

.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.form-field label {
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--text-mute);
}

.dock-input {
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  padding: 0.55rem 0.85rem;
  border-radius: 8px;
  font-size: 0.84rem;
  outline: none;
  transition: all 0.15s ease;
}

.dock-input:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px var(--accent-soft);
}

.dock-btn-primary {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 1.25rem;
  background: var(--accent);
  color: #ffffff;
  border: none;
  border-radius: 8px;
  font-size: 0.82rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.dock-btn-primary:hover:not(:disabled) {
  opacity: 0.9;
  transform: translateY(-1px);
}

.dock-btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.form-footer {
  display: flex;
  align-items: center;
  gap: 1rem;
}

/* About tab */
.about-hero-card {
  padding: 1.5rem 1.75rem;
  border-radius: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border);
}

.about-meta-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1.5rem;
  flex-wrap: wrap;
}

.about-brand-group {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}

.about-brand-text {
  display: flex;
  flex-direction: column;
}

.about-title-row {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  line-height: 1;
}

.brand-logo-img {
  width: 48px;
  height: 48px;
  object-fit: contain;
  border-radius: 10px;
}

.about-brand-title {
  font-size: 1.35rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
  margin: 0;
}

.about-brand-desc {
  font-size: 0.78rem;
  color: var(--text-mute);
  margin: 0.15rem 0 0;
}

.version-tag {
  font-size: 0.72rem;
  font-family: var(--font-mono);
  font-weight: 800;
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.about-link-row {
  display: flex;
  gap: 0.5rem;
}

.link-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  padding: 0 0.85rem;
  height: 28px;
  border-radius: 9999px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 0.75rem;
  font-weight: 700;
  text-decoration: none;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.link-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
}

.mono-badge {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  font-weight: 700;
  padding: 0.2rem 0.55rem;
  border-radius: 6px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-main);
}

.embedded-manager-card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
  padding: 1.25rem;
}

.embedded-manager-card :deep(.page-hero),
.embedded-manager-card :deep(.page-metrics) {
  display: none !important;
}

.embedded-manager-card :deep(.page-view) {
  padding: 0 !important;
  max-width: none !important;
}

/* Quick Shortcuts Sidebar Card */
.shortcuts-card {
  margin-top: 1.25rem;
  padding: 0.85rem 0.95rem;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.shortcuts-card-title {
  font-size: 0.64rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--text-mute);
}

.shortcut-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.76rem;
  color: var(--text-dim);
}

.shortcut-kbd {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.14rem 0.42rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

@media (max-width: 900px) {
  .shortcuts-card {
    display: none;
  }
}

.config-block-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.config-kicker-tag {
  font-size: 0.68rem;
  color: var(--text-mute);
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

/* About Telemetry 4-Column Strip */
.telemetry-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border-bottom: 1px solid var(--border);
}

.telemetry-cell {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  padding: 0.9rem 1.15rem;
  border-right: 1px solid var(--border);
}

.telemetry-cell:last-child {
  border-right: none;
}

.telemetry-lbl {
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.07em;
  color: var(--text-mute);
}

.telemetry-val {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--text-main);
}

.telemetry-val.accent {
  color: #38bdf8;
}

.telemetry-val.success {
  color: #10b981;
}

@media (max-width: 720px) {
  .telemetry-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .telemetry-cell {
    border-bottom: 1px solid var(--border);
  }
}

.db-usage-track {
  margin-top: 0.5rem;
  height: 4px;
  width: 100%;
  max-width: 340px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.16);
  overflow: hidden;
}

.db-usage-fill {
  height: 100%;
  border-radius: 999px;
  background: #10b981;
  transition: width 0.3s ease;
}

.storage-panel-header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
}

.storage-header-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-shrink: 0;
}

.btn-secondary-sm,
.btn-danger-sm {
  padding: 0.42rem 0.78rem;
  border-radius: 8px;
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid var(--border);
  transition: all 0.15s ease;
}

.btn-secondary-sm {
  background: var(--bg-input);
  color: var(--text-main);
}

.btn-secondary-sm:hover:not(:disabled) {
  border-color: var(--accent, #38bdf8);
}

.btn-danger-sm {
  background: rgba(239, 68, 68, 0.12);
  border-color: rgba(239, 68, 68, 0.35);
  color: #ef4444;
}

[data-theme="light"] .btn-danger-sm {
  background: rgba(220, 38, 38, 0.08);
  border-color: rgba(220, 38, 38, 0.35);
  color: #dc2626;
}

.btn-danger-sm:hover:not(:disabled) {
  background: rgba(239, 68, 68, 0.24);
}

.btn-secondary-sm:disabled,
.btn-danger-sm:disabled {
  opacity: 0.32;
  filter: grayscale(1);
  border-style: dashed;
  cursor: not-allowed;
}

.storage-alert {
  padding: 0.65rem 0.9rem;
  border-radius: 8px;
  font-size: 0.8rem;
  margin-bottom: 1rem;
}

.storage-alert.error {
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #fca5a5;
}

.storage-alert.success {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.3);
  color: #6ee7b7;
}

.storage-loading {
  padding: 1.5rem;
  text-align: center;
  color: var(--text-mute);
  font-size: 0.84rem;
}

.storage-summary-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
  margin-bottom: 1rem;
}

.storage-stat-card {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0.85rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.storage-stat-label {
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
}

.storage-stat-val {
  font-size: 1.15rem;
  font-weight: 700;
  color: var(--text-main);
}

.storage-stat-val.accent {
  color: #34d399;
}

.storage-rows {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.storage-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.8rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.storage-row-info {
  flex: 1;
  min-width: 0;
}

.storage-row-title {
  font-size: 0.86rem;
  font-weight: 600;
  color: var(--text-main);
}

.storage-row-meta {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.storage-row-metrics {
  text-align: right;
}

.storage-row-size {
  font-size: 0.84rem;
  font-weight: 700;
  color: var(--text-main);
}

.storage-row-reclaim {
  font-size: 0.7rem;
  color: var(--text-mute);
}

.storage-breakdown-bar {
  display: flex;
  height: 8px;
  border-radius: 999px;
  overflow: hidden;
  background: rgba(148, 163, 184, 0.14);
  margin-bottom: 1rem;
  gap: 2px;
}

.storage-breakdown-seg {
  height: 100%;
  transition: width 0.3s ease;
}

.seg-images {
  background: #38bdf8;
}

.seg-containers {
  background: #a78bfa;
}

.seg-volumes {
  background: #34d399;
}

.seg-build_cache {
  background: #fbbf24;
}

.storage-check-wrap {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}

.storage-check-wrap input[type='checkbox']:disabled {
  opacity: 0.28;
  cursor: not-allowed;
}

.storage-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.storage-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}

.storage-modal {
  width: 100%;
  max-width: 420px;
  background: var(--bg-card, #11151c);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 1.25rem;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.5);
}

.storage-modal h3 {
  margin: 0 0 0.5rem;
  font-size: 1rem;
  color: var(--text-main);
}

.storage-modal-desc {
  margin: 0 0 1.1rem;
  font-size: 0.84rem;
  line-height: 1.45;
  color: var(--text-mute);
}

.storage-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}

.storage-presets-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 1rem;
  padding: 0.7rem 0.9rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.storage-option-toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.78rem;
  color: var(--text-main);
  cursor: pointer;
}

.storage-option-toggle input[type='checkbox'] {
  accent-color: var(--accent, #38bdf8);
  cursor: pointer;
}

.storage-preset-btns {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}

.storage-history-card {
  margin-top: 1rem;
  padding: 0.75rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.storage-history-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  margin-bottom: 0.5rem;
}

.storage-history-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.32rem 0;
  font-size: 0.74rem;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.storage-history-target {
  color: var(--text-main);
  flex: 1;
}

.storage-history-reclaimed {
  color: #34d399;
  font-weight: 600;
}

.storage-history-time {
  color: var(--text-mute);
}

.explorer-card {
  margin-top: 1rem;
  padding: 0.85rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.explorer-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.65rem;
  margin-bottom: 0.75rem;
}

.explorer-tabs {
  display: flex;
  gap: 0.35rem;
}

.explorer-tab-btn {
  padding: 0.35rem 0.65rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-mute);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
}

.explorer-tab-btn.active {
  background: rgba(56, 189, 248, 0.14);
  border-color: var(--accent, #38bdf8);
  color: var(--text-main);
}

.explorer-search {
  padding: 0.35rem 0.65rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-card, #11151c);
  color: var(--text-main);
  font-size: 0.76rem;
  min-width: 180px;
}

.explorer-list {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
  height: 290px;
  overflow-y: auto;
}

.explorer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.55rem 0.7rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-card, #11151c);
}

.explorer-row-main {
  flex: 1;
  min-width: 0;
}

.explorer-row-title {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-main);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.explorer-row-sub {
  font-size: 0.68rem;
  color: var(--text-mute);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.explorer-row-size {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-main);
  flex-shrink: 0;
}

.ver-pill,
.ver-pill-update {
  display: inline-flex;
  align-items: center;
  padding: 0.28rem 0.65rem;
  border-radius: 6px;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.ver-pill {
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
}

.ver-pill-update {
  background: rgba(245, 158, 11, 0.14);
  border: 1px solid rgba(245, 158, 11, 0.45);
  color: #fb923c;
}

.btn-self-update {
  padding: 0.32rem 0.75rem;
  border-radius: 7px;
  border: 1px solid rgba(245, 158, 11, 0.45);
  background: rgba(245, 158, 11, 0.18);
  color: #fbbf24;
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn-self-update:hover:not(:disabled) {
  background: rgba(245, 158, 11, 0.28);
}

.btn-self-update:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
