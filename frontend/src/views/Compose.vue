<template>
  <div class="compose-view animate-fade-in">
    <section class="compose-panel">
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-brand-inline">
            <span class="toolbar-eyebrow">STACKS</span>
            <span class="toolbar-sep">·</span>
            <h1 class="toolbar-title">Docker Compose</h1>
          </div>

          <div class="filter-pills">
            <button
              v-for="f in filterTabs"
              :key="f.value"
              type="button"
              class="filter-pill"
              :class="{ active: scopeFilter === f.value }"
              @click="scopeFilter = f.value"
            >
              <span>{{ f.label }}</span>
              <span class="pill-count">{{ f.count }}</span>
            </button>
          </div>
        </div>

        <div class="toolbar-right">
          <span class="mem-total-pill mono" title="Total memory used by visible running containers">
            <span class="mem-lbl">MEM</span>
            <strong>{{ totalMemLabel }}</strong>
          </span>

          <div class="search-box">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.4">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              type="text"
              v-model="searchFilter"
              placeholder="Filter stacks, services, images..."
            />
            <button v-if="searchFilter" type="button" class="clear-search-btn" @click="searchFilter = ''">×</button>
          </div>

          <div class="view-toggle-group" role="group" aria-label="View mode">
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: viewMode === 'grouped' }"
              @click="viewMode = 'grouped'"
              title="Grouped by Compose Stack"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                <polyline points="2 17 12 22 22 17"></polyline>
                <polyline points="2 12 12 17 22 12"></polyline>
              </svg>
              <span>Stacks</span>
            </button>
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: viewMode === 'list' }"
              @click="viewMode = 'list'"
              title="Flat List View"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <line x1="8" y1="6" x2="21" y2="6"></line>
                <line x1="8" y1="12" x2="21" y2="12"></line>
                <line x1="8" y1="18" x2="21" y2="18"></line>
                <line x1="3" y1="6" x2="3.01" y2="6"></line>
                <line x1="3" y1="12" x2="3.01" y2="12"></line>
                <line x1="3" y1="18" x2="3.01" y2="18"></line>
              </svg>
              <span>List</span>
            </button>
          </div>

          <div v-if="hasSeveralHosts()" class="view-toggle-group">
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: showAllHosts }"
              :aria-pressed="showAllHosts"
              title="Show the stacks of every host"
              @click="setShowAllHosts(!showAllHosts)"
            >
              <span>All hosts</span>
            </button>
          </div>

          <button type="button" class="refresh-btn" @click="refreshAll" :disabled="loading">
            <svg
              viewBox="0 0 24 24"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              :class="{ spinning: loading }"
            >
              <polyline points="23 4 23 10 17 10"></polyline>
              <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
            </svg>
            <span>Refresh</span>
          </button>

          <button
            v-if="editableHosts.length"
            type="button"
            class="new-stack-btn"
            @click="openEditor(null)"
            title="Create or deploy a new Docker Compose stack"
          >
            <span>+ New Stack</span>
          </button>
        </div>
      </div>

      <template v-for="(message, host) in hostErrors" :key="host">
        <!-- The layout already says so for the host that the page shows. -->
        <p v-if="message !== sharedState.hostError" class="host-error" role="alert">{{ message }}</p>
      </template>

      <!-- Loading State -->
      <div v-if="loading && containers.length === 0" class="compose-loading">
        <div class="shimmer"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredGroups.length === 0" class="empty-state">
        <p v-if="searchFilter">Nothing matches your search.</p>
        <p v-else-if="scopeFilter === 'all'">There are no containers here.</p>
        <p v-else-if="scopeFilter !== 'stacks'">There are no {{ scopeFilter }} Compose stacks.</p>
        <p v-else>No Compose stacks yet. Containers that were started with <code>docker compose</code> appear here.</p>
      </div>

      <!-- GROUPED BY COMPOSE STACK -->
      <div v-else-if="viewMode === 'grouped'" class="stacks-wrap">
        <div
          v-for="group in paginatedGroups"
          :key="group.key"
          class="stack-card"
        >
          <div class="stack-header" @click="toggleGroup(group.key)">
            <div class="stack-header-left">
              <button
                type="button"
                class="stack-chevron-btn"
                :aria-label="`Show or hide ${group.title}`"
                :aria-expanded="!isCollapsed(group.key)"
              >
                <svg
                  viewBox="0 0 24 24"
                  width="14"
                  height="14"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.5"
                  :style="{ transform: isCollapsed(group.key) ? 'rotate(-90deg)' : 'rotate(0deg)' }"
                >
                  <polyline points="6 9 12 15 18 9"></polyline>
                </svg>
              </button>

              <div class="stack-icon" :class="group.standalone ? 'is-standalone' : stackHealthClass(group)">
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                  <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                  <polyline points="2 17 12 22 22 17"></polyline>
                  <polyline points="2 12 12 17 22 12"></polyline>
                </svg>
              </div>

              <div class="stack-title-col">
                <div class="stack-title-row">
                  <h2 class="stack-name">{{ group.title }}</h2>
                  <span
                    class="stack-status-pill mono"
                    :class="group.standalone ? 'is-muted' : stackHealthClass(group)"
                  >
                    <span class="pulse-dot"></span>
                    <span>{{ group.running }}/{{ group.containers.length }} running</span>
                  </span>
                  <span v-if="showHosts" class="host-badge">{{ group.host }}</span>
                  <span v-if="group.configFile" class="config-file-chip mono" :title="group.workingDir || group.configFile">
                    {{ group.configFile }}
                  </span>
                </div>
                <span v-if="group.workingDir" class="stack-workdir mono">{{ group.workingDir }}</span>
              </div>
            </div>

            <div class="stack-header-right" @click.stop>
              <span v-if="group.running > 0" class="list-metric-pill mono" :class="{ 'is-hot': group.cpu >= 35 }">
                CPU {{ formatCpuMetric(group.cpu) }}
              </span>
              <span v-if="group.running > 0" class="list-metric-pill mono">
                MEM {{ formatCompactBytesSpace(group.memory) }}
              </span>

              <div v-if="!group.standalone" class="stack-actions">
                <button
                  v-if="userCanStart(sharedState.currentUser, group.host) && group.running < group.containers.length"
                  type="button"
                  class="stack-act-btn start"
                  :disabled="stackActionPending === group.key"
                  @click="triggerStackConfirm(group, 'start')"
                  title="Start all services in this Compose stack"
                >
                  Start
                </button>
                <button
                  v-if="userCanRestart(sharedState.currentUser, group.host) && group.running > 0"
                  type="button"
                  class="stack-act-btn restart"
                  :disabled="stackActionPending === group.key"
                  @click="triggerStackConfirm(group, 'restart')"
                  title="Restart all services in this Compose stack"
                >
                  Restart
                </button>
                <button
                  v-if="userCanStop(sharedState.currentUser, group.host) && group.running > 0"
                  type="button"
                  class="stack-act-btn stop"
                  :disabled="stackActionPending === group.key"
                  @click="triggerStackConfirm(group, 'stop')"
                  title="Stop all services in this Compose stack"
                >
                  Stop
                </button>
                <button
                  v-if="userCanRecreate(sharedState.currentUser, group.host) && group.containers.length > 0"
                  type="button"
                  class="stack-act-btn update"
                  :disabled="stackActionPending === group.key"
                  @click="triggerStackConfirm(group, 'deploy_latest')"
                  title="Pull latest images and recreate all services in this Compose stack"
                >
                  Update
                </button>
                <button
                  v-if="canRemove(group)"
                  type="button"
                  class="stack-act-btn delete"
                  :disabled="stackActionPending === group.key"
                  @click="triggerStackConfirm(group, 'remove')"
                  :title="deletesFile(group) ? 'Stop this stack and delete it with its Compose file' : 'Remove all containers in this Compose stack'"
                >
                  Delete
                </button>
              </div>
              <button
                v-if="!group.standalone"
                type="button"
                class="stack-act-btn config"
                @click="openEditor(group)"
                :title="canEdit(group.host) ? 'View or edit the Compose file' : 'View the settings of the containers'"
              >
                {{ canEdit(group.host) ? 'Compose File' : 'Config' }}
              </button>
            </div>
          </div>

          <div v-if="!isCollapsed(group.key)" class="stack-body table-scroll">
            <div v-if="group.containers.length === 0" class="stack-empty-managed mono">
              Not deployed yet. Click <strong>Compose File</strong> to edit and deploy it.
            </div>
            <table v-else class="premium-table stack-table card-table">
              <thead>
                <tr>
                  <th style="min-width: 190px;">Service / Container</th>
                  <th>Image</th>
                  <th>Resources</th>
                  <th>Ports</th>
                  <th>Status</th>
                  <th class="text-right" style="min-width: 140px;">Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="c in group.shown"
                  :key="c.id"
                  class="clickable-row"
                  @click="goToDetail(c.id)"
                >
                  <td data-label="Service">
                    <div class="name-cell-flex">
                      <span class="row-state-dot" :class="c.state === 'running' ? 'running' : 'stopped'"></span>
                      <div class="name-main">
                        <span class="container-title">
                          {{ c.compose_service || c.name }}
                          <span v-if="c.compose_service && c.compose_service !== c.name" class="container-subname mono">
                            ({{ c.name }})
                          </span>
                        </span>
                        <button
                          type="button"
                          class="id-copy-btn mono"
                          @click.stop="copyId(c.id)"
                          title="Copy container ID"
                        >
                          {{ c.id.substring(0, 12) }}
                        </button>
                      </div>
                    </div>
                  </td>
                  <td data-label="Image">
                    <div class="image-cell-inline" :title="c.image">
                      <span class="image-name mono">{{ splitImageRef(c.image).repo }}</span>
                      <span v-if="splitImageRef(c.image).tag" class="image-tag-pill mono">
                        {{ splitImageRef(c.image).tag }}
                      </span>
                    </div>
                  </td>
                  <td data-label="Resources">
                    <div v-if="c.state === 'running'" class="resource-cell">
                      <div class="resource-nums mono">
                        <span class="res-cpu" :class="{ 'is-hot': isHighCpu(c.cpu) }">{{ formatCpuMetric(c.cpu) }}</span>
                        <span class="res-mem">{{ formatCompactBytesSpace(c.memory) }}</span>
                      </div>
                      <div class="resource-track">
                        <div
                          class="resource-fill"
                          :class="{ 'is-hot': isHighCpu(c.cpu) }"
                          :style="{ width: `${resourceBarPct(c)}%` }"
                        ></div>
                      </div>
                    </div>
                    <span v-else class="text-muted mono">—</span>
                  </td>
                  <td data-label="Ports">
                    <span v-if="c.ports && c.ports.length" class="ports-badge mono">
                      {{ formatPortsBrief(c.ports) }}
                    </span>
                    <span v-else class="text-muted">—</span>
                  </td>
                  <td data-label="Status">
                    <span class="status-pill" :class="statusClass(c)">
                      <span class="pulse-dot"></span>
                      <span>{{ formatMergedStatus(c) }}</span>
                    </span>
                  </td>
                  <td data-label="Actions" class="text-right action-cell" @click.stop>
                    <div class="action-group justify-end">
                      <div class="action-cluster">
                        <button
                          v-for="act in getContainerActions(c)"
                          :key="act.key"
                          type="button"
                          :class="['icon-btn', act.cls]"
                          :data-tooltip="act.title"
                          :aria-label="act.title"
                          @click="act.onClick()"
                        >
                          <AppIcon v-if="act.icon" :name="act.icon" :size="14" :stroke-width="2.2" />
                          <svg v-else-if="act.key === 'logs'" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                            <polyline points="14 2 14 8 20 8"></polyline>
                            <line x1="8" y1="13" x2="16" y2="13"></line>
                            <line x1="8" y1="17" x2="12" y2="17"></line>
                          </svg>
                          <svg v-else-if="act.key === 'restart'" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.3">
                            <path d="M23 4v6h-6"></path>
                            <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                          </svg>
                          <svg v-else-if="act.key === 'stop'" viewBox="0 0 24 24" width="12" height="12" fill="currentColor">
                            <rect x="6" y="6" width="12" height="12" rx="1.5"></rect>
                          </svg>
                          <svg v-else-if="act.key === 'start'" viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
                            <polygon points="6 4 20 12 6 20 6 4"></polygon>
                          </svg>
                          <svg v-else-if="act.key === 'remove'" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                            <polyline points="3 6 5 6 21 6"></polyline>
                            <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                          </svg>
                        </button>
                      </div>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- FLAT LIST VIEW (Containers tagged with Compose Project) -->
      <div v-else class="compact-list-wrap">
        <div
          v-for="c in paginatedFlatContainers"
          :key="'flat-' + c.id"
          class="compact-list-row"
          @click="goToDetail(c.id)"
        >
          <div class="list-row-left">
            <span class="list-dot" :class="c.state === 'running' ? 'running' : 'stopped'"></span>
            <span class="compose-proj-chip mono" :class="{ 'is-standalone': !c.compose_project }">
              {{ c.compose_project || 'standalone' }}
            </span>
            <span v-if="showHosts" class="host-badge">{{ c.host }}</span>
            <span class="list-name">{{ c.compose_service || c.name }}</span>
            <button
              type="button"
              class="list-id-pill mono"
              @click.stop="copyId(c.id)"
              title="Copy short ID"
            >
              <span>{{ c.id.substring(0, 8) }}</span>
              <svg viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </button>
            <span class="list-image-chip mono" :title="c.image">{{ c.image }}</span>
            <span v-if="c.ports && c.ports.length" class="list-ports-meta mono">
              {{ formatPortsBrief(c.ports) }}
            </span>
          </div>

          <div class="list-row-right" @click.stop>
            <span class="list-uptime-pill mono" :class="statusClass(c)">
              {{ formatMergedStatus(c) }}
            </span>
            <span v-if="c.state === 'running'" class="list-metric-pill mono" :class="{ 'is-hot': isHighCpu(c.cpu) }">
              CPU {{ formatCpuMetric(c.cpu) }}
            </span>
            <span v-if="c.state === 'running'" class="list-metric-pill mono">
              MEM {{ formatCompactBytesSpace(c.memory) }}
            </span>
            <div class="list-actions">
              <button
                v-for="act in getContainerActions(c)"
                :key="'fl-' + act.key"
                type="button"
                :class="['icon-btn list-icon-btn', act.cls]"
                :data-tooltip="act.title"
                          :aria-label="act.title"
                @click="act.onClick()"
              >
                <AppIcon v-if="act.icon" :name="act.icon" :size="14" :stroke-width="2.2" />
                <svg v-else-if="act.key === 'logs'" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                  <polyline points="14 2 14 8 20 8"></polyline>
                  <line x1="8" y1="13" x2="16" y2="13"></line>
                  <line x1="8" y1="17" x2="12" y2="17"></line>
                </svg>
                <svg v-else-if="act.key === 'restart'" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.3">
                  <path d="M23 4v6h-6"></path>
                  <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                </svg>
                <svg v-else-if="act.key === 'stop'" viewBox="0 0 24 24" width="12" height="12" fill="currentColor">
                  <rect x="6" y="6" width="12" height="12" rx="1.5"></rect>
                </svg>
                <svg v-else-if="act.key === 'start'" viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
                  <polygon points="6 4 20 12 6 20 6 4"></polygon>
                </svg>
                <svg v-else-if="act.key === 'remove'" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2">
                  <polyline points="3 6 5 6 21 6"></polyline>
                  <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination Footer -->
      <div v-if="activeItemCount > 0" class="table-footer">
        <div class="footer-left-meta">
          <span>
            Showing <strong>{{ rangeStart }}–{{ rangeEnd }}</strong> of <strong>{{ activeItemCount }}</strong>
            {{ viewMode === 'grouped' ? (activeItemCount === 1 ? 'stack' : 'stacks') : (activeItemCount === 1 ? 'container' : 'containers') }}
          </span>
          <label class="rows-select-wrap">
            <span>Rows:</span>
            <select v-model.number="pageSize" class="rows-select mono">
              <option :value="10">10</option>
              <option :value="25">25</option>
              <option :value="50">50</option>
              <option :value="100">100</option>
            </select>
          </label>
        </div>

        <div v-if="totalPages > 1" class="pagination-controls">
          <button
            type="button"
            class="page-btn"
            :disabled="currentPage <= 1"
            @click="currentPage -= 1"
          >
            &lt; Prev
          </button>
          <template v-for="(p, idx) in paginationItems" :key="`cp-${idx}-${p}`">
            <span v-if="p === '...'" class="page-ellipsis">…</span>
            <button
              v-else
              type="button"
              class="page-btn page-num"
              :class="{ active: p === currentPage }"
              @click="currentPage = p"
            >
              {{ p }}
            </button>
          </template>
          <button
            type="button"
            class="page-btn"
            :disabled="currentPage >= totalPages"
            @click="currentPage += 1"
          >
            Next &gt;
          </button>
        </div>
      </div>
    </section>

    <!-- Single Container Action Confirm Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showConfirm" class="modal-overlay" @click.self="closeConfirm">
          <div class="modal-content shadow-2xl" :class="{ 'modal-content-working': actionPending }" :aria-busy="actionPending">
            <div :class="['modal-icon', actionClass]">
              <svg v-if="pendingAction === 'start'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polygon points="5 3 19 12 5 21 5 3"></polygon></svg>
              <svg v-else-if="pendingAction === 'stop'" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2.5"><rect x="6" y="6" width="12" height="12"></rect></svg>
              <svg v-else-if="pendingAction === 'restart'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M23 4v6h-6"></path><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path></svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="3 6 5 6 21 6"></polyline>
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
              </svg>
            </div>
            <div class="modal-text-center">
              <h3>Confirm Operation</h3>
              <p>Are you sure you want to <strong>{{ pendingAction }}</strong> <strong>{{ pendingName }}</strong>?</p>
            </div>
            <div class="modal-divider"></div>
            <div class="modal-actions">
              <button type="button" :disabled="actionPending" @click="closeConfirm" class="modal-btn cancel">Cancel</button>
              <button type="button" :disabled="actionPending" @click="executeAction" :class="['modal-btn confirm', actionClass]">
                {{ actionPending ? 'Working...' : `Confirm ${pendingAction}` }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- Stack-Level Bulk Action Confirm Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="pendingStack" class="modal-overlay" @click.self="!stackActionPending && (pendingStack = null)">
          <div class="modal-content shadow-2xl" :aria-busy="Boolean(stackActionPending)">
            <div :class="['modal-icon', stackModalTone]">
              <svg v-if="pendingStackAction === 'start'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polygon points="5 3 19 12 5 21 5 3"></polygon></svg>
              <svg v-else-if="pendingStackAction === 'stop'" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2.5"><rect x="6" y="6" width="12" height="12"></rect></svg>
              <svg v-else-if="pendingStackAction === 'remove'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="3 6 5 6 21 6"></polyline>
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
              </svg>
              <svg v-else-if="pendingStackAction === 'deploy_latest'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <path d="M12 19V5M5 12l7-7 7 7"></path>
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M23 4v6h-6"></path><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path></svg>
            </div>
            <div class="modal-text-center">
              <h3>{{ stackActionTitle }}</h3>
              <p>
                <template v-if="pendingStackAction === 'deploy_latest'">
                  Pull the images of <strong>{{ pendingStack.title }}</strong> and recreate the containers that have a newer one?
                  Ports, volumes, variables and networks stay the same.
                </template>
                <template v-else-if="deletesFile(pendingStack) && pendingStackAction === 'remove'">
                  Remove <strong>{{ pendingStack.title }}</strong> with its {{ countOf(pendingStack) }}, its networks and its Compose file?
                  Volumes are kept. This cannot be undone.
                </template>
                <template v-else-if="pendingStackAction === 'remove'">
                  Remove {{ countOf(pendingStack) }} of <strong>{{ pendingStack.title }}</strong>?
                  Volumes and the Compose file are kept. This cannot be undone.
                </template>
                <template v-else>
                  Are you sure you want to <strong>{{ pendingStackAction }}</strong>
                  <strong>{{ pendingStack.title }}</strong> ({{ countOf(pendingStack) }})?
                </template>
                <template v-if="showHosts"> Host: <strong>{{ pendingStack.host }}</strong>.</template>
              </p>
            </div>
            <div class="modal-divider"></div>
            <div class="modal-actions">
              <button type="button" :disabled="Boolean(stackActionPending)" @click="pendingStack = null" class="modal-btn cancel">Cancel</button>
              <button
                type="button"
                :disabled="Boolean(stackActionPending)"
                @click="executeStackAction"
                :class="['modal-btn confirm', stackModalTone]"
              >
                {{ stackActionPending ? (pendingStackAction === 'deploy_latest' ? 'Pulling & Deploying...' : 'Working...') : stackActionConfirmLabel }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <ComposeFileModal
      v-if="editor"
      :project="editor.project"
      :host="editor.host"
      :hosts="editableHosts"
      @saved="refreshAll"
      @close="editor = null"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from "vue";
import AppIcon from "../components/AppIcon.vue";
import ComposeFileModal from "./compose/ComposeFileModal.vue";
import { useContainers } from "../composables/useContainers";
import { apiFetch } from "../utils/apiFetch";
import { copyText } from "../utils/clipboard";
import { buildStacks, searchStacks } from "../utils/composeStacks";
import { hasSeveralHosts, hostState, setShowAllHosts, showAllHosts } from "../utils/hosts";
import {
  sharedState,
  showToast,
  userCanStart,
  userCanStop,
  userCanRestart,
  userCanDelete,
  userCanRecreate,
  userCanShell,
  formatCompactBytesSpace,
  formatShortUptime,
  splitImageRef,
  formatCpuMetric,
  buildPaginationPages,
} from "../utils/sharedState";

const {
  containers,
  hostErrors,
  loading,
  showConfirm,
  pendingAction,
  pendingName,
  actionPending,
  actionClass,
  fetchContainers,
  goToLogs,
  goToShell,
  goToDetail,
  triggerConfirm,
  closeConfirm,
  executeAction,
} = useContainers({ liveStats: true, allHosts: true });

const scopeFilter = ref("stacks"); // "stacks" | "running" | "stopped" | "all"
const viewMode = ref("grouped"); // "grouped" | "list"
const searchFilter = ref("");
const currentPage = ref(1);
const pageSize = ref(10);
const collapsedGroups = ref({});

const pendingStack = ref(null);
const pendingStackAction = ref("restart");
const stackActionPending = ref(null);

// What each shown host says about its Compose files: { can_edit, stacks }.
const hostFiles = ref({});
// The open editor: { project, host }, without a project for a new stack.
const editor = ref(null);

const shownHosts = computed(() =>
  showAllHosts.value && hasSeveralHosts() ? hostState.names : [hostState.active]);
const showHosts = computed(() => shownHosts.value.length > 1);
const canEdit = (host) => hostFiles.value[host]?.can_edit === true;
const editableHosts = computed(() => shownHosts.value.filter(canEdit));

// A stack that was made in DockLog goes away together with its file.
const deletesFile = (stack) => stack.own && canEdit(stack.host);
const canRemove = (stack) =>
  deletesFile(stack) || (stack.containers.length > 0 && userCanDelete(sharedState.currentUser, stack.host));

function countOf(stack) {
  const count = stack.containers.length;
  return `${count} ${count === 1 ? "container" : "containers"}`;
}

const stackModalTone = computed(() => {
  if (pendingStackAction.value === "start") return "success";
  if (pendingStackAction.value === "stop" || pendingStackAction.value === "remove") return "error";
  return "warning";
});

const stackActionTitle = computed(() => {
  if (pendingStackAction.value === "deploy_latest") return "Update Compose Stack";
  if (pendingStackAction.value === "remove") return "Delete Compose Stack";
  return `${capitalize(pendingStackAction.value)} Compose Stack`;
});

const stackActionConfirmLabel = computed(() => {
  if (pendingStackAction.value === "deploy_latest") return "Update Stack";
  if (pendingStackAction.value === "remove") return "Delete Stack";
  return `${capitalize(pendingStackAction.value)} Stack`;
});

const plainContainers = computed(() => containers.value.filter((c) => !c.is_swarm));
const allGroups = computed(() =>
  buildStacks(
    plainContainers.value,
    Object.fromEntries(shownHosts.value.map((host) => [host, hostFiles.value[host]?.stacks || []])),
  ));
const composeOnlyGroups = computed(() => allGroups.value.filter((g) => !g.standalone));

const filterTabs = computed(() => [
  { label: "Compose Stacks", value: "stacks", count: composeOnlyGroups.value.length },
  { label: "Running", value: "running", count: composeOnlyGroups.value.filter((g) => g.running > 0).length },
  { label: "Stopped", value: "stopped", count: composeOnlyGroups.value.filter((g) => g.running === 0).length },
  { label: "All", value: "all", count: allGroups.value.length },
]);

const filteredGroups = computed(() => {
  const base = scopeFilter.value === "all" ? allGroups.value : composeOnlyGroups.value;
  const inScope = base.filter((g) => {
    if (scopeFilter.value === "running") return g.running > 0;
    if (scopeFilter.value === "stopped") return g.running === 0;
    return true;
  });
  return searchStacks(inScope, searchFilter.value);
});

const flatContainers = computed(() => filteredGroups.value.flatMap((g) => g.shown));

const totalMemLabel = computed(() => {
  const bytes = flatContainers.value
    .filter((c) => c.state === "running")
    .reduce((acc, c) => acc + (Number(c.memory) || 0), 0);
  return formatCompactBytesSpace(bytes);
});

const activeItemCount = computed(() =>
  viewMode.value === "grouped"
    ? filteredGroups.value.length
    : flatContainers.value.length
);

const totalPages = computed(() =>
  Math.max(1, Math.ceil(activeItemCount.value / pageSize.value))
);

watch([scopeFilter, viewMode, searchFilter, pageSize], () => {
  currentPage.value = 1;
});

watch(totalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp;
});

const paginatedGroups = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  return filteredGroups.value.slice(start, start + pageSize.value);
});

const paginatedFlatContainers = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  return flatContainers.value.slice(start, start + pageSize.value);
});

const rangeStart = computed(() =>
  activeItemCount.value === 0 ? 0 : (currentPage.value - 1) * pageSize.value + 1
);
const rangeEnd = computed(() =>
  Math.min(activeItemCount.value, currentPage.value * pageSize.value)
);
const paginationItems = computed(() =>
  buildPaginationPages(currentPage.value, totalPages.value)
);

function isCollapsed(key) {
  return collapsedGroups.value[key] === true;
}

function toggleGroup(key) {
  collapsedGroups.value = {
    ...collapsedGroups.value,
    [key]: !isCollapsed(key),
  };
}

function stackHealthClass(group) {
  if (group.running > 0 && group.running >= group.containers.length) return "running";
  return group.running > 0 ? "partial" : "stopped";
}

function isHighCpu(cpuVal) {
  return Number(cpuVal || 0) >= 25;
}

function resourceBarPct(c) {
  const cpuPct = Math.min(100, Math.max(0, Number(c.cpu || 0) * 1.6));
  const memPct = c.mem_limit > 0 ? Math.min(100, (Number(c.memory || 0) / c.mem_limit) * 100) : 0;
  return Math.max(3, Math.round(Math.max(cpuPct, memPct)));
}

const isUnhealthy = (c) => c.state === "running" && c.health === "unhealthy";

function statusClass(c) {
  if (isUnhealthy(c)) return "is-unhealthy";
  return c.state === "running" ? "is-running" : "is-stopped";
}

function formatMergedStatus(c) {
  const state = (c.state || "stopped").toLowerCase();
  if (state === "running") {
    const label = isUnhealthy(c) ? "Unhealthy" : "Running";
    const up = formatShortUptime(c.status, state);
    return up ? `${label} · ${up}` : label;
  }
  return capitalize(state);
}

function formatPortsBrief(ports) {
  if (!Array.isArray(ports) || ports.length === 0) return "";
  const shown = ports.slice(0, 2).join(", ");
  return ports.length > 2 ? `${shown} +${ports.length - 2}` : shown;
}

function capitalize(str) {
  if (!str) return "";
  return str.charAt(0).toUpperCase() + str.slice(1);
}

async function copyId(id) {
  try {
    await copyText(id);
    showToast("Copied", "Container ID copied to clipboard", "info");
  } catch {
    showToast("Copy failed", "Clipboard unavailable", "warning");
  }
}

function getContainerActions(c) {
  const actions = [
    { key: "logs", cls: "logs", title: "View logs", onClick: () => goToLogs(c.id) },
  ];
  if (userCanShell(sharedState.currentUser, c.host) && c.state === "running") {
    actions.push({ key: "shell", cls: "shell", icon: "terminal", title: "Shell", onClick: () => goToShell(c.id) });
  }
  if (userCanRestart(sharedState.currentUser, c.host)) {
    actions.push({ key: "restart", cls: "restart", title: "Restart", onClick: () => triggerConfirm(c.id, "restart") });
  }
  if (userCanStop(sharedState.currentUser, c.host) && c.state === "running") {
    actions.push({ key: "stop", cls: "stop", title: "Stop", onClick: () => triggerConfirm(c.id, "stop") });
  } else if (userCanStart(sharedState.currentUser, c.host) && c.state !== "running") {
    actions.push({ key: "start", cls: "start", title: "Start", onClick: () => triggerConfirm(c.id, "start") });
  }
  if (userCanDelete(sharedState.currentUser, c.host)) {
    actions.push({ key: "remove", cls: "delete", title: "Delete", onClick: () => triggerConfirm(c.id, "remove") });
  }
  return actions;
}

function triggerStackConfirm(group, action) {
  pendingStack.value = group;
  pendingStackAction.value = action;
}

async function fetchHostFiles() {
  await Promise.all(shownHosts.value.map(async (host) => {
    const res = await apiFetch("/api/compose", { host }).catch(() => null);
    // An agent of an older version does not have this page.
    hostFiles.value = { ...hostFiles.value, [host]: res?.ok ? await res.json().catch(() => ({})) : {} };
  }));
}

const refreshAll = () => Promise.all([fetchContainers(), fetchHostFiles()]);

onMounted(fetchHostFiles);
watch(shownHosts, fetchHostFiles);

function openEditor(group) {
  const host = editableHosts.value.includes(hostState.active) ? hostState.active : editableHosts.value[0];
  editor.value = group ? { project: group.project, host: group.host } : { project: "", host };
}

const DONE = { start: "Started", stop: "Stopped", restart: "Restarted", remove: "Removed" };

function reportStackAction(group, action, { changed, total, failed }) {
  if (failed.length) {
    const rest = failed.length > 1 ? ` (and ${failed.length - 1} more)` : "";
    showToast("Not everything worked", `${failed[0].name}: ${failed[0].error}${rest}`, "error", 9000);
  } else if (action === "deploy_latest") {
    showToast("Success", changed ? `Updated ${changed} of ${total} containers in ${group.title}.` : `${group.title} already has the latest images.`, "success");
  } else {
    showToast("Success", `${DONE[action]} ${countOf(group)} of ${group.title}.`, "success");
  }
}

async function executeStackAction() {
  if (!pendingStack.value || stackActionPending.value) return;
  const group = pendingStack.value;
  const action = pendingStackAction.value;
  const address = `/api/compose/${encodeURIComponent(group.project)}`;
  stackActionPending.value = group.key;
  try {
    const removesFile = action === "remove" && deletesFile(group);
    const form = new FormData();
    form.append("action", action);
    const res = removesFile
      ? await apiFetch(address, { method: "DELETE", host: group.host })
      : await apiFetch(`${address}/action`, { method: "POST", host: group.host, body: form });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      showToast("Stack Action Failed", data.error || "Operation failed.", "error", 9000);
    } else if (removesFile) {
      showToast("Deleted", `Deleted ${group.title}.${data.kept_data ? " Its folder still holds files of the services, so it was kept." : ""}`, "success", 6000);
    } else {
      reportStackAction(group, action, data);
    }
    await refreshAll();
  } catch {
    showToast("Error", "The action failed. Check your connection.", "error");
  } finally {
    stackActionPending.value = null;
    pendingStack.value = null;
  }
}
</script>

<style scoped>
.compose-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 1.5rem;
}

.compose-panel {
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.panel-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.85rem;
  padding: 0.78rem 1.1rem;
  border-bottom: 1px solid var(--border);
  background: var(--bg-subtle);
  flex-wrap: wrap;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  flex-wrap: wrap;
}

.toolbar-brand-inline {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.toolbar-eyebrow {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: #38bdf8;
}

.toolbar-sep {
  color: var(--text-mute);
}

.toolbar-title {
  margin: 0;
  font-size: 0.96rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--text-main);
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.mem-total-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.38rem 0.7rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 0.74rem;
  color: var(--text-main);
  font-variant-numeric: tabular-nums;
}

.mem-lbl {
  font-size: 0.65rem;
  font-weight: 800;
  color: var(--text-mute);
}

.filter-pills {
  display: flex;
  gap: 0.22rem;
  padding: 0.2rem;
  border-radius: 9px;
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.35rem 0.68rem;
  border-radius: 7px;
  border: none;
  background: transparent;
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.filter-pill:hover {
  color: var(--text-main);
  background: var(--bg-subtle);
}

.filter-pill.active {
  background: #0284c7;
  color: #ffffff;
}

.pill-count {
  font-size: 0.65rem;
  padding: 0.08rem 0.36rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.18);
  font-variant-numeric: tabular-nums;
}

.filter-pill:not(.active) .pill-count {
  background: var(--bg-subtle);
  color: var(--text-mute);
}

.search-box {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.4rem 0.75rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  min-width: 195px;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.search-box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px rgba(var(--accent-rgb), 0.12);
}

.search-box svg {
  color: var(--text-mute);
  flex-shrink: 0;
}

.search-box input {
  background: transparent;
  border: none;
  outline: none;
  color: var(--text-main);
  font-size: 0.78rem;
  font-weight: 600;
  width: 100%;
}

.clear-search-btn {
  background: transparent;
  border: none;
  color: var(--text-mute);
  cursor: pointer;
  font-size: 1rem;
  padding: 0;
  line-height: 1;
}

.view-toggle-group {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  gap: 0.15rem;
}

.view-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.32rem;
  padding: 0.32rem 0.62rem;
  border-radius: 6px;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.74rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.view-toggle-btn:hover {
  color: var(--text-main);
}

.view-toggle-btn.active {
  background: var(--bg-card);
  color: var(--text-main);
  border: 1px solid var(--border);
}

.refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.42rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-main);
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.refresh-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.refresh-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.spinning {
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.compose-loading {
  padding: 2rem;
}

.compose-loading .shimmer {
  min-height: 180px;
  border-radius: 10px;
}

.empty-state {
  padding: 3rem 1.5rem;
  text-align: center;
  color: var(--text-mute);
}

/* Stacks Grouped View */
.stacks-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
  padding: 0.95rem 1.05rem;
}

.stack-card {
  border-radius: 12px;
  border: 1px solid var(--border);
  background: var(--bg-subtle);
  overflow: hidden;
}

.stack-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.9rem;
  padding: 0.75rem 1rem;
  cursor: pointer;
  flex-wrap: wrap;
  transition: background 0.15s ease;
}

.stack-header:hover {
  background: var(--card-hover);
}

.stack-header-left {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  min-width: 0;
  flex: 1;
}

.stack-chevron-btn {
  background: none;
  border: none;
  color: var(--text-mute);
  padding: 0.15rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.stack-chevron-btn svg {
  transition: transform 0.15s ease;
}

.stack-icon {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.stack-icon.running {
  background: rgba(16, 185, 129, 0.12);
  border-color: rgba(16, 185, 129, 0.25);
  color: #10b981;
}

.stack-icon.partial {
  background: rgba(245, 158, 11, 0.12);
  border-color: rgba(245, 158, 11, 0.28);
  color: #f59e0b;
}

.stack-icon.stopped {
  color: var(--text-mute);
}

.stack-title-col {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  min-width: 0;
}

.stack-title-row {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.stack-name {
  margin: 0;
  font-size: 0.92rem;
  font-weight: 800;
  color: var(--text-main);
}

.stack-workdir {
  font-size: 0.68rem;
  color: var(--text-mute);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stack-status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.36rem;
  padding: 0.16rem 0.52rem;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 800;
  border: 1px solid transparent;
}

.stack-status-pill.running {
  background: rgba(16, 185, 129, 0.12);
  border-color: rgba(16, 185, 129, 0.28);
  color: #10b981;
}

.stack-status-pill.partial {
  background: rgba(245, 158, 11, 0.12);
  border-color: rgba(245, 158, 11, 0.28);
  color: #f59e0b;
}

.stack-status-pill.stopped,
.stack-status-pill.is-muted {
  background: var(--bg-input);
  border-color: var(--border);
  color: var(--text-mute);
}

.config-file-chip {
  font-size: 0.67rem;
  font-weight: 600;
  padding: 0.12rem 0.45rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.stack-header-right {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  flex-wrap: wrap;
}

.stack-actions {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-left: 0.25rem;
}

.stack-act-btn {
  padding: 0.26rem 0.6rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 0.71rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.stack-act-btn.start:hover:not(:disabled) {
  border-color: rgba(16, 185, 129, 0.45);
  color: #10b981;
}

.stack-act-btn.restart:hover:not(:disabled) {
  border-color: rgba(56, 189, 248, 0.45);
  color: #38bdf8;
}

.stack-act-btn.stop:hover:not(:disabled),
.stack-act-btn.delete:hover:not(:disabled) {
  border-color: rgba(244, 63, 94, 0.45);
  color: #f43f5e;
}

.stack-act-btn.update:hover:not(:disabled) {
  border-color: rgba(245, 158, 11, 0.5);
  color: #f59e0b;
}

.stack-act-btn.config:hover:not(:disabled) {
  border-color: var(--border-active);
  color: var(--text-main);
}

.stack-act-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.stack-body {
  background: var(--bg-card);
  border-top: 1px solid var(--border);
}

.stack-empty-managed {
  padding: 1rem 1.25rem;
  font-size: 0.76rem;
  color: var(--text-mute);
}

.table-scroll {
  overflow-x: auto;
}

/* Table Cells */
.name-cell-flex {
  display: flex;
  align-items: flex-start;
  gap: 0.6rem;
}

.row-state-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  margin-top: 0.4rem;
  flex-shrink: 0;
}

.row-state-dot.running {
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.row-state-dot.stopped {
  background: var(--text-mute);
}

.name-main {
  display: flex;
  flex-direction: column;
}

.container-title {
  font-weight: 700;
  font-size: 0.85rem;
  color: var(--text-main);
}

.container-subname {
  font-size: 0.72rem;
  font-weight: 500;
  color: var(--text-mute);
  margin-left: 0.25rem;
}

.id-copy-btn {
  background: none;
  border: none;
  padding: 0;
  margin-top: 0.12rem;
  text-align: left;
  font-size: 0.72rem;
  color: var(--text-mute);
  cursor: pointer;
  width: fit-content;
}

.id-copy-btn:hover {
  color: var(--accent);
}

.image-cell-inline {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.image-name {
  font-size: 0.81rem;
  font-weight: 700;
  color: var(--text-main);
  max-width: 190px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.image-tag-pill {
  font-size: 0.67rem;
  font-weight: 600;
  padding: 0.12rem 0.44rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.resource-cell {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 120px;
  max-width: 150px;
}

.resource-nums {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
  font-size: 0.74rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.res-cpu {
  color: var(--text-main);
}

.res-cpu.is-hot {
  color: #f43f5e;
}

.res-mem {
  color: var(--text-dim);
  font-size: 0.71rem;
}

.resource-track {
  height: 3px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.14);
  overflow: hidden;
}

.resource-fill {
  height: 100%;
  border-radius: 999px;
  background: #38bdf8;
  transition: width 0.25s ease, background 0.2s ease;
}

.resource-fill.is-hot {
  background: #f43f5e;
}

.ports-badge {
  font-size: 0.72rem;
  padding: 0.16rem 0.46rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-dim);
}

.status-pill {
  white-space: nowrap;
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.69rem;
  font-weight: 800;
  padding: 0.25rem 0.6rem;
  border-radius: 999px;
  border: 1px solid transparent;
}

.status-pill.is-running {
  color: var(--success);
  background: rgba(var(--success-rgb), 0.1);
  border-color: rgba(var(--success-rgb), 0.2);
}

.status-pill.is-stopped {
  color: var(--text-mute);
  background: var(--bg-subtle);
  border-color: var(--border);
}

.pulse-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
  background: currentColor;
}

/* Action buttons */
.action-group {
  display: flex;
  justify-content: flex-end;
}

.action-cluster {
  display: inline-flex;
  gap: 0.25rem;
}

.icon-btn {
  width: 28px;
  height: 28px;
  border-radius: 7px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-dim);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.icon-btn:hover {
  background: var(--bg-input);
  color: var(--text-main);
  border-color: var(--border);
}

.icon-btn.delete:hover {
  color: var(--error);
  background: rgba(var(--error-rgb), 0.12);
  border-color: rgba(var(--error-rgb), 0.3);
}

/* Compact List View */
.compact-list-wrap {
  display: flex;
  flex-direction: column;
}

.compact-list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.85rem;
  padding: 0.62rem 1.1rem;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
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
  gap: 0.55rem;
  min-width: 0;
  flex: 1;
  flex-wrap: wrap;
}

.list-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.list-dot.running {
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.list-dot.stopped {
  background: var(--text-mute);
}

.compose-proj-chip {
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.14rem 0.45rem;
  border-radius: 5px;
  background: rgba(14, 165, 233, 0.12);
  border: 1px solid rgba(56, 189, 248, 0.25);
  color: #38bdf8;
}

.compose-proj-chip.is-standalone {
  background: var(--bg-input);
  border-color: var(--border);
  color: var(--text-mute);
}

.list-name {
  font-size: 0.84rem;
  font-weight: 700;
  color: var(--text-main);
}

.list-id-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.28rem;
  padding: 0.14rem 0.4rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
  font-size: 0.68rem;
  cursor: pointer;
}

.list-image-chip {
  padding: 0.14rem 0.46rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 0.7rem;
  font-weight: 600;
}

.list-ports-meta {
  font-size: 0.7rem;
  color: var(--text-mute);
}

.list-row-right {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  flex-shrink: 0;
}

.list-uptime-pill {
  font-size: 0.68rem;
  font-weight: 700;
  padding: 0.18rem 0.5rem;
  border-radius: 6px;
  border: 1px solid transparent;
}

.list-uptime-pill.is-running {
  background: rgba(16, 185, 129, 0.12);
  border-color: rgba(16, 185, 129, 0.3);
  color: #10b981;
}

.list-uptime-pill.is-stopped {
  background: var(--bg-subtle);
  border-color: var(--border);
  color: var(--text-mute);
}

.list-metric-pill {
  font-size: 0.69rem;
  font-weight: 700;
  padding: 0.18rem 0.5rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-variant-numeric: tabular-nums;
}

.list-metric-pill.is-hot {
  background: rgba(244, 63, 94, 0.14);
  border-color: rgba(244, 63, 94, 0.35);
  color: #f43f5e;
}

.list-actions {
  display: inline-flex;
  align-items: center;
  gap: 0.22rem;
}

/* Pagination */
.table-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  padding: 0.75rem 1.1rem;
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--text-mute);
  border-top: 1px solid var(--border);
  background: var(--bg-subtle);
}

.footer-left-meta {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  flex-wrap: wrap;
}

.rows-select-wrap {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}

.rows-select {
  padding: 0.2rem 0.45rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  font-size: 0.72rem;
  font-weight: 700;
  outline: none;
}

.pagination-controls {
  display: inline-flex;
  align-items: center;
  gap: 0.28rem;
}

.page-btn {
  padding: 0.26rem 0.58rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
}

.page-btn.active {
  background: #0284c7;
  border-color: #0284c7;
  color: #ffffff;
}

.page-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.page-ellipsis {
  padding: 0 0.25rem;
}

.mono {
  font-family: var(--font-mono);
}

@media (max-width: 960px) {
  .panel-toolbar {
    flex-direction: column;
    align-items: stretch;
  }
  .toolbar-left,
  .toolbar-right {
    width: 100%;
  }
  .search-box {
    flex: 1;
    min-width: 0;
  }
  .compact-list-row {
    flex-direction: column;
    align-items: flex-start;
  }
  .list-row-right {
    width: 100%;
    flex-wrap: wrap;
    justify-content: space-between;
  }
}

.new-stack-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.42rem 0.85rem;
  border-radius: 8px;
  border: 1px solid #0284c7;
  background: #0284c7;
  color: #ffffff;
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.new-stack-btn:hover:not(:disabled) {
  background: #0369a1;
  border-color: #0369a1;
}

.new-stack-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.host-error {
  margin: 0;
  padding: 0.6rem 1.1rem;
  font-size: 0.82rem;
  color: var(--error);
  border-bottom: 1px solid var(--border);
}

.host-badge {
  padding: 0.05rem 0.4rem;
  border-radius: 5px;
  font-size: 0.68rem;
  font-weight: 700;
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.12);
}

.status-pill.is-unhealthy,
.list-uptime-pill.is-unhealthy {
  background: rgba(var(--error-rgb), 0.12);
  border-color: rgba(var(--error-rgb), 0.3);
  color: var(--error);
}

@media (max-width: 850px) {
  .stacks-wrap {
    padding: 0.7rem;
  }
  .stack-header-left {
    flex: 1 1 100%;
  }
  .stack-workdir {
    white-space: normal;
    overflow-wrap: anywhere;
  }
  .stack-actions {
    flex-wrap: wrap;
    margin-left: 0;
  }
  .resource-cell {
    width: 150px;
  }
}

@media (max-width: 600px) {
  .search-box {
    flex: 1 1 100%;
    order: -1;
  }
  .filter-pills {
    max-width: 100%;
    overflow-x: auto;
  }
  .filter-pill {
    white-space: nowrap;
  }
}
</style>
