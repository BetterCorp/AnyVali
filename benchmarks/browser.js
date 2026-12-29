import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { setTimeout as delay } from "node:timers/promises";
import { chromium } from "playwright";
import { preview } from "vite";
import { mkdirSync, writeFileSync } from "node:fs";

const servers = [];
const browser = await chromium.launch();
const rows = [];
async function launch(command, args, url) {
  const child = spawn(command, args, {
    stdio: ["ignore", "ignore", "inherit"],
  });
  servers.push(() => child.kill());
  for (let i = 0; i < 100; i++) {
    await delay(100);
    if (child.exitCode !== null) throw Error(command + " exited");
    if (
      await fetch(url)
        .then((r) => r.ok)
        .catch(() => false)
    )
      return;
  }
  throw Error("Server failed to start: " + command);
}
// Hold the first successful response until the newer UI state is visible.
async function checkRace(page, button, scenario) {
  // Mock only after measuring the real PHP requests. Resolve the first
  // request last, without making timing assumptions about the network.
  await page.evaluate(() => {
    const original = window.fetch;
    window.fetch = (url, options) => {
      if (url !== "/address" || options?.method !== "POST")
        return original(url, options);
      if (window.releasePost)
        return Promise.resolve(Response.json({ success: false }));
      return new Promise((resolve) => {
        window.releasePost = () => {
          window.fetch = original;
          delete window.releasePost;
          resolve(Response.json({ success: true }));
        };
      });
    };
  });
  await button.click();
  await page.waitForFunction(() => !!window.releasePost);
  const output = page.locator("output");
  if (scenario === "retry") {
    // No edit. Only the submission revision protects this rejection.
    await button.click();
    await output.filter({ hasText: "Server rejected address" }).waitFor();
  } else {
    await page.locator('[name="postcode"]').fill("");
    if (scenario === "resubmit") {
      await button.click();
      await output.filter({ hasText: "postcode" }).waitFor();
    }
  }
  await page.evaluate(() => window.releasePost());
  await page.evaluate(
    () =>
      new Promise((resolve) =>
        requestAnimationFrame(() => requestAnimationFrame(() => resolve(true))),
      ),
  );
  const text = await output.innerText();
  if (scenario === "edit") assert.equal(text, "");
  if (scenario === "retry") assert.equal(text, "Server rejected address");
  if (scenario === "resubmit") assert.match(text, /postcode/);
}

async function run(app, url) {
  const page = await browser.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(error));
  let posts = 0,
    schemas = 0;
  page.on("request", (r) => {
    if (r.url() === url + "address")
      r.method() === "POST" ? posts++ : schemas++;
  });
  const button = page.getByRole("button");
  await page.goto(url, { waitUntil: "commit" });
  await page.waitForSelector("button:enabled");
  const readyMs = await page.evaluate(() => performance.now());
  await button.click();
  await page.locator("output").filter({ hasText: "postcode" }).waitFor();
  assert.equal(posts, 0);
  for (const [name, value] of Object.entries({
    name: "Test User",
    city: "Durban",
    postcode: "4001",
  })) {
    await page.locator('[name="' + name + '"]').fill(value);
  }
  const start = performance.now();
  await button.click();
  await page.getByText("Address verified").waitFor();
  const submitMs = performance.now() - start;
  assert.equal(posts, 1);
  assert.equal(schemas, app === "Vue compiled" ? 0 : 1);
  assert.deepEqual(errors, []);
  const jsBytes = await page.evaluate(() =>
    performance
      .getEntriesByType("resource")
      .filter((r) => new URL(r.name).pathname.endsWith(".js"))
      .reduce((n, r) => n + r.decodedBodySize, 0),
  );
  const bypass = await page.request.post(url + "address", {
    data: { name: "X" },
  });
  assert.equal(bypass.status(), 422);
  await checkRace(page, button, "retry");
  await checkRace(page, button, "edit");
  await page.locator('[name="postcode"]').fill("4001");
  await checkRace(page, button, "resubmit");
  assert.deepEqual(errors, []);
  await page.close();
  rows.push({ app, readyMs, submitMs, jsBytes });
}

try {
  await launch(
    "php",
    ["-S", "127.0.0.1:18761", "php/index.php"],
    "http://127.0.0.1:18761/",
  );
  const apps = [];
  for (const [index, mode] of ["runtime", "compiled"].entries()) {
    const port = 18762 + index;
    const server = await preview({
      build: { outDir: "dist/" + mode },
      preview: { host: "127.0.0.1", port, strictPort: true },
    });
    servers.push(() => server.close());
    apps.push(["Vue " + mode, "http://127.0.0.1:" + port + "/"]);
  }
  const url = "http://127.0.0.1:18764/";
  await launch(
    "node",
    [
      "node_modules/next/dist/bin/next",
      "start",
      "next",
      "-H",
      "127.0.0.1",
      "-p",
      "18764",
    ],
    url,
  );
  apps.push(["Next.js", url]);
  for (let i = 0; i < 5; i++) for (const app of apps) await run(...app);
  // Run outside the timing loop. A failed schema request leaves Next's
  // server-rendered fields editable but must keep verification disabled.
  const offline = await browser.newPage();
  await offline.route("**/address", (route) => route.fulfill({ status: 503 }));
  await offline.goto(url);
  const unavailable = offline.getByText("Address validation is unavailable.");
  await unavailable.waitFor();
  await offline.locator('[name="city"]').fill("Durban");
  await offline.locator("form").evaluate((form) => form.requestSubmit());
  assert.equal(await offline.getByRole("button").isDisabled(), true);
  assert.equal(await unavailable.isVisible(), true);
  await offline.close();
  mkdirSync("results", { recursive: true });
  writeFileSync(
    "results/browser.json",
    JSON.stringify({ chromium: browser.version(), rows }, null, 2),
  );
  console.table(rows);
} finally {
  await browser.close();
  for (const close of servers.reverse()) await close();
}
