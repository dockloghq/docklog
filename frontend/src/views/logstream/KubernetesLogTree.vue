<template>
  <div
    v-for="grp in k8sNamespaceGroups"
    :key="'k8s-ns-' + grp.namespace"
    class="tree-group k8s-tree-group"
  >
    <div
      class="tree-group-header"
      @click="toggleK8sCollapse(grp.namespace)"
    >
      <div class="header-main-side">
        <svg
          class="chevron-arrow"
          :class="{ collapsed: k8sCollapsed[grp.namespace] }"
          viewBox="0 0 24 24"
          width="12"
          height="12"
          fill="none"
          stroke="currentColor"
          stroke-width="3"
        >
          <polyline points="6 9 12 15 18 9"></polyline>
        </svg>
        <!-- Kubernetes wheel icon -->
        <svg
          class="group-type-icon k8s-icon"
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
        <span class="group-title">{{ grp.namespace }}</span>
      </div>
      <span class="group-count">{{ grp.pods.length }}</span>
    </div>

    <!-- Pods inside namespace -->
    <div v-if="!k8sCollapsed[grp.namespace]" class="tree-group-children">
      <div
        v-for="pod in grp.pods"
        :key="podKey(pod)"
        class="tree-item container-item"
        :class="{ active: isPodVisible(pod) }"
        @click="togglePodStream(pod)"
        :title="pod.name"
      >
        <div class="tree-item-icon-wrapper">
          <!-- Cylinder/pod container icon matching Docker & Swarm -->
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
            :class="(pod.phase || '').toLowerCase() === 'running' ? 'running' : 'stopped'"
          ></span>
        </div>
        <div class="tree-item-name">
          <span class="truncate">{{ pod.name }}</span>
        </div>
      </div>
    </div>
  </div>

  <div v-if="k8sNamespaceGroups.length === 0" class="empty-search-msg">
    <p class="text-mute">No pods found</p>
  </div>
</template>

<script setup>
import { ref, computed } from "vue";
import { sharedState, kubernetesEnabled } from "../../utils/sharedState";
import { podKey } from "./helpers";

const { splitView, updateUrl, displayPods, pods } = defineProps(["splitView", "updateUrl", "displayPods", "pods"]);
const selectedPodKeys = defineModel("selectedPodKeys");
const selectedContainerIds = defineModel("selectedContainerIds");
const selectedServiceIds = defineModel("selectedServiceIds");
const isSidebarHidden = defineModel("isSidebarHidden");

const filteredPods = computed(() => {
  if (!sharedState.searchQuery) return pods;
  const q = sharedState.searchQuery.toLowerCase();
  return pods.filter(
    (pod) =>
      pod.name.toLowerCase().includes(q) ||
      pod.namespace.toLowerCase().includes(q) ||
      (pod.images || []).some((image) => image.toLowerCase().includes(q)),
  );
});

const k8sCollapsed = ref({});
const toggleK8sCollapse = (namespace) => {
  k8sCollapsed.value[namespace] = !k8sCollapsed.value[namespace];
};

const k8sNamespaceGroups = computed(() => {
  const groupsMap = {};
  filteredPods.value.forEach((p) => {
    const ns = p.namespace || "default";
    if (!groupsMap[ns]) {
      groupsMap[ns] = {
        namespace: ns,
        pods: [],
      };
    }
    groupsMap[ns].pods.push(p);
  });
  return Object.values(groupsMap);
});
const isPodVisible = (pod) =>
  displayPods.some((item) => podKey(item) === podKey(pod));

const togglePodStream = (pod) => {
  const key = podKey(pod);
  if (splitView) {
    if (selectedPodKeys.value.includes(key)) {
      selectedPodKeys.value = selectedPodKeys.value.filter((sid) => sid !== key);
    } else {
      if (selectedPodKeys.value.length >= 2) {
        selectedPodKeys.value.shift();
      }
      selectedPodKeys.value.push(key);
    }
  } else {
    selectedContainerIds.value = [];
    selectedServiceIds.value = [];
    selectedPodKeys.value = selectedPodKeys.value.includes(key) ? [] : [key];
  }
  if (window.innerWidth < 900) {
    isSidebarHidden.value = true;
  }
  updateUrl();
};
</script>

<style scoped src="./logs.css"></style>
