<template>
  <div class="container-table" :class="{ embedded }">
    <BulkActionBar v-if="selectable && selectedContainers.length" :selected="selectedContainers" @clear="selected = new Set()" />
    <div class="premium-table-container" :class="{ embedded }">
      <!-- TABLE VIEW -->
      <table v-if="viewMode !== 'list'" class="premium-table containers-table card-table">
        <thead>
          <tr>
            <th>
              <label v-if="selectable" class="pick pick-all">
                <input
                  type="checkbox"
                  aria-label="Select all containers on this page"
                  :checked="allPicked"
                  :indeterminate="!allPicked && selectedContainers.length > 0"
                  @change="pickAll($event.target.checked)"
                />
              </label>
              Container
            </th>
            <th v-if="isColVisible('image')">Image</th>
            <th v-if="isColVisible('cpu')">CPU</th>
            <th v-if="isColVisible('memory')">Memory</th>
            <th v-if="isColVisible('uptime')">Uptime</th>
            <th v-if="isColVisible('network')">Network</th>
            <th v-if="isColVisible('disk')">Disk I/O</th>
            <th v-if="isColVisible('ports')">Ports</th>
            <th v-if="isColVisible('created')">Created</th>
            <th v-if="isColVisible('status')">Status</th>
            <th class="text-right">Actions</th>
          </tr>
        </thead>
        <tbody v-if="loading">
          <tr>
            <td :colspan="visibleColCount">
              <div class="table-loading">
                <div class="shimmer"></div>
              </div>
            </td>
          </tr>
        </tbody>
        <tbody v-else-if="visibleContainers.length > 0">
          <template v-for="c in visibleContainers" :key="c.id">
          <tr v-if="headers.get(c.id)" class="project-row">
            <td :colspan="visibleColCount">
              <ComposeGroupHeader
                :group="headers.get(c.id)"
                :collapsed="collapsed.has(headers.get(c.id).key)"
                @toggle="toggleGroup(headers.get(c.id).key)"
              />
            </td>
          </tr>
          <tr
            v-if="!isCollapsed(c)"
            class="container-row"
            :class="{ 'is-running': c.state === 'running', 'is-hovered': showInlineStats && activeLiveId === c.id }"
          >
            <td data-label="Container">
              <div class="name-cell clickable" @click="goToDetail(c.id)">
                <label v-if="selectable" class="pick" @click.stop>
                  <input type="checkbox" :aria-label="`Select ${c.name}`" :checked="selected.has(c.id)" @change="pick(c.id, $event.target.checked)" />
                </label>
                <div class="container-avatar" :class="c.state === 'running' ? 'running' : 'stopped'">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
                  </svg>
                </div>
                <div class="name-main">
                  <router-link
                    :to="pageOnHost(`/containers/${encodeURIComponent(c.id)}`, c.host)"
                    class="row-detail-link"
                    @click.stop
                    @mouseenter="handleRowMouseEnter(c, $event)"
                    @mouseleave="handleRowMouseLeave"
                  >
                    <span class="container-title">{{ c.name }}</span>
                  </router-link>
                  <span v-if="showHosts" class="host-badge">{{ c.host }}</span>
                  <span class="container-id">{{ c.id.substring(0, 12) }}</span>
                </div>
              </div>
            </td>

            <td v-if="isColVisible('image')" data-label="Image">
              <div class="image-cell">
                <span class="image-name" :title="c.image">{{ splitImageRef(c.image).repo }}</span>
                <span v-if="splitImageRef(c.image).tag" class="image-tag-pill mono">
                  {{ splitImageRef(c.image).tag }}
                </span>
              </div>
            </td>

            <td v-if="isColVisible('cpu')" data-label="CPU">
              <div
                v-if="c.state === 'running'"
                class="resource-cell"
                :title="`CPU now: ${formatCpuMetric(c.cpu)} · 1m avg: ${formatCpuMetric(getOneMinStats(c).cpuAvg)}`"
              >
                <div class="resource-nums mono">
                  <span class="res-cpu" :class="{ 'is-hot': isHighCpu(c.cpu) }">
                    {{ formatCpuMetric(c.cpu) }}
                    <span v-if="c.cpu_limit > 0" class="res-limit">/ {{ Number(c.cpu_limit).toFixed(c.cpu_limit % 1 === 0 ? 0 : 1) }}c</span>
                  </span>
                </div>
                <div class="resource-track">
                  <div
                    class="resource-fill cpu"
                    :class="{ 'is-hot': isHighCpu(c.cpu) }"
                    :style="{ width: `${cpuBarPct(c)}%` }"
                  ></div>
                </div>
              </div>
              <span v-else class="text-mute mono">—</span>
            </td>

            <td v-if="isColVisible('memory')" data-label="Memory">
              <div
                v-if="c.state === 'running'"
                class="resource-cell"
                :title="`MEM now: ${formatCompactBytesSpace(c.memory)} · 1m avg: ${formatCompactBytesSpace(getOneMinStats(c).memAvg)}`"
              >
                <div class="resource-nums mono">
                  <span class="res-mem">
                    {{ formatCompactBytesSpace(c.memory) }}
                    <span v-if="c.mem_limit > 0" class="res-limit">/ {{ formatCompactBytesSpace(c.mem_limit) }}</span>
                  </span>
                </div>
                <div class="resource-track">
                  <div
                    class="resource-fill mem"
                    :style="{ width: `${memBarPct(c)}%` }"
                  ></div>
                </div>
              </div>
              <span v-else class="text-mute mono">—</span>
            </td>

            <td v-if="isColVisible('uptime')" data-label="Uptime">
              <span v-if="c.state === 'running'" class="uptime-pill mono" :title="c.status">
                {{ formatShortUptime(c.status, c.state) || 'Running' }}
              </span>
              <span v-else class="text-mute mono">—</span>
            </td>

            <td v-if="isColVisible('network')" data-label="Network">
              <div v-if="c.state === 'running'" class="io-cell mono">
                <div class="io-row">
                  <span class="io-badge io-down">↓ {{ formatRateShort(getNetRxRate(c)) }}</span>
                  <span class="io-badge io-up">↑ {{ formatRateShort(getNetTxRate(c)) }}</span>
                </div>
                <div class="io-sub">Total {{ formatCompactBytesSpace(getNetRx(c)) }} / {{ formatCompactBytesSpace(getNetTx(c)) }}</div>
              </div>
              <span v-else class="text-mute mono">—</span>
            </td>

            <td v-if="isColVisible('disk')" data-label="Disk I/O">
              <div v-if="c.state === 'running'" class="io-cell mono">
                <div class="io-row">
                  <span class="io-badge io-read">R {{ formatCompactBytesSpace(getBlkRead(c)) }}</span>
                  <span class="io-badge io-write">W {{ formatCompactBytesSpace(getBlkWrite(c)) }}</span>
                </div>
                <div class="io-sub">{{ formatRateShort(getBlkReadRate(c)) }} / {{ formatRateShort(getBlkWriteRate(c)) }}</div>
              </div>
              <span v-else class="text-mute mono">—</span>
            </td>

            <td v-if="isColVisible('ports')" data-label="Ports">
              <span v-if="formatPortsBrief(c.ports)" class="ports-cell mono" :title="(c.ports || []).join(', ')">
                {{ formatPortsBrief(c.ports) }}
              </span>
              <span v-else class="text-mute mono">—</span>
            </td>

            <td v-if="isColVisible('created')" data-label="Created">
              <span class="date-label">{{ formatDate(c.created) }}</span>
            </td>

            <td v-if="isColVisible('status')" data-label="Status">
              <div
                class="status-pill"
                :class="statusClass(c)"
                :title="c.status"
              >
                <span class="pulse-dot"></span>
                <span>{{ formatMergedStatus(c) }}</span>
              </div>
            </td>

            <td class="text-right" data-label="Actions">
              <div class="action-group justify-end" @click.stop>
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
                    <AppIcon v-if="act.icon" :name="act.icon" :size="15" :stroke-width="2.2" />
                    <svg v-else-if="act.key === 'logs'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2">
                      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                      <polyline points="14 2 14 8 20 8"></polyline>
                      <line x1="8" y1="13" x2="16" y2="13"></line>
                      <line x1="8" y1="17" x2="12" y2="17"></line>
                    </svg>
                    <svg v-else-if="act.key === 'restart'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.3">
                      <path d="M23 4v6h-6"></path>
                      <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                    </svg>
                    <svg v-else-if="act.key === 'stop'" viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
                      <rect x="6" y="6" width="12" height="12" rx="1.5"></rect>
                    </svg>
                    <svg v-else-if="act.key === 'start'" viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
                      <polygon points="6 4 20 12 6 20 6 4"></polygon>
                    </svg>
                    <svg v-else-if="act.key === 'remove'" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2">
                      <polyline points="3 6 5 6 21 6"></polyline>
                      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                    </svg>
                  </button>
                </div>
              </div>
            </td>
          </tr>
          </template>
        </tbody>
        <tbody v-else>
          <tr>
            <td :colspan="visibleColCount">
              <div class="empty-state-wrapper">
                <div class="empty-state-content">
                  <div class="empty-icon-box">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                      <rect x="2" y="3" width="20" height="14" rx="2" ry="2"></rect>
                      <line x1="8" y1="21" x2="16" y2="21"></line>
                      <line x1="12" y1="17" x2="12" y2="21"></line>
                    </svg>
                  </div>
                  <h4 class="empty-title">{{ emptyTitle }}</h4>
                  <p class="empty-text">
                    {{ emptyText }}
                  </p>
                </div>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- COMPACT LIST VIEW -->
      <div v-else class="compact-list-wrap">
        <div v-if="loading" class="table-loading">
          <div class="shimmer"></div>
        </div>
        <div v-else-if="visibleContainers.length === 0" class="empty-state-wrapper">
          <div class="empty-state-content">
            <h4 class="empty-title">{{ emptyTitle }}</h4>
            <p class="empty-text">
              {{ emptyText }}
            </p>
          </div>
        </div>
        <template v-else v-for="c in visibleContainers" :key="'list-' + c.id">
        <ComposeGroupHeader
          v-if="headers.get(c.id)"
          class="project-row"
          :group="headers.get(c.id)"
          :collapsed="collapsed.has(headers.get(c.id).key)"
          @toggle="toggleGroup(headers.get(c.id).key)"
        />
        <div
          v-if="!isCollapsed(c)"
          class="compact-list-row"
          :class="{ 'is-running': c.state === 'running' }"
          @click="goToDetail(c.id)"
        >
          <div class="list-row-left">
            <label v-if="selectable" class="pick" @click.stop>
              <input type="checkbox" :aria-label="`Select ${c.name}`" :checked="selected.has(c.id)" @change="pick(c.id, $event.target.checked)" />
            </label>
            <span class="list-dot" :class="c.state === 'running' ? 'running' : 'stopped'"></span>
            <router-link
              :to="pageOnHost(`/containers/${encodeURIComponent(c.id)}`, c.host)"
              class="row-detail-link"
              @click.stop
              @mouseenter="handleRowMouseEnter(c, $event)"
              @mouseleave="handleRowMouseLeave"
            >
              <span class="list-name">{{ c.name }}</span>
            </router-link>
            <span v-if="showHosts" class="host-badge">{{ c.host }}</span>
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
            <span v-if="formatPortsBrief(c.ports)" class="list-ports-meta mono">
              {{ formatPortsBrief(c.ports) }}
            </span>
          </div>

          <div class="list-row-right" @click.stop>
            <span
              class="list-uptime-pill mono"
              :class="statusClass(c)"
              :title="c.status"
            >
              {{ isUnhealthy(c) ? formatMergedStatus(c) : c.state === 'running' ? (formatShortUptime(c.status, c.state) ? `Up ${formatShortUptime(c.status, c.state)}` : 'Running') : (c.state || 'Stopped') }}
            </span>

            <span
              v-if="c.state === 'running'"
              class="list-metric-pill mono"
              :class="{ 'is-hot': isHighCpu(c.cpu) }"
            >
              CPU {{ formatCpuMetric(c.cpu) }}
            </span>

            <span v-if="c.state === 'running'" class="list-metric-pill mono">
              MEM {{ formatCompactBytesSpace(c.memory) }}
            </span>

            <div class="list-actions">
              <button
                v-for="act in getContainerActions(c)"
                :key="'list-act-' + act.key"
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
        </template>
      </div>

      <!-- Footer / Pagination -->
      <div v-if="!loading && totalCount" class="table-footer">
        <div class="footer-left-meta">
          <span v-if="usePages">
            Showing <strong>{{ rangeStart }}–{{ rangeEnd }}</strong> of <strong>{{ totalCount }}</strong> container{{ totalCount === 1 ? '' : 's' }}
          </span>
          <span v-else>
            Showing {{ visibleContainers.length }} of {{ totalCount }} container{{ totalCount === 1 ? '' : 's' }}
          </span>

          <label v-if="usePages" class="rows-select-wrap">
            <span>Rows:</span>
            <select v-model.number="pageSize" class="rows-select mono">
              <option :value="10">10</option>
              <option :value="25">25</option>
              <option :value="50">50</option>
              <option :value="100">100</option>
            </select>
          </label>
        </div>

        <div v-if="usePages && totalPages > 1" class="pagination-controls">
          <button
            type="button"
            class="page-btn"
            :disabled="currentPage <= 1"
            @click="currentPage -= 1"
          >
            &lt; Prev
          </button>
          <template v-for="(p, idx) in paginationItems" :key="`p-${idx}-${p}`">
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

        <router-link
          v-else-if="showViewAllLink"
          :to="viewAllTo"
          class="view-all-link"
        >
          {{ viewAllLabel }}
        </router-link>
      </div>
    </div>

    <!-- Unified Action Confirmation Modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showConfirm" class="modal-overlay" @click.self="closeConfirm">
          <div
            class="modal-content shadow-2xl"
            :class="{ 'modal-content-working': actionPending }"
            :aria-busy="actionPending"
          >
            <div :class="['modal-icon', actionClass]">
              <svg v-if="pendingAction === 'start'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polygon points="5 3 19 12 5 21 5 3"></polygon></svg>
              <svg v-else-if="pendingAction === 'stop'" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2.5"><rect x="6" y="6" width="12" height="12"></rect></svg>
              <svg v-else-if="pendingAction === 'restart'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M23 4v6h-6"></path><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path></svg>
              <svg v-else-if="pendingAction === 'remove'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="3 6 5 6 21 6"></polyline>
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
              </svg>
            </div>
            <div class="modal-text-center">
              <h3>Confirm Operation</h3>
              <p>Are you sure you want to <strong>{{ pendingAction }}</strong> <strong class="confirm-name">{{ pendingName || "this container" }}</strong>? This may affect active services.</p>
            </div>
            <div class="modal-divider"></div>
            <div class="modal-actions">
              <button
                type="button"
                :disabled="actionPending"
                @click="closeConfirm"
                class="modal-btn cancel"
              >
                Cancel
              </button>
              <button
                type="button"
                :disabled="actionPending"
                @click="executeAction"
                :class="['modal-btn confirm', actionClass, { 'is-working': actionPending }]"
              >
                <span v-if="actionPending" class="btn-spinner" aria-hidden="true"></span>
                {{ actionPending ? `Working on ${pendingAction}...` : `Confirm ${pendingAction}` }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
    <!-- Interactive Metrics Hover Card -->
    <Teleport to="body">
      <ContainerHoverCard
        :visible="isHoverCardActive"
        :container="hoveredContainer"
        :stats="liveStats"
        :position="hoverPosition"
        metrics-only
        @card-mouseenter="handleCardMouseEnter"
        @card-mouseleave="handleCardMouseLeave"
      />
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { containersError, useContainers } from '../composables/useContainers';
import AppIcon from './AppIcon.vue';
import BulkActionBar from './BulkActionBar.vue';
import ComposeGroupHeader from './ComposeGroupHeader.vue';
import { hostState, pageOnHost } from '../utils/hosts';
import { groupByProject, groupKey } from '../utils/composeGroups';
import { canHover } from '../utils/device';
import ContainerHoverCard from './ContainerHoverCard.vue';
import {
  sharedState,
  showToast,
  userCanStart,
  userCanStop,
  userCanRestart,
  userCanDelete,
  userCanShell,
  formatCompactBytesSpace,
  formatShortUptime,
  splitImageRef,
  formatCpuMetric,
  buildPaginationPages,
} from '../utils/sharedState';

const props = defineProps({
  stateFilter: {
    type: String,
    default: 'all',
  },
  showInlineStats: {
    type: Boolean,
    default: false,
  },
  visibleColumns: {
    type: Object,
    default: null,
  },
  embedded: {
    type: Boolean,
    default: false,
  },
  maxRows: {
    type: Number,
    default: 0,
  },
  viewMode: {
    type: String,
    default: 'table',
  },
  paginated: {
    type: Boolean,
    default: false,
  },
  selectable: {
    type: Boolean,
    default: false,
  },
  grouped: {
    type: Boolean,
    default: false,
  },
  viewAllTo: {
    type: [String, Object],
    default: '',
  },
  viewAllLabel: {
    type: String,
    default: 'View all containers',
  },
});

const {
  loading, filteredContainers, activeLiveId, liveStats,
  showConfirm, pendingAction, pendingName, actionPending, actionClass,
  startLiveStats, stopLiveStats, goToLogs, goToShell, goToDetail, triggerConfirm, closeConfirm, executeAction,
  formatDate,
} = useContainers();

// Name the host as soon as the list holds more than the current one.
const showHosts = computed(() => filteredContainers.value.some((c) => c.host && c.host !== hostState.active));

const currentPage = ref(1);
const pageSize = ref(10);

const displayContainers = computed(() => {
  if (props.stateFilter === 'running') {
    return filteredContainers.value.filter((c) => c.state === 'running');
  }
  if (props.stateFilter === 'stopped') {
    return filteredContainers.value.filter((c) => c.state !== 'running');
  }
  return filteredContainers.value;
});

// Grouped by Compose project, everything is on one page: a project split over
// two pages would show the wrong half of its containers.
const groups = computed(() => (props.grouped ? groupByProject(displayContainers.value) : null));
const usePages = computed(() => props.paginated && !props.grouped);
// The header goes above the first container of each group.
const headers = computed(() => new Map((groups.value || []).map((g) => [g.containers[0].id, g])));
const collapsed = ref(new Set());
const isCollapsed = (c) => props.grouped && collapsed.value.has(groupKey(c));
function toggleGroup(key) {
  const next = new Set(collapsed.value);
  if (!next.delete(key)) next.add(key);
  collapsed.value = next;
}

const totalCount = computed(() => displayContainers.value.length);
const totalPages = computed(() => Math.max(1, Math.ceil(totalCount.value / pageSize.value)));
const paginationItems = computed(() => buildPaginationPages(currentPage.value, totalPages.value));

watch([() => props.stateFilter, () => sharedState.searchQuery, pageSize], () => {
  currentPage.value = 1;
});

watch(totalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp;
});

const rangeStart = computed(() => (totalCount.value === 0 ? 0 : (currentPage.value - 1) * pageSize.value + 1));
const rangeEnd = computed(() => Math.min(totalCount.value, currentPage.value * pageSize.value));

const visibleContainers = computed(() => {
  if (props.maxRows && props.maxRows > 0) {
    return displayContainers.value.slice(0, props.maxRows);
  }
  if (groups.value) return groups.value.flatMap((g) => g.containers);
  if (props.paginated) {
    const start = (currentPage.value - 1) * pageSize.value;
    return displayContainers.value.slice(start, start + pageSize.value);
  }
  return displayContainers.value;
});

const selected = ref(new Set());
// Only what the list still shows: a filter must not hide part of a selection.
const selectedContainers = computed(() => displayContainers.value.filter((c) => selected.value.has(c.id)));
const pickable = computed(() => visibleContainers.value.filter((c) => !isCollapsed(c)));
const allPicked = computed(() => pickable.value.length > 0 && pickable.value.every((c) => selected.value.has(c.id)));

function pick(id, on) {
  const next = new Set(selected.value);
  if (on) next.add(id);
  else next.delete(id);
  selected.value = next;
}

function pickAll(on) {
  selected.value = new Set(on ? pickable.value.map((c) => c.id) : []);
}

const showViewAllLink = computed(
  () => props.maxRows > 0 && totalCount.value > props.maxRows && !!props.viewAllTo,
);

const COLUMN_STORAGE_KEY = 'docklog_container_table_columns_v1';
const COLUMN_OPTIONS = [
  { key: 'image', label: 'Image' },
  { key: 'cpu', label: 'CPU' },
  { key: 'memory', label: 'Memory' },
  { key: 'uptime', label: 'Uptime' },
  { key: 'network', label: 'Network' },
  { key: 'disk', label: 'Disk I/O' },
  { key: 'ports', label: 'Ports' },
  { key: 'created', label: 'Created' },
  { key: 'status', label: 'Status' },
];
const DEFAULT_COLUMNS = {
  image: true,
  cpu: false,
  memory: false,
  uptime: false,
  network: false,
  disk: false,
  ports: false,
  created: true,
  status: true,
};

function loadSavedColumns() {
  try {
    const raw = localStorage.getItem(COLUMN_STORAGE_KEY);
    if (!raw) return { ...DEFAULT_COLUMNS };
    const parsed = JSON.parse(raw);
    return { ...DEFAULT_COLUMNS, ...parsed };
  } catch {
    return { ...DEFAULT_COLUMNS };
  }
}

const savedColumns = ref(loadSavedColumns());
const showColumnMenu = ref(false);

function isColVisible(key) {
  if (props.visibleColumns) {
    return !!props.visibleColumns[key];
  }
  return !!savedColumns.value[key];
}

function toggleColumn(key) {
  savedColumns.value = {
    ...savedColumns.value,
    [key]: !savedColumns.value[key],
  };
  try {
    localStorage.setItem(COLUMN_STORAGE_KEY, JSON.stringify(savedColumns.value));
  } catch {
    // ignore storage errors
  }
}

function resetColumns() {
  savedColumns.value = { ...DEFAULT_COLUMNS };
  try {
    localStorage.removeItem(COLUMN_STORAGE_KEY);
  } catch {
    // ignore storage errors
  }
}

const visibleColCount = computed(() => {
  return 2 + COLUMN_OPTIONS.filter((col) => isColVisible(col.key)).length;
});

function handleDocClickForColMenu() {
  if (showColumnMenu.value) showColumnMenu.value = false;
}

onMounted(() => {
  document.addEventListener('click', handleDocClickForColMenu);
});

onUnmounted(() => {
  document.removeEventListener('click', handleDocClickForColMenu);
});

function formatRateShort(bytesPerSec) {
  const b = Number(bytesPerSec) || 0;
  if (b <= 0) return '0 B/s';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(1024)));
  const val = b / Math.pow(1024, idx);
  return `${idx === 0 ? Math.round(val) : val.toFixed(1)} ${units[idx]}/s`;
}

function liveFor(c) {
  return activeLiveId.value === c.id && liveStats.value ? liveStats.value : null;
}
function getNetRx(c) {
  const l = liveFor(c);
  return Number(l?.netRx ?? l?.net_rx ?? c.net_rx ?? 0);
}
function getNetTx(c) {
  const l = liveFor(c);
  return Number(l?.netTx ?? l?.net_tx ?? c.net_tx ?? 0);
}
function getNetRxRate(c) {
  const l = liveFor(c);
  return Number(l?.netRxRate ?? l?.net_rx_rate ?? c.net_rx_rate ?? 0);
}
function getNetTxRate(c) {
  const l = liveFor(c);
  return Number(l?.netTxRate ?? l?.net_tx_rate ?? c.net_tx_rate ?? 0);
}
function getBlkRead(c) {
  const l = liveFor(c);
  return Number(l?.blkRead ?? l?.blk_read ?? c.blk_read ?? 0);
}
function getBlkWrite(c) {
  const l = liveFor(c);
  return Number(l?.blkWrite ?? l?.blk_write ?? c.blk_write ?? 0);
}
function getBlkReadRate(c) {
  const l = liveFor(c);
  return Number(l?.blkReadRate ?? l?.blk_read_rate ?? c.blk_read_rate ?? 0);
}
function getBlkWriteRate(c) {
  const l = liveFor(c);
  return Number(l?.blkWriteRate ?? l?.blk_write_rate ?? c.blk_write_rate ?? 0);
}

const stats1mHistory = ref({});

watch(
  () => props.containers,
  (list) => {
    if (!Array.isArray(list) || list.length === 0) return;
    const now = Date.now();
    const cutoff = now - 60000;
    const next = { ...stats1mHistory.value };
    for (const c of list) {
      if (!c?.id || c.state !== 'running') continue;
      const arr = (next[c.id] || []).filter((p) => p.ts >= cutoff);
      arr.push({
        ts: now,
        cpu: Number(c.cpu || 0),
        mem: Number(c.memory || 0),
      });
      next[c.id] = arr;
    }
    stats1mHistory.value = next;
  },
  { immediate: true, deep: true },
);

function getOneMinStats(c) {
  const arr = stats1mHistory.value[c.id];
  if (!arr || arr.length === 0) {
    return { cpuAvg: Number(c.cpu || 0), memAvg: Number(c.memory || 0) };
  }
  let cpuSum = 0;
  let memSum = 0;
  for (const p of arr) {
    cpuSum += p.cpu;
    memSum += p.mem;
  }
  return {
    cpuAvg: cpuSum / arr.length,
    memAvg: memSum / arr.length,
  };
}

function isHighCpu(cpuVal) {
  return Number(cpuVal || 0) >= 25;
}

function cpuBarPct(c) {
  const cpuPct = Math.min(100, Math.max(0, Number(c.cpu || 0)));
  return Math.max(3, Math.round(cpuPct));
}

function memBarPct(c) {
  const limit = Number(c.mem_limit || sharedState.systemStats?.total_memory || 0);
  const memPct = limit > 0 ? Math.min(100, (Number(c.memory || 0) / limit) * 100) : 0;
  return Math.max(3, Math.round(memPct));
}

const emptyTitle = computed(() => (containersError.value ? 'Containers could not be loaded' : 'No Containers Found'));
const emptyText = computed(
  () => containersError.value || 'No containers match your search or you may not have access to any yet.',
);

const isUnhealthy = (c) => c.state === 'running' && c.health === 'unhealthy';

function statusClass(c) {
  if (isUnhealthy(c)) return 'is-unhealthy';
  return c.state === 'running' ? 'is-running' : 'is-stopped';
}

function formatMergedStatus(c) {
  const state = (c.state || 'stopped').toLowerCase();
  if (state === 'running') {
    const up = formatShortUptime(c.status, state);
    const label = isUnhealthy(c) ? 'Unhealthy' : 'Running';
    return up ? `${label} · ${up}` : label;
  }
  return state.charAt(0).toUpperCase() + state.slice(1);
}

function formatPortsBrief(ports) {
  if (!Array.isArray(ports) || ports.length === 0) return '';
  const shown = ports.slice(0, 2).join(', ');
  return ports.length > 2 ? `${shown} +${ports.length - 2}` : shown;
}

function copyId(id) {
  navigator.clipboard.writeText(id).then(() => {
    showToast('Copied', 'Container ID copied to clipboard', 'info');
  });
}

function getContainerActions(c) {
  const actions = [
    { key: 'logs', cls: 'logs', title: 'View logs', onClick: () => goToLogs(c.id) },
  ];
  if (userCanShell(sharedState.currentUser, c.host) && c.state === 'running') {
    actions.push({ key: 'shell', cls: 'shell', icon: 'terminal', title: 'Shell (bash)', onClick: () => goToShell(c.id) });
  }
  if (userCanRestart(sharedState.currentUser, c.host)) {
    actions.push({ key: 'restart', cls: 'restart', title: 'Restart', onClick: () => triggerConfirm(c.id, 'restart') });
  }
  if (userCanStop(sharedState.currentUser, c.host) && c.state === 'running') {
    actions.push({ key: 'stop', cls: 'stop', title: 'Stop', onClick: () => triggerConfirm(c.id, 'stop') });
  } else if (userCanStart(sharedState.currentUser, c.host) && c.state !== 'running') {
    actions.push({ key: 'start', cls: 'start', title: 'Start', onClick: () => triggerConfirm(c.id, 'start') });
  }
  if (userCanDelete(sharedState.currentUser, c.host)) {
    actions.push({ key: 'remove', cls: 'delete', title: 'Delete', onClick: () => triggerConfirm(c.id, 'remove') });
  }
  return actions;
}

// Floating Hover Card state
const hoveredContainer = ref(null);
const hoverPosition = ref({ top: 0, left: 0 });
const isHoverCardActive = ref(false);
let hoverLeaveTimeout = null;

const handleRowMouseEnter = (c, event) => {
  if (!props.showInlineStats || c.state !== 'running' || !canHover()) return;
  if (hoverLeaveTimeout) {
    clearTimeout(hoverLeaveTimeout);
    hoverLeaveTimeout = null;
  }
  hoveredContainer.value = c;
  if (event && event.currentTarget) {
    const rect = event.currentTarget.getBoundingClientRect();
    const cardWidth = 308;
    const cardHeight = 205;
    let top = rect.top + (rect.height / 2) - (cardHeight / 2);
    top = Math.max(12, Math.min(window.innerHeight - cardHeight - 16, top));

    let left = rect.left + 220;
    if (left + cardWidth > window.innerWidth - 16) {
      left = Math.max(16, rect.left - cardWidth - 12);
    }
    hoverPosition.value = { top, left };
  }
  isHoverCardActive.value = true;
  startLiveStats(c.id);
};

const handleRowMouseLeave = () => {
  if (!props.showInlineStats) return;
  hoverLeaveTimeout = setTimeout(() => {
    isHoverCardActive.value = false;
    hoveredContainer.value = null;
    stopLiveStats();
  }, 200);
};

const handleCardMouseEnter = () => {
  if (hoverLeaveTimeout) {
    clearTimeout(hoverLeaveTimeout);
    hoverLeaveTimeout = null;
  }
};

const handleCardMouseLeave = () => {
  isHoverCardActive.value = false;
  hoveredContainer.value = null;
  stopLiveStats();
};
</script>

<style scoped>
.pick {
  display: inline-flex;
  align-self: center;
  padding: 0.35rem;
  margin: 0 0 0 -0.35rem;
  cursor: pointer;
}

.pick input {
  width: 15px;
  height: 15px;
  accent-color: var(--accent);
  cursor: pointer;
}

.pick-all {
  margin-right: 0.3rem;
  vertical-align: middle;
}

.host-badge {
  display: inline-block;
  width: fit-content;
  padding: 0.05rem 0.4rem;
  border-radius: 5px;
  font-size: 0.68rem;
  font-weight: 700;
  color: var(--accent);
  background: rgba(var(--accent-rgb), 0.12);
}
.container-table.embedded {
  display: flex;
  flex-direction: column;
  flex: 1;
}

.premium-table-container.embedded {
  display: flex;
  flex-direction: column;
  flex: 1;
  background: transparent;
  border: none;
  border-radius: 0;
  box-shadow: none;
}

.containers-table tr.container-row {
  transition: background 0.2s ease;
}

.containers-table tr.container-row td:first-child {
  position: relative;
}

.containers-table tr.container-row:hover td {
  background: var(--card-hover);
}

.containers-table tr.container-row.is-running:hover td:first-child::before {
  content: "";
  position: absolute;
  left: 0;
  top: 8px;
  bottom: 8px;
  width: 3px;
  border-radius: 0 4px 4px 0;
  background: var(--success);
}

.containers-table tr.container-row:not(.is-running):hover td:first-child::before {
  content: "";
  position: absolute;
  left: 0;
  top: 8px;
  bottom: 8px;
  width: 3px;
  border-radius: 0 4px 4px 0;
  background: var(--text-mute);
  opacity: 0.5;
}

.action-group {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.45rem;
}

.action-cluster {
  display: flex;
  gap: 0.35rem;
  padding: 0.25rem;
  border-radius: var(--radius-md);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
}

.secondary-actions {
  background: transparent;
  border-color: transparent;
  padding: 0.25rem 0;
}

.icon-btn {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  border: 1px solid transparent;
  background: var(--bg-input);
  color: var(--text-dim);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}

.icon-btn:hover {
  transform: translateY(-1px);
  color: var(--text-main);
  border-color: var(--border);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.08);
}

.icon-btn.start:hover {
  color: var(--success);
  border-color: rgba(var(--success-rgb), 0.35);
  background: rgba(var(--success-rgb), 0.08);
}

.icon-btn.stop:hover {
  color: var(--warning);
  border-color: rgba(var(--warning-rgb), 0.35);
  background: rgba(var(--warning-rgb), 0.08);
}

.icon-btn.restart:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.35);
  background: var(--accent-soft);
}

.icon-btn.logs:hover {
  color: var(--accent);
  border-color: rgba(var(--accent-rgb), 0.35);
  background: var(--accent-soft);
}

.icon-btn.shell:hover,
.icon-btn.shell:focus-visible {
  color: #8b5cf6;
  border-color: rgba(139, 92, 246, 0.4);
  background: rgba(139, 92, 246, 0.1);
  box-shadow: 0 4px 14px rgba(139, 92, 246, 0.15);
}

.icon-btn.delete:hover {
  color: var(--error);
  border-color: rgba(var(--error-rgb), 0.35);
  background: rgba(var(--error-rgb), 0.08);
}

.container-avatar {
  width: 38px;
  height: 38px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  border: 1px solid var(--border);
}

.container-avatar svg {
  width: 18px;
  height: 18px;
}

.container-avatar.running {
  background: rgba(var(--success-rgb), 0.1);
  color: var(--success);
  border-color: rgba(var(--success-rgb), 0.2);
}

.container-avatar.stopped {
  background: var(--bg-subtle);
  color: var(--text-mute);
}

.inline-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  margin-top: 0.35rem;
  animation: stats-in 0.15s ease-out;
}

@keyframes stats-in {
  from {
    opacity: 0;
    transform: translateY(-2px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.stat-chip {
  font-family: var(--font-mono);
  font-size: 0.62rem;
  font-weight: 700;
  padding: 0.15rem 0.45rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-dim);
  transition: color 0.2s, border-color 0.2s;
}

.stat-chip.live {
  color: var(--success);
  border-color: rgba(var(--success-rgb), 0.35);
  background: rgba(var(--success-rgb), 0.08);
}

.name-cell {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  min-width: 0;
}

.name-cell.clickable {
  cursor: pointer;
}

.row-detail-link {
  text-decoration: none;
  color: inherit;
  display: inline-flex;
  align-items: center;
  min-width: 0;
  cursor: pointer;
}

.name-cell.clickable:hover .container-title,
.compact-list-row:hover .list-name,
.row-detail-link:hover .container-title,
.row-detail-link:hover .list-name {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.name-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.image-cell {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.42rem;
  min-width: 0;
}

.image-name {
  font-size: 0.82rem;
  font-weight: 700;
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

/* RESOURCES CELL */
.premium-table-container {
  width: 100%;
  max-width: 100%;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
}

.resource-cell {
  display: flex;
  flex-direction: column;
  gap: 0.28rem;
  min-width: 118px;
  max-width: 150px;
}

.actions-header-wrap {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.4rem;
}

.col-picker-wrap {
  position: relative;
  display: inline-flex;
}

.col-picker-btn {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-mute);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.15s ease;
}

.col-picker-btn:hover,
.col-picker-btn.active {
  background: var(--bg-input);
  border-color: var(--border);
  color: var(--text-main);
}

.col-picker-menu {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  z-index: 50;
  min-width: 170px;
  background: var(--bg-card, #11151c);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0.45rem;
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.45);
  text-align: left;
  text-transform: none;
  letter-spacing: normal;
}

.col-picker-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.2rem 0.35rem 0.4rem;
  margin-bottom: 0.25rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.7rem;
  font-weight: 700;
  color: var(--text-mute);
}

.col-reset-btn {
  background: transparent;
  border: none;
  color: var(--accent, #38bdf8);
  font-size: 0.68rem;
  font-weight: 600;
  cursor: pointer;
  padding: 0;
}

.col-picker-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.32rem 0.35rem;
  border-radius: 6px;
  font-size: 0.76rem;
  font-weight: 500;
  color: var(--text-main);
  cursor: pointer;
}

.col-picker-item:hover {
  background: var(--bg-input);
}

.col-picker-item input[type='checkbox'] {
  accent-color: var(--accent, #38bdf8);
  cursor: pointer;
}

.uptime-pill {
  font-size: 0.74rem;
  color: var(--text-main);
}

.io-cell {
  display: flex;
  flex-direction: column;
  gap: 0.12rem;
  font-size: 0.72rem;
  font-variant-numeric: tabular-nums;
}

.io-row {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.io-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.12rem 0.38rem;
  border-radius: 5px;
  background: rgba(148, 163, 184, 0.08);
  font-size: 0.69rem;
  font-weight: 600;
}

.io-down {
  color: #38bdf8;
}

.io-up {
  color: #a78bfa;
}

.io-read {
  color: #fbbf24;
}

.io-write {
  color: #34d399;
}

.io-sub {
  font-size: 0.64rem;
  color: var(--text-mute);
}

.ports-cell {
  font-size: 0.72rem;
  color: var(--text-mute);
}

.res-metric-group {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.resource-nums {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  font-size: 0.72rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.res-label {
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  color: var(--text-mute);
}

.res-val-group {
  display: inline-flex;
  align-items: baseline;
  gap: 0.42rem;
}

.res-cpu {
  color: var(--text-main);
}

.res-cpu.is-hot {
  color: #f43f5e;
}

.res-mem {
  color: var(--text-main);
  font-size: 0.72rem;
}

.res-limit {
  color: var(--text-mute);
  font-weight: 500;
}

.res-1m {
  font-size: 0.65rem;
  font-weight: 600;
  color: var(--text-mute);
}

.res-limit {
  font-size: 0.64rem;
  font-weight: 500;
  color: var(--text-mute);
  margin-left: 0.15rem;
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

.resource-fill.cpu.is-hot {
  background: #f43f5e;
}

.resource-fill.mem {
  background: #10b981;
}

.resource-fill.is-hot {
  background: #f43f5e;
}

.mono {
  font-family: var(--font-mono);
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
  padding: 0.65rem 1.1rem;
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

.list-dot.stopped {
  background: var(--text-mute);
}

.list-name {
  font-size: 0.84rem;
  font-weight: 700;
  color: var(--text-main);
  white-space: nowrap;
}

.confirm-name {
  overflow-wrap: anywhere;
}

.list-id-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.14rem 0.42rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: var(--text-mute);
  font-size: 0.68rem;
  cursor: pointer;
}

.list-id-pill:hover {
  color: var(--accent);
  border-color: var(--border-active);
}

.list-image-chip {
  padding: 0.14rem 0.48rem;
  border-radius: 6px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  color: #38bdf8;
  font-size: 0.7rem;
  font-weight: 600;
  max-width: 240px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.list-ports-meta {
  font-size: 0.7rem;
  color: var(--text-mute);
  white-space: nowrap;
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
  white-space: nowrap;
}

.list-uptime-pill.is-running {
  background: rgba(16, 185, 129, 0.12);
  border-color: rgba(16, 185, 129, 0.3);
  color: #10b981;
}

.list-uptime-pill.is-unhealthy {
  background: rgba(var(--error-rgb), 0.1);
  border-color: rgba(var(--error-rgb), 0.3);
  color: var(--error);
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
  white-space: nowrap;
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
  gap: 0.25rem;
  margin-left: 0.25rem;
}

.icon-btn.list-icon-btn {
  width: 28px;
  height: 28px;
  border-radius: 7px;
  background: transparent;
}

.icon-btn.list-icon-btn:hover {
  background: var(--bg-input);
}

/* PAGINATION FOOTER */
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

@media (max-width: 920px) {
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

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.04em;
  padding: 0.35rem 0.7rem;
  border-radius: 999px;
  width: fit-content;
  border: 1px solid transparent;
}

.status-pill.is-running {
  color: var(--success);
  background: rgba(var(--success-rgb), 0.1);
  border-color: rgba(var(--success-rgb), 0.2);
}

.status-pill.is-unhealthy {
  color: var(--error);
  background: rgba(var(--error-rgb), 0.1);
  border-color: rgba(var(--error-rgb), 0.3);
}

.status-pill.is-stopped {
  color: var(--text-mute);
  background: var(--bg-subtle);
  border-color: var(--border-subtle);
}

.pulse-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.is-running .pulse-dot {
  background: var(--success);
  box-shadow: 0 0 6px rgba(var(--success-rgb), 0.6);
  animation: pulse-mini 2s infinite;
}

.is-unhealthy .pulse-dot {
  background: var(--error);
}

.is-stopped .pulse-dot {
  background: var(--text-mute);
}

.uptime-label.is-stopped {
  color: var(--text-dim) !important;
  border-color: var(--border) !important;
  background: var(--bg-subtle) !important;
}

@keyframes pulse-mini {
  0%, 100% { transform: scale(0.95); opacity: 1; }
  50% { transform: scale(1.08); opacity: 0.75; }
}

.table-footer {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  padding: 0.75rem 1.25rem;
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--text-mute);
  border-top: 1px solid var(--border);
  background: var(--bg-subtle);
}

.view-all-link {
  color: var(--accent);
  font-weight: 700;
  text-decoration: none;
}

.view-all-link:hover {
  text-decoration: underline;
}

@media (max-width: 850px) {
  .action-cluster {
    background: transparent;
    border: none;
    padding: 0;
  }

  .action-group {
    flex-wrap: wrap;
    justify-content: flex-start;
  }

  .inline-stats {
    display: none;
  }

  .list-name {
    white-space: normal;
    overflow-wrap: anywhere;
  }
}

.table-loading {
  padding: 2rem 1rem;
}

.table-loading .shimmer {
  min-height: 180px;
  border-radius: var(--radius-lg);
}

.empty-state-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 260px;
}

.empty-state-content {
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.empty-icon-box {
  width: 68px;
  height: 68px;
  background: var(--accent-soft);
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--accent);
  margin-bottom: 1rem;
  border: 1px solid rgba(var(--accent-rgb), 0.15);
}

.empty-icon-box svg {
  width: 32px;
  height: 32px;
}

.empty-title {
  font-size: 1.05rem;
  font-weight: 800;
  color: var(--text-main);
  margin-bottom: 0.4rem;
}

.empty-text {
  font-size: 0.85rem;
  color: var(--text-mute);
  max-width: 300px;
  line-height: 1.55;
}

.project-row > td {
  padding: 0;
}
.project-row {
  border-bottom: 1px solid var(--border);
}
</style>
