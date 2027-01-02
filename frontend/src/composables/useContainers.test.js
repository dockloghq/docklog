import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { apiFetch } from "../utils/apiFetch";
import { HOST_TIMEOUT } from "../utils/hosts";
import { createAuthenticatedWebSocket } from "../utils/wsAuth";
import { useContainers } from "./useContainers.js";

vi.mock("vue", async (original) => ({ ...(await original()), onMounted: (run) => run(), onUnmounted: () => {} }));
vi.mock("vue-router", () => ({ useRouter: () => ({}) }));
vi.mock("../utils/wsAuth", () => ({ createAuthenticatedWebSocket: vi.fn(() => ({ close: () => {} })) }));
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

const page = { hidden: false, addEventListener: (_, run) => (page.changed = run), removeEventListener: () => {} };
vi.stubGlobal("document", page);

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

test("a tab in the background asks for no live figures", async () => {
  const close = vi.fn();
  createAuthenticatedWebSocket.mockImplementation(() => ({ close }));
  // The page is open from the test before, with two streams for each host.
  page.hidden = true;
  page.changed();
  createAuthenticatedWebSocket.mockClear();
  apiFetch.mockClear();
  useContainers({ liveStats: true, allHosts: true });
  await vi.advanceTimersByTimeAsync(120000);
  expect(createAuthenticatedWebSocket).not.toHaveBeenCalled();

  page.hidden = false;
  page.changed();
  const paths = createAuthenticatedWebSocket.mock.calls.map(([path, host]) => `${path} ${host}`);
  expect(paths).toContain("/ws/containers-stats nas");
  expect(paths).toHaveLength(6);
  expect(apiFetch).toHaveBeenCalled();

  page.hidden = true;
  page.changed();
  expect(close).toHaveBeenCalledTimes(6);
});
