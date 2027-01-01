import { codeFor, expect, signIn, test } from "./helpers.js";

const addChannel = (page) => page.evaluate(async () => {
  const token = decodeURIComponent(atob(localStorage.getItem("dl_token")));
  const channel = { new: true, name: "team", type: "slack", enabled: true, config: { webhook_url: "https://hooks.slack.com/services/T0/B0/x" }, events: { notify_health_events: true } };
  const answer = await fetch("/api/admin/notifications", {
    method: "PUT",
    headers: { "Content-Type": "application/json", "X-DockLog-Client": "web", Authorization: `Bearer ${token}` },
    body: JSON.stringify({ enabled: true, channels: [channel] }),
  });
  if (!answer.ok) throw new Error(await answer.text());
});

test("every page opens without an error", async ({ page }) => {
  const pages = ["/dashboard", "/containers", "/updates", "/compose", "/swarm", "/kubernetes", "/logs", "/logs/search", "/logs/removed",
    "/shell", "/health", "/users", "/audit", "/notifications", "/alerts", "/settings"];
  for (const path of pages) {
    await page.goto(path);
    await expect(page.locator(".layout-main-content > :not(header)").first(), path).not.toBeEmpty();
    await page.waitForLoadState("networkidle").catch(() => {}); // live pages keep asking
    await expect(page, path).not.toHaveURL(/login/);
  }
});

test("create, change and delete an alert rule", async ({ page }) => {
  await page.goto("/alerts");
  await addChannel(page); // a rule needs somewhere to send its alerts
  await page.reload();
  await page.getByRole("button", { name: "New rule" }).click();
  const editor = page.locator(".alert-editor");
  await editor.locator("input").first().fill("e2e-cpu");
  await editor.locator("#rule-name").fill("E2E rule");
  await editor.getByRole("button", { name: "Metrics" }).click();
  await editor.locator(".channel-card", { hasText: "team" }).click();
  await editor.locator("button[type=submit]").click();

  await page.locator("tr", { hasText: "E2E rule" }).getByRole("button", { name: "Edit" }).click();
  await expect(editor.locator("#rule-name")).toHaveValue("E2E rule");
  await editor.locator("#rule-name").fill("E2E rule, renamed");
  await editor.locator("button[type=submit]").click();

  const rule = page.locator("tr", { hasText: "E2E rule, renamed" });
  page.once("dialog", (dialog) => dialog.accept());
  await rule.locator("button.danger").click();
  await expect(rule).toHaveCount(0);
});

test("a new user sees only what is allowed and can turn on two-factor sign-in", async ({ page, browser, baseURL }) => {
  await page.goto("/users");
  await page.getByRole("button", { name: "Add user" }).click();
  await page.getByPlaceholder("e.g. john_doe").fill("viewer");
  await page.locator(".modal-card input[type=password]").fill("viewer-password");
  for (const right of ["Start", "Stop", "Restart"]) await page.locator(".right-card", { hasText: new RegExp(`^${right}$`) }).click();
  await page.getByRole("button", { name: "Create Account" }).click();
  await expect(page.locator("td", { hasText: "viewer" }).first()).toBeVisible();

  const theirs = await browser.newPage({ baseURL, storageState: undefined });
  await signIn(theirs, "viewer", "viewer-password");
  await expect(theirs).toHaveURL(/\/dashboard/);
  await theirs.goto("/users");
  await expect(theirs.getByRole("button", { name: "Add user" })).toHaveCount(0);
  await theirs.goto("/containers");
  await expect(theirs.getByText("docklog-e2e-web", { exact: true })).toBeVisible();
  await expect(theirs.getByRole("button", { name: /^(Stop|Restart)\b/ })).toHaveCount(0);

  await theirs.goto("/settings?tab=security");
  await theirs.getByRole("button", { name: "Turn on", exact: true }).click();
  const key = await theirs.locator(".two-factor-key").textContent();
  const form = theirs.locator(".two-factor-form");
  await form.getByLabel("Code from the app").fill(codeFor(key));
  await form.getByLabel("Your password").fill("viewer-password");
  await form.getByRole("button", { name: "Turn on" }).click();
  const [recovery] = (await theirs.locator(".recovery-codes").textContent()).trim().split("\n");
  await theirs.close();

  const again = await browser.newPage({ baseURL, storageState: undefined });
  await signIn(again, "viewer", "viewer-password");
  await again.locator("#login-code").fill("000000");
  await again.getByRole("button", { name: "Access Dashboard" }).click();
  await expect(again.locator(".error-msg")).toBeVisible();
  await again.locator("#login-code").fill(recovery);
  await again.getByRole("button", { name: "Access Dashboard" }).click();
  await expect(again).toHaveURL(/\/dashboard/);
  await again.close();
});
