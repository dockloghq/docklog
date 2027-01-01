import { reactive, ref } from "vue";

// Data of the user and of the main DockLog itself. Everything else belongs to
// the host that the page shows.
const MAIN_ONLY = ["/api/token", "/api/auth", "/api/user", "/api/admin/users", "/api/admin/hosts", "/api/admin/backup", "/api/hosts", "/api/system/general", "/api/system/logc"];

// The main DockLog waits as long as another host does, so a host that hangs
// would otherwise never give the browser an answer.
export const HOST_TIMEOUT = 10000;

const ALL_HOSTS_KEY = "docklog_all_hosts";

export const hostState = reactive({
  local: "local",
  names: [],
  // The host that the pages show. It is part of the address (?host=).
  active: "local",
  // What each other host allows, by name. Filled when it is first needed.
  allowed: {},
});

export const showAllHosts = ref(globalThis.localStorage?.getItem(ALL_HOSTS_KEY) === "1");

export function setShowAllHosts(on) {
  showAllHosts.value = on;
  localStorage.setItem(ALL_HOSTS_KEY, on ? "1" : "0");
}

export const hasSeveralHosts = () => hostState.names.length > 1;

// Sends an address of the API to a host, through the main DockLog.
export function addressOnHost(address, host = hostState.active) {
  if (typeof address !== "string" || !host || host === hostState.local) return address;
  const [path] = address.split("?");
  if (MAIN_ONLY.some((prefix) => path === prefix || path.startsWith(`${prefix}/`))) return address;
  const match = /^\/(api|ws)\/(.*)$/s.exec(address);
  return match ? `/${match[1]}/hosts/${encodeURIComponent(host)}/${match[2]}` : address;
}

// A page about something on the given host.
export function pageOnHost(location, host) {
  if (!host || host === hostState.active) return location;
  const target = typeof location === "string" ? { path: location } : location;
  return { ...target, query: { ...target.query, host } };
}

export const actionsAllowed = (config) => ({
  start: config.allow_start === true,
  stop: config.allow_stop === true,
  restart: config.allow_restart === true,
  delete: config.allow_delete === true,
  shell: config.allow_shell === true,
});

// Says which host a page should show. Pages keep the host in their address, so
// links, bookmarks and the back button lead to the right one.
export function hostForRoute(query, state = hostState) {
  const wanted = Array.isArray(query.host) ? query.host[0] : query.host;
  if (state.names.includes(wanted)) return wanted;
  return state.names.includes(state.active) ? state.active : state.local;
}
