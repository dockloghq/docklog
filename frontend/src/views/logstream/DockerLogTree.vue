<template>
  <div class="tree-group all-containers-group">
    <div
      class="tree-group-header"
      @click="allContainersCollapsed = !allContainersCollapsed"
    >
      <div class="header-main-side">
        <svg
          class="chevron-arrow"
          :class="{ collapsed: allContainersCollapsed }"
          viewBox="0 0 24 24"
          width="12"
          height="12"
          fill="none"
          stroke="currentColor"
          stroke-width="3"
        >
          <polyline points="6 9 12 15 18 9"></polyline>
        </svg>
        <!-- Cube / Package icon matching reference -->
        <svg
          class="group-type-icon box-icon"
          viewBox="0 0 24 24"
          width="16"
          height="16"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
          <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
          <line x1="12" y1="22.08" x2="12" y2="12"></line>
        </svg>
        <span class="group-title">All Containers</span>
      </div>
      <span class="group-count">{{ filteredStandaloneContainers.length }}</span>
    </div>

    <!-- Standalone Containers List -->
    <div v-if="!allContainersCollapsed" class="tree-group-children">
      <div
        v-for="c in filteredStandaloneContainers"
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

      <div v-if="filteredStandaloneContainers.length === 0" class="empty-search-msg">
        <p class="text-mute">No standalone containers</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from "vue";
import { sharedState, dockerEnabled } from "../../utils/sharedState";

const { containers } = defineProps([
  "isContainerVisible",
  "toggleContainerStream",
  "handleContainerMouseEnter",
  "handleContainerMouseLeave",
  "containers",
]);

const allContainersCollapsed = ref(false);

const standaloneContainers = computed(() => {
  return containers.filter((c) => !c.is_swarm);
});

const filteredStandaloneContainers = computed(() => {
  let list = standaloneContainers.value;
  if (!sharedState.searchQuery) return list;
  const q = sharedState.searchQuery.toLowerCase();
  return list.filter(
    (c) =>
      c.name.toLowerCase().includes(q) ||
      c.id.toLowerCase().includes(q) ||
      c.image.toLowerCase().includes(q)
  );
});
</script>

<style scoped src="./logs.css"></style>
