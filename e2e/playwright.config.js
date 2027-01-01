import { defineConfig } from "@playwright/test";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// The file is read again in every worker; only the first read makes the folder.
const data = (process.env.DOCKLOG_E2E_DATA ??= mkdtempSync(join(tmpdir(), "docklog-e2e-")));
const port = process.env.DOCKLOG_E2E_PORT || "8977";
const baseURL = `http://localhost:${port}`;

export default defineConfig({
  testDir: "tests",
  globalSetup: "./containers.js",
  workers: 1, // all tests share one DockLog
  timeout: 30_000,
  expect: { timeout: 10_000 },
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? [["list"], ["github"]] : "list",
  use: {
    baseURL,
    viewport: { width: 1300, height: 900 },
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
    launchOptions: { executablePath: process.env.DOCKLOG_E2E_BROWSER || undefined }, // empty: the browser Playwright installed
    contextOptions: { reducedMotion: "reduce" },
  },
  projects: [
    { name: "first sign-in", testMatch: "*.setup.js" },
    { name: "chromium", dependencies: ["first sign-in"], use: { storageState: join(data, "admin.json") } },
  ],
  webServer: {
    command: process.env.DOCKLOG_E2E_BINARY || "./docklog",
    cwd: "..",
    url: `${baseURL}/healthz`,
    reuseExistingServer: false,
    env: {
      PORT: port,
      DB_PATH: join(data, "docklog.db"),
      SETTINGS_DIR: data,
      SECRET_KEY: "only-for-the-browser-tests-0123456789",
      ADMIN_PASSWORD: "first-password",
      ALLOW_START: "true",
      ALLOW_STOP: "true",
      ALLOW_RESTART: "true",
    },
  },
});
