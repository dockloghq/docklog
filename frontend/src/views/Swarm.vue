<template>
  <div class="swarm-view animate-fade-in">
    <div v-if="!isSwarmActive" class="swarm-unavailable-banner">
      <div class="banner-icon">
        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="8" x2="12" y2="12"></line>
          <line x1="12" y1="16" x2="12.01" y2="16"></line>
        </svg>
      </div>
      <div>
        <strong>Docker Swarm is not active on this host.</strong>
        <p>
          Run <code>docker swarm init</code> to initialize a Swarm cluster or <code>docker swarm join</code> to join an existing cluster.
        </p>
      </div>
    </div>
    <div v-else-if="fetchError" class="swarm-unavailable-banner error-banner">
      <div class="banner-icon">
        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="15" y1="9" x2="9" y2="15"></line>
          <line x1="9" y1="9" x2="15" y2="15"></line>
        </svg>
      </div>
      <div>
        <strong>Could not load Docker Swarm data.</strong>
        <p>{{ fetchError }}</p>
      </div>
    </div>

    <!-- Main Panel -->
    <section class="swarm-panel">
      <div class="panel-toolbar">
        <div class="toolbar-left">
          <div class="toolbar-brand-inline">
            <span class="toolbar-eyebrow">CLUSTER</span>
            <h1 class="toolbar-title">Docker Swarm</h1>
          </div>

          <div class="filter-pills">
            <button
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'services' }"
              @click="switchTab('services')"
            >
              <span>Services</span>
              <span class="pill-count">{{ swarmServices.length }}</span>
            </button>
            <button
              v-if="canViewSystem"
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'nodes' }"
              @click="switchTab('nodes')"
            >
              <span>Nodes</span>
              <span class="pill-count">{{ swarmNodes.length }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'tasks' }"
              @click="switchTab('tasks')"
            >
              <span>Tasks</span>
              <span class="pill-count">{{ swarmTasks.length }}</span>
            </button>
            <button
              v-if="canViewSystem"
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'secrets' }"
              @click="switchTab('secrets')"
            >
              <span>Secrets</span>
              <span class="pill-count">{{ swarmSecrets.length }}</span>
            </button>
            <button
              v-if="canViewSystem"
              type="button"
              class="filter-pill"
              :class="{ active: activeTab === 'configs' }"
              @click="switchTab('configs')"
            >
              <span>Configs</span>
              <span class="pill-count">{{ swarmConfigs.length }}</span>
            </button>
          </div>

          <div v-if="swarmOverview && swarmOverview.active" class="cluster-summary-pill mono">
            <span class="summary-running">
              <span class="summary-dot"></span>
              <span>{{ swarmOverview.running_tasks_count }} Running</span>
            </span>
            <span v-if="canViewSystem" class="summary-sep">|</span>
            <span v-if="canViewSystem" class="summary-nodes">
              <strong>{{ swarmOverview.managers_count }}</strong> Mgr · <strong>{{ swarmOverview.workers_count }}</strong> Wkr
            </span>
          </div>
        </div>

        <div class="toolbar-right">
          <div class="search-box">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.4">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              type="text"
              v-model="searchFilter"
              :placeholder="searchPlaceholder"
            />
            <button v-if="searchFilter" type="button" class="clear-search-btn" @click="searchFilter = ''">×</button>
          </div>

          <div class="view-toggle-group" role="group" aria-label="View mode">
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: viewMode === 'table' }"
              @click="viewMode = 'table'"
              title="Table View"
            >
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2">
                <rect x="3" y="3" width="18" height="18" rx="2"></rect>
                <line x1="3" y1="9" x2="21" y2="9"></line>
                <line x1="3" y1="15" x2="21" y2="15"></line>
              </svg>
              <span>Table</span>
            </button>
            <button
              type="button"
              class="view-toggle-btn"
              :class="{ active: viewMode === 'list' }"
              @click="viewMode = 'list'"
              title="Compact List View"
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

          <button type="button" class="refresh-btn" @click="fetchSwarmData" :disabled="loading" title="Refresh">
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
        </div>
      </div>

      <!-- Services Tab -->
      <div v-if="activeTab === 'services'" class="swarm-content-area">
        <div v-if="filteredServices.length === 0" class="empty-state">
          <p>No Swarm services found.</p>
        </div>

        <!-- Services Table View -->
        <div v-else-if="viewMode === 'table'" class="table-scroll">
          <table class="premium-table card-table">
            <thead>
              <tr>
                <th style="min-width: 190px;">Service</th>
                <th>Image</th>
                <th>Mode</th>
                <th>Replicas</th>
                <th>Ports</th>
                <th>Created</th>
                <th class="text-right" style="min-width: 150px;">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="svc in paginatedServices"
                :key="svc.id"
                class="clickable-row"
                @click="goToServiceDetail(svc.id)"
              >
                <td data-label="Service">
                  <div class="name-cell-flex">
                    <div class="container-avatar" :class="serviceHealthClass(svc)">
                      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2">
                        <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                        <polyline points="2 17 12 22 22 17"></polyline>
                        <polyline points="2 12 12 17 22 12"></polyline>
                      </svg>
                    </div>
                    <div class="name-main">
                      <router-link
                        :to="`/swarm/services/${encodeURIComponent(svc.id)}`"
                        class="service-link"
                        @click.stop
                      >
                        <span class="container-title" :title="svc.name">{{ svc.name }}</span>
                      </router-link>
                      <button
                        type="button"
                        class="container-id id-copy-btn mono"
                        @click.stop="copyId(svc.id, 'Service ID')"
                        title="Copy service ID"
                      >
                        {{ svc.id.substring(0, 12) }}
                      </button>
                    </div>
                  </div>
                </td>
                <td data-label="Image">
                  <div class="image-cell-inline" :title="svc.image">
                    <span class="image-name mono">{{ splitImageRef(svc.image).repo }}</span>
                    <span v-if="splitImageRef(svc.image).tag" class="image-tag-pill mono">
                      {{ splitImageRef(svc.image).tag }}
                    </span>
                  </div>
                </td>
                <td data-label="Mode">
                  <span class="mode-badge" :class="svc.mode === 'global' ? 'is-global' : 'is-replicated'">
                    {{ svc.mode }}
                  </span>
                </td>
                <td data-label="Replicas" @click.stop>
                  <div class="replicas-cell-flex">
                    <button
                      v-if="svc.mode === 'replicated' && canRestart"
                      type="button"
                      class="step-mini-btn"
                      :disabled="svc.replicas <= 0 || quickScaleLoadingId === svc.id"
                      @click="quickScale(svc, -1)"
                      title="Scale down by 1"
                    >
                      −
                    </button>
                    <span class="replica-inline">
                      <span class="replica-dot" :class="serviceHealthClass(svc)"></span>
                      <strong class="mono">{{ svc.running }} / {{ svc.mode === 'global' ? svc.running : svc.replicas }}</strong>
                    </span>
                    <button
                      v-if="svc.mode === 'replicated' && canRestart"
                      type="button"
                      class="step-mini-btn"
                      :disabled="quickScaleLoadingId === svc.id"
                      @click="quickScale(svc, 1)"
                      title="Scale up by 1"
                    >
                      +
                    </button>
                  </div>
                </td>
                <td data-label="Ports">
                  <span v-if="svc.ports && svc.ports.length > 0" class="ports-badge">
                    {{ svc.ports.join(', ') }}
                  </span>
                  <span v-else class="text-muted mono">—</span>
                </td>
                <td data-label="Created" class="date-cell">
                  <span class="date-label mono">{{ formatSwarmDate(svc.created_at) }}</span>
                </td>
                <td data-label="Actions" class="text-right action-cell" @click.stop>
                  <div class="action-group justify-end">
                    <div class="action-cluster clean">
                      <button
                        v-if="svc.mode === 'replicated' && canRestart"
                        class="icon-btn scale-btn"
                        @click="openScaleModal(svc)"
                        data-tooltip="Set replica count"
                        type="button"
                      >
                        <AppIcon name="refresh" :size="14" :stroke-width="2.2" />
                      </button>
                      <button
                        class="icon-btn tasks-btn"
                        @click="viewServiceTasks(svc.name)"
                        data-tooltip="View tasks"
                        type="button"
                      >
                        <AppIcon name="containers" :size="14" />
                      </button>
                      <button
                        class="icon-btn logs-btn"
                        @click="viewServiceLogs(svc.id, svc.name)"
                        data-tooltip="Service logs"
                        type="button"
                      >
                        <AppIcon name="logsBubble" :size="14" />
                      </button>
                      <span v-if="canDelete" class="action-divider"></span>
                      <button
                        v-if="canDelete"
                        class="icon-btn delete-btn"
                        @click="confirmDeleteService(svc)"
                        data-tooltip="Delete service"
                        type="button"
                      >
                        <AppIcon name="trash" :size="14" />
                      </button>
                    </div>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Services Compact List View -->
        <div v-else class="compact-list-wrap">
          <div
            v-for="svc in paginatedServices"
            :key="'svc-list-' + svc.id"
            class="compact-list-row"
            @click="goToServiceDetail(svc.id)"
          >
            <div class="list-row-left">
              <span class="list-dot" :class="serviceHealthClass(svc)"></span>
              <router-link
                :to="`/swarm/services/${encodeURIComponent(svc.id)}`"
                class="service-link"
                @click.stop
              >
                <span class="list-name">{{ svc.name }}</span>
              </router-link>
              <span class="list-image-plain mono" :title="svc.image">{{ svc.image }}</span>
              <span class="mode-badge" :class="svc.mode === 'global' ? 'is-global' : 'is-replicated'">
                {{ svc.mode }}
              </span>
            </div>

            <div class="list-row-right" @click.stop>
              <span class="list-ports-meta mono">
                {{ svc.ports && svc.ports.length ? svc.ports.join(', ') : '—' }}
              </span>
              <strong class="list-replicas-label mono">
                {{ svc.running }}/{{ svc.mode === 'global' ? svc.running : svc.replicas }} replicas
              </strong>
              <div v-if="svc.mode === 'replicated' && canRestart" class="scale-steppers">
                <button
                  type="button"
                  class="step-mini-btn"
                  :disabled="svc.replicas <= 0 || quickScaleLoadingId === svc.id"
                  @click="quickScale(svc, -1)"
                  title="Scale down by 1"
                >
                  −
                </button>
                <button
                  type="button"
                  class="step-mini-btn"
                  :disabled="quickScaleLoadingId === svc.id"
                  @click="quickScale(svc, 1)"
                  title="Scale up by 1"
                >
                  +
                </button>
              </div>
              <button
                type="button"
                class="list-logs-btn"
                @click="viewServiceLogs(svc.id, svc.name)"
              >
                Logs
              </button>
              <button
                type="button"
                class="icon-btn list-icon-btn tasks-btn"
                @click="viewServiceTasks(svc.name)"
                data-tooltip="View tasks"
              >
                <AppIcon name="containers" :size="13" />
              </button>
              <button
                v-if="canDelete"
                type="button"
                class="icon-btn list-icon-btn delete-btn"
                @click="confirmDeleteService(svc)"
                data-tooltip="Delete service"
              >
                <AppIcon name="trash" :size="13" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Nodes Tab -->
      <div v-if="activeTab === 'nodes'" class="swarm-content-area">
        <div v-if="filteredNodes.length === 0" class="empty-state">
          <p>No Swarm nodes found.</p>
        </div>

        <div v-else-if="viewMode === 'table'" class="table-scroll">
          <table class="premium-table card-table">
            <thead>
              <tr>
                <th>Hostname</th>
                <th>Role</th>
                <th>Status</th>
                <th>Availability</th>
                <th>Engine</th>
                <th>CPUs / Memory</th>
                <th class="text-right">Manage</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="node in paginatedNodes" :key="node.id">
                <td data-label="Hostname" class="name-cell">
                  <div class="container-title" :title="node.hostname">
                    {{ node.hostname }}
                    <span v-if="node.leader" class="leader-badge">Leader</span>
                  </div>
                  <button
                    type="button"
                    class="container-id id-copy-btn mono"
                    @click="copyId(node.id, 'Node ID')"
                    title="Copy node ID"
                  >
                    {{ node.id.substring(0, 12) }}
                  </button>
                </td>
                <td data-label="Role">
                  <span class="node-role-pill" :class="node.manager ? 'is-manager' : 'is-worker'">
                    {{ node.role }}
                  </span>
                </td>
                <td data-label="Status">
                  <span class="node-state-pill" :class="node.state === 'ready' ? 'is-ready' : 'is-down'">
                    {{ node.state }}
                  </span>
                </td>
                <td data-label="Availability">
                  <span class="avail-pill" :class="'avail-' + node.availability">
                    {{ node.availability }}
                  </span>
                </td>
                <td data-label="Engine" class="text-muted mono-text">
                  {{ node.engine_version || '—' }}
                </td>
                <td data-label="CPUs / Memory" class="text-muted mono-text">
                  {{ node.cpus }} CPUs / {{ formatMemory(node.memory) }}
                </td>
                <td data-label="Manage" class="text-right">
                  <div class="availability-actions" v-if="isAdmin">
                    <select
                      :value="node.availability"
                      @change="handleAvailabilityChange(node, $event.target.value)"
                      class="avail-select"
                    >
                      <option value="active">Active</option>
                      <option value="pause">Pause</option>
                      <option value="drain">Drain</option>
                    </select>
                  </div>
                  <span v-else class="text-muted">—</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Nodes Compact List View -->
        <div v-else class="compact-list-wrap">
          <div v-for="node in paginatedNodes" :key="'node-list-' + node.id" class="compact-list-row static-row">
            <div class="list-row-left">
              <span class="list-name">
                {{ node.hostname }}
                <span v-if="node.leader" class="leader-badge">Leader</span>
              </span>
              <span class="node-role-text" :class="node.manager ? 'is-manager' : 'is-worker'">
                {{ node.role }}
              </span>
              <span class="list-ports-meta mono">· Engine {{ node.engine_version || 'N/A' }}</span>
            </div>

            <div class="list-row-right">
              <span class="list-ports-meta mono">{{ node.cpus }} CPUs / {{ formatMemory(node.memory) }}</span>
              <span class="node-avail-text" :class="'avail-text-' + node.availability">
                {{ capitalize(node.availability) }}
              </span>
              <select
                v-if="isAdmin"
                :value="node.availability"
                @change="handleAvailabilityChange(node, $event.target.value)"
                class="avail-select compact"
                title="Change node availability"
              >
                <option value="active">Active</option>
                <option value="pause">Pause</option>
                <option value="drain">Drain</option>
              </select>
            </div>
          </div>
        </div>
      </div>

      <!-- Tasks Tab -->
      <div v-if="activeTab === 'tasks'" class="swarm-content-area">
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

      <div v-if="activeTab === 'secrets'" class="swarm-content-area">
        <div class="premium-table-container">
          <table class="premium-table swarm-table card-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>ID</th>
                <th>Created</th>
                <th>Updated</th>
              </tr>
            </thead>
            <tbody v-if="filteredSecrets.length > 0">
              <tr v-for="sec in filteredSecrets" :key="sec.id">
                <td data-label="Name"><strong class="mono">{{ sec.name }}</strong></td>
                <td data-label="ID"><span class="mono text-muted">{{ sec.id.slice(0, 12) }}</span></td>
                <td data-label="Created"><span class="mono text-muted">{{ sec.created_at ? new Date(sec.created_at).toLocaleString() : '—' }}</span></td>
                <td data-label="Updated"><span class="mono text-muted">{{ sec.updated_at ? new Date(sec.updated_at).toLocaleString() : '—' }}</span></td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr>
                <td colspan="4" class="empty-table-cell">No Swarm secrets found.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div v-if="activeTab === 'configs'" class="swarm-content-area">
        <div class="premium-table-container">
          <table class="premium-table swarm-table card-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>ID</th>
                <th>Created</th>
                <th>Updated</th>
              </tr>
            </thead>
            <tbody v-if="filteredConfigs.length > 0">
              <tr v-for="cfg in filteredConfigs" :key="cfg.id">
                <td data-label="Name"><strong class="mono">{{ cfg.name }}</strong></td>
                <td data-label="ID"><span class="mono text-muted">{{ cfg.id.slice(0, 12) }}</span></td>
                <td data-label="Created"><span class="mono text-muted">{{ cfg.created_at ? new Date(cfg.created_at).toLocaleString() : '—' }}</span></td>
                <td data-label="Updated"><span class="mono text-muted">{{ cfg.updated_at ? new Date(cfg.updated_at).toLocaleString() : '—' }}</span></td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr>
                <td colspan="4" class="empty-table-cell">No Swarm configs found.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Pagination Footer -->
      <div v-if="activeListLength > 0" class="table-footer">
        <div class="footer-left-meta">
          <span>
            Showing <strong>{{ rangeStart }}–{{ rangeEnd }}</strong> of <strong>{{ activeListLength }}</strong> {{ activeTabLabel }}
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
          <template v-for="(p, idx) in paginationItems" :key="`sp-${idx}-${p}`">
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

    <!-- Scale Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="scalingService" class="modal-overlay" @click.self="scalingService = null">
          <div class="modal-content shadow-2xl scale-modal-content">
            <div class="scale-modal-header">
              <div class="scale-header-icon">
                <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2.2">
                  <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                  <polyline points="2 17 12 22 22 17"></polyline>
                  <polyline points="2 12 12 17 22 12"></polyline>
                </svg>
              </div>
              <div class="scale-header-title">
                <h3>Scale Service</h3>
                <span class="scale-service-chip">{{ scalingService.name }}</span>
              </div>
              <button class="scale-close-btn" @click="scalingService = null">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>

            <p class="scale-modal-sub">
              Set the desired number of running replicas for this Swarm service. Tasks will automatically be rebalanced across available cluster nodes.
            </p>

            <div class="scale-stepper-wrap">
              <label for="replicas-input" class="scale-input-label">Target Replicas</label>
              <div class="scale-counter-box">
                <button
                  type="button"
                  class="stepper-btn"
                  @click="targetReplicas = Math.max(0, targetReplicas - 1)"
                  :disabled="targetReplicas <= 0 || scaleLoading"
                >
                  −
                </button>
                <input
                  id="replicas-input"
                  type="number"
                  min="0"
                  max="1000"
                  v-model.number="targetReplicas"
                  class="scale-input-number"
                  :disabled="scaleLoading"
                />
                <button
                  type="button"
                  class="stepper-btn"
                  @click="targetReplicas = targetReplicas + 1"
                  :disabled="scaleLoading"
                >
                  +
                </button>
              </div>
            </div>

            <div class="scale-actions">
              <button class="scale-btn-cancel" @click="scalingService = null" :disabled="scaleLoading">
                Cancel
              </button>
              <button class="scale-btn-submit" @click="applyScale" :disabled="scaleLoading">
                {{ scaleLoading ? 'Scaling Service...' : 'Apply Scale' }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- Live Logs Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="activeLogService" class="modal-overlay" @click.self="closeServiceLogs">
          <div class="modal-content shadow-2xl logs-modal-box">
            <div class="logs-modal-header">
              <div>
                <h3>Live Logs: {{ activeLogService.name }}</h3>
                <span class="container-id">{{ activeLogService.id }}</span>
              </div>
              <button class="scale-close-btn" @click="closeServiceLogs">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>
            <div class="logs-stream-container">
              <div v-if="serviceLogLines.length === 0" class="logs-loading">
                Connecting and streaming service logs...
              </div>
              <div v-for="(line, idx) in serviceLogLines" :key="idx" class="log-row" :class="line.stream">
                <span class="log-time">{{ line.timestamp }}</span>
                <span class="log-text">{{ line.message }}</span>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import AppIcon from '../components/AppIcon.vue';
import { apiFetch } from "../utils/apiFetch";
import {
  useSwarm,
  startSwarmPolling,
  stopSwarmPolling,
  formatSwarmDate,
  formatMemory,
} from '../composables/useSwarm';
import {
  sharedState,
  showToast,
  userCanRestart,
  userCanViewSystem,
  userCanDelete,
  splitImageRef,
  buildPaginationPages,
} from '../utils/sharedState';

const {
  swarmOverview,
  swarmServices,
  swarmNodes,
  swarmTasks,
  loading,
  fetchError,
  fetchSwarmData,
  scaleService,
  deleteService,
  updateNodeAvailability,
} = useSwarm();

const router = useRouter();

const activeTab = ref('services');
const swarmSecrets = ref([]);
const swarmConfigs = ref([]);

async function fetchSwarmSecretsAndConfigs() {
  if (!canViewSystem.value) return;
  try {
    const [secRes, cfgRes] = await Promise.all([
      apiFetch('/api/swarm/secrets'),
      apiFetch('/api/swarm/configs'),
    ]);
    if (secRes.ok) {
      const secData = await secRes.json();
      swarmSecrets.value = Array.isArray(secData) ? secData : [];
    }
    if (cfgRes.ok) {
      const cfgData = await cfgRes.json();
      swarmConfigs.value = Array.isArray(cfgData) ? cfgData : [];
    }
  } catch {
    // ignore
  }
}

const filteredSecrets = computed(() => {
  const list = Array.isArray(swarmSecrets.value) ? swarmSecrets.value : [];
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return list;
  return list.filter((s) => s.name?.toLowerCase().includes(q) || s.id?.toLowerCase().includes(q));
});

const filteredConfigs = computed(() => {
  const list = Array.isArray(swarmConfigs.value) ? swarmConfigs.value : [];
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return list;
  return list.filter((c) => c.name?.toLowerCase().includes(q) || c.id?.toLowerCase().includes(q));
});
const viewMode = ref('table');
const searchFilter = ref('');
const currentPage = ref(1);
const pageSize = ref(10);
const quickScaleLoadingId = ref(null);

function switchTab(tab) {
  activeTab.value = tab;
  searchFilter.value = '';
  currentPage.value = 1;
}

const scalingService = ref(null);
const targetReplicas = ref(1);
const scaleLoading = ref(false);

const activeLogService = ref(null);
const serviceLogLines = ref([]);
let logSocket = null;

const isSwarmActive = computed(() => {
  return swarmOverview.value ? swarmOverview.value.active : sharedState.swarmActive;
});

const isAdmin = computed(() => {
  return sharedState.currentUser?.is_admin === true || sharedState.isAuthDisabled;
});

const canViewSystem = computed(() => userCanViewSystem(sharedState.currentUser));

const canRestart = computed(() => {
  return userCanRestart(sharedState.currentUser);
});

const canDelete = computed(() => {
  return userCanDelete(sharedState.currentUser);
});

const searchPlaceholder = computed(() => {
  if (activeTab.value === 'nodes') return 'Filter nodes...';
  if (activeTab.value === 'tasks') return 'Filter tasks...';
  if (activeTab.value === 'secrets') return 'Filter secrets...';
  if (activeTab.value === 'configs') return 'Filter configs...';
  return 'Filter services...';
});

function serviceHealthClass(svc) {
  if (svc.running > 0 && (svc.mode === 'global' || svc.running >= svc.replicas)) {
    return 'running';
  }
  if (svc.running > 0) return 'partial';
  return 'stopped';
}

function capitalize(str) {
  if (!str) return '';
  return str.charAt(0).toUpperCase() + str.slice(1);
}

function taskStateTextClass(state) {
  if (state === 'running') return 'is-running';
  if (state === 'failed' || state === 'rejected') return 'is-failed';
  return 'is-muted';
}

function goToServiceDetail(serviceId) {
  router.push(`/swarm/services/${encodeURIComponent(serviceId)}`);
}

async function copyId(id, label = 'ID') {
  try {
    await navigator.clipboard.writeText(id.substring(0, 12));
    showToast('Copied', `${label} copied to clipboard`, 'info');
  } catch {
    showToast('Copy failed', 'Clipboard unavailable', 'warning');
  }
}

async function quickScale(svc, delta) {
  if (quickScaleLoadingId.value === svc.id) return;
  const next = Math.max(0, (svc.replicas || 0) + delta);
  if (next === svc.replicas) return;
  quickScaleLoadingId.value = svc.id;
  try {
    await scaleService(svc.id, next);
    showToast('Scaled', `${svc.name} replicas set to ${next}`, 'success');
  } catch (err) {
    showToast('Scale Failed', err.message, 'error');
  } finally {
    quickScaleLoadingId.value = null;
  }
}

const filteredServices = computed(() => {
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return swarmServices.value;
  return swarmServices.value.filter(
    (s) =>
      (s.name || '').toLowerCase().includes(q) ||
      (s.image || '').toLowerCase().includes(q) ||
      (s.id || '').toLowerCase().includes(q)
  );
});

const filteredNodes = computed(() => {
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return swarmNodes.value;
  return swarmNodes.value.filter(
    (n) =>
      (n.hostname || '').toLowerCase().includes(q) ||
      (n.role || '').toLowerCase().includes(q) ||
      (n.id || '').toLowerCase().includes(q) ||
      (n.availability || '').toLowerCase().includes(q)
  );
});

const filteredTasks = computed(() => {
  const q = searchFilter.value.trim().toLowerCase();
  if (!q) return swarmTasks.value;
  return swarmTasks.value.filter(
    (t) =>
      (t.service_name || '').toLowerCase().includes(q) ||
      (t.node_hostname || '').toLowerCase().includes(q) ||
      (t.current_state || '').toLowerCase().includes(q) ||
      (t.id || '').toLowerCase().includes(q)
  );
});

const activeListLength = computed(() => {
  if (activeTab.value === 'nodes') return filteredNodes.value.length;
  if (activeTab.value === 'tasks') return filteredTasks.value.length;
  if (activeTab.value === 'secrets') return filteredSecrets.value.length;
  if (activeTab.value === 'configs') return filteredConfigs.value.length;
  return filteredServices.value.length;
});

const activeTabLabel = computed(() => {
  const n = activeListLength.value;
  if (activeTab.value === 'nodes') return n === 1 ? 'node' : 'nodes';
  if (activeTab.value === 'tasks') return n === 1 ? 'task' : 'tasks';
  if (activeTab.value === 'secrets') return n === 1 ? 'secret' : 'secrets';
  if (activeTab.value === 'configs') return n === 1 ? 'config' : 'configs';
  return n === 1 ? 'service' : 'services';
});

const totalPages = computed(() =>
  Math.max(1, Math.ceil(activeListLength.value / pageSize.value))
);

watch([searchFilter, pageSize], () => {
  currentPage.value = 1;
});

watch(totalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp;
});

const paginatedServices = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  return filteredServices.value.slice(start, start + pageSize.value);
});

const paginatedNodes = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  return filteredNodes.value.slice(start, start + pageSize.value);
});

const paginatedTasks = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  return filteredTasks.value.slice(start, start + pageSize.value);
});

const rangeStart = computed(() =>
  activeListLength.value === 0 ? 0 : (currentPage.value - 1) * pageSize.value + 1
);

const rangeEnd = computed(() =>
  Math.min(activeListLength.value, currentPage.value * pageSize.value)
);

const paginationItems = computed(() =>
  buildPaginationPages(currentPage.value, totalPages.value)
);

function openScaleModal(svc) {
  scalingService.value = svc;
  targetReplicas.value = svc.replicas;
}

async function applyScale() {
  if (!scalingService.value) return;
  scaleLoading.value = true;
  try {
    await scaleService(scalingService.value.id, targetReplicas.value);
    showToast('Success', `Scaled ${scalingService.value.name} to ${targetReplicas.value} replicas`, 'success');
    scalingService.value = null;
  } catch (err) {
    showToast('Scale Failed', err.message, 'error');
  } finally {
    scaleLoading.value = false;
  }
}

async function confirmDeleteService(svc) {
  if (!confirm(`Are you sure you want to delete Swarm service "${svc.name}"?`)) {
    return;
  }
  try {
    await deleteService(svc.id);
    showToast('Service Deleted', `Deleted service ${svc.name}`, 'success');
  } catch (err) {
    showToast('Delete Failed', err.message, 'error');
  }
}

async function handleAvailabilityChange(node, newAvail) {
  try {
    await updateNodeAvailability(node.id, newAvail);
    showToast('Node Updated', `${node.hostname} availability set to ${newAvail}`, 'success');
  } catch (err) {
    showToast('Update Failed', err.message, 'error');
  }
}

function viewServiceTasks(serviceName) {
  activeTab.value = 'tasks';
  searchFilter.value = serviceName;
  currentPage.value = 1;
}

function viewServiceLogs(serviceId) {
  router.push({ path: '/logs', query: { s: serviceId } });
}

function closeServiceLogs() {
  if (logSocket) {
    logSocket.close();
    logSocket = null;
  }
  activeLogService.value = null;
  serviceLogLines.value = [];
}

onMounted(() => {
  fetchSwarmSecretsAndConfigs();
  startSwarmPolling();
});

onUnmounted(() => {
  stopSwarmPolling();
  closeServiceLogs();
});
</script>

<style scoped>
.swarm-view {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding-bottom: 1.5rem;
}

.swarm-unavailable-banner {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 1rem 1.25rem;
  border-radius: var(--radius-lg);
  background: rgba(var(--warning-rgb, 234, 179, 8), 0.1);
  border: 1px solid rgba(var(--warning-rgb, 234, 179, 8), 0.3);
  color: var(--text-main);
}

.swarm-unavailable-banner.error-banner {
  background: rgba(var(--error-rgb, 239, 68, 68), 0.1);
  border-color: rgba(var(--error-rgb, 239, 68, 68), 0.3);
}

.banner-icon {
  color: var(--warning, #eab308);
  flex-shrink: 0;
  margin-top: 2px;
}

.error-banner .banner-icon {
  color: var(--error, #ef4444);
}

.swarm-panel {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 108px);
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

.cluster-summary-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.36rem 0.72rem;
  border-radius: 9px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 0.73rem;
  color: var(--text-dim);
  white-space: nowrap;
}

.summary-running {
  display: inline-flex;
  align-items: center;
  gap: 0.38rem;
  color: #10b981;
  font-weight: 700;
}

.summary-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.summary-sep {
  color: var(--border);
}

.summary-nodes strong {
  color: var(--text-main);
  font-weight: 800;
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
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--text-dim);
  cursor: pointer;
  background: transparent;
  border: none;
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
  min-width: 190px;
  transition: border-color 0.2s, box-shadow 0.2s;
  position: relative;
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

.swarm-content-area {
  width: 100%;
}

.table-scroll {
  overflow-x: auto;
}

.table-scroll .premium-table th,
.table-scroll .premium-table td {
  padding-inline: 0.7rem;
}

.mono {
  font-family: var(--font-mono);
}

/* Table cells matching ContainerTable.vue */
.name-cell-flex {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  min-width: 0;
}

.container-avatar {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.container-avatar.running {
  background: rgba(14, 165, 233, 0.12);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.25);
}

.container-avatar.partial {
  background: rgba(245, 158, 11, 0.12);
  color: #f59e0b;
  border-color: rgba(245, 158, 11, 0.3);
}

.container-avatar.stopped {
  background: var(--bg-subtle);
  color: var(--text-mute);
}

.name-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.id-copy-btn {
  background: none;
  border: none;
  padding: 0;
  margin-top: 0.15rem;
  text-align: left;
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
  gap: 0.42rem;
  min-width: 0;
}

.image-name {
  font-weight: 700;
  font-size: 0.82rem;
  color: var(--text-main);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 190px;
}

.image-tag-pill {
  font-size: 0.68rem;
  font-weight: 600;
  padding: 0.12rem 0.45rem;
  border-radius: 5px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  white-space: nowrap;
}

/* MODE & REPLICAS CELLS */
.mode-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.5rem;
  border-radius: 5px;
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  border: 1px solid transparent;
}

.mode-badge.is-replicated {
  background: rgba(14, 165, 233, 0.12);
  border-color: rgba(56, 189, 248, 0.25);
  color: #38bdf8;
}

.mode-badge.is-global {
  background: rgba(20, 184, 166, 0.12);
  border-color: rgba(45, 212, 191, 0.25);
  color: #2dd4bf;
}

.replicas-cell-flex {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.15rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-input);
}

.step-mini-btn {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  border: none;
  background: transparent;
  color: var(--text-mute);
  font-size: 0.9rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.step-mini-btn:hover:not(:disabled) {
  background: var(--bg-card);
  color: var(--text-main);
}

.step-mini-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.replica-inline {
  display: inline-flex;
  align-items: center;
  gap: 0.42rem;
  font-size: 0.82rem;
  white-space: nowrap;
  color: var(--text-main);
  font-variant-numeric: tabular-nums;
}

.replica-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.replica-dot.running {
  background: #10b981;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.55);
}

.replica-dot.partial {
  background: #f59e0b;
}

.replica-dot.stopped {
  background: var(--error);
}

.scale-steppers {
  display: inline-flex;
  align-items: center;
  gap: 0.2rem;
}

.step-mini-btn {
  width: 21px;
  height: 21px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.82rem;
  font-weight: 700;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.step-mini-btn:hover:not(:disabled) {
  border-color: var(--border-active);
  color: var(--text-main);
  background: var(--bg-subtle);
}

.step-mini-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.ports-badge {
  display: inline-block;
  font-family: var(--font-mono);
  font-size: 0.72rem;
  padding: 0.16rem 0.48rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-dim);
  white-space: nowrap;
}

.action-cluster.clean {
  background: transparent;
  border: none;
  padding: 0;
  gap: 0.25rem;
  align-items: center;
}

.action-cluster.clean .icon-btn {
  width: 28px;
  height: 28px;
  background: transparent;
}

.action-cluster.clean .icon-btn:hover {
  background: var(--bg-input);
}

.action-divider {
  width: 1px;
  height: 16px;
  background: var(--border);
  margin: 0 0.18rem;
}

/* NODE & TASK BADGES / CELLS */
.node-role-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.52rem;
  border-radius: 5px;
  font-size: 0.66rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  border: 1px solid transparent;
}

.node-role-pill.is-manager {
  background: rgba(16, 185, 129, 0.12);
  border-color: rgba(16, 185, 129, 0.28);
  color: #10b981;
}

.node-role-pill.is-worker {
  background: rgba(14, 165, 233, 0.12);
  border-color: rgba(56, 189, 248, 0.25);
  color: #38bdf8;
}

.node-state-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.55rem;
  border-radius: 6px;
  font-size: 0.72rem;
  font-weight: 700;
}

.node-state-pill.is-ready {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
}

.node-state-pill.is-down {
  background: rgba(var(--error-rgb), 0.14);
  color: var(--error);
}

.node-host-text {
  font-weight: 700;
  font-size: 0.82rem;
  color: var(--text-main);
}

/* COMPACT LIST VIEW */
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

.compact-list-row.static-row {
  cursor: default;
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
  gap: 0.6rem;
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

.list-dot.partial {
  background: #f59e0b;
}

.list-dot.failed {
  background: #f43f5e;
}

.list-dot.stopped {
  background: var(--text-mute);
}

.list-name {
  font-size: 0.83rem;
  font-weight: 700;
  color: var(--text-main);
  white-space: nowrap;
}

.list-image-plain {
  font-size: 0.75rem;
  color: var(--text-mute);
  max-width: 280px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.list-slot-text {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.node-role-text {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.node-role-text.is-manager {
  color: #10b981;
}

.node-role-text.is-worker {
  color: #38bdf8;
}

.list-ports-meta {
  font-size: 0.72rem;
  color: var(--text-mute);
  white-space: nowrap;
}

.list-row-right {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-shrink: 0;
}

.list-replicas-label {
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--text-main);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.list-logs-btn {
  padding: 0.22rem 0.58rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-input);
  color: var(--text-dim);
  font-size: 0.72rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
}

.list-logs-btn:hover {
  color: var(--text-main);
  border-color: var(--border-active);
}

.node-avail-text {
  font-size: 0.76rem;
  font-weight: 700;
}

.node-avail-text.avail-text-active {
  color: #10b981;
}

.node-avail-text.avail-text-pause,
.node-avail-text.avail-text-drain {
  color: #f59e0b;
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

.icon-btn.list-icon-btn {
  width: 26px;
  height: 26px;
  border-radius: 6px;
  background: transparent;
}

.icon-btn.list-icon-btn:hover {
  background: var(--bg-input);
}

.task-err-inline {
  font-size: 0.72rem;
  color: var(--error);
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* PAGINATION FOOTER */
.table-footer {
  margin-top: auto;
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
  color: var(--text-mute);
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
  cursor: pointer;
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
  transition: all 0.15s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: var(--border-active);
  color: var(--text-main);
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
  color: var(--text-mute);
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 0.25rem 0.6rem;
  border-radius: 99px;
  font-size: 0.68rem;
  font-weight: 850;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.badge-primary { background: rgba(var(--accent-rgb), 0.15); color: var(--accent); }
.badge-info { background: rgba(99, 102, 241, 0.15); color: #818cf8; }
.badge-manager { background: rgba(var(--success-rgb), 0.15); color: var(--success); }
.badge-worker { background: rgba(148, 163, 184, 0.15); color: var(--text-mute); }

.leader-badge {
  font-size: 0.65rem;
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
  background: #f59e0b;
  color: #000;
  font-weight: 800;
  margin-left: 0.35rem;
  display: inline-block;
}

.avail-pill {
  display: inline-flex;
  align-items: center;
  padding: 0.2rem 0.55rem;
  border-radius: 99px;
  font-size: 0.72rem;
  font-weight: 800;
  text-transform: capitalize;
}

.avail-active { background: rgba(var(--success-rgb), 0.15); color: var(--success); }
.avail-pause { background: rgba(245, 158, 11, 0.15); color: #f59e0b; }
.avail-drain { background: rgba(var(--error-rgb), 0.15); color: var(--error); }

.avail-select {
  padding: 0.3rem 0.6rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-main);
  border-radius: var(--radius-sm, 4px);
  font-size: 0.8rem;
  font-weight: 600;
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

.mono-text {
  font-family: var(--font-mono);
  font-size: 0.8rem;
}

.sub-text {
  font-size: 0.72rem;
  color: var(--text-mute);
  font-weight: 600;
}

/* Action group styling matching Kubernetes & ContainerTable */
.action-cell {
  white-space: nowrap;
}

.action-group {
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.action-cluster {
  display: flex;
  gap: 0.35rem;
  padding: 0.25rem;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle, var(--border));
}

.icon-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: var(--bg-input);
  color: var(--text-dim);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s ease;
}

.icon-btn:hover {
  transform: translateY(-1px);
  color: var(--text-main);
  border-color: var(--border);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.08);
}

.icon-btn.delete-btn:hover {
  color: var(--error);
  background: rgba(var(--error-rgb), 0.12);
  border-color: rgba(var(--error-rgb), 0.3);
}

.icon-btn.scale-btn:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.3);
}

.icon-btn.logs-btn:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.3);
}

.text-right { text-align: right; }
.justify-end { justify-content: flex-end; }
.text-muted { color: var(--text-mute); }

.empty-state {
  padding: 3rem 1.5rem;
  text-align: center;
  color: var(--text-mute);
}

/* Scale & Logs Modern Modals matching DockLog design system */
.scale-modal-content {
  max-width: 460px;
  border-radius: 20px;
  padding: 1.75rem;
  background: var(--bg-card);
  border: 1px solid var(--border);
  box-shadow: 0 25px 60px -15px var(--shadow);
}

.scale-modal-header {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  position: relative;
  margin-bottom: 0.75rem;
}

.scale-header-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgba(var(--accent-rgb), 0.12);
  color: var(--accent);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.scale-header-title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.scale-header-title h3 {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 800;
  color: var(--text-main);
  letter-spacing: -0.01em;
}

.scale-service-chip {
  font-family: var(--font-mono, monospace);
  font-size: 0.75rem;
  color: var(--accent);
  background: var(--bg-input);
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  display: inline-block;
  max-width: 260px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.scale-close-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
  flex-shrink: 0;
}

.scale-close-btn:hover {
  background: var(--bg-subtle);
  color: var(--text-main);
}

.scale-modal-sub {
  color: var(--text-mute);
  font-size: 0.82rem;
  line-height: 1.5;
  margin: 0 0 1.5rem;
}

.scale-stepper-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-bottom: 1.75rem;
}

.scale-input-label {
  font-size: 0.72rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-mute);
}

.scale-counter-box {
  display: flex;
  align-items: center;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 0.3rem;
  gap: 0.35rem;
}

.stepper-btn {
  width: 44px;
  height: 44px;
  border-radius: 8px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  color: var(--text-main);
  font-size: 1.25rem;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
  user-select: none;
}

.stepper-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.08);
}

.stepper-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.scale-input-number {
  flex: 1;
  background: transparent;
  border: none;
  text-align: center;
  font-family: var(--font-mono, monospace);
  font-size: 1.4rem;
  font-weight: 800;
  color: var(--text-main);
  outline: none;
  -moz-appearance: textfield;
}

.scale-input-number::-webkit-outer-spin-button,
.scale-input-number::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.scale-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}

.scale-btn-cancel {
  padding: 0.65rem 1.15rem;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  border-radius: 10px;
  cursor: pointer;
  font-size: 0.85rem;
  font-weight: 700;
  transition: all 0.15s ease;
}

.scale-btn-cancel:hover {
  background: var(--bg-subtle);
  color: var(--text-main);
}

.scale-btn-submit {
  padding: 0.65rem 1.35rem;
  background: var(--accent);
  border: 1px solid var(--accent);
  color: #fff;
  border-radius: 10px;
  font-size: 0.85rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.15s ease;
  box-shadow: 0 4px 14px rgba(var(--accent-rgb), 0.35);
}

.scale-btn-submit:hover:not(:disabled) {
  background: var(--accent-hover);
  transform: translateY(-1px);
}

.scale-btn-submit:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Logs Drawer Modal */
.logs-modal-box {
  background: #090d16;
  border: 1px solid var(--border);
  border-radius: var(--radius-xl);
  width: 100%;
  max-width: 900px;
  height: 80vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: 0 25px 50px rgba(0, 0, 0, 0.4);
}

.logs-modal-header {
  padding: 1rem 1.25rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #0f172a;
}

.logs-modal-header h3 {
  margin: 0;
  font-size: 1.1rem;
  color: #f8fafc;
}

.close-btn {
  background: transparent;
  border: none;
  color: #94a3b8;
  font-size: 1.5rem;
  cursor: pointer;
  line-height: 1;
}

.close-btn:hover {
  color: #fff;
}

.logs-stream-container {
  flex: 1;
  overflow-y: auto;
  padding: 1rem;
  font-family: var(--font-mono, monospace);
  font-size: 0.82rem;
  background: #090d16;
}

.clickable-row {
  cursor: pointer;
}

.clickable-row:hover .container-title,
.compact-list-row:not(.static-row):hover .list-name,
.service-link {
  text-decoration: none;
  color: inherit;
  display: inline-flex;
  align-items: center;
  cursor: pointer;
}

.clickable-row:hover .container-title,
.compact-list-row:not(.static-row):hover .list-name,
.service-link:hover .container-title,
.service-link:hover .list-name {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.logs-loading {
  color: #64748b;
  text-align: center;
  padding: 2rem;
}

.log-row {
  display: flex;
  gap: 0.75rem;
  line-height: 1.5;
  padding: 0.15rem 0;
}

.log-time {
  color: #64748b;
  flex-shrink: 0;
}

.log-text {
  color: #e2e8f0;
  word-break: break-all;
  white-space: pre-wrap;
}

.log-row.stderr .log-text {
  color: #f87171;
}

.avail-select.compact {
  padding: 0.18rem 0.45rem;
  font-size: 0.72rem;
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

  .toolbar-left {
    min-width: 0;
  }

  .filter-pills {
    max-width: 100%;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .filter-pill {
    flex-shrink: 0;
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
@media (max-width: 600px) {
  .search-box {
    flex: 1 1 100%;
  }
}
</style>
