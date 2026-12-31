import { addressOnHost } from "./hosts";
import { secureStorage } from "./storage";

export function createAuthenticatedWebSocket(path, host) {
  const protocol = location.protocol === "https:" ? "wss:" : "ws:";
  const token = secureStorage.getItem("token");
  return new WebSocket(`${protocol}//${location.host}${addressOnHost(path, host)}`, [
    "docklog-auth",
    token,
  ]);
}
