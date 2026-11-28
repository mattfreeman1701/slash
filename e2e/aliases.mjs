// Browser test of this fork's features, run by the workflow against a throwaway
// instance with an empty database. The account it creates exists only there.
import { chromium } from "playwright";
import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";

const BASE = process.env.BASE_URL || "http://localhost:5231";
// A destination on the instance itself, under another host name, so that a
// redirect is easy to recognise and nothing outside the runner is contacted.
const TARGET = BASE.replace("localhost", "127.0.0.1") + "/e2e-target";
const email = "e2e@example.test";
const password = randomUUID();

const browser = await chromium.launch();
const context = await browser.newContext({ baseURL: BASE });
const page = await context.newPage();
page.setDefaultTimeout(15000);

const dialog = () => page.getByRole("dialog");
const field = (id) => dialog().locator(`#${id}`);

async function step(name, fn) {
  try {
    await fn();
    console.log("PASS", name);
  } catch (error) {
    console.log("FAIL", name, "at", page.url());
    await page.screenshot({ path: "e2e-failure.png", fullPage: true });
    throw error;
  }
}

async function opensTarget(keyword) {
  await page.goto(`/s/${keyword}`);
  await page.waitForURL(TARGET);
}

try {
  await step("first account signs up", async () => {
    await page.goto("/auth/signup");
    await page.locator('input[type="email"]').fill(email);
    await page.locator('input[type="text"]').fill("e2e");
    await page.locator('input[type="password"]').fill(password);
    await page.getByRole("button", { name: "Sign up" }).click();
    await page.waitForURL(/\/(shortcuts)?$/);
  });

  await step("unused keyword opens the create form, filled in", async () => {
    await page.goto("/s/bitwarden");
    await dialog().getByText("Create Shortcut").waitFor();
    assert.equal(await field("name").inputValue(), "bitwarden");
  });

  await step("a shortcut is created with aliases", async () => {
    // Spaces around commas, a repeat and a trailing comma are all tidied away.
    await field("aliases").fill("bw,  pwds ,bw,");
    await field("link").fill(TARGET);
    await dialog().getByRole("button", { name: "Save" }).click();
    await page.waitForURL(/\/(shortcuts)?$/);
  });

  await step("name and aliases all redirect", async () => {
    for (const keyword of ["bitwarden", "bw", "pwds"]) await opensTarget(keyword);
  });

  await step("an unused keyword can be added as an alias", async () => {
    await page.goto("/s/passwords");
    await dialog().getByRole("button", { name: "Add as alias to…" }).click();
    await dialog().getByRole("button", { name: /s\/bitwarden/ }).click();
    await dialog().getByRole("button", { name: "Add alias", exact: true }).click();
    await page.waitForURL(/\/(shortcuts)?$/);
    await opensTarget("passwords");
  });

  await step("aliases separated only by spaces are refused", async () => {
    await page.goto("/s/spaced");
    await field("aliases").fill("one two");
    await field("link").fill(TARGET);
    await dialog().getByRole("button", { name: "Save" }).click();
    await page.getByText("must not contain spaces or commas").waitFor();
    assert.equal(await field("name").inputValue(), "spaced");
  });

  await step("a keyword already in use is refused", async () => {
    await page.goto("/s/other");
    await field("aliases").fill("bw");
    await field("link").fill(TARGET);
    await dialog().getByRole("button", { name: "Save" }).click();
    await page.getByText('already used by shortcut "bitwarden"').waitFor();
    assert.equal(await field("name").inputValue(), "other");
  });

  await step("the list shows aliases and search finds them", async () => {
    await page.goto("/shortcuts");
    await page.getByText("Also: bw, pwds, passwords").waitFor();
    await page.getByPlaceholder("Search").fill("zz-no-match");
    await page.getByText("Also: bw, pwds, passwords").waitFor({ state: "detached" });
    await page.getByPlaceholder("Search").fill("pwds");
    await page.getByText("Also: bw, pwds, passwords").waitFor();
  });

  await step("aliases can be edited", async () => {
    await page.goto("/shortcut/1");
    await page.getByText("Also: s/bw, s/pwds, s/passwords").waitFor();
    // The first menu button on this page is the shortcut's own.
    await page.locator('button[aria-haspopup="menu"], div[aria-haspopup="menu"]').last().click();
    await page.getByRole("button", { name: "Edit" }).click();
    await field("aliases").waitFor();
    assert.equal(await field("aliases").inputValue(), "bw, pwds, passwords");
    await field("aliases").fill("bw, vault");
    await dialog().getByRole("button", { name: "Save" }).click();
    await page.getByText("Also: s/bw, s/vault").waitFor();
    await opensTarget("vault");
    await page.goto("/s/pwds");
    await dialog().getByText("Create Shortcut").waitFor();
  });

  await step("a link typed without a scheme is saved with https://", async () => {
    await page.goto("/s/bare");
    await field("link").fill("example.com/page");
    await dialog().getByRole("button", { name: "Save" }).click();
    await page.waitForURL(/\/(shortcuts)?$/);
    await page.goto("/shortcuts");
    // The search box remembers the last search, so clear it first.
    await page.getByPlaceholder("Search").fill("");
    // Only read the saved link: following it would leave the runner.
    await page.getByRole("link", { name: "https://example.com/page", exact: true }).waitFor();
  });

  for (const [what, keyword] of [
    ["an unused keyword", "brand-new"],
    ["a private alias", "vault"],
  ]) {
    await step(`signed out, ${what}: sign in, then return to it`, async () => {
      await context.clearCookies();
      await page.goto(`/s/${keyword}`);
      await page.waitForURL(`${BASE}/auth`);
      await page.locator('input[type="email"]').fill(email);
      await page.locator('input[type="password"]').fill(password);
      await page.getByRole("button", { name: "Sign in" }).click();
      if (keyword === "vault") {
        await page.waitForURL(TARGET);
      } else {
        await page.waitForURL(`${BASE}/s/${keyword}`);
        await dialog().getByText("Create Shortcut").waitFor();
      }
    });
  }
  console.log("all browser tests passed");
} finally {
  await browser.close();
}
