// No network calls, page hooks, credential access or persistent telemetry storage.
export const REPORT_URL = "https://df.infra.sz.shopee.co.id/v2/shpsec/web/report"
export const ACCOUNT_ORIGIN = "https://partner.business.accounts.shopee.co.id"
export const MAX_REPORT_BYTES = 256 * 1024
export const PAIR_LIFETIME = 5 * 60 * 1000
export const REPORT_LIFETIME = 2 * 60 * 1000

export function pair(descriptor, tabId, now) {
  let url
  try { url = new URL(descriptor?.origin) } catch { throw new Error("Pairing tidak valid.") }
  if (url.origin !== descriptor.origin || url.username || url.password ||
      !(url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))) ||
      !/^[a-f0-9-]{36}$/.test(descriptor.nonce) || !Number.isSafeInteger(tabId) || tabId < 0 ||
      !Number.isSafeInteger(descriptor.expires) || descriptor.expires <= now || descriptor.expires > now + PAIR_LIFETIME) {
    throw new Error("Pairing tidak valid.")
  }
  return { origin: descriptor.origin, nonce: descriptor.nonce, expires: descriptor.expires, atlasTab: tabId, phase: "paired" }
}

function matching(state, event, now) {
  return state && now < state.expires && event.url === REPORT_URL && event.initiator === ACCOUNT_ORIGIN &&
    event.tabId === state.providerTab && event.frameId === 0 && event.method === "POST"
}

export function capture(state, event, now) {
  if (state?.phase !== "armed") return null
  if (!matching(state, event, now) || !state.userAgent || event.requestBody?.error || event.requestBody?.formData) return null
  const raw = event.requestBody?.raw
  if (!Array.isArray(raw) || raw.length === 0) return null
  let size = 0
  for (const item of raw) {
    if (item.file || !(item.bytes instanceof ArrayBuffer)) return null
    size += item.bytes.byteLength
    if (size > MAX_REPORT_BYTES) return null
  }
  if (size === 0) return null
  let report = ""
  for (const item of raw) {
    for (const byte of new Uint8Array(item.bytes)) {
      if (byte < 32 || byte > 126) return null
      report += String.fromCharCode(byte)
    }
  }
  if (["", "{}", "[]", "null"].includes(report.trim())) return null
  return { ...state, phase: "pending", report, capturedAt: now, requestID: event.requestId }
}

export function complete(state, event, now) {
  if (state?.phase !== "pending" || !matching(state, event, now) || event.requestId !== state.requestID || event.statusCode !== 200 || now - state.capturedAt >= REPORT_LIFETIME) return null
  return { ...state, phase: "ready" }
}

export function delivery(state, descriptor, tabId, now) {
  if (state?.phase !== "ready" || state.atlasTab !== tabId || state.origin !== descriptor?.origin || state.nonce !== descriptor?.nonce ||
      state.expires !== descriptor?.expires || now >= state.expires || now - state.capturedAt >= REPORT_LIFETIME || now < state.capturedAt) return null
  return { device_report: state.report, device_report_at: state.capturedAt, device_user_agent: state.userAgent }
}
