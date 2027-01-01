import { expect, test as setup } from "@playwright/test";
import { adminPassword, signIn, storageState } from "./helpers.js";

setup("the first sign-in asks for a new password", async ({ page }) => {
  await signIn(page, "admin", "wrong-password");
  await expect(page.locator(".error-msg")).toBeVisible();
  await signIn(page, "admin", "first-password");

  const dialog = page.getByRole("dialog", { name: "Welcome to DockLog" });
  await expect(dialog).toBeVisible();
  for (const field of await dialog.locator("input[type=password]").all()) await field.fill(adminPassword);
  await dialog.locator(".modal-btn.confirm").click();
  await expect(dialog).toBeHidden();

  await signIn(page, "admin", adminPassword);
  await expect(page).toHaveURL(/\/dashboard/);
  await page.context().storageState({ path: storageState });
});
