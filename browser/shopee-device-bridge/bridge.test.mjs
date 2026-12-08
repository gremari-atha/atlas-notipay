import { test } from "node:test"
import assert from "node:assert/strict"
import { pair, capture, complete, delivery, MAX_REPORT_BYTES } from "./bridge.js"

const now = 1800000000000
const descriptor = { origin: "http://localhost:8080", nonce: "01234567-89ab-4def-8123-0123456789ab", expires: now + 120000 }
const details = {
  url: "https://df.infra.sz.shopee.co.id/v2/shpsec/web/report",
  initiator: "https://partner.business.accounts.shopee.co.id",
  method: "POST", tabId: 2, frameId: 0, requestId: "fixture-request",
  requestBody: { raw: [{ bytes: new TextEncoder().encode("synthetic-device-report").buffer }] },
}
const start = () => ({ ...pair(descriptor, 1, now), phase: "armed", providerTab: 2, userAgent: "Mozilla/5.0 fixture-browser" })

test("captures only the explicitly paired official tab and endpoint", () => {
  const pending = capture(start(), details, now)
  assert.equal(pending.report, "synthetic-device-report")
  assert.equal(pending.phase, "pending")
  for (const override of [
    { tabId: 3 }, { frameId: 1 }, { method: "GET" }, { initiator: "https://attacker.test" },
    { initiator: "null" }, { url: details.url + "?forward=secret" },
    { url: details.url.replace("df.infra.sz.shopee.co.id", "df.infra.sz.shopee.co.id.attacker.test") },
    { url: "https://partner.business.accounts.shopee.co.id/api/v4/account/business/send_otp" },
  ]) assert.equal(capture(start(), { ...details, ...override }, now), null)
  assert.equal(capture(start(), details, descriptor.expires), null)
})

test("rejects malformed, empty, binary, oversized and file bodies without logging them", () => {
  for (const requestBody of [undefined, { error: "sensitive-error" }, { formData: { password: ["secret"] } },
    { raw: [{ file: "/secret" }] }, { raw: [] }, { raw: [{ bytes: new TextEncoder().encode("{}").buffer }] },
    { raw: [{ bytes: new Uint8Array([255]).buffer }] },
    { raw: [{ bytes: new TextEncoder().encode("x".repeat(MAX_REPORT_BYTES + 1)).buffer }] },
    { raw: [{ bytes: new TextEncoder().encode("secret\nvalue").buffer }] },
  ]) assert.equal(capture(start(), { ...details, requestBody }, now), null)
})

test("waits for matching successful completion, never equates HTTP success with token acceptance", () => {
  const pending = capture(start(), details, now)
  assert.equal(complete(pending, { ...details, requestId: "other", statusCode: 200 }, now), null)
  assert.equal(complete(pending, { ...details, statusCode: 403 }, now), null)
  const ready = complete(pending, { ...details, statusCode: 200 }, now)
  assert.equal(ready.phase, "ready")
  assert.equal(capture(ready, details, now), null)
  assert.equal(delivery(ready, descriptor, 1, now).device_report, "synthetic-device-report")
  assert.equal(delivery(pending, descriptor, 1, now), null)
})

test("delivery checks origin, nonce, tab and expiry and returns only device fields", () => {
  const ready = complete(capture(start(), details, now), { ...details, statusCode: 200 }, now)
  for (const changed of [{ ...descriptor, origin: "https://attacker.test" }, { ...descriptor, nonce: "new-attempt" }, { ...descriptor, expires: now - 1 }]) {
    assert.equal(delivery(ready, changed, 1, now), null)
  }
  assert.equal(delivery(ready, descriptor, 3, now), null)
  assert.equal(delivery(ready, descriptor, 1, now + 120000), null)
  assert.deepEqual(Object.keys(delivery(ready, descriptor, 1, now)).sort(), ["device_report", "device_report_at", "device_user_agent"])
})

test("pairing accepts HTTPS or exact loopback HTTP, not arbitrary insecure origins", () => {
  for (const origin of ["http://evil.test", "http://localhost.attacker.test", "https://user:pass@atlas.test", "https://atlas.test/path", "file:///secret"]) {
    assert.throws(() => pair({ ...descriptor, origin }, 1, now), /Pairing tidak valid/)
  }
  assert.equal(pair({ ...descriptor, origin: "https://atlas.example" }, 1, now).origin, "https://atlas.example")
  assert.throws(() => pair({ ...descriptor, expires: now + 301000 }, 1, now), /Pairing tidak valid/)
})
