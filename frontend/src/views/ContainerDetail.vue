<template>
  <div class="inspect-view animate-fade-in" :class="{ 'is-fullscreen': isFullscreen }">
    <div v-if="loading && !container" class="inspect-loading">
      <div class="shimmer-block"></div>
      <div class="shimmer-block wide"></div>
    </div>

    <template v-else-if="container">
      <div class="inspect-top-nav">
        <button
          type="button"
          class="back-pill-btn"
          @click="goBack"
          title="Back to containers"
        >
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.5">
            <path d="M19 12H5M12 19l-7-7 7-7"></path>
          </svg>
          <span>Back to Containers</span>
        </button>
      </div>

      <!-- Hero Card: Container Identity, Actions & Section Tabs -->
      <header class="card inspect-hero-card">
        <div class="hero-top-row">
          <div class="hero-identity">
            <div class="hero-icon-tile" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.9">
                <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
                <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
                <line x1="12" y1="22.08" x2="12" y2="12"></line>
              </svg>
            </div>
            <div class="hero-meta">
              <div class="hero-title-line">
                <h1 class="container-name">{{ container.name }}</h1>
                <span
                  class="hero-pill"
                  :class="container.state === 'running' ? 'state-running' : 'state-stopped'"
                >
                  <span class="pill-dot"></span>
                  {{ (container.state || 'stopped').toUpperCase() }}
                </span>
                <span
                  v-if="healthStatus"
                  class="hero-pill"
                  :class="`health-${healthStatus}`"
                >
                  <span class="pill-dot"></span>
                  {{ healthStatus.toUpperCase() }}
                </span>
                <span
                  v-if="updateStatus && updateStatus.status !== 'unchecked'"
                  class="hero-pill clickable-pill"
                  :class="updateBadgeClass"
                  @click="activeTab = 'updates'"
                  title="View image update details"
                >
                  {{ updateBadgeLabel }}
                </span>
              </div>

              <div class="hero-sub-line mono">
                <button
                  type="button"
                  class="meta-copy-chip"
                  @click="copyText(container.image, 'Image')"
                  title="Copy image reference"
                >
                  <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                    <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                    <polyline points="2 17 12 22 22 17"></polyline>
                    <polyline points="2 12 12 17 22 12"></polyline>
                  </svg>
                  <span>{{ container.image }}</span>
                  <svg class="copy-mini-ic" viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
                <span class="meta-dot">·</span>
                <button
                  type="button"
                  class="meta-copy-chip"
                  @click="copyText(container.id, 'Container ID')"
                  title="Copy full container ID"
                >
                  <span>{{ container.id.substring(0, 12) }}</span>
                  <svg class="copy-mini-ic" viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>

              <div v-if="composeSummary" class="hero-compose-line mono">
                <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="18" cy="18" r="3"></circle>
                  <circle cx="6" cy="6" r="3"></circle>
                  <path d="M6 21V9a9 9 0 0 0 9 9"></path>
                </svg>
                <span>Compose: {{ composeSummary }}</span>
              </div>
            </div>
          </div>

          <div class="hero-actions-col">
            <div class="actions-cluster-row">
              <button
                type="button"
                class="action-btn update-btn"
                :class="{ 'has-update': updateStatus?.update_available }"
                :disabled="checkingUpdate"
                @click="checkImageUpdate(false)"
                title="Check if a newer image digest is available in the registry"
              >
                <svg
                  viewBox="0 0 24 24"
                  width="14"
                  height="14"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.2"
                  :class="{ 'spin-icon': checkingUpdate }"
                >
                  <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
                  <polyline points="7 10 12 15 17 10"></polyline>
                  <line x1="12" y1="15" x2="12" y2="3"></line>
                </svg>
                <span>{{ checkingUpdate ? 'Checking...' : 'Check Update' }}</span>
              </button>

              <div class="action-segment-group">
                <button
                  type="button"
                  class="seg-btn logs-btn"
                  @click="handleContainerLogs"
                  title="View Logs"
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                    <polyline points="14 2 14 8 20 8"></polyline>
                    <line x1="8" y1="13" x2="16" y2="13"></line>
                    <line x1="8" y1="17" x2="12" y2="17"></line>
                  </svg>
                  <span>Logs</span>
                </button>
                <button
                  type="button"
                  class="seg-btn metrics-btn"
                  @click="goToMetrics"
                  title="Container Metrics & History"
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                    <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
                  </svg>
                  <span>Metrics</span>
                </button>
                <button
                  v-if="userCanShell(sharedState.currentUser) && container.state === 'running'"
                  type="button"
                  class="seg-btn shell-btn"
                  @click="goToShell(container.id)"
                  title="Terminal Shell"
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                    <polyline points="4 17 10 11 4 5"></polyline>
                    <line x1="12" y1="19" x2="20" y2="19"></line>
                  </svg>
                  <span>Shell</span>
                </button>
              </div>
            </div>

            <div class="actions-cluster-row" v-if="userCanStart(sharedState.currentUser) || userCanStop(sharedState.currentUser) || userCanRestart(sharedState.currentUser) || userCanDelete(sharedState.currentUser)">
              <div class="action-segment-group">
                <button
                  v-if="userCanStart(sharedState.currentUser) && container.state !== 'running'"
                  type="button"
                  class="seg-btn start-btn"
                  @click="triggerConfirm(container.id, 'start')"
                  title="Start Container"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                    <polygon points="5 3 19 12 5 21 5 3"></polygon>
                  </svg>
                  <span>Start</span>
                </button>
                <button
                  v-if="userCanStop(sharedState.currentUser) && container.state === 'running'"
                  type="button"
                  class="seg-btn stop-btn"
                  @click="triggerConfirm(container.id, 'stop')"
                  title="Stop Container"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                    <rect x="5" y="5" width="14" height="14" rx="2" ry="2"></rect>
                  </svg>
                  <span>Stop</span>
                </button>
                <button
                  v-if="userCanRestart(sharedState.currentUser)"
                  type="button"
                  class="seg-btn restart-btn"
                  @click="triggerConfirm(container.id, 'restart')"
                  title="Restart Container"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                    <polyline points="23 4 23 10 17 10"></polyline>
                    <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                  </svg>
                  <span>Restart</span>
                </button>
                <button
                  v-if="userCanDelete(sharedState.currentUser)"
                  type="button"
                  class="seg-btn delete-btn"
                  @click="triggerConfirm(container.id, 'remove')"
                  title="Delete Container"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                    <polyline points="3 6 5 6 21 6"></polyline>
                    <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                  </svg>
                  <span>Delete</span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Section Navigation Tabs -->
        <nav class="inspect-tabs-bar" aria-label="Container inspection sections">
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'all' }"
            @click="activeTab = 'all'"
          >
            <span>All Details</span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'overview' }"
            @click="activeTab = 'overview'"
          >
            <span>Overview</span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'updates' }"
            @click="activeTab = 'updates'"
          >
            <span>Image &amp; Updates</span>
            <span
              v-if="updateStatus && updateStatus.status !== 'unchecked'"
              class="tab-status-dot"
              :class="updateStatus.update_available ? 'dot-warn' : updateStatus.status === 'up_to_date' ? 'dot-ok' : 'dot-muted'"
            ></span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'network' }"
            @click="activeTab = 'network'"
          >
            <span>Ports &amp; Networks</span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'mounts' }"
            @click="activeTab = 'mounts'"
          >
            <span>Mounts</span>
            <span class="tab-count">{{ mountsList.length }}</span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'labels' }"
            @click="activeTab = 'labels'"
          >
            <span>Labels</span>
            <span class="tab-count">{{ labelItems.length }}</span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'env' }"
            @click="activeTab = 'env'"
          >
            <span>Environment</span>
            <span class="tab-count">{{ envItems.length }}</span>
          </button>
          <button
            type="button"
            class="inspect-tab"
            :class="{ active: activeTab === 'processes' }"
            @click="activeTab = 'processes'; loadContainerTop()"
          >
            <span>Processes</span>
            <span v-if="topProcesses.length" class="tab-count">{{ topProcesses.length }}</span>
          </button>
        </nav>
      </header>

      <!-- SECTION: PROCESSES (docker top) -->
      <section v-if="activeTab === 'all' || activeTab === 'processes'" class="inspect-section">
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

      <!-- SECTION: OVERVIEW -->
      <section v-if="activeTab === 'all' || activeTab === 'overview'" class="inspect-section">
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <svg class="sec-ic sec-ic-blue" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="4" y1="21" x2="4" y2="14"></line>
                <line x1="4" y1="10" x2="4" y2="3"></line>
                <line x1="12" y1="21" x2="12" y2="12"></line>
                <line x1="12" y1="8" x2="12" y2="3"></line>
                <line x1="20" y1="21" x2="20" y2="16"></line>
                <line x1="20" y1="12" x2="20" y2="3"></line>
                <line x1="1" y1="14" x2="7" y2="14"></line>
                <line x1="9" y1="8" x2="15" y2="8"></line>
                <line x1="17" y1="16" x2="23" y2="16"></line>
              </svg>
              <span class="section-card-title">OVERVIEW</span>
            </div>
            <span class="section-card-sub mono">Runtime Specification</span>
          </div>

          <div class="overview-card-body">
            <div class="overview-grid">
              <div class="overview-cell">
                <span class="cell-label">Started</span>
                <span class="cell-value">{{ overviewData.startedAgo }}</span>
              </div>
              <div class="overview-cell">
                <span class="cell-label">Created</span>
                <span class="cell-value">{{ overviewData.createdAgo }}</span>
              </div>
              <div class="overview-cell">
                <span class="cell-label">ID</span>
                <button
                  type="button"
                  class="cell-value mono clickable-id-btn"
                  @click="copyText(container.id, 'Container ID')"
                  title="Click to copy full container ID"
                >
                  <span>{{ container.id.substring(0, 12) }}</span>
                  <svg class="copy-mini-ic" viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>
              <div class="overview-cell">
                <span class="cell-label">Restart policy</span>
                <span class="cell-value mono">{{ overviewData.restartPolicy }}</span>
              </div>
              <div class="overview-cell">
                <span class="cell-label">Memory limit</span>
                <span class="cell-value mono">{{ overviewData.memoryLimit }}</span>
              </div>
              <div class="overview-cell">
                <span class="cell-label">CPU limit</span>
                <span class="cell-value mono">{{ overviewData.cpuLimit }}</span>
              </div>
            </div>

            <div class="command-block">
              <div class="command-head-row">
                <span class="command-label">&gt;_ Command</span>
                <button
                  type="button"
                  class="inline-copy-btn"
                  @click="copyText(overviewData.command, 'Command')"
                  title="Copy command"
                >
                  <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                  <span>Copy</span>
                </button>
              </div>
              <div class="command-box mono">
                <span class="cmd-prompt">$</span>
                <code>{{ overviewData.command }}</code>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- SECTION: IMAGE & UPDATES -->
      <section v-if="activeTab === 'all' || activeTab === 'updates'" class="inspect-section">
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <svg class="sec-ic sec-ic-amber" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
                <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
                <line x1="12" y1="22.08" x2="12" y2="12"></line>
              </svg>
              <span class="section-card-title">IMAGE &amp; UPDATES</span>
            </div>
            <span class="section-card-sub sub-amber mono">Registry Digest Check</span>
          </div>

          <div class="update-card">
            <div class="update-top-row">
              <div class="update-title-side">
                <span class="update-image-ref mono">{{ updateStatus?.image || container.image }}</span>
                <span class="update-status-pill" :class="updateBadgeClass">
                  {{ updateBadgeLabel }}
                </span>
                <span v-if="updateStatus?.checked_at" class="update-checked-meta">
                  Checked {{ formatTimeAgo(updateStatus.checked_at) }}{{ updateStatus.cached ? ' · cached' : '' }}
                </span>
              </div>
              <div class="update-actions-side">
                <button
                  type="button"
                  class="update-inline-btn"
                  :disabled="checkingUpdate"
                  @click="checkImageUpdate(Boolean(updateStatus && updateStatus.status !== 'unchecked'))"
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="13"
                    height="13"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.4"
                    :class="{ 'spin-icon': checkingUpdate }"
                  >
                    <polyline points="23 4 23 10 17 10"></polyline>
                    <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                  </svg>
                  <span>
                    {{
                      checkingUpdate
                        ? 'Checking...'
                        : updateStatus && updateStatus.status !== 'unchecked'
                          ? 'Recheck'
                          : 'Check Update'
                    }}
                  </span>
                </button>
                <button
                  v-if="updateStatus && updateStatus.update_available"
                  type="button"
                  class="btn-pull-update"
                  :disabled="pullingImage || recreatingContainer"
                  @click="pullContainerUpdate"
                >
                  {{ pullingImage ? 'Pulling...' : 'Pull Image' }}
                </button>
                <button
                  v-if="imagePulled"
                  type="button"
                  class="btn-recreate"
                  :disabled="pullingImage || recreatingContainer"
                  @click="recreateContainer"
                >
                  {{ recreatingContainer ? 'Recreating...' : 'Recreate' }}
                </button>
              </div>
              <div v-if="pullImageMsg" class="pull-msg success">{{ pullImageMsg }}</div>
              <div v-if="pullImageError" class="pull-msg error">{{ pullImageError }}</div>
            </div>

            <p v-if="updateStatus?.error" class="update-message is-error">
              {{ updateStatus.error }}
            </p>
            <p v-else-if="updateStatus?.message" class="update-message">
              {{ updateStatus.message }}
            </p>
            <p v-else class="update-message">
              Run an on-demand check against the container registry to see if a newer image digest is available.
            </p>

            <div
              v-if="updateStatus && updateStatus.status !== 'unchecked' && (updateStatus.local_digest || updateStatus.remote_digest)"
              class="digest-compare-grid"
            >
              <div class="digest-cell">
                <div class="digest-cell-main">
                  <span class="cell-label">Running Digest</span>
                  <span
                    v-if="updateStatus.local_digest"
                    class="digest-val mono"
                    :title="updateStatus.local_digest"
                  >
                    {{ formatShortDigest(updateStatus.local_digest) }}
                  </span>
                  <span v-else class="digest-na mono">Unavailable</span>
                </div>
                <button
                  v-if="updateStatus.local_digest"
                  type="button"
                  class="row-copy-icon-btn"
                  @click="copyText(updateStatus.local_digest, 'Running digest')"
                  title="Copy running digest"
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>

              <div class="digest-cell" :class="{ 'is-newer-box': updateStatus.update_available }">
                <div class="digest-cell-main">
                  <span class="cell-label">Registry Digest</span>
                  <span
                    v-if="updateStatus.remote_digest"
                    class="digest-val mono"
                    :class="{ 'is-newer': updateStatus.update_available }"
                    :title="updateStatus.remote_digest"
                  >
                    {{ formatShortDigest(updateStatus.remote_digest) }}
                  </span>
                  <span v-else class="digest-na mono">Unavailable</span>
                </div>
                <button
                  v-if="updateStatus.remote_digest"
                  type="button"
                  class="row-copy-icon-btn"
                  @click="copyText(updateStatus.remote_digest, 'Registry digest')"
                  title="Copy registry digest"
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>
            </div>

            <div v-if="updateStatus?.update_available && updateStatus?.pull_command" class="pull-cmd-wrap">
              <span class="command-label">Update Command</span>
              <div class="pull-cmd-box mono">
                <div class="pull-cmd-text">
                  <span class="cmd-prompt">$</span>
                  <code>{{ updateStatus.pull_command }}</code>
                </div>
                <button
                  type="button"
                  class="copy-cmd-btn"
                  @click="copyText(updateStatus.pull_command, 'Pull command')"
                  title="Copy pull command"
                >
                  <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                  <span>Copy</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- SECTION: PORTS & NETWORKS (2-Column Grid) -->
      <section v-if="activeTab === 'all' || activeTab === 'network'" class="inspect-section ports-networks-grid">
        <!-- PORTS -->
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <svg class="sec-ic sec-ic-green" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M12 2v6"></path>
                <path d="M8 6h8"></path>
                <rect x="6" y="8" width="12" height="8" rx="2"></rect>
                <path d="M12 16v6"></path>
              </svg>
              <span class="section-card-title">PORTS</span>
            </div>
            <span class="section-card-sub mono">
              {{ portsItems.length }} Binding{{ portsItems.length === 1 ? '' : 's' }}
            </span>
          </div>

          <div class="ports-card">
            <div v-if="portsItems.length > 0" class="ports-list mono">
              <div v-for="port in portsItems" :key="port.id" class="port-binding-row">
                <div class="port-binding-left">
                  <span
                    v-if="port.family"
                    class="ip-family-pill"
                    :class="port.family === 'IPv6' ? 'is-v6' : 'is-v4'"
                  >
                    {{ port.family }}
                  </span>
                  <span v-if="port.hostPort" class="port-host">{{ port.hostPort }}</span>
                  <span v-if="port.hostPort" class="port-arrow">→</span>
                  <span class="port-target">{{ port.containerPort }}</span>
                </div>
                <button
                  type="button"
                  class="row-copy-icon-btn"
                  @click="copyText(port.copyValue, 'Port mapping')"
                  title="Copy port mapping"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>
            </div>
            <div v-else class="empty-field-text mono">
              No published ports
            </div>
          </div>
        </div>

        <!-- NETWORKS -->
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <svg class="sec-ic sec-ic-blue" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="2" y="3" width="6" height="6" rx="1"></rect>
                <rect x="16" y="3" width="6" height="6" rx="1"></rect>
                <rect x="9" y="15" width="6" height="6" rx="1"></rect>
                <path d="M5 9v3h14V9"></path>
                <line x1="12" y1="12" x2="12" y2="15"></line>
              </svg>
              <span class="section-card-title">NETWORKS</span>
            </div>
            <span class="section-card-sub mono">
              {{ networksList.length }} Attached
            </span>
          </div>

          <div v-if="networksList.length > 0" class="networks-card">
            <div
              v-for="net in networksList"
              :key="net.name"
              class="network-row-group"
            >
              <div class="network-header" @click="toggleNetwork(net.name)">
                <div class="net-title-side">
                  <svg
                    class="chevron-icon"
                    :class="{ open: isNetworkExpanded(net.name) }"
                    viewBox="0 0 24 24"
                    width="14"
                    height="14"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="3"
                  >
                    <polyline points="6 9 12 15 18 9"></polyline>
                  </svg>
                  <span class="net-name">{{ net.name }}</span>
                  <span class="net-driver-pill mono">{{ net.driver }}</span>
                </div>
                <div class="net-ip-side mono">
                  <button
                    v-if="net.ip"
                    type="button"
                    class="net-ip-copy-btn"
                    @click.stop="copyText(net.ip, 'IP Address')"
                    title="Copy container IP"
                  >
                    <span>{{ net.ip }}</span>
                    <svg class="copy-mini-ic" viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                      <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                    </svg>
                  </button>
                  <span v-else>—</span>
                </div>
              </div>

              <div v-if="isNetworkExpanded(net.name)" class="network-body">
                <div class="net-grid">
                  <div class="net-cell">
                    <span class="cell-label">Subnet</span>
                    <span class="cell-value mono">{{ net.subnet || "—" }}</span>
                  </div>
                  <div class="net-cell">
                    <span class="cell-label">Gateway</span>
                    <span class="cell-value mono">{{ net.gateway || "—" }}</span>
                  </div>
                  <div class="net-cell" v-if="net.ipCount">
                    <span class="cell-label">IPs in use</span>
                    <span class="cell-value mono net-ip-usage">{{ net.ipCount }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
          <div v-else class="empty-field-text mono">
            No attached networks
          </div>
        </div>
      </section>

      <!-- SECTION: MOUNTS -->
      <section v-if="activeTab === 'all' || activeTab === 'mounts'" class="inspect-section">
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <svg class="sec-ic sec-ic-purple" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
              </svg>
              <span class="section-card-title">MOUNTS</span>
              <span class="section-count-badge mono">{{ mountsList.length }}</span>
            </div>
            <span class="section-card-sub mono">Volumes &amp; Bind Paths</span>
          </div>

          <div v-if="mountsList.length > 0" class="mounts-table">
            <div
              v-for="(m, idx) in mountsList"
              :key="'mount-' + idx"
              class="mount-row"
            >
              <div class="mount-main">
                <div class="mount-path-row">
                  <span class="row-dot dot-purple"></span>
                  <span class="mount-dest mono">{{ m.destination }}</span>
                  <span v-if="m.type" class="mount-type-tag mono" :class="`type-${m.type}`">{{ m.type }}</span>
                  <span v-if="m.mode" class="mount-mode-tag mono" :class="m.mode === 'ro' ? 'mode-ro' : 'mode-rw'">{{ m.mode }}</span>
                  <span v-if="m.driver" class="mount-driver-tag mono">{{ m.driver }}</span>
                </div>
                <div class="mount-source-row mono" v-if="m.source">
                  <span class="source-label">Source:</span>
                  <span class="source-val">{{ m.source }}</span>
                </div>
              </div>
              <button
                type="button"
                class="row-copy-icon-btn"
                @click="copyText(m.source ? `${m.source}:${m.destination}` : m.destination, 'Mount')"
                title="Copy mount specification"
              >
                <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                  <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                  <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                </svg>
              </button>
            </div>
          </div>
          <div v-else class="empty-field-text mono">
            No volume or bind mounts configured.
          </div>
        </div>
      </section>

      <!-- SECTION: LABELS -->
      <section v-if="activeTab === 'all' || activeTab === 'labels'" class="inspect-section">
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <svg class="sec-ic sec-ic-indigo" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"></path>
                <line x1="7" y1="7" x2="7.01" y2="7"></line>
              </svg>
              <span class="section-card-title">LABELS</span>
              <span class="section-count-badge mono">{{ labelItems.length }}</span>
              <span v-if="composeConfigFile" class="compose-file-hint mono">
                {{ composeConfigFile }}
              </span>
            </div>
            <div class="section-header-tools">
              <div class="mini-filter-box">
                <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                  <polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"></polygon>
                </svg>
                <input
                  v-model="labelSearch"
                  type="text"
                  class="mini-filter-input"
                  placeholder="Filter labels..."
                />
              </div>
            </div>
          </div>

          <div v-if="filteredLabelItems.length > 0" class="kv-table">
            <div
              v-for="item in filteredLabelItems"
              :key="item.key"
              class="kv-row"
            >
              <div class="kv-key-side">
                <span class="row-dot dot-indigo"></span>
                <span class="kv-key mono">{{ item.key }}</span>
              </div>
              <div class="kv-val-side">
                <span v-if="item.value === ''" class="empty-val-pill mono">(empty)</span>
                <span v-else class="kv-val mono" :title="item.value">{{ item.value }}</span>
                <button
                  type="button"
                  class="row-copy-icon-btn"
                  @click="copyText(`${item.key}=${item.value}`, 'Label')"
                  title="Copy label"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>
            </div>
          </div>
          <div v-else class="empty-field-text mono">
            {{ labelItems.length ? 'No matching labels found.' : 'No labels configured.' }}
          </div>
        </div>
      </section>

      <!-- SECTION: ENVIRONMENT -->
      <section v-if="activeTab === 'all' || activeTab === 'env'" class="inspect-section">
        <div class="card section-card">
          <div class="section-card-header">
            <div class="section-title-left">
              <span class="sec-braces mono">{}</span>
              <span class="section-card-title">ENVIRONMENT</span>
              <span class="section-count-badge mono">{{ envItems.length }}</span>
            </div>
            <div class="section-header-tools">
              <button
                type="button"
                class="mask-toggle-btn"
                :class="{ active: maskHashes }"
                @click="maskHashes = !maskHashes"
                title="Mask or reveal keys and hashes"
              >
                <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24"></path>
                  <line x1="1" y1="1" x2="23" y2="23"></line>
                </svg>
                <span>{{ maskHashes ? 'Show Hashes' : 'Mask Hashes' }}</span>
              </button>
              <div class="mini-filter-box">
                <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="8"></circle>
                  <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
                </svg>
                <input
                  v-model="envSearch"
                  type="text"
                  class="mini-filter-input"
                  placeholder="Filter environment..."
                />
              </div>
            </div>
          </div>

          <div v-if="filteredEnvItems.length > 0" class="kv-table">
            <div
              v-for="item in filteredEnvItems"
              :key="item.key"
              class="kv-row"
            >
              <div class="kv-key-side">
                <span class="row-dot" :class="item.isSensitive ? 'dot-amber' : 'dot-green'"></span>
                <span class="kv-key mono">{{ item.key }}</span>
                <span v-if="item.isSensitive" class="sha-key-badge mono">SHA/KEY</span>
              </div>
              <div class="kv-val-side">
                <span
                  class="kv-val mono"
                  :class="{ 'is-masked': item.value === '••••••••••••' || (maskHashes && item.isSensitive) }"
                  :title="maskHashes && item.isSensitive ? 'Masked' : item.value"
                >
                  {{ maskHashes && item.isSensitive ? '••••••••••••••••' : item.value }}
                </span>
                <button
                  type="button"
                  class="row-copy-icon-btn"
                  @click="copyText(`${item.key}=${item.value}`, 'Environment variable')"
                  title="Copy variable"
                >
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                  </svg>
                </button>
              </div>
            </div>
          </div>
          <div v-else class="empty-field-text mono">
            {{ envItems.length ? 'No matching environment variables found.' : 'No environment variables configured.' }}
          </div>
        </div>
        <p v-if="hasMaskedEnv" class="env-disclaimer">
          Environment variables are hidden. Reading them requires shell access.
        </p>
      </section>
    </template>

    <div v-else class="inspect-empty">
      <h2>Container not found</h2>
      <p>This container may have been removed or you do not have permission to inspect it.</p>
      <router-link to="/containers" class="back-btn">Back to containers</router-link>
    </div>

    <!-- Confirm Action Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div
          v-if="showConfirm"
          class="modal-overlay"
          @click.self="closeConfirm"
        >
          <div
            class="modal-content shadow-2xl"
            :class="{ 'modal-content-working': actionPending }"
            :aria-busy="actionPending"
          >
            <div :class="['modal-icon', actionClass]">
              <svg v-if="pendingAction === 'start'" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polygon points="5 3 19 12 5 21 5 3"></polygon>
              </svg>
              <svg v-else-if="pendingAction === 'stop'" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
                <rect x="5" y="5" width="14" height="14" rx="2" ry="2"></rect>
              </svg>
              <svg v-else-if="pendingAction === 'restart'" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="23 4 23 10 17 10"></polyline>
                <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
              </svg>
              <svg v-else viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="3 6 5 6 21 6"></polyline>
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
              </svg>
            </div>
            <div class="modal-text-center">
              <h3>Confirm {{ pendingAction }}</h3>
              <p>Are you sure you want to <strong>{{ pendingAction }}</strong> this container?</p>
            </div>
            <div class="modal-actions">
              <button
                type="button"
                class="modal-btn cancel"
                :disabled="actionPending"
                @click="closeConfirm"
              >
                Cancel
              </button>
              <button
                type="button"
                :class="['modal-btn confirm', actionClass, { 'is-working': actionPending }]"
                :disabled="actionPending"
                @click="confirmAction"
              >
                {{ actionPending ? `Working...` : `Confirm ${pendingAction}` }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useContainers } from "../composables/useContainers";
import { logsRouteForContainer } from "../utils/logRoutes";
import { apiFetch } from "../utils/apiFetch";
import { secureStorage } from "../utils/storage";
import {
  sharedState,
  showToast,
  userCanStart,
  userCanStop,
  userCanRestart,
  userCanDelete,
  userCanShell,
} from "../utils/sharedState";

const route = useRoute();
const router = useRouter();
const containerId = computed(() => route.params.id);

const {
  containers,
  loading,
  fetchContainers,
  goToLogs,
  goToShell,
  showConfirm,
  pendingAction,
  actionPending,
  actionClass,
  triggerConfirm,
  closeConfirm,
  executeAction,
} = useContainers({ autoPoll: true });

const clockTick = ref(0);
let clockTickTimer = null;

const inspectData = ref(null);
const isFullscreen = ref(false);
const rawNetworks = ref([]);
const updateStatus = ref(null);
const checkingUpdate = ref(false);
const activeTab = ref("all");
const topTitles = ref([]);
const topProcesses = ref([]);
const topLoading = ref(false);
const healthStatus = computed(() => {
  const s = inspectData.value?.State?.Health?.Status || container.value?.health || "";
  return String(s).trim().toLowerCase();
});
const topError = ref("");
const pullingImage = ref(false);
const recreatingContainer = ref(false);
const imagePulled = ref(false);
const pullImageMsg = ref("");
const pullImageError = ref("");

async function recreateContainer() {
  const id = route.params.id;
  if (!id) return;
  recreatingContainer.value = true;
  pullImageMsg.value = "";
  pullImageError.value = "";
  try {
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/recreate`, {
      method: "POST",
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Recreate failed (${res.status})`);
    }
    const data = await res.json();
    if (data.new_id) {
      router.replace(`/containers/${encodeURIComponent(data.new_id)}`);
    }
    pullImageMsg.value = `Container ${data.name || ""} recreated successfully.`;
  } catch (e) {
    pullImageError.value = e?.message || "Failed to recreate container.";
  } finally {
    recreatingContainer.value = false;
  }
}

async function pullContainerUpdate() {
  const id = route.params.id;
  if (!id) return;
  pullingImage.value = true;
  pullImageMsg.value = "";
  pullImageError.value = "";
  try {
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/pull-update`, {
      method: "POST",
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Pull failed (${res.status})`);
    }
    const data = await res.json();
    imagePulled.value = true;
    pullImageMsg.value = `Pulled latest ${data.image || "image"}. Click Recreate to apply it.`;
  } catch (e) {
    pullImageError.value = e?.message || "Failed to pull image.";
  } finally {
    pullingImage.value = false;
  }
}

async function loadContainerTop() {
  if (container.value?.state !== "running") return;
  const id = route.params.id;
  if (!id) return;
  topLoading.value = true;
  topError.value = "";
  try {
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/top`);
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || `Failed to load processes (${res.status})`);
    }
    const data = await res.json();
    topTitles.value = Array.isArray(data.titles) ? data.titles : [];
    topProcesses.value = Array.isArray(data.processes) ? data.processes : [];
  } catch (e) {
    topError.value = e?.message || "Failed to load processes.";
  } finally {
    topLoading.value = false;
  }
}
const labelSearch = ref("");
const envSearch = ref("");
const maskHashes = ref(false);
const expandedNetworks = ref({});

function isNetworkExpanded(name) {
  return expandedNetworks.value[name] !== false;
}

function toggleNetwork(name) {
  expandedNetworks.value = {
    ...expandedNetworks.value,
    [name]: !isNetworkExpanded(name),
  };
}

const container = computed(() => {
  const id = containerId.value;
  if (!id) return null;
  return containers.value.find(
    (c) => c.id === id || c.id.startsWith(id) || id.startsWith(c.id)
  );
});

const handleContainerLogs = () => {
  if (!container.value) return;
  router.push(logsRouteForContainer(container.value));
};

const resolvedInspect = computed(() => {
  const data = inspectData.value;
  if (!data) return {};
  if (data.Container && typeof data.Container === "object") {
    return { ...data, ...data.Container };
  }
  return data;
});

const hasMaskedEnv = computed(() => {
  return envItems.value.some((item) => item.value === "••••••••••••");
});

const canShell = computed(() => {
  return userCanShell(sharedState.currentUser);
});

function formatTimeAgo(dateString) {
  void clockTick.value;
  if (!dateString || dateString === "0001-01-01T00:00:00Z") return "Never";
  const date = new Date(dateString);
  if (Number.isNaN(date.getTime())) return dateString;

  const seconds = Math.floor((Date.now() - date.getTime()) / 1000);
  if (seconds < 0) return "Just now";
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} minute${minutes === 1 ? "" : "s"} ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} hour${hours === 1 ? "" : "s"} ago`;
  const days = Math.floor(hours / 24);
  return `${days} day${days === 1 ? "" : "s"} ago`;
}

const overviewData = computed(() => {
  const cfg = resolvedInspect.value?.Config || {};
  const state = resolvedInspect.value?.State || {};
  const host = resolvedInspect.value?.HostConfig || {};

  let cmd = "-";
  if (Array.isArray(cfg.Cmd) && cfg.Cmd.length > 0) {
    cmd = cfg.Cmd.join(" ");
  } else if (typeof cfg.Cmd === "string") {
    cmd = cfg.Cmd;
  } else if (Array.isArray(cfg.Entrypoint) && cfg.Entrypoint.length > 0) {
    cmd = cfg.Entrypoint.join(" ");
  }

  // Memory Limit
  let memLimitStr = "Unlimited";
  const mem = host.Memory || 0;
  if (mem > 0) {
    const mb = mem / (1024 * 1024);
    memLimitStr = mb >= 1024 ? `${(mb / 1024).toFixed(1)} GB` : `${mb.toFixed(0)} MB`;
  }

  // CPU Limit
  let cpuLimitStr = "Unlimited";
  const nano = host.NanoCpus || 0;
  if (nano > 0) {
    const cpus = nano / 1e9;
    cpuLimitStr = `${cpus} CPU${cpus === 1 ? "" : "s"}`;
  }

  return {
    startedAgo: formatTimeAgo(state.StartedAt),
    createdAgo: formatTimeAgo(resolvedInspect.value?.Created || container.value?.created),
    restartPolicy: host.RestartPolicy?.Name || "no",
    memoryLimit: memLimitStr,
    cpuLimit: cpuLimitStr,
    command: cmd,
  };
});

const composeSummary = computed(() => {
  const labels = resolvedInspect.value?.Config?.Labels || {};
  const project = labels["com.docker.compose.project"];
  if (!project) return "";
  const version = labels["org.opencontainers.image.version"];
  const service = labels["com.docker.compose.service"];
  if (version) return `${project} (${version.startsWith("v") ? version : `v${version}`})`;
  if (service && service !== project) return `${project} (${service})`;
  return project;
});

const composeConfigFile = computed(() => {
  const labels = resolvedInspect.value?.Config?.Labels || {};
  const raw = labels["com.docker.compose.project.config_files"] || "";
  if (!raw) return "";
  const first = raw.split(",")[0].trim();
  const parts = first.split("/");
  return parts[parts.length - 1] || first;
});

const portsItems = computed(() => {
  const bindings = resolvedInspect.value?.NetworkSettings?.Ports || {};
  const list = [];
  for (const [containerPort, hostBindings] of Object.entries(bindings)) {
    if (!hostBindings || hostBindings.length === 0) {
      list.push({
        id: containerPort,
        family: "",
        hostPort: "",
        containerPort,
        copyValue: containerPort,
      });
      continue;
    }
    for (const binding of hostBindings) {
      const hostIp = binding.HostIp || "";
      const hostPort = binding.HostPort || "";
      const family = hostIp.includes(":") ? "IPv6" : "IPv4";
      list.push({
        id: `${family}-${hostIp}-${hostPort}-${containerPort}`,
        family,
        hostPort,
        containerPort,
        copyValue: hostPort ? `${hostPort}:${containerPort}` : containerPort,
      });
    }
  }
  return list.sort((a, b) => a.id.localeCompare(b.id));
});

const networksList = computed(() => {
  const netSettings = resolvedInspect.value?.NetworkSettings?.Networks || {};
  const result = [];

  for (const [name, net] of Object.entries(netSettings)) {
    const ip = net.IPAddress;
    const gateway = net.Gateway;
    const prefix = net.IPPrefixLen;
    let subnet = "";
    if (ip && prefix) {
      const parts = ip.split(".");
      if (prefix === 16 && parts.length === 4) {
        subnet = `${parts[0]}.${parts[1]}.0.0/16`;
      } else if (prefix === 24 && parts.length === 4) {
        subnet = `${parts[0]}.${parts[1]}.${parts[2]}.0/24`;
      } else {
        subnet = `${ip}/${prefix}`;
      }
    }

    let driver = net.Driver;
    if (!driver) {
      if (name === "bridge" || name === "host" || name === "none" || name === "macvlan" || name === "ipvlan") {
        driver = name;
      } else if (name.includes("overlay") || name === "ingress" || name.includes("swarm")) {
        driver = "overlay";
      } else {
        driver = "bridge";
      }
    }

    let ipCount = "";
    if (prefix === 16) {
      ipCount = "4 / 65,536";
    } else if (prefix === 24) {
      ipCount = "4 / 256";
    }

    result.push({
      name,
      driver,
      ip: ip || "",
      gateway: gateway || "",
      subnet: subnet || "",
      ipCount,
      expanded: true,
    });
  }

  return result;
});

const mountsList = computed(() => {
  const inspect = resolvedInspect.value || {};
  const mounts = inspect.Mounts || [];

  if (mounts.length > 0) {
    return mounts.map((m) => ({
      type: m.Type || (m.Name ? "volume" : "bind"),
      destination: m.Destination || m.Target || "",
      source: m.Source || m.Name || "",
      mode: m.Mode || (m.RW ? "rw" : "ro"),
      driver: m.Driver || "",
    }));
  }

  // Fallback to HostConfig.Binds if Mounts array is empty
  const binds = inspect.HostConfig?.Binds || [];
  if (Array.isArray(binds) && binds.length > 0) {
    return binds.map((b) => {
      const parts = String(b).split(":");
      return {
        type: parts[0]?.startsWith("/") ? "bind" : "volume",
        destination: parts[1] || parts[0],
        source: parts[0] || "",
        mode: parts[2] || "rw",
        driver: "",
      };
    });
  }

  return [];
});

const labelItems = computed(() => {
  const labels = resolvedInspect.value?.Config?.Labels || {};
  return Object.entries(labels)
    .map(([key, value]) => ({ key, value: String(value ?? "") }))
    .sort((a, b) => a.key.localeCompare(b.key));
});

const filteredLabelItems = computed(() => {
  const q = labelSearch.value.trim().toLowerCase();
  if (!q) return labelItems.value;
  return labelItems.value.filter(
    (item) => item.key.toLowerCase().includes(q) || item.value.toLowerCase().includes(q)
  );
});

const sensitiveKeyRe = /(key|token|secret|pass|pwd|auth|hash|sha256|sha512|digest|sig|private)/i;
const hexDigestRe = /^[a-f0-9]{32,}$/i;

function isSensitiveEnv(key, value) {
  return sensitiveKeyRe.test(key) || hexDigestRe.test(String(value || "").trim());
}

const envItems = computed(() => {
  const env = resolvedInspect.value?.Config?.Env || [];
  return env.map((line) => {
    const idx = line.indexOf("=");
    if (idx === -1) {
      return { key: line, value: "", isSensitive: isSensitiveEnv(line, "") };
    }
    const key = line.slice(0, idx);
    const value = line.slice(idx + 1);
    return { key, value, isSensitive: isSensitiveEnv(key, value) };
  });
});

const filteredEnvItems = computed(() => {
  const q = envSearch.value.trim().toLowerCase();
  if (!q) return envItems.value;
  return envItems.value.filter(
    (item) => item.key.toLowerCase().includes(q) || item.value.toLowerCase().includes(q)
  );
});

function toggleFullscreen() {
  isFullscreen.value = !isFullscreen.value;
}

function goBack() {
  router.push("/containers");
}

function goToMetrics() {
  if (!container.value?.id) return;
  router.push(`/containers/${encodeURIComponent(container.value.id)}/metrics`);
}

function handleKeydown(e) {
  if (e.key === "Escape") {
    if (isFullscreen.value) {
      isFullscreen.value = false;
    } else {
      goBack();
    }
  }
}

function copyText(text, label) {
  if (!navigator.clipboard?.writeText) {
    showToast("Copy Failed", "Clipboard is unavailable in this browser context", "error");
    return;
  }
  navigator.clipboard.writeText(text).then(() => {
    showToast("Copied", "Copied to clipboard", "info");
  }).catch(() => {
    showToast("Copy Failed", "Unable to write to clipboard", "error");
  });
}

const updateBadgeLabel = computed(() => {
  switch (updateStatus.value?.status) {
    case "update_available":
      return "Update Available";
    case "up_to_date":
      return "Up to Date";
    case "pinned":
      return "Pinned Digest";
    case "local_only":
      return "Local Image";
    case "error":
      return "Check Failed";
    case "unknown":
      return "Digest Unknown";
    default:
      return "Not Checked";
  }
});

const updateBadgeClass = computed(() => {
  switch (updateStatus.value?.status) {
    case "update_available":
      return "update-available";
    case "up_to_date":
      return "update-uptodate";
    case "pinned":
      return "update-pinned";
    case "error":
      return "update-error";
    default:
      return "update-muted";
  }
});

function formatShortDigest(digest) {
  if (!digest) return "";
  if (digest.startsWith("sha256:") && digest.length > 19) {
    return `${digest.slice(0, 19)}…`;
  }
  return digest.length > 22 ? `${digest.slice(0, 22)}…` : digest;
}

async function fetchCachedUpdateStatus() {
  try {
    const token = secureStorage.getItem("token");
    const res = await apiFetch(
      `/api/containers/${encodeURIComponent(containerId.value)}/update-status`,
      { headers: { Authorization: `Bearer ${token}` } }
    );
    if (res.ok) {
      updateStatus.value = await res.json();
    }
  } catch (err) {
    console.debug("Failed to load cached update status:", err);
  }
}

async function checkImageUpdate(force = false) {
  if (checkingUpdate.value || !containerId.value) return;
  checkingUpdate.value = true;
  try {
    const token = secureStorage.getItem("token");
    const suffix = force ? "?force=true" : "";
    const res = await apiFetch(
      `/api/containers/${encodeURIComponent(containerId.value)}/check-update${suffix}`,
      {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
      }
    );
    if (res.ok) {
      const data = await res.json();
      updateStatus.value = data;
      if (data.status === "update_available") {
        showToast("Update Available", `Newer digest found for ${data.image}.`, "warning");
      } else if (data.status === "up_to_date") {
        showToast("Up to Date", `${data.image} is running the latest digest.`, "success");
      } else if (data.status === "error") {
        showToast("Check Failed", data.error || "Could not contact image registry.", "error");
      }
    } else {
      const errBody = await res.json().catch(() => ({}));
      showToast("Error", errBody.error || "Failed to check image update.", "error");
    }
  } catch (err) {
    console.error("Image update check failed:", err);
    showToast("Error", "Failed to check container update.", "error");
  } finally {
    checkingUpdate.value = false;
  }
}

async function fetchInspect() {
  const id = containerId.value;
  if (!id) return;
  try {
    const token = secureStorage.getItem("token");
    const res = await apiFetch(`/api/containers/${encodeURIComponent(id)}/inspect`, {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok && containerId.value === id) {
      inspectData.value = await res.json();
    }
  } catch (err) {
    console.error("Inspect fetch failed", err);
  }
}

const confirmAction = async () => {
  const action = pendingAction.value;
  await executeAction();
  if (action === "remove") {
    router.push("/containers");
  } else {
    await fetchContainers();
    await fetchInspect();
    await fetchCachedUpdateStatus();
  }
};

watch(containerId, async (newId) => {
  if (!newId) return;
  inspectData.value = null;
  updateStatus.value = null;
  activeTab.value = "all";
  labelSearch.value = "";
  envSearch.value = "";
  expandedNetworks.value = {};
  await fetchContainers();
  await Promise.all([fetchInspect(), fetchCachedUpdateStatus()]);
});

onMounted(async () => {
  window.addEventListener("keydown", handleKeydown);
  clockTickTimer = setInterval(() => {
    clockTick.value++;
  }, 30000);
  await fetchContainers();
  await Promise.all([fetchInspect(), fetchCachedUpdateStatus()]);
});

onUnmounted(() => {
  if (clockTickTimer) {
    clearInterval(clockTickTimer);
    clockTickTimer = null;
  }
  window.removeEventListener("keydown", handleKeydown);
});
</script>

<style scoped>
.inspect-view {
  max-width: 1180px;
  margin: 0 auto;
  padding: 1.25rem 1.5rem 3rem;
  color: var(--text-main);
  font-family: var(--font-main);
  transition: all 0.2s ease;
}

.inspect-view.is-fullscreen {
  max-width: 100%;
  padding: 1.5rem 2rem 4rem;
}

/* Back Top Nav */
.inspect-top-nav {
  display: flex;
  align-items: center;
  margin-bottom: 0.9rem;
}

.back-pill-btn {
  background: transparent;
  border: 1px solid transparent;
  color: var(--text-dim);
  font-size: 0.82rem;
  font-weight: 600;
  padding: 0.35rem 0.6rem 0.35rem 0.25rem;
  border-radius: 8px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  transition: all 0.15s ease;
}

.back-pill-btn:hover {
  color: var(--text-main);
  background: var(--bg-subtle);
}

/* Hero Card */
.inspect-hero-card {
  margin-bottom: 1.25rem;
  border-radius: 12px;
}

.hero-top-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1.25rem;
  flex-wrap: wrap;
  padding: 1.25rem 1.4rem 1.15rem;
}

.hero-identity {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  min-width: 0;
  flex: 1;
}

.hero-icon-tile {
  width: 44px;
  height: 44px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: rgba(56, 189, 248, 0.08);
  border: 1px solid rgba(56, 189, 248, 0.22);
  color: #38bdf8;
}

.hero-meta {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}

.hero-title-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.55rem;
}

.container-name {
  font-size: 1.4rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
  margin: 0;
  line-height: 1.15;
}

.hero-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.18rem 0.6rem;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.03em;
  border-radius: 999px;
}

.hero-pill.clickable-pill {
  cursor: pointer;
}

.pill-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.state-running {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.32);
}

.state-stopped {
  background: var(--bg-subtle);
  color: var(--text-mute);
  border: 1px solid var(--border);
}

.hero-sub-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.35rem;
  font-size: 0.78rem;
  color: var(--text-dim);
}

.meta-copy-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.1rem 0.2rem;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: inherit;
  font-size: inherit;
  cursor: pointer;
  border-radius: 4px;
  transition: color 0.15s ease;
}

.meta-copy-chip:hover {
  color: var(--accent);
}

.copy-mini-ic {
  opacity: 0.65;
}

.meta-dot {
  color: var(--text-mute);
}

.hero-compose-line {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.76rem;
  color: var(--text-mute);
}

/* Action Clusters */
.hero-actions-col {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.5rem;
}

.actions-cluster-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.55rem;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.42rem;
  padding: 0.42rem 0.82rem;
  font-size: 0.78rem;
  font-weight: 700;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  cursor: pointer;
  transition: all 0.15s ease;
}

.action-btn.update-btn {
  background: rgba(245, 158, 11, 0.1);
  border-color: rgba(245, 158, 11, 0.35);
  color: #f59e0b;
}

.action-btn.update-btn:hover:not(:disabled) {
  background: rgba(245, 158, 11, 0.18);
  border-color: #f59e0b;
}

.action-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.action-segment-group {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  background: var(--bg-input);
}

.seg-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  padding: 0.42rem 0.78rem;
  border: none;
  border-right: 1px solid var(--border);
  background: transparent;
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}

.seg-btn:last-child {
  border-right: none;
}

.seg-btn:hover {
  background: var(--bg-subtle);
}

.seg-btn.logs-btn:hover { color: var(--accent); }
.seg-btn.metrics-btn:hover { color: var(--success); }
.seg-btn.shell-btn:hover { color: #a78bfa; }
.seg-btn.start-btn:hover { color: var(--success); }
.seg-btn.stop-btn:hover { color: var(--warning); }
.seg-btn.restart-btn:hover { color: #38bdf8; }
.seg-btn.delete-btn { color: #f87171; }
.seg-btn.delete-btn:hover { background: rgba(239, 68, 68, 0.12); color: #ef4444; }

.spin-icon {
  animation: spinRotate 0.9s linear infinite;
}

@keyframes spinRotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* Section Tabs Bar */
.inspect-tabs-bar {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0 1.25rem;
  border-top: 1px solid var(--border);
  overflow-x: auto;
  scrollbar-width: none;
}

.inspect-tabs-bar::-webkit-scrollbar {
  display: none;
}

.inspect-tab {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.72rem 0.85rem;
  border: none;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--text-dim);
  font-size: 0.8rem;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: color 0.15s ease, border-color 0.15s ease;
}

.inspect-tab:hover {
  color: var(--text-main);
}

.inspect-tab.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
}

.tab-count {
  font-family: var(--font-mono);
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.08rem 0.42rem;
  border-radius: 6px;
  background: var(--bg-subtle);
  color: var(--text-mute);
  border: 1px solid var(--border);
}

.tab-status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}
.tab-status-dot.dot-warn { background: #f59e0b; }
.tab-status-dot.dot-ok { background: #10b981; }
.tab-status-dot.dot-muted { background: #64748b; }

/* Modal styles */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(2, 6, 23, 0.65);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: 1rem;
}

.modal-content {
  width: min(400px, 100%);
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 20px 25px -5px var(--shadow);
}

.modal-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 1rem;
  background: var(--bg-input);
}

.modal-icon.success {
  color: var(--success);
}

.modal-icon.warning {
  color: var(--warning);
}

.modal-icon.error {
  color: var(--error);
}

.modal-text-center {
  text-align: center;
  margin-bottom: 1.25rem;
}

.modal-text-center h3 {
  font-size: 1.1rem;
  font-weight: 700;
  margin: 0 0 0.35rem;
  color: var(--text-main);
  text-transform: capitalize;
}

.modal-text-center p {
  font-size: 0.85rem;
  color: var(--text-dim);
  margin: 0;
}

.modal-actions {
  display: flex;
  gap: 0.65rem;
}

.modal-btn {
  flex: 1;
  padding: 0.65rem 1rem;
  border-radius: 8px;
  font-size: 0.85rem;
  font-weight: 700;
  cursor: pointer;
  border: 1px solid transparent;
  transition: all 0.15s ease;
}

.modal-btn.cancel {
  background: var(--bg-input);
  color: var(--text-main);
  border-color: var(--border);
}

.modal-btn.cancel:hover {
  background: var(--bg-subtle);
}

.modal-btn.confirm {
  color: #fff;
}

.modal-btn.confirm.success {
  background: var(--success);
}

.modal-btn.confirm.warning {
  background: var(--warning);
}

.modal-btn.confirm.error {
  background: var(--error);
}

/* Section Layout & Shared Card Headers */
.inspect-section {
  margin-bottom: 1.25rem;
}

.card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
}

.section-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  padding: 0.85rem 1.25rem;
  border-bottom: 1px solid var(--border);
  background: var(--bg-subtle);
}

.section-title-left {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
  flex-wrap: wrap;
}

.sec-ic { flex-shrink: 0; }
.sec-ic-blue { color: #38bdf8; }
.sec-ic-amber { color: #f59e0b; }
.sec-ic-green { color: #10b981; }
.sec-ic-purple { color: #a78bfa; }
.sec-ic-indigo { color: #818cf8; }

.sec-braces {
  font-size: 0.85rem;
  font-weight: 800;
  color: #10b981;
}

.section-card-title {
  font-size: 0.74rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--text-main);
  text-transform: uppercase;
}

.section-count-badge {
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.1rem 0.48rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.compose-file-hint {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.section-card-sub {
  font-size: 0.74rem;
  color: var(--text-mute);
}

.section-card-sub.sub-amber {
  color: #f59e0b;
}

.section-header-tools {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.mini-filter-box {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.34rem 0.65rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
}

.mini-filter-box:focus-within {
  border-color: var(--border-active);
  color: var(--text-main);
}

.mini-filter-input {
  border: none;
  outline: none;
  background: transparent;
  color: var(--text-main);
  font-size: 0.76rem;
  width: 150px;
}

.mini-filter-input::placeholder {
  color: var(--text-mute);
}

.mask-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.34rem 0.7rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.mask-toggle-btn:hover,
.mask-toggle-btn.active {
  border-color: var(--accent);
  color: var(--accent);
}

.row-copy-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.25rem;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-mute);
  cursor: pointer;
  flex-shrink: 0;
  transition: color 0.15s ease, background 0.15s ease;
}

.row-copy-icon-btn:hover {
  color: var(--accent);
  background: var(--bg-subtle);
}

/* OVERVIEW CARD */
.overview-card-body {
  padding: 1.25rem;
}

.overview-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 1.15rem;
  margin-bottom: 1.25rem;
}

@media (max-width: 1024px) {
  .overview-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .overview-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.overview-cell {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 0;
}

.cell-label {
  font-size: 0.72rem;
  color: var(--text-mute);
  font-weight: 500;
}

.cell-value {
  font-size: 0.88rem;
  font-weight: 700;
  color: var(--text-main);
  word-break: break-word;
}

.mono {
  font-family: var(--font-mono);
}

.clickable-id-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
  color: var(--text-main);
  text-align: left;
}

.clickable-id-btn:hover {
  color: var(--accent);
}

.command-block {
  border-top: 1px solid var(--border);
  padding-top: 1rem;
}

.command-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.45rem;
}

.command-label {
  font-size: 0.74rem;
  color: var(--text-mute);
  font-weight: 600;
}

.inline-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.74rem;
  font-weight: 600;
  cursor: pointer;
}

.inline-copy-btn:hover {
  color: var(--accent);
}

.command-box {
  display: flex;
  align-items: flex-start;
  gap: 0.55rem;
  background: var(--bg-input);
  border-radius: 8px;
  padding: 0.7rem 0.9rem;
  color: var(--text-main);
  font-size: 0.8rem;
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-all;
  border: 1px solid var(--border-subtle);
}

.cmd-prompt {
  color: #38bdf8;
  font-weight: 700;
  user-select: none;
}

/* PORTS & NETWORKS 2-COLUMN GRID */
.ports-networks-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1.15rem;
  align-items: start;
}

@media (max-width: 860px) {
  .ports-networks-grid {
    grid-template-columns: 1fr;
  }
}

.ports-card {
  padding: 0.85rem 1rem;
}

.ports-list {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.port-binding-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.55rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 0.82rem;
}

.port-binding-left {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
}

.ip-family-pill {
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.14rem 0.45rem;
  border-radius: 5px;
}

.ip-family-pill.is-v4 {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
}

.ip-family-pill.is-v6 {
  background: rgba(129, 140, 248, 0.16);
  color: #a5b4fc;
}

.port-host {
  color: var(--text-main);
  font-weight: 700;
}

.port-arrow {
  color: var(--text-mute);
}

.port-target {
  color: #10b981;
  font-weight: 700;
}

/* NETWORKS CARD */
.networks-card {
  padding: 0;
}

.network-row-group {
  border-bottom: 1px solid var(--border);
}
.network-row-group:last-child {
  border-bottom: none;
}

.network-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.85rem 1.15rem;
  cursor: pointer;
  user-select: none;
  transition: background 0.15s ease;
}
.network-header:hover {
  background: var(--bg-subtle);
}

.net-title-side {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  font-size: 0.88rem;
}

.chevron-icon {
  color: var(--text-mute);
  transition: transform 0.2s ease;
}
.chevron-icon.open {
  transform: rotate(0deg);
}
.chevron-icon:not(.open) {
  transform: rotate(-90deg);
}

.net-name {
  color: var(--text-main);
  font-weight: 700;
}

.net-driver-pill {
  font-size: 0.72rem;
  font-weight: 600;
  padding: 0.12rem 0.48rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.net-ip-side {
  color: var(--text-dim);
  font-size: 0.82rem;
}

.net-ip-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  border: none;
  background: transparent;
  padding: 0.15rem 0.25rem;
  color: #38bdf8;
  font-family: inherit;
  font-size: inherit;
  font-weight: 600;
  cursor: pointer;
}

.net-ip-copy-btn:hover {
  opacity: 0.85;
}

.network-body {
  padding: 0.85rem 1.15rem 1rem;
  border-top: 1px solid var(--border);
  background: var(--bg-input);
}

.net-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;
}

@media (max-width: 520px) {
  .net-grid {
    grid-template-columns: 1fr;
  }
}

.net-cell {
  display: flex;
  flex-direction: column;
  gap: 0.22rem;
}

.net-ip-usage {
  color: #10b981;
}

/* MOUNTS CARD */
.mounts-table {
  display: flex;
  flex-direction: column;
}

.mount-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.8rem 1.25rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.82rem;
}
.mount-row:last-child {
  border-bottom: none;
}

.mount-main {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 0;
  flex: 1;
}

.mount-path-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.mount-dest {
  color: var(--text-main);
  font-weight: 700;
  font-size: 0.84rem;
}

.mount-type-tag,
.mount-mode-tag,
.mount-driver-tag {
  font-size: 0.65rem;
  font-weight: 700;
  text-transform: uppercase;
  padding: 0.12rem 0.45rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--accent);
}

.mount-mode-tag.mode-rw { color: #10b981; border-color: rgba(16, 185, 129, 0.3); }
.mount-mode-tag.mode-ro { color: #f59e0b; border-color: rgba(245, 158, 11, 0.3); }
.mount-driver-tag { color: var(--text-mute); }

.mount-source-row {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.76rem;
  color: var(--text-dim);
  padding-left: 0.85rem;
  word-break: break-all;
}

.source-label {
  color: var(--text-mute);
  font-weight: 600;
}

.source-val {
  color: var(--text-dim);
}

/* LABELS & ENVIRONMENT KEY-VALUE TABLES */
.kv-table {
  display: flex;
  flex-direction: column;
}

.kv-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.72rem 1.25rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.8rem;
}

.kv-row:last-child {
  border-bottom: none;
}

.kv-row:hover {
  background: var(--bg-subtle);
}

.kv-key-side {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
  flex-shrink: 0;
  max-width: 48%;
}

.row-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot-indigo { background: #818cf8; }
.dot-purple { background: #a78bfa; }
.dot-green { background: #10b981; }
.dot-amber { background: #f59e0b; }

.kv-key {
  color: var(--text-main);
  font-weight: 600;
  word-break: break-word;
}

.sha-key-badge {
  font-size: 0.62rem;
  font-weight: 800;
  padding: 0.1rem 0.42rem;
  border-radius: 5px;
  background: rgba(245, 158, 11, 0.14);
  color: #f59e0b;
  border: 1px solid rgba(245, 158, 11, 0.35);
  flex-shrink: 0;
}

.kv-val-side {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.55rem;
  min-width: 0;
  flex: 1;
}

.kv-val {
  color: var(--text-dim);
  font-weight: 500;
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kv-val.is-masked {
  letter-spacing: 0.15em;
  color: var(--text-mute);
}

.empty-val-pill {
  font-size: 0.72rem;
  padding: 0.12rem 0.48rem;
  border-radius: 5px;
  background: var(--bg-input);
  color: var(--text-mute);
  border: 1px solid var(--border);
}

.env-disclaimer {
  margin-top: 0.65rem;
  font-size: 0.75rem;
  color: var(--text-mute);
}

.empty-field-text {
  padding: 0.95rem 1.25rem;
  font-size: 0.82rem;
  color: var(--text-mute);
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

/* Loading & Empty States */
.inspect-loading {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.shimmer-block {
  height: 120px;
  border-radius: 12px;
  background: var(--bg-card);
  animation: shimmer 1.5s infinite;
}

.shimmer-block.wide {
  height: 260px;
}

.inspect-empty {
  text-align: center;
  padding: 4rem 1rem;
}

.back-btn {
  display: inline-block;
  margin-top: 1rem;
  padding: 0.5rem 1.2rem;
  border-radius: 6px;
  background: var(--accent);
  color: #fff;
  font-weight: 700;
  text-decoration: none;
}

/* Image & Updates Section */
.update-card {
  padding: 1.15rem 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.update-top-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.update-title-side {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.55rem;
  min-width: 0;
}

.update-image-ref {
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--text-main);
}

.update-status-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  border: 1px solid transparent;
}

.update-available {
  background: rgba(245, 158, 11, 0.16);
  color: #f59e0b;
  border-color: rgba(245, 158, 11, 0.4);
}

.update-uptodate {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
  border-color: rgba(16, 185, 129, 0.35);
}

.update-pinned {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.35);
}

.update-error {
  background: rgba(239, 68, 68, 0.14);
  color: #ef4444;
  border-color: rgba(239, 68, 68, 0.35);
}

.update-muted {
  background: var(--bg-subtle);
  color: var(--text-mute);
  border-color: var(--border);
}

.update-checked-meta {
  font-size: 0.75rem;
  color: var(--text-mute);
}

.update-inline-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.38rem 0.78rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.update-inline-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.update-inline-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.update-message {
  margin: 0;
  font-size: 0.82rem;
  color: var(--text-dim);
  line-height: 1.45;
}

.update-message.is-error {
  color: var(--error);
}

.digest-compare-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
}

.digest-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.7rem 0.9rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.digest-cell.is-newer-box {
  border-color: rgba(245, 158, 11, 0.38);
}

.digest-cell-main {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  min-width: 0;
}

.digest-val {
  color: var(--text-main);
  font-size: 0.8rem;
  font-weight: 600;
}

.digest-val.is-newer {
  color: #f59e0b;
}

.digest-na {
  font-size: 0.78rem;
  color: var(--text-mute);
}

.pull-cmd-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.pull-cmd-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.55rem 0.85rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid rgba(245, 158, 11, 0.35);
  font-size: 0.8rem;
  color: var(--text-main);
  overflow-x: auto;
}

.pull-cmd-text {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
}

.copy-cmd-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.28rem 0.65rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
  flex-shrink: 0;
}

.copy-cmd-btn:hover {
  color: var(--accent);
  border-color: var(--accent);
}

@media (max-width: 720px) {
  .hero-actions-col {
    align-items: flex-start;
  }
  .kv-row {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.35rem;
  }
  .kv-key-side,
  .kv-val-side {
    max-width: 100%;
    width: 100%;
  }
  .kv-val-side {
    justify-content: space-between;
  }
  .kv-val {
    text-align: left;
  }
}

@media (max-width: 640px) {
  .digest-compare-grid {
    grid-template-columns: 1fr;
  }
}
.top-table-wrap {
  overflow-x: auto;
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

.btn-pull-update {
  padding: 0.4rem 0.85rem;
  border-radius: 8px;
  border: 1px solid rgba(245, 158, 11, 0.45);
  background: rgba(245, 158, 11, 0.14);
  color: #fbbf24;
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  margin-left: 0.5rem;
  transition: all 0.15s ease;
}

.btn-recreate {
  padding: 0.4rem 0.85rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  margin-left: 0.5rem;
  transition: all 0.15s ease;
}

.btn-recreate:hover:not(:disabled) {
  border-color: var(--accent, #38bdf8);
}

.btn-recreate:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-pull-update:hover:not(:disabled) {
  background: rgba(245, 158, 11, 0.24);
}

.btn-pull-update:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pull-msg {
  margin-top: 0.65rem;
  padding: 0.5rem 0.75rem;
  border-radius: 8px;
  font-size: 0.78rem;
}

.pull-msg.success {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.3);
  color: #34d399;
}

.pull-msg.error {
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #f87171;
}
.hero-pill.health-healthy {
  background: rgba(16, 185, 129, 0.14);
  border-color: rgba(16, 185, 129, 0.35);
  color: #34d399;
}

.hero-pill.health-unhealthy {
  background: rgba(239, 68, 68, 0.14);
  border-color: rgba(239, 68, 68, 0.35);
  color: #f87171;
}

.hero-pill.health-starting {
  background: rgba(245, 158, 11, 0.14);
  border-color: rgba(245, 158, 11, 0.35);
  color: #fbbf24;
}
</style>
