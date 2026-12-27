// Run against the local production build with Wrangler serving dist.
const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
const { mkdirSync } = require("node:fs");
const baseURL = "http://127.0.0.1:8327";
const output = process.argv[2];

async function walk(browser, width) {
  const phone = width === 390;
  const page = await browser.newPage({
    baseURL,
    viewport: { width, height: phone ? 844 : 900 },
    isMobile: phone,
    hasTouch: phone,
    colorScheme: "light",
    permissions: ["clipboard-read", "clipboard-write"],
  });
  const errors = [];
  let documents = 0;
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("request", (r) => {
    if (r.resourceType() === "document") documents++;
    if (r.url().includes("private-query")) errors.push("search left the browser");
  });
  page.setDefaultTimeout(5000);
  const el = (selector) => page.locator(selector).first();
  // Let disclosures finish opening before the driver scrolls their contents
  // into view. Otherwise the click itself can move the screenshot viewport.
  async function tap(selector) {
    const target = el(selector);
    await target.waitFor();
    await page.evaluate(() => Promise.allSettled(
      document.getAnimations().map((animation) => animation.finished)
    ));
    if (phone) await target.tap();
    else await target.click();
  }
  async function capture(view) {
    await page.evaluate(() => document.fonts.ready);
    assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    if (output)
      await page.screenshot({ path: `${output}/${view}-${width}.png`, animations: "disabled" });
  }
  await page.route(/^https:/, (route) => route.abort());
  await page.goto("/");
  await capture("discover");
  await tap('.top nav a[href="/"]');
  await tap("#theme");
  assert.equal(await el("html").getAttribute("data-mode"), "dark");
  await capture("dark");
  await tap("#theme");
  await tap("[data-topic=math]");
  await tap("#free");
  await el("#lookup").fill("private-query");
  await el("#no-results").waitFor();
  assert.equal(new URL(page.url()).hash, "#math");
  await el("#lookup").fill("khan");
  assert.equal(await page.locator(".choice").count(), 1);
  await page.evaluate(() => {
    window.addEventListener("click", () => { window.tapY = scrollY }, true);
  });
  await tap(".choice summary");
  assert.equal(await page.evaluate(() => scrollY - window.tapY), 0);
  await tap("[data-save=khan-academy]");
  assert.equal(await page.evaluate(() => scrollY - window.tapY), 0);
  await tap("#library-filters");
  await el("#filters[aria-expanded=true]").waitFor();
  assert.equal(await el("#search").inputValue(), "khan");
  assert.equal(new URL(page.url()).search, "?access=Free");
  await tap("[data-value=elementary]");
  await tap("[data-value=General]");
  await tap("[data-value=Course]");
  assert.equal(await page.locator(".entry:visible").count(), 1);
  await el("#search").fill("private-query");
  await el("#empty").waitFor();
  assert(!page.url().includes("private-query"));
  await tap("#clear");
  assert.equal(await page.locator(".entry:visible").count(), await page.locator(".entry").count());
  await page.goBack();
  await el("#lookup").waitFor();
  assert.equal(await el("#lookup").inputValue(), "khan");
  assert.equal(await el("#free").getAttribute("aria-pressed"), "true");
  assert.equal(new URL(page.url()).hash, "#math");
  await tap('.top a[href="/nearby/"]');
  await tap("#filters");
  await tap("[data-value=elementary]");
  await tap('[data-region][href*="yuba-city"]');
  await el('[data-region][aria-current][href*="yuba-city"]').waitFor();
  assert.match(await el("#count").innerText(), /Elementary/);
  await capture("nearby");
  await page.goBack();
  await el('[data-region][aria-current][href*="sacramento"]').waitFor();
  await page.goBack();
  await el("#lookup").waitFor();
  assert.equal(await el("#lookup").inputValue(), "khan");
  assert.equal(await el("#free").getAttribute("aria-pressed"), "true");
  await page.goForward();
  await el("#filters").waitFor();
  await tap('.top a[href="/paths/"]');
  await el('a[href="/paths/number-theory/"]').waitFor();
  await tap('.top a[href="/"]');
  await tap("[data-save=mentava]");
  await tap("[data-save=math-academy]");
  assert.equal(await el("#saved-count").innerText(), "(3)");
  await page.route("**/items.json", (route) => route.abort(), { times: 1 });
  await tap('.top a[href="/saved/"]');
  await tap("#saved-rows button.alt");
  await tap("#saved-compare");
  await tap(".ww-pair summary");
  await tap(".ww-pair details button");
  assert.equal(await page.evaluate(() => scrollY - window.tapY), 0);
  await capture("compare");
  await tap("#saved-link");
  const pair = await page.evaluate(() => navigator.clipboard.readText());
  assert.equal(pair, baseURL + "/saved/#pair=math-academy,mentava");
  assert.equal(documents, 1, "unexpected full-page navigation");
  await page.goto(pair);
  await el("#saved-mine").waitFor();
  assert.deepEqual(await page.locator(".ww-pair thead a").allTextContents(), ["Math Academy", "Mentava"]);
  await tap("#saved-compare");
  assert.equal(await page.locator(".ww-item").count(), 2);
  assert.equal(await el("#saved-count").innerText(), "(3)");
  await tap("#saved-mine");
  await page.locator(".ww-item").nth(2).waitFor();
  assert.equal(documents, 1, "return to personal list reloaded");
  const items = await (await page.request.get("/items.json")).json();
  await page.goto("/saved/#list=chatgpt-study,synthesis-tutor");
  await el(".ww-item .copy-prompt").waitFor();
  await tap("#saved-compare");
  assert.equal(await page.locator(".ww-pair .copy-prompt").count(), 1);
  await tap(".ww-pair .copy-prompt");
  assert.equal(await page.evaluate(() => navigator.clipboard.readText()), items["chatgpt-study"].prompt);
  await capture("prompt");
  await tap("#saved-link");
  const shared = await page.evaluate(() => navigator.clipboard.readText());
  assert.equal(shared, baseURL + "/saved/#pair=chatgpt-study,synthesis-tutor");
  await tap("#saved-mine");
  await page.locator(".ww-item").nth(2).waitFor();
  await page.goto(shared);
  await el(".ww-pair .copy-prompt").waitFor();
  assert.equal(await el("#saved-count").innerText(), "(3)");
  await tap("#saved-add");
  assert.equal(await el("#saved-count").innerText(), "(5)");
  await tap("#saved-copy");
  const copied = await page.evaluate(() => navigator.clipboard.readText());
  for (const id of ["chatgpt-study", "synthesis-tutor"]) assert(copied.includes(items[id].url));
  assert(copied.includes(items["chatgpt-study"].prompt));

  // A read failure must never allow a subsequent write to replace the list.
  await tap("#saved-mine");
  await page.locator(".ww-item").nth(4).waitFor();
  await page.evaluate(() => {
    const read = Storage.prototype.getItem;
    Storage.prototype.getItem = function (key) {
      if (key === "winding-way-saved-v1") throw new Error("Storage blocked");
      return read.call(this, key);
    };
  });
  await tap("[data-save=mentava]");
  assert.match(await el("#saved-warning").innerText(), /Storage unavailable/);
  await page.reload();
  await el("[data-save=mentava]").waitFor();
  assert.equal(await el("#saved-count").innerText(), "(5)");
  await page.goto("/states/ca/");
  await tap("article.ref details summary");
  await el("article.ref details[open]").waitFor();
  assert.deepEqual(errors, []);
  await page.close();
  console.log(`Guide walk passed at ${width}px`);
}

async function reporting(browser) {
  const page = await browser.newPage({ baseURL });
  // Exercise the real configuration with a local stand-in. Never send reports.
  await page.route(/^https:/, (route) => route.fulfill({
    contentType: "application/javascript",
    headers: { "Access-Control-Allow-Origin": "*" },
    body: `
      window.Sentry = {
        init(options) { this.options = options },
        captureException(error) { this.pending = error.message }
      };
      window.sentryOnLoad();
    `,
  }));
  await page.goto("/");
  assert.equal(await page.evaluate(() => typeof window.sentryOnLoad), "function");
  assert.equal(await page.evaluate(() => !!window.Sentry), false);
  await page.evaluate(() => window.dispatchEvent(new ErrorEvent("error", {
    error: new Error("test exception"),
  })));
  await page.waitForFunction(() => window.Sentry?.pending === "test exception", null, { timeout: 5000 });
  const report = await page.evaluate(() => Sentry.options.beforeSend({
    exception: { values: [{ type: "Error", value: "private-query" }] },
  }));
  assert(report.release && !JSON.stringify(report).includes("private-query"));
  await page.close();
  console.log("Error loader and privacy checks passed");
}

(async () => {
  if (output) mkdirSync(output, { recursive: true });
  const browser = await chromium.launch({ channel: "chrome" });
  try {
    await walk(browser, 1440);
    await walk(browser, 390);
    await reporting(browser);
  } finally {
    await browser.close();
  }
})();
