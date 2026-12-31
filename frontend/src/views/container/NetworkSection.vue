<template>
  <section class="inspect-section ports-networks-grid">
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
            </div>
          </div>
        </div>
      </div>
      <div v-else class="empty-field-text mono">
        No attached networks
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from "vue";
import { copyText } from "./helpers";

const { resolvedInspect } = defineProps(["resolvedInspect"]);
const expandedNetworks = defineModel("expandedNetworks");

function isNetworkExpanded(name) {
  return expandedNetworks.value[name] !== false;
}

function toggleNetwork(name) {
  expandedNetworks.value = {
    ...expandedNetworks.value,
    [name]: !isNetworkExpanded(name),
  };
}

const portsItems = computed(() => {
  const bindings = resolvedInspect?.NetworkSettings?.Ports || {};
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
  const netSettings = resolvedInspect?.NetworkSettings?.Networks || {};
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

    result.push({
      name,
      driver,
      ip: ip || "",
      gateway: gateway || "",
      subnet: subnet || "",
      expanded: true,
    });
  }

  return result;
});
</script>

<style scoped src="./container.css"></style>

<style scoped>
.sec-ic-green { color: #10b981; }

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
</style>
