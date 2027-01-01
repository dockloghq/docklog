import { createHmac } from "node:crypto";
import { join } from "node:path";
import { expect, test as base } from "@playwright/test";

export { expect };
export const adminPassword = "second-password";
export const storageState = join(process.env.DOCKLOG_E2E_DATA, "admin.json");

// A page error fails the test, also when the screen still looks right.
export const test = base.extend({
  page: async ({ page }, use) => {
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await use(page);
    expect(errors, "errors in the page").toEqual([]);
  },
});

export async function signIn(page, username, password) {
  await page.goto("/login");
  await page.getByPlaceholder("e.g. admin").fill(username);
  await page.locator("input[type=password]").fill(password);
  await page.getByRole("button", { name: "Access Dashboard" }).click();
}

// The code an authenticator app shows for this key (RFC 6238).
export function codeFor(key) {
  const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const bits = [...key.replace(/\s/g, "")].map((c) => letters.indexOf(c).toString(2).padStart(5, "0")).join("");
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30_000)));
  const hash = createHmac("sha1", Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)))).update(counter).digest();
  const number = hash.readUInt32BE(hash.at(-1) & 15) & 0x7fffffff;
  return String(number % 1_000_000).padStart(6, "0");
}
