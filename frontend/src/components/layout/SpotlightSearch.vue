<template>
  <Teleport to="body">
    <Transition name="spotlight-fade">
      <div
        v-if="isSpotlightOpen"
        class="spotlight-overlay"
        @click.self="closeSpotlight"
        role="presentation"
      >
        <div
          class="spotlight-modal"
          role="dialog"
          aria-modal="true"
          aria-label="Spotlight search"
        >
          <!-- Spotlight Search Input Bar -->
          <div class="spotlight-search-header">
            <svg
              class="spotlight-search-icon"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
            >
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              ref="spotlightInputRef"
              type="text"
              v-model="spotlightQuery"
              @keydown.down.prevent="navigateResults(1)"
              @keydown.up.prevent="navigateResults(-1)"
              @keydown.enter.prevent="selectHighlightedResult"
              @keydown.esc.prevent="closeSpotlight"
              placeholder="Search containers, pods, services, nodes..."
              class="spotlight-input"
            />
            <button
              v-if="spotlightQuery"
              class="spotlight-clear-btn"
              @click="spotlightQuery = ''"
              aria-label="Clear input"
            >
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
            <kbd class="spotlight-esc-badge" @click="closeSpotlight">ESC</kbd>
          </div>

          <!-- Spotlight Content List -->
          <div class="spotlight-body" ref="spotlightBodyRef">
            <!-- Empty state when no query -->
            <div v-if="!spotlightQuery.trim()" class="spotlight-quick-links">
              <div class="spotlight-group-title">QUICK NAVIGATION</div>
              <div
                v-for="(link, idx) in quickNavigationLinks"
                :key="link.path"
                class="spotlight-item"
                :class="{ 'is-selected': highlightedIndex === idx }"
                @mouseenter="highlightedIndex = idx"
                @click="handleQuickNav(link)"
              >
                <div class="spotlight-item-icon">
                  <!-- Dashboard -->
                  <svg
                    v-if="link.iconType === 'dashboard'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <rect x="3" y="3" width="7" height="7"></rect>
                    <rect x="14" y="3" width="7" height="7"></rect>
                    <rect x="14" y="14" width="7" height="7"></rect>
                    <rect x="3" y="14" width="7" height="7"></rect>
                  </svg>
                  <!-- Containers -->
                  <svg
                    v-else-if="link.iconType === 'containers'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
                  </svg>
                  <!-- Swarm -->
                  <svg
                    v-else-if="link.iconType === 'swarm'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                    <polyline points="2 17 12 22 22 17"></polyline>
                    <polyline points="2 12 12 17 22 12"></polyline>
                  </svg>
                  <!-- Kubernetes -->
                  <svg
                    v-else-if="link.iconType === 'kubernetes'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <circle cx="12" cy="12" r="9"></circle>
                    <circle cx="12" cy="12" r="3"></circle>
                    <line x1="12" y1="3" x2="12" y2="9"></line>
                    <line x1="12" y1="15" x2="12" y2="21"></line>
                    <line x1="4.2" y1="7.5" x2="9.4" y2="10.5"></line>
                    <line x1="14.6" y1="13.5" x2="19.8" y2="16.5"></line>
                    <line x1="4.2" y1="16.5" x2="9.4" y2="13.5"></line>
                    <line x1="14.6" y1="10.5" x2="19.8" y2="7.5"></line>
                  </svg>
                  <!-- Live Logs -->
                  <svg
                    v-else-if="link.iconType === 'logs'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <line x1="8" y1="6" x2="21" y2="6"></line>
                    <line x1="8" y1="12" x2="21" y2="12"></line>
                    <line x1="8" y1="18" x2="21" y2="18"></line>
                    <line x1="3" y1="6" x2="3.01" y2="6"></line>
                    <line x1="3" y1="12" x2="3.01" y2="12"></line>
                    <line x1="3" y1="18" x2="3.01" y2="18"></line>
                  </svg>
                  <!-- System Health -->
                  <svg
                    v-else-if="link.iconType === 'health'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M22 12h-4l-3 9L9 3l-3 9H2"></path>
                  </svg>
                  <!-- Users -->
                  <svg
                    v-else-if="link.iconType === 'users'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
                    <circle cx="9" cy="7" r="4"></circle>
                    <polyline points="16 3.13 16 3.13 16 3.13"></polyline>
                    <path d="M23 21v-2a4 4 0 0 0-3-3.87"></path>
                    <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
                  </svg>
                  <!-- Audit Logs -->
                  <svg
                    v-else-if="link.iconType === 'audit'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                    <polyline points="14 2 14 8 20 8"></polyline>
                    <line x1="16" y1="13" x2="8" y2="13"></line>
                    <line x1="16" y1="17" x2="8" y2="17"></line>
                    <polyline points="10 9 9 9 8 9"></polyline>
                  </svg>
                  <!-- Notifications -->
                  <svg
                    v-else-if="link.iconType === 'notifications'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
                    <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
                  </svg>
                  <!-- Alerts -->
                  <svg
                    v-else-if="link.iconType === 'alerts'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
                    <line x1="12" y1="9" x2="12" y2="13"></line>
                    <line x1="12" y1="17" x2="12.01" y2="17"></line>
                  </svg>
                  <!-- Documentation -->
                  <svg
                    v-else-if="link.iconType === 'docs'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"></path>
                    <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5V4.5A2.5 2.5 0 0 1 6.5 2z"></path>
                  </svg>
                  <!-- Settings -->
                  <svg
                    v-else-if="link.iconType === 'settings'"
                    viewBox="0 0 24 24"
                    width="16"
                    height="16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                  >
                    <circle cx="12" cy="12" r="3"></circle>
                    <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
                  </svg>
                </div>
                <div class="spotlight-item-info">
                  <span class="spotlight-item-name">{{ link.name }}</span>
                  <span class="spotlight-item-meta">{{ link.desc }}</span>
                </div>
                <span class="spotlight-item-badge">Page</span>
              </div>
            </div>

            <!-- Matches found (Pages or Workloads) -->
            <div v-else-if="allSpotlightResults.length > 0" class="spotlight-results">
              <!-- Matched Navigation Pages -->
              <template v-if="matchedNavigationPages.length > 0">
                <div class="spotlight-group-title">
                  PAGES ({{ matchedNavigationPages.length }})
                </div>
                <div
                  v-for="(link, pIdx) in matchedNavigationPages"
                  :key="'page-' + link.path"
                  class="spotlight-item"
                  :class="{ 'is-selected': highlightedIndex === pIdx }"
                  @mouseenter="highlightedIndex = pIdx"
                  @click="handleQuickNav(link)"
                >
                  <div class="spotlight-item-icon">
                    <!-- Dashboard -->
                    <svg
                      v-if="link.iconType === 'dashboard'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <rect x="3" y="3" width="7" height="7"></rect>
                      <rect x="14" y="3" width="7" height="7"></rect>
                      <rect x="14" y="14" width="7" height="7"></rect>
                      <rect x="3" y="14" width="7" height="7"></rect>
                    </svg>
                    <!-- Containers -->
                    <svg
                      v-else-if="link.iconType === 'containers'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
                    </svg>
                    <!-- Swarm -->
                    <svg
                      v-else-if="link.iconType === 'swarm'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                      <polyline points="2 17 12 22 22 17"></polyline>
                      <polyline points="2 12 12 17 22 12"></polyline>
                    </svg>
                    <!-- Kubernetes -->
                    <svg
                      v-else-if="link.iconType === 'kubernetes'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <circle cx="12" cy="12" r="9"></circle>
                      <circle cx="12" cy="12" r="3"></circle>
                      <line x1="12" y1="3" x2="12" y2="9"></line>
                      <line x1="12" y1="15" x2="12" y2="21"></line>
                      <line x1="4.2" y1="7.5" x2="9.4" y2="10.5"></line>
                      <line x1="14.6" y1="13.5" x2="19.8" y2="16.5"></line>
                      <line x1="4.2" y1="16.5" x2="9.4" y2="13.5"></line>
                      <line x1="14.6" y1="10.5" x2="19.8" y2="7.5"></line>
                    </svg>
                    <!-- Live Logs -->
                    <svg
                      v-else-if="link.iconType === 'logs'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <line x1="8" y1="6" x2="21" y2="6"></line>
                      <line x1="8" y1="12" x2="21" y2="12"></line>
                      <line x1="8" y1="18" x2="21" y2="18"></line>
                      <line x1="3" y1="6" x2="3.01" y2="6"></line>
                      <line x1="3" y1="12" x2="3.01" y2="12"></line>
                      <line x1="3" y1="18" x2="3.01" y2="18"></line>
                    </svg>
                    <!-- System Health -->
                    <svg
                      v-else-if="link.iconType === 'health'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M22 12h-4l-3 9L9 3l-3 9H2"></path>
                    </svg>
                    <!-- Users -->
                    <svg
                      v-else-if="link.iconType === 'users'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
                      <circle cx="9" cy="7" r="4"></circle>
                      <polyline points="16 3.13 16 3.13 16 3.13"></polyline>
                      <path d="M23 21v-2a4 4 0 0 0-3-3.87"></path>
                      <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
                    </svg>
                    <!-- Audit Logs -->
                    <svg
                      v-else-if="link.iconType === 'audit'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                      <polyline points="14 2 14 8 20 8"></polyline>
                      <line x1="16" y1="13" x2="8" y2="13"></line>
                      <line x1="16" y1="17" x2="8" y2="17"></line>
                      <polyline points="10 9 9 9 8 9"></polyline>
                    </svg>
                    <!-- Notifications -->
                    <svg
                      v-else-if="link.iconType === 'notifications'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
                      <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
                    </svg>
                    <!-- Alerts -->
                    <svg
                      v-else-if="link.iconType === 'alerts'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
                      <line x1="12" y1="9" x2="12" y2="13"></line>
                      <line x1="12" y1="17" x2="12.01" y2="17"></line>
                    </svg>
                    <!-- Documentation -->
                    <svg
                      v-else-if="link.iconType === 'docs'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"></path>
                      <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5V4.5A2.5 2.5 0 0 1 6.5 2z"></path>
                    </svg>
                    <!-- Settings -->
                    <svg
                      v-else-if="link.iconType === 'settings'"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                    >
                      <circle cx="12" cy="12" r="3"></circle>
                      <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
                    </svg>
                  </div>
                  <div class="spotlight-item-info">
                    <span class="spotlight-item-name">{{ link.name }}</span>
                    <span class="spotlight-item-meta">{{ link.desc }}</span>
                  </div>
                  <span class="spotlight-item-badge">Page</span>
                </div>
              </template>

              <!-- Matched Workloads -->
              <template v-if="spotlightMatches.length > 0">
                <div class="spotlight-group-title">
                  WORKLOADS ({{ spotlightMatches.length }})
                </div>
                <div
                  v-for="(item, wIdx) in spotlightMatches"
                  :key="item.key"
                  class="spotlight-item"
                  :class="{ 'is-selected': highlightedIndex === (matchedNavigationPages.length + wIdx) }"
                  @mouseenter="highlightedIndex = (matchedNavigationPages.length + wIdx)"
                  @click="handleSpotlightSelect(item)"
                >
                  <!-- Container Icon -->
                  <div
                    v-if="item.type === 'Container'"
                    class="spotlight-item-icon"
                    :class="item.status === 'running' ? 'running' : 'stopped'"
                  >
                    <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2">
                      <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
                    </svg>
                  </div>
                  <!-- Service Icon -->
                  <div
                    v-else-if="item.type === 'Service' || item.type === 'Deployment'"
                    class="spotlight-item-icon"
                    :class="item.status === 'running' ? 'running' : 'stopped'"
                  >
                    <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2">
                      <polygon points="12 2 2 7 12 12 22 7 12 2" />
                      <polyline points="2 17 12 22 22 17" />
                      <polyline points="2 12 12 17 22 12" />
                    </svg>
                  </div>
                  <!-- Node Icon -->
                  <div
                    v-else-if="item.type === 'Node'"
                    class="spotlight-item-icon"
                    :class="item.status === 'running' ? 'running' : 'stopped'"
                  >
                    <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2">
                      <rect x="2" y="3" width="20" height="7" rx="2" ry="2" />
                      <rect x="2" y="14" width="20" height="7" rx="2" ry="2" />
                      <line x1="6" y1="6.5" x2="6.01" y2="6.5" />
                      <line x1="6" y1="17.5" x2="6.01" y2="17.5" />
                    </svg>
                  </div>
                  <!-- Pod Icon -->
                  <div
                    v-else
                    class="spotlight-item-icon"
                    :class="item.status === 'running' ? 'running' : 'stopped'"
                  >
                    <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2">
                      <path d="M12 2l8.5 4.9v9.8L12 21.6 3.5 16.7V6.9L12 2zm0 2.3L5.5 8v7.9l6.5 3.8 6.5-3.8V8L12 4.3z" />
                    </svg>
                  </div>

                  <div class="spotlight-item-info">
                    <div class="spotlight-item-name-row">
                      <span class="spotlight-item-name">{{ item.name }}</span>
                      <span class="spotlight-type-tag">{{ item.type }}</span>
                      <span class="spotlight-platform-tag">{{ item.platform }}</span>
                    </div>
                    <span class="spotlight-item-meta">{{ item.meta }}</span>
                  </div>

                  <span class="spotlight-item-badge" :class="item.status === 'running' ? 'running' : 'stopped'">
                    {{ item.status }}
                  </span>

                  <div class="spotlight-actions" v-if="item.logsRoute">
                    <button
                      class="spotlight-action-btn"
                      title="View Logs (⌘L)"
                      @click.stop="handleSpotlightLogs(item)"
                    >
                      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2">
                        <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"></path>
                      </svg>
                      <span>Logs</span>
                    </button>
                  </div>
                </div>
              </template>
            </div>

            <!-- No matches found -->
            <div v-else class="spotlight-no-results">
              <svg viewBox="0 0 24 24" width="36" height="36" fill="none" stroke="currentColor" stroke-width="1.8">
                <circle cx="11" cy="11" r="8"></circle>
                <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
                <line x1="8" y1="11" x2="14" y2="11"></line>
              </svg>
              <p>No results found matching "<strong>{{ spotlightQuery }}</strong>"</p>
              <span>Try searching by page name (Users, Swarm, Health), container, pod, service, or node.</span>
            </div>
          </div>

          <!-- Spotlight Footer with Shortcuts -->
          <div class="spotlight-footer">
            <div class="spotlight-hints">
              <span class="hint-item"><kbd>↑</kbd><kbd>↓</kbd> to navigate</span>
              <span class="hint-item"><kbd>↵</kbd> to open</span>
              <span class="hint-item"><kbd>esc</kbd> to close</span>
            </div>
            <button
              v-if="spotlightQuery.trim()"
              class="spotlight-view-all-btn"
              @click="submitSpotlightToFleet"
            >
              View in Fleet Overview &rarr;
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { sharedState, dockerEnabled, swarmEnabled, kubernetesEnabled } from "../../utils/sharedState";
import { pageOnHost } from "../../utils/hosts";
import { useContainers } from "../../composables/useContainers";
import { swarmServices, swarmNodes } from "../../composables/useSwarm";
import { pods, deployments } from "../../composables/useKubernetes";

const { isSpotlightOpen, closeSpotlight, canViewSystem } = defineProps(["isSpotlightOpen", "closeSpotlight", "canViewSystem"]);
const route = useRoute();
const router = useRouter();

const spotlightInputRef = ref(null);
const spotlightBodyRef = ref(null);
const spotlightQuery = ref("");
const highlightedIndex = ref(0);

const { containers } = useContainers();

const allNavigationPages = computed(() => {
  const pages = [
    { name: "Dashboard", desc: "Fleet overview & system metrics", path: "/dashboard", iconType: "dashboard", keywords: "home overview fleet stats" },
    { name: "Containers", desc: "Manage Docker containers", path: "/containers", iconType: "containers", keywords: "docker containers list manage" },
    { name: "Image updates", desc: "Containers with a newer image", path: "/updates", iconType: "containers", keywords: "update upgrade newer version pull" },
  ];

  if (dockerEnabled()) {
    pages.push({ name: "Docker Compose", desc: "Manage Compose stacks and services", path: "/compose", iconType: "containers", keywords: "docker compose stacks projects services deploy" });
  }

  if (swarmEnabled()) {
    pages.push({
      name: "Docker Swarm",
      desc: "Manage services, tasks and cluster nodes",
      path: "/swarm",
      iconType: "swarm",
      keywords: "swarm services tasks nodes cluster replicas scale",
    });
  }

  if (kubernetesEnabled()) {
    pages.push({
      name: "Kubernetes",
      desc: "Pods, deployments, services and namespaces",
      path: "/kubernetes",
      iconType: "kubernetes",
      keywords: "k8s kubernetes pods deployments services namespaces",
    });
  }

  pages.push(
    { name: "Live Logs", desc: "Real-time streaming container logs", path: "/logs", iconType: "logs", keywords: "logs stream console stdout stderr" }
  );
  if (dockerEnabled()) {
    pages.push(
      { name: "Search Logs", desc: "Search the logs of several containers at once", path: "/logs/search", iconType: "logs", keywords: "logs search find all containers grep" },
      { name: "Removed Containers", desc: "Saved logs of recreated or removed containers", path: "/logs/removed", iconType: "logs", keywords: "logs saved archive removed deleted recreated old history" }
    );
  }
  if (canViewSystem) {
    pages.push(
      { name: "System Health", desc: "Host CPU, memory and resource metrics", path: "/health", iconType: "health", keywords: "health cpu ram memory system metrics load" }
    );
  }

  if (!sharedState.isAuthDisabled && sharedState.currentUser?.is_admin) {
    pages.push(
      { name: "Users", desc: "User accounts, roles & permissions", path: "/admin", iconType: "users", keywords: "users admin accounts rbac permissions staff password" },
      { name: "Audit Logs", desc: "System activity and security audit trail", path: "/audit", iconType: "audit", keywords: "audit logs security trail activity events history" },
      { name: "Notifications", desc: "System alerts and notification channels", path: "/notifications", iconType: "notifications", keywords: "notifications alerts webhooks channels slack discord telegram email" },
      { name: "Alerts", desc: "System thresholds and alert rules", path: "/alerts", iconType: "alerts", keywords: "alerts rules triggers threshold warnings monitoring" }
    );
  }

  pages.push({
    name: "Documentation",
    desc: "Guides and reference documentation",
    path: "https://www.docklog.dev/docs",
    isExternal: true,
    iconType: "docs",
    keywords: "docs documentation help guide api manual",
  });

  if (!sharedState.isAuthDisabled) {
    pages.push({
      name: "Settings",
      desc: "DockLog system & display preferences",
      path: "/settings",
      iconType: "settings",
      keywords: "settings preferences config password display theme appearance",
    });
  }

  return pages;
});

const quickNavigationLinks = computed(() => {
  return allNavigationPages.value.slice(0, 7);
});

// Matched pages when searching
const matchedNavigationPages = computed(() => {
  const query = (spotlightQuery.value || "").trim().toLowerCase();
  if (!query) return [];
  return allNavigationPages.value.filter((p) => {
    return (
      p.name.toLowerCase().includes(query) ||
      p.desc.toLowerCase().includes(query) ||
      p.path.toLowerCase().includes(query) ||
      (p.keywords && p.keywords.toLowerCase().includes(query))
    );
  });
});

// Unified search matches across Containers, Swarm Services/Nodes, K8s Pods/Deployments/Services
const spotlightMatches = computed(() => {
  const query = (spotlightQuery.value || "").trim().toLowerCase();
  if (!query) return [];

  const results = [];

  // 1. Docker Containers
  (containers.value || []).forEach((c) => {
    const name = (c.name || "").replace(/^\//, "").toLowerCase();
    const image = (c.image || "").toLowerCase();
    const id = (c.id || "").toLowerCase();
    if (name.includes(query) || image.includes(query) || id.startsWith(query)) {
      const isRunning = c.state === "running";
      results.push({
        id: c.id,
        key: `container-${c.id}`,
        name: (c.name || "").replace(/^\//, ""),
        meta: c.image || c.id.slice(0, 12),
        type: "Container",
        platform: c.is_swarm ? "Swarm" : "Docker",
        status: isRunning ? "running" : (c.state || "stopped"),
        targetRoute: pageOnHost(`/containers/${c.id}`, c.host),
        logsRoute: c.is_swarm ? `/logs?c=${c.id}&rt=swarm` : `/logs?c=${c.id}&rt=docker`,
      });
    }
  });

  // 2. Swarm Services & Nodes (if Swarm enabled)
  if (swarmEnabled()) {
    (swarmServices.value || []).forEach((s) => {
      const name = (s.name || "").toLowerCase();
      const image = (s.image || "").toLowerCase();
      const id = (s.id || "").toLowerCase();
      if (name.includes(query) || image.includes(query) || id.startsWith(query)) {
        const running = s.running ?? 0;
        const replicas = s.replicas ?? 1;
        results.push({
          id: s.id,
          key: `swarm-svc-${s.id}`,
          name: s.name,
          meta: s.image || `Replicas: ${running}/${replicas}`,
          type: "Service",
          platform: "Swarm",
          status: running > 0 ? "running" : "stopped",
          targetRoute: `/swarm/services/${s.id}`,
          logsRoute: `/logs?rt=swarm&s=${s.name}`,
        });
      }
    });

    (swarmNodes.value || []).forEach((n) => {
      const name = (n.hostname || n.id || "").toLowerCase();
      const id = (n.id || "").toLowerCase();
      if (name.includes(query) || id.startsWith(query)) {
        const stateStr = (n.state || n.status || "").toLowerCase();
        const availStr = (n.availability || "").toLowerCase();
        const isReady = stateStr === "ready" || (availStr === "active" && stateStr !== "down" && stateStr !== "unknown");
        results.push({
          id: n.id,
          key: `swarm-node-${n.id}`,
          name: n.hostname || n.id.slice(0, 10),
          meta: n.role === "manager" ? "Manager Node" : "Worker Node",
          type: "Node",
          platform: "Swarm",
          status: isReady ? "running" : "stopped",
          targetRoute: "/swarm?tab=nodes",
          logsRoute: "/swarm?tab=nodes",
        });
      }
    });
  }

  // 3. Kubernetes Pods & Deployments (if K8s enabled)
  if (kubernetesEnabled() && sharedState.k8sAvailable) {
    (pods.value || []).forEach((p) => {
      const name = (p.name || "").toLowerCase();
      const ns = (p.namespace || "").toLowerCase();
      if (name.includes(query) || ns.includes(query)) {
        const isRunning = p.phase === "Running";
        results.push({
          id: p.name,
          key: `k8s-pod-${p.namespace}-${p.name}`,
          name: p.name,
          meta: `Namespace: ${p.namespace}`,
          type: "Pod",
          platform: "Kubernetes",
          status: isRunning ? "running" : (p.phase?.toLowerCase() || "pending"),
          targetRoute: `/kubernetes/pods/${p.namespace}/${p.name}`,
          logsRoute: `/logs?p=${encodeURIComponent(p.namespace + '/' + p.name)}&rt=kubernetes`,
        });
      }
    });

    (deployments.value || []).forEach((d) => {
      const name = (d.name || "").toLowerCase();
      const ns = (d.namespace || "").toLowerCase();
      if (name.includes(query) || ns.includes(query)) {
        const ready = d.ready_replicas ?? d.replicas ?? 1;
        results.push({
          id: d.name,
          key: `k8s-deploy-${d.namespace}-${d.name}`,
          name: d.name,
          meta: `Deployment • ${d.namespace}`,
          type: "Deployment",
          platform: "Kubernetes",
          status: ready > 0 ? "running" : "stopped",
          targetRoute: `/kubernetes?tab=deployments&namespace=${d.namespace}`,
          logsRoute: `/kubernetes?tab=deployments&namespace=${d.namespace}`,
        });
      }
    });
  }

  return results.slice(0, 12);
});

// Combined spotlight results: matched pages followed by matched workloads
const allSpotlightResults = computed(() => {
  return [...matchedNavigationPages.value, ...spotlightMatches.value];
});

// Reset highlighted index on query change
watch(
  () => spotlightQuery.value,
  () => {
    highlightedIndex.value = 0;
  }
);

watch(() => isSpotlightOpen, (open) => {
  if (!open) return;
  spotlightQuery.value = sharedState.searchQuery || "";
  highlightedIndex.value = 0;
  setTimeout(() => {
    spotlightInputRef.value?.focus();
    spotlightInputRef.value?.select();
  }, 50);
});

const navigateResults = (direction) => {
  const max = spotlightQuery.value.trim()
    ? allSpotlightResults.value.length
    : quickNavigationLinks.value.length;
  if (max === 0) return;
  highlightedIndex.value = (highlightedIndex.value + direction + max) % max;
};

const selectHighlightedResult = () => {
  if (!spotlightQuery.value.trim()) {
    const link = quickNavigationLinks.value[highlightedIndex.value];
    if (link) handleQuickNav(link);
    return;
  }
  const item = allSpotlightResults.value[highlightedIndex.value];
  if (item) {
    if (item.path) {
      handleQuickNav(item);
    } else {
      handleSpotlightSelect(item);
    }
  } else {
    submitSpotlightToFleet();
  }
};

const handleSpotlightSelect = (item) => {
  closeSpotlight();
  if (item.targetRoute) {
    router.push(item.targetRoute);
  }
};

const handleSpotlightLogs = (item) => {
  closeSpotlight();
  if (item.logsRoute) {
    router.push(item.logsRoute);
  }
};

const handleQuickNav = (link) => {
  closeSpotlight();
  if (typeof link === 'string') {
    if (link.startsWith('http')) {
      window.open(link, '_blank', 'noopener,noreferrer');
    } else {
      router.push(link);
    }
    return;
  }
  if (link.isExternal || link.path?.startsWith('http')) {
    window.open(link.path, '_blank', 'noopener,noreferrer');
  } else if (link.path) {
    router.push(link.path);
  }
};

const submitSpotlightToFleet = () => {
  sharedState.searchQuery = spotlightQuery.value;
  closeSpotlight();
  if (route.path !== "/containers" && route.path !== "/dashboard") {
    router.push("/dashboard");
  }
};
</script>

<style scoped src="./layout.css"></style>

<style scoped>
/* ==========================================================
   MAC SPOTLIGHT MODAL STYLING
   ========================================================== */
.spotlight-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.55);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  z-index: 9999;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 12vh;
}

.spotlight-modal {
  width: 100%;
  max-width: 640px;
  background: var(--bg-card);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 18px;
  box-shadow: 0 25px 60px -10px rgba(0, 0, 0, 0.6), 0 0 0 1px rgba(255, 255, 255, 0.08);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  animation: spotlightPop 0.18s cubic-bezier(0.16, 1, 0.3, 1);
}

.spotlight-fade-enter-active,
.spotlight-fade-leave-active {
  transition: opacity 0.15s ease;
}

.spotlight-fade-enter-from,
.spotlight-fade-leave-to {
  opacity: 0;
}

.spotlight-search-header {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  padding: 1rem 1.25rem;
  border-bottom: 1px solid var(--border);
  background: var(--bg-subtle);
}

.spotlight-search-icon {
  width: 22px;
  height: 22px;
  color: var(--accent);
  flex-shrink: 0;
}

.spotlight-input {
  flex: 1;
  background: transparent;
  border: none;
  font-size: 1.15rem;
  font-weight: 500;
  color: var(--text-main);
  outline: none;
}

.spotlight-input::placeholder {
  color: var(--text-mute);
  opacity: 0.7;
}

.spotlight-clear-btn {
  background: transparent;
  border: none;
  color: var(--text-mute);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4px;
  border-radius: 6px;
  transition: all 0.15s ease;
}

.spotlight-clear-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: var(--text-main);
}

.spotlight-esc-badge {
  font-size: 0.68rem;
  font-weight: 700;
  padding: 2px 6px;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-mute);
  cursor: pointer;
}

.spotlight-esc-badge:hover {
  color: var(--text-main);
  border-color: var(--accent);
}

.spotlight-body {
  max-height: 420px;
  overflow-y: auto;
  padding: 0.5rem;
  scrollbar-width: thin;
}

.spotlight-group-title {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  color: var(--text-mute);
  padding: 0.6rem 0.85rem 0.35rem 0.85rem;
  text-transform: uppercase;
}

.spotlight-item {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  padding: 0.65rem 0.85rem;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.12s ease;
  user-select: none;
}

.spotlight-item.is-selected {
  background: rgba(var(--accent-rgb), 0.15);
}

.spotlight-item:hover {
  background: rgba(var(--accent-rgb), 0.12);
}

.spotlight-item-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-mute);
  flex-shrink: 0;
}

.spotlight-item-icon.running {
  background: rgba(34, 197, 94, 0.16);
  color: #22c55e;
}

.spotlight-item-icon.stopped {
  background: rgba(239, 68, 68, 0.14);
  color: #ef4444;
}

.spotlight-item-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.spotlight-item-name-row {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.spotlight-item-name {
  font-size: 0.92rem;
  font-weight: 700;
  color: var(--text-main);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.spotlight-type-tag {
  font-size: 0.62rem;
  font-weight: 700;
  text-transform: uppercase;
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.08);
  color: var(--text-mute);
  letter-spacing: 0.03em;
}

.spotlight-platform-tag {
  font-size: 0.62rem;
  font-weight: 600;
  color: var(--accent);
}

.spotlight-item-meta {
  font-size: 0.74rem;
  color: var(--text-mute);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-family: monospace;
}

.spotlight-item-badge {
  font-size: 0.68rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  padding: 0.15rem 0.5rem;
  border-radius: 9999px;
  flex-shrink: 0;
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-mute);
}

.spotlight-item-badge.running {
  background: rgba(34, 197, 94, 0.16);
  color: #22c55e;
}

.spotlight-item-badge.stopped {
  background: rgba(239, 68, 68, 0.14);
  color: #ef4444;
}

.spotlight-actions {
  display: flex;
  align-items: center;
  margin-left: 0.4rem;
}

.spotlight-action-btn {
  display: flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.3rem 0.65rem;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.04);
  color: var(--text-mute);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.spotlight-action-btn:hover {
  background: var(--accent);
  color: #fff;
  border-color: var(--accent);
}

.spotlight-no-results {
  padding: 3rem 1.5rem;
  text-align: center;
  color: var(--text-mute);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}

.spotlight-no-results p {
  margin: 0;
  font-size: 0.95rem;
  color: var(--text-main);
}

.spotlight-no-results span {
  font-size: 0.8rem;
  color: var(--text-mute);
}

.spotlight-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.65rem 1rem;
  border-top: 1px solid var(--border);
  background: var(--bg-subtle);
  font-size: 0.74rem;
}

.spotlight-hints {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  color: var(--text-mute);
}

.hint-item {
  display: flex;
  align-items: center;
  gap: 0.3rem;
}

.hint-item kbd {
  font-size: 0.65rem;
  font-weight: 700;
  padding: 1px 5px;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-main);
}

.spotlight-view-all-btn {
  background: transparent;
  border: none;
  color: var(--accent);
  font-weight: 700;
  font-size: 0.76rem;
  cursor: pointer;
  transition: opacity 0.15s ease;
}

.spotlight-view-all-btn:hover {
  text-decoration: underline;
}

@keyframes spotlightPop {
  from {
    opacity: 0;
    transform: scale(0.97) translateY(-8px);
  }
  to {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}
@media (max-width: 600px) {
  .spotlight-type-tag,
  .spotlight-platform-tag,
  .spotlight-hints,
  .spotlight-action-btn span {
    display: none;
  }

  .spotlight-item-name {
    min-width: 0;
  }

  .spotlight-footer {
    justify-content: flex-end;
  }
}
</style>
