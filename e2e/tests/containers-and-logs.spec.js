import { execFileSync } from "node:child_process";
import { expect, test } from "./helpers.js";

const web = "docklog-e2e-web", worker = "docklog-e2e-worker";

const startedAt = (name) => execFileSync("docker", ["inspect", "-f", "{{.State.StartedAt}}", name]).toString();

test("restart two containers at once", async ({ page }) => {
  const before = [web, worker].map(startedAt);
  await page.goto("/containers");
  await page.getByPlaceholder("Filter containers...").fill("docklog-e2e");
  for (const name of [web, worker]) await page.getByLabel(`Select ${name}`).check();
  const bar = page.locator(".bulk-bar");
  await bar.getByRole("button", { name: "Restart 2" }).click();
  await bar.getByRole("button", { name: "Yes" }).click();
  await expect(bar).toBeHidden({ timeout: 20_000 });
  for (const [i, name] of [web, worker].entries()) expect(startedAt(name), name).not.toBe(before[i]);
});

test("follow a log, make it readable and search in it", async ({ page }) => {
  await page.goto("/logs");
  await page.getByText(web, { exact: true }).first().click();
  const lines = page.locator(".log-line");
  await expect(lines.filter({ hasText: `${web} request` }).first()).toBeVisible();

  // New lines keep arriving.
  const before = await lines.last().textContent();
  await expect.poll(() => lines.last().textContent()).not.toBe(before);

  // JSON lines show their message, not the raw text.
  const failed = lines.filter({ hasText: "payment failed" }).first();
  await expect(failed).toBeVisible();
  await expect(failed).not.toContainText('{"level"');

  await page.keyboard.press("Control+f");
  await page.keyboard.type("payment failed");
  await page.keyboard.press("Enter");
  await expect(lines.filter({ hasText: `${web} request` })).toHaveCount(0);
  await expect(lines.first()).toContainText("payment failed");
});

test("search the logs of several containers", async ({ page }) => {
  await page.goto("/logs/search");
  await page.getByLabel("Filter by name or stack").fill("docklog-e2e");
  for (const name of [web, worker]) await page.getByRole("checkbox", { name }).check();
  await page.getByLabel("Text to find").fill("request");
  await page.getByLabel("Text to find").press("Enter");
  const from = page.locator(".log-lines .from");
  await expect(from.filter({ hasText: web }).first()).toBeVisible();
  await expect(from.filter({ hasText: worker }).first()).toBeVisible();
});
