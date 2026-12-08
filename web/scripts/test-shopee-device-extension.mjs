// Real extension/isolated-world plumbing against a synthetic Atlas page ONLY.
// No provider page, SDK, telemetry, OTP or credentials are involved.
import { chromium } from "@playwright/test"
import assert from "node:assert/strict"
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from "node:fs"

const directory = mkdtempSync("/tmp/opencode/atlas-device-extension-test-")
const source = new URL("../../browser/shopee-device-bridge/", import.meta.url)
const origin = "http://127.0.0.1:18543"
const manifest = JSON.parse(readFileSync(new URL("manifest.json", source), "utf8"))
// This extra permission exists ONLY in the disposable test copy. Production
// uses activeTab, so installation never grants access to all Atlas websites.
manifest.host_permissions.push("http://127.0.0.1/*")
writeFileSync(`${directory}/manifest.json`, JSON.stringify(manifest))
for (const name of ["background.js", "bridge.js", "popup.html", "popup.js"]) writeFileSync(`${directory}/${name}`, readFileSync(new URL(name, source)))
// Only the disposable copy substitutes the two fixed provider constants. Real
// Chrome webRequest events can then exercise requestBody capture with no egress.
const core = readFileSync(new URL("bridge.js", source), "utf8")
assert.ok(core.includes('"https://df.infra.sz.shopee.co.id/v2/shpsec/web/report"'))
assert.ok(core.includes('"https://partner.business.accounts.shopee.co.id"'))
writeFileSync(`${directory}/bridge.js`, core.replace('"https://df.infra.sz.shopee.co.id/v2/shpsec/web/report"', JSON.stringify(origin + "/report")).replace('"https://partner.business.accounts.shopee.co.id"', JSON.stringify(origin)))
writeFileSync(`${directory}/test.html`, '<!doctype html><script type="module" src="test.js"></script>')
writeFileSync(`${directory}/test.js`, 'import { readPairing, deliverToAtlas } from "./background.js"; globalThis.testBridge = { readPairing, deliverToAtlas };')
let context
try {
  context = await chromium.launchPersistentContext("", {
    channel: "chromium", headless: true,
    args: [`--disable-extensions-except=${directory}`, `--load-extension=${directory}`, "--proxy-server=http://127.0.0.1:1"],
  })
  const blocked = []
  await context.route("**/*", route => {
    if (route.request().url().startsWith("chrome-extension://")) return route.continue()
    if (route.request().url() === origin + "/report") return route.fulfill({ contentType: "text/plain", body: "synthetic-report-response" })
    if (route.request().url() === origin + "/") return route.fulfill({ contentType: "text/html", body: `<!doctype html><html><body>
      <div id="bridge"></div><script>
      const node = document.getElementById('bridge');
      const pair = {nonce:'01234567-89ab-4def-8123-0123456789ab',expires:Date.now()+300000};
      node.setAttribute('data-shopee-device-pairing',JSON.stringify(pair));
      window.received = 0;
      node.addEventListener('atlas:shopee-device-report', event => {
        if (!(event instanceof CustomEvent) || event.detail.nonce !== pair.nonce || event.detail.device_report !== 'synthetic-extension-report') return;
        window.received++; event.preventDefault(); node.removeAttribute('data-shopee-device-pairing');
      });</script></body></html>` })
    blocked.push(route.request().url())
    return route.abort()
  })
  const worker = context.serviceWorkers()[0] ?? await context.waitForEvent("serviceworker")
  const page = await context.newPage()
  await page.goto(origin)
  const popup = await context.newPage()
  await popup.goto(`chrome-extension://${new URL(worker.url()).host}/test.html`)
  await popup.waitForFunction(() => Boolean(globalThis.testBridge))
  await worker.evaluate(async origin => {
    const [tab] = await chrome.tabs.query({ url: origin + "/*" })
    await chrome.storage.session.set({ pairing: { origin, nonce: "01234567-89ab-4def-8123-0123456789ab", expires: Date.now() + 300000, atlasTab: tab.id, providerTab: tab.id, phase: "armed", userAgent: "Mozilla/5.0 synthetic-browser" } })
  }, origin)
  await page.evaluate(() => fetch("/report", { method: "POST", headers: { "Content-Type": "text/plain" }, body: "synthetic-extension-report" }))
  await popup.waitForFunction(async () => (await chrome.storage.session.get("pairing")).pairing?.phase === "ready")
  assert.equal(await popup.evaluate(async () => (await chrome.storage.session.get("pairing")).pairing.report), "synthetic-extension-report")
  await popup.evaluate(() => chrome.storage.session.remove("pairing"))
  const outcome = await popup.evaluate(async origin => {
    const { readPairing, deliverToAtlas } = globalThis.testBridge
    const [tab] = await chrome.tabs.query({ url: origin + "/*" })
    const [first] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: readPairing })
    const payload = { device_report: "synthetic-extension-report", device_report_at: Date.now(), device_user_agent: first.result.userAgent }
    const target = { tabId: tab.id, documentIds: [first.documentId] }
    const [wrong] = await chrome.scripting.executeScript({ target, func: deliverToAtlas, args: ["https://wrong-origin.test", first.result.nonce, payload] })
    const [right] = await chrome.scripting.executeScript({ target, func: deliverToAtlas, args: [origin, first.result.nonce, payload] })
    const [repeat] = await chrome.scripting.executeScript({ target, func: deliverToAtlas, args: [origin, first.result.nonce, payload] })
    return { wrong: wrong.result, right: right.result, repeat: repeat.result, documentPinned: Boolean(first.documentId) }
  }, origin)
  assert.deepEqual(outcome, { wrong: false, right: true, repeat: false, documentPinned: true })
  assert.equal(await page.evaluate(() => window.received), 1)
  assert.ok(!await page.content().then(html => html.includes('"device_report":')))
  assert.deepEqual(blocked, [])
  console.log("PASS: real Chromium extension requestBody capture at substituted loopback endpoint + isolated script → Atlas DOM receipt; wrong-origin/replay rejected; zero provider requests")
} finally {
  await context?.close()
  rmSync(directory, { recursive: true, force: true }) // Only this run's mkdtemp.
}
