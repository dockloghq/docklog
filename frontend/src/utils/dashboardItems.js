import { pageOnHost } from "./hosts";
import { logsRouteForContainer, logsRouteForPod } from "./logRoutes";

export const MAX_ITEMS = 10;

// Exit codes of a container that finished, or that somebody stopped.
const CLEAN_EXITS = new Set([0, 130, 143]);

const capitalize = (text) => text.charAt(0).toUpperCase() + text.slice(1);

// Docker's own words, such as "Up 2 days (unhealthy)" or "Exited (1) 3 hours ago".
function containerStatus(c) {
  const status = String(c.status || "").replace(/About|Less/, (word) => word.toLowerCase());
  if (c.state === "running") {
    const up = status.replace(/\s*\(.*\)\s*$/, "") || "Running";
    return c.health === "unhealthy"
      ? { level: "warn", title: "Unhealthy", text: "Unhealthy" }
      : { level: "ok", title: "Running", text: up };
  }
  const exit = /^(Exited|Restarting) \((\d+)\)\s*(.*)$/i.exec(status);
  const code = exit ? Number(exit[2]) : 0;
  const when = exit?.[3] || "";
  if (c.state === "restarting") return { level: "bad", title: "Restarting", text: `Exit code ${code}` };
  if (c.state === "dead") return { level: "bad", title: "Dead", text: "Docker could not remove it" };
  if (c.state === "exited" && !CLEAN_EXITS.has(code)) {
    return { level: "bad", title: "Stopped", text: [`Exit code ${code}`, when].filter(Boolean).join(", ") };
  }
  if (c.state === "exited") return { level: "off", title: "Stopped", text: when };
  return { level: "off", title: capitalize(c.state || "stopped"), text: "" };
}

export function containerItem(c) {
  const running = c.state === "running";
  return {
    key: `container-${c.host || ""}-${c.id}`,
    id: c.id,
    host: c.host,
    name: String(c.name || "").replace(/^\//, ""),
    group: c.compose_project || "",
    ...containerStatus(c),
    usage: running,
    cpu: running ? Number(c.cpu) || 0 : null,
    memory: running ? Number(c.memory) || 0 : null,
    memoryLimit: Number(c.mem_limit) || 0,
    action: running ? "restart" : "start",
    to: pageOnHost(`/containers/${encodeURIComponent(c.id)}`, c.host),
    logs: pageOnHost(logsRouteForContainer(c), c.host),
  };
}

function replicas(running, wanted) {
  const title = `${running} of ${wanted}`;
  const text = "replicas running";
  if (!wanted) return { level: "off", title: "Stopped", text: "Scaled to 0" };
  if (running >= wanted) return { level: "ok", title, text };
  return { level: running ? "warn" : "bad", title, text };
}

export function serviceItem(s) {
  return {
    key: `service-${s.id}`,
    name: s.name,
    group: "Swarm",
    ...replicas(s.running ?? 0, s.replicas ?? 0),
    to: `/swarm/services/${encodeURIComponent(s.id)}`,
    logs: { path: "/logs", query: { rt: "swarm", s: s.name } },
  };
}

export function deploymentItem(d) {
  return {
    key: `deployment-${d.namespace}-${d.name}`,
    name: d.name,
    group: d.namespace,
    ...replicas(d.ready ?? 0, d.replicas ?? 0),
    to: { path: "/kubernetes", query: { tab: "deployments", namespace: d.namespace } },
  };
}

function podStatus(p) {
  const [ready, total] = String(p.ready || "").split("/").map(Number);
  const title = p.status || p.phase || "Unknown";
  const text = total ? `${ready} of ${total} ready` : "";
  if (p.phase === "Succeeded") return { level: "off", title: "Completed", text: "" };
  if (p.phase === "Failed" || /BackOff|^Err|Error$/.test(title)) return { level: "bad", title, text };
  if (title === "Terminating") return { level: "off", title, text };
  if (p.phase === "Running" && ready >= total) return { level: "ok", title, text };
  return { level: "warn", title: title === "Running" ? "Not ready" : title, text };
}

export function podItem(p) {
  return {
    key: `pod-${p.namespace}-${p.name}`,
    name: p.name,
    group: p.namespace,
    ...podStatus(p),
    to: `/kubernetes/pods/${encodeURIComponent(p.namespace)}/${encodeURIComponent(p.name)}`,
    logs: logsRouteForPod(p),
  };
}

const ORDER = { bad: 0, warn: 1, ok: 2, off: 3 };

export const FILTERS = {
  all: () => true,
  running: (item) => item.level === "ok",
  degraded: (item) => item.level === "warn",
  stopped: (item) => item.level === "bad" || item.level === "off",
};

// Problems first, then the busiest, then what was stopped on purpose.
export function pickItems(items, filter = "all", max = MAX_ITEMS) {
  const matching = items.filter(FILTERS[filter]);
  return {
    total: matching.length,
    shown: matching
      .sort((a, b) => ORDER[a.level] - ORDER[b.level] || (b.cpu ?? 0) - (a.cpu ?? 0) || a.name.localeCompare(b.name))
      .slice(0, max),
  };
}
