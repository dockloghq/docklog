import { addressOnHost } from "./hosts";
import { secureStorage } from "./storage";

// Asks the host that the page shows, or the one named in init.host.
export function apiFetch(input, { host, ...init } = {}) {
  const headers = new Headers(init.headers || {});
  if (!headers.has("X-DockLog-Client")) {
    headers.set("X-DockLog-Client", "web");
  }
  const token = secureStorage.getItem("token");
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`);
  }
  return fetch(addressOnHost(input, host), { ...init, headers });
}
