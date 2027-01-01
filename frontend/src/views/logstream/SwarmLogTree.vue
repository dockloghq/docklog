<template>
  <div
    v-for="grp in swarmGroups"
    :key="'swarm-group-' + grp.name"
    class="tree-group swarm-tree-group"
  >
    <div
      class="tree-group-header"
      @click="toggleSwarmCollapse(grp.name)"
    >
      <div class="header-main-side">
        <svg
          class="chevron-arrow"
          :class="{ collapsed: swarmCollapsed[grp.name] }"
          viewBox="0 0 24 24"
          width="12"
          height="12"
          fill="none"
          stroke="currentColor"
          stroke-width="3"
        >
          <polyline points="6 9 12 15 18 9"></polyline>
        </svg>
        <!-- Swarm Stack Icon (layers) -->
        <svg
          class="group-type-icon swarm-icon"
          viewBox="0 0 24 24"
          width="16"
          height="16"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
          <polyline points="2 17 12 22 22 17"></polyline>
          <polyline points="2 12 12 17 22 12"></polyline>
        </svg>
        <span class="group-title">{{ grp.name }}</span>
      </div>
      <span class="group-count">{{ grp.containers.length || grp.services.length }}</span>
    </div>

    <!-- Swarm Containers & Services within this Stack -->
    <div v-if="!swarmCollapsed[grp.name]" class="tree-group-children">
      <!-- Swarm Service Log shortcut if available -->
      <div
        v-for="svc in grp.services"
        :key="'svc-' + svc.id"
        class="tree-item service-item"
        :class="{ active: isServiceVisible(svc.id) }"
        @click="toggleServiceStream(svc.id)"
        :title="svc.name + ' (All replicas aggregated stream)'"
      >
        <div class="tree-item-icon-wrapper">
          <!-- Service aggregate icon -->
          <svg
            class="item-icon svc-icon"
            viewBox="0 0 24 24"
            width="15"
            height="15"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <rect x="2" y="2" width="20" height="8" rx="2" ry="2"></rect>
            <rect x="2" y="14" width="20" height="8" rx="2" ry="2"></rect>
            <line x1="6" y1="6" x2="6.01" y2="6"></line>
            <line x1="6" y1="18" x2="6.01" y2="18"></line>
          </svg>
          <span
            class="mini-status-dot"
            :class="svc.running === svc.replicas && svc.replicas > 0 ? 'running' : (svc.running > 0 ? 'partial' : 'stopped')"
          ></span>
        </div>
        <div class="tree-item-name">
          <span>{{ svc.name }}</span>
          <span class="mini-tag">svc</span>
        </div>
      </div>

      <!-- Swarm Task Containers -->
      <div
        v-for="c in grp.containers"
        :key="c.id"
        class="tree-item container-item"
        :class="{ active: isContainerVisible(c.id) }"
        @click="toggleContainerStream(c.id)"
        @mouseenter="handleContainerMouseEnter(c, $event)"
        @mouseleave="handleContainerMouseLeave"
      >
        <div class="tree-item-icon-wrapper">
          <!-- Cylinder/Container database-style icon matching reference -->
          <svg
            class="item-icon container-cylinder-icon"
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
          >
            <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
            <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
            <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
          </svg>
          <span
            class="mini-status-dot"
            :class="c.state"
          ></span>
        </div>
        <span class="tree-item-name truncate">{{ c.name }}</span>
      </div>
    </div>
  </div>

  <div v-if="swarmGroups.length === 0" class="empty-search-msg">
    <p class="text-mute">No swarm services or stacks found</p>
  </div>
</template>

<script setup>
import { ref, computed } from "vue";
import { sharedState } from "../../utils/sharedState";

const { splitView, updateUrl, displayServices, containers, swarmServices } = defineProps([
  "isContainerVisible",
  "toggleContainerStream",
  "handleContainerMouseEnter",
  "handleContainerMouseLeave",
  "splitView",
  "updateUrl",
  "displayServices",
  "containers",
  "swarmServices",
]);
const selectedServiceIds = defineModel("selectedServiceIds");
const selectedContainerIds = defineModel("selectedContainerIds");
const selectedPodKeys = defineModel("selectedPodKeys");
const isSidebarHidden = defineModel("isSidebarHidden");

const swarmCollapsed = ref({});

const toggleSwarmCollapse = (groupName) => {
  swarmCollapsed.value[groupName] = !swarmCollapsed.value[groupName];
};

// Group swarm containers and services under their stack / service family
const swarmGroups = computed(() => {
  const groupsMap = {};
  const q = (sharedState.searchQuery || "").toLowerCase();

  // Swarm containers
  containers.filter((c) => c.is_swarm).forEach((c) => {
    // Determine group/stack name: e.g. "adminer-swarm_adminer.1..." -> "adminer-swarm"
    let groupName = c.swarm_service || "swarm";
    if (groupName.includes("_")) {
      groupName = groupName.split("_")[0];
    }
    if (!groupsMap[groupName]) {
      groupsMap[groupName] = {
        name: groupName,
        services: [],
        containers: [],
      };
    }
    if (!q || c.name.toLowerCase().includes(q) || c.id.toLowerCase().includes(q) || (c.swarm_service && c.swarm_service.toLowerCase().includes(q))) {
      groupsMap[groupName].containers.push(c);
    }
  });

  // Also include Swarm services if present
  swarmServices.forEach((s) => {
    let groupName = s.name || "swarm";
    if (groupName.includes("_")) {
      groupName = groupName.split("_")[0];
    }
    if (!groupsMap[groupName]) {
      groupsMap[groupName] = {
        name: groupName,
        services: [],
        containers: [],
      };
    }
    if (!q || s.name.toLowerCase().includes(q) || s.id.toLowerCase().includes(q) || s.image.toLowerCase().includes(q)) {
      groupsMap[groupName].services.push(s);
    }
  });

  return Object.values(groupsMap).filter((g) => g.containers.length > 0 || g.services.length > 0);
});
const isServiceVisible = (serviceId) =>
  displayServices.some((s) => s.id === serviceId);

const toggleServiceStream = (serviceId) => {
  if (splitView) {
    if (selectedServiceIds.value.includes(serviceId)) {
      selectedServiceIds.value = selectedServiceIds.value.filter((sid) => sid !== serviceId);
    } else {
      if (selectedContainerIds.value.length + selectedServiceIds.value.length >= 2) {
        if (selectedContainerIds.value.length > 0) {
          selectedContainerIds.value.shift();
        } else {
          selectedServiceIds.value.shift();
        }
      }
      selectedServiceIds.value.push(serviceId);
    }
  } else {
    selectedPodKeys.value = [];
    selectedContainerIds.value = [];
    selectedServiceIds.value = selectedServiceIds.value.includes(serviceId) ? [] : [serviceId];
  }
  if (window.innerWidth < 900) {
    isSidebarHidden.value = true;
  }
  updateUrl();
};
</script>

<style scoped src="./logs.css"></style>

<style scoped>
.card-status-dot.partial {
  background: var(--warning);
  box-shadow: 0 0 10px var(--warning);
}

.svc-icon {
  color: #7c3aed;
}

[data-theme="dark"] .svc-icon {
  color: #a78bfa;
}

.mini-status-dot.partial {
  background: #f59e0b;
}

.mini-tag {
  font-size: 0.58rem;
  font-weight: 800;
  text-transform: uppercase;
  padding: 0.05rem 0.25rem;
  border-radius: 3px;
  background: rgba(167, 139, 250, 0.2);
  color: #7c3aed;
}

[data-theme="dark"] .mini-tag {
  color: #c084fc;
}

.mini-status-dot.running {
  background: #10b981;
}

.mini-status-dot.exited,
.mini-status-dot.stopped {
  background: #64748b;
}
</style>
