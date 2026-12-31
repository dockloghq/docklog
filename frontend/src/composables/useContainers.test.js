import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { apiFetch } from "../utils/apiFetch";
import { HOST_TIMEOUT } from "../utils/hosts";
import { useContainers } from "./useContainers.js";

vi.mock("vue", async (original) => ({ ...(await original()), onMounted: (run) => run(), onUnmounted: () => {} }));
vi.mock("vue-router", () => ({ useRouter: () => ({}) }));
vi.mock("../utils/wsAuth", () => ({ createAuthenticatedWebSocket: () => ({}) }));
vi.mock("../utils/logRoutes", () => ({ logsRouteForContainer: () => "" }));
vi.mock("../utils/sharedState", () => ({
  sharedState: { searchQuery: "", hostError: "" },
  showToast: () => {},
  formatBytes: () => "",
  normalizeContainerStats: () => ({}),
}));
vi.mock("../utils/apiFetch", () => ({ apiFetch: vi.fn() }));
vi.mock("../utils/hosts", () => ({
  HOST_TIMEOUT: 10000,
  hostState: { local: "local", names: ["local", "nas", "vps"], active: "local", allowed: { nas: {}, vps: {} } },
  showAllHosts: { value: true, __v_isRef: true },
  hasSeveralHosts: () => true,
  actionsAllowed: () => ({}),
  pageOnHost: (page) => page,
}));

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

test("a host that hangs does not hold up the others", async () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  apiFetch.mockImplementation((path, { host, signal }) =>
    host === "vps"
      ? new Promise((_, reject) => signal.addEventListener("abort", () => reject(new Error("aborted"))))
      : Promise.resolve(new Response(JSON.stringify([{ id: host, name: `web-${host}` }]))),
  );
  const { containers, hostErrors, loading } = useContainers({ allHosts: true });

  await vi.advanceTimersByTimeAsync(10);
  expect(containers.value.map((c) => c.host)).toEqual(["local", "nas"]);
  expect(loading.value).toBe(false);
  expect(hostErrors.value).toEqual({});

  await vi.advanceTimersByTimeAsync(HOST_TIMEOUT);
  expect(hostErrors.value).toEqual({ vps: "The host vps did not answer in time." });
  expect(containers.value).toHaveLength(2);
});
