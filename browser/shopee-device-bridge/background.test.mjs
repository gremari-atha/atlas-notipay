import { test } from "node:test"
import assert from "node:assert/strict"
import { installBridge } from "./background.js"
import { REPORT_URL } from "./bridge.js"

function fixture() {
  const event = () => ({ addListener(fn, filter, extra) { this.fn = fn; this.filter = filter; this.extra = extra } })
  const state = {}
  const injections = []
  const descriptor = { origin: "http://localhost:8080", nonce: "01234567-89ab-4def-8123-0123456789ab", expires: Date.now() + 300000, userAgent: "Mozilla/5.0 fixture" }
  const api = {
    runtime: { id: "fixture-extension", getURL: path => `chrome-extension://fixture-extension/${path}`, onMessage: event() },
    storage: { session: {
      async get() { return structuredClone(state) },
      async set(data) { Object.assign(state, structuredClone(data)) },
      async remove(key) { delete state[key] },
    } },
    alarms: { onAlarm: event(), async clear() {}, async create() {} },
    tabs: { onRemoved: event(), async query() { return [{ id: 1, url: descriptor.origin }] }, async create() { return { id: 2 } }, async update() {} },
    scripting: { async executeScript(input) {
      injections.push(input)
      return [{ documentId: "atlas-document", result: input.func.name === "readPairing" ? { ...descriptor } : true }]
    } },
    webRequest: { onBeforeRequest: event(), onCompleted: event(), onErrorOccurred: event() },
  }
  installBridge(api)
  const sender = { id: api.runtime.id, url: api.runtime.getURL("popup.html") }
  const send = (action, from = sender) => new Promise(resolve => {
    if (api.runtime.onMessage.fn({ action }, from, resolve) === false) resolve("rejected")
  })
  const request = { url: REPORT_URL, initiator: "https://partner.business.accounts.shopee.co.id", tabId: 2, frameId: 0, method: "POST", requestId: "fixture-report", requestBody: { raw: [{ bytes: new TextEncoder().encode("synthetic-owner-report").buffer }] } }
  return { api, state, injections, descriptor, send, request }
}

test("actual event handlers pair, survive worker restart, capture and deliver once to the pinned document", async () => {
  const f = fixture()
  assert.equal((await f.send("pair")).phase, "armed")
  assert.deepEqual(f.api.webRequest.onBeforeRequest.filter, { urls: [REPORT_URL] })
  assert.deepEqual(f.api.webRequest.onBeforeRequest.extra, ["requestBody"])
  installBridge(f.api) // Fresh worker, only session state survives.
  f.api.webRequest.onBeforeRequest.fn(f.request)
  f.api.webRequest.onCompleted.fn({ ...f.request, statusCode: 200 })
  const status = await f.send("status") // Serialized after both events.
  assert.equal(status.phase, "ready")
  assert.ok(!JSON.stringify(status).includes("synthetic-owner-report"))
  assert.equal((await f.send("deliver")).phase, "delivered")
  assert.equal(f.state.pairing, undefined)
  const transfer = f.injections.find(input => input.func.name === "deliverToAtlas")
  assert.deepEqual(transfer.target, { tabId: 1, documentIds: ["atlas-document"] })
  assert.equal(transfer.args[0], f.descriptor.origin)
  assert.equal(transfer.args[2].device_report, "synthetic-owner-report")
  assert.ok((await f.send("deliver")).error)
})

test("ignores messages from websites/content scripts and never redirects reports to a new target", async () => {
  const f = fixture()
  assert.equal(await f.send("pair", { id: "attacker", url: "https://attacker.test" }), "rejected")
  assert.equal(await f.send("pair", { id: "fixture-extension", tab: { id: 1 }, url: "https://atlas.test" }), "rejected")
  await f.send("pair")
  f.api.webRequest.onBeforeRequest.fn(f.request)
  f.api.webRequest.onCompleted.fn({ ...f.request, statusCode: 200 })
  await f.send("status")
  f.descriptor.nonce = "another-attempt"
  assert.ok((await f.send("deliver")).error)
  assert.equal(f.state.pairing, undefined)
  assert.equal(f.injections.some(input => input.func.name === "deliverToAtlas"), false)
})

test("tab closure, errors, expiry and explicit cancellation purge session material", async () => {
  for (const method of ["closed", "error", "expired", "cancel"]) {
    const f = fixture()
    await f.send("pair")
    f.api.webRequest.onBeforeRequest.fn(f.request)
    await f.send("status")
    if (method === "closed") f.api.tabs.onRemoved.fn(1)
    if (method === "error") f.api.webRequest.onErrorOccurred.fn({ requestId: f.request.requestId })
    if (method === "expired") { f.state.pairing.expires = Date.now() - 1; f.api.alarms.onAlarm.fn({ name: "device-expiry" }) }
    if (method === "cancel") await f.send("cancel")
    assert.equal((await f.send("status")).phase, "idle")
    assert.equal(f.state.pairing, undefined)
  }
})
