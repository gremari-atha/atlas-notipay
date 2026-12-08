import { pair, capture, complete, delivery, REPORT_URL, REPORT_LIFETIME } from "./bridge.js"

// Only invoked in Atlas under activeTab, never injected into a provider page.
export function readPairing() {
  const nodes = document.querySelectorAll("[data-shopee-device-pairing]")
  if (nodes.length !== 1 || window.top !== window) return null
  try {
    return { ...JSON.parse(nodes[0].getAttribute("data-shopee-device-pairing")), origin: location.origin, userAgent: navigator.userAgent }
  } catch { return null }
}

export function deliverToAtlas(origin, nonce, payload) {
  if (location.origin !== origin || window.top !== window) return false
  const node = [...document.querySelectorAll("[data-shopee-device-pairing]")].find(element => {
    try { return JSON.parse(element.getAttribute("data-shopee-device-pairing")).nonce === nonce } catch { return false }
  })
  if (!node) return false
  return !node.dispatchEvent(new CustomEvent("atlas:shopee-device-report", { detail: { nonce, ...payload }, cancelable: true }))
}

// All mutations are serialized: capture/completion/cancel/delivery cannot race.
export function installBridge(api) {
  let queue = Promise.resolve()
  const enqueue = operation => {
    const result = queue.then(operation)
    queue = result.catch(() => {})
    return result
  }
  const clear = async () => { await api.storage.session.remove("pairing"); await api.alarms.clear("device-expiry") }
  async function read() {
    const { pairing } = await api.storage.session.get("pairing")
    if (pairing && (Date.now() >= pairing.expires || (pairing.capturedAt && Date.now() - pairing.capturedAt >= REPORT_LIFETIME))) {
      await clear()
      return null
    }
    return pairing ?? null
  }
  const save = async state => {
    await api.storage.session.set({ pairing: state })
    await api.alarms.create("device-expiry", { when: Math.min(state.expires, state.capturedAt ? state.capturedAt + REPORT_LIFETIME : state.expires) })
  }
  async function status() {
    const state = await read()
    return state ? { phase: state.phase, origin: state.origin, expires: state.expires } : { phase: "idle" }
  }
  async function command(message) {
    if (message.action === "status") return status()
    if (message.action === "cancel") { await clear(); return status() }
    if (message.action === "pair") {
      if (await read()) throw new Error("active-pairing")
      const [tab] = await api.tabs.query({ active: true, currentWindow: true })
      if (!Number.isSafeInteger(tab?.id) || tab.id < 0 || !tab.url) throw new Error("no-tab")
      const [injection] = await api.scripting.executeScript({ target: { tabId: tab.id, frameIds: [0] }, func: readPairing })
      const descriptor = injection?.result
      const state = pair(descriptor, tab.id, Date.now())
      if (!injection.documentId || new URL(tab.url).origin !== state.origin || !descriptor.userAgent || descriptor.userAgent.length > 512) throw new Error("invalid-tab")
      state.documentID = injection.documentId
      state.userAgent = descriptor.userAgent
      const provider = await api.tabs.create({ url: "about:blank", active: false })
      if (!Number.isSafeInteger(provider.id)) throw new Error("no-provider-tab")
      state.providerTab = provider.id
      state.phase = "armed"
      await save(state)
      await api.tabs.update(provider.id, { url: "https://partner.shopee.co.id/", active: true })
      return status()
    }
    if (message.action === "deliver") {
      const state = await read()
      if (state?.phase !== "ready") throw new Error("not-ready")
      const [injection] = await api.scripting.executeScript({ target: { tabId: state.atlasTab, documentIds: [state.documentID] }, func: readPairing })
      const payload = delivery(state, injection?.result, state.atlasTab, Date.now())
      if (!payload) { await clear(); throw new Error("stale-pairing") }
      // Consume before transfer. Lost responses never cause automatic redelivery.
      await clear()
      const [result] = await api.scripting.executeScript({ target: { tabId: state.atlasTab, documentIds: [state.documentID] }, func: deliverToAtlas, args: [state.origin, state.nonce, payload] })
      if (result?.result !== true) throw new Error("not-received")
      await api.tabs.update(state.atlasTab, { active: true })
      return { phase: "delivered", origin: state.origin }
    }
    throw new Error("unknown-action")
  }
  api.runtime.onMessage.addListener((message, sender, reply) => {
    if (sender.id !== api.runtime.id || sender.tab || sender.url !== api.runtime.getURL("popup.html")) return false
    enqueue(() => command(message)).then(reply, () => reply({ error: "Langkah gagal. Pastikan tab Atlas masih sama, pairing belum kedaluwarsa, dan izin ekstensi aktif. Batalkan lalu pasangkan ulang bila perlu." }))
    return true
  })
  const filter = { urls: [REPORT_URL] }
  api.webRequest.onBeforeRequest.addListener(details => {
    enqueue(async () => {
      const next = capture(await read(), details, Date.now())
      if (next) await save(next)
    }).catch(() => {})
  }, filter, ["requestBody"])
  api.webRequest.onCompleted.addListener(details => {
    enqueue(async () => {
      const state = await read()
      if (state?.phase !== "pending" || state.requestID !== details.requestId) return
      const next = complete(state, details, Date.now())
      if (next) await save(next)
      else await clear()
    }).catch(() => {})
  }, filter)
  api.webRequest.onErrorOccurred.addListener(details => {
    enqueue(async () => { if ((await read())?.requestID === details.requestId) await clear() }).catch(() => {})
  }, filter)
  api.tabs.onRemoved.addListener(tabID => {
    enqueue(async () => {
      const state = await read()
      if (state && (state.atlasTab === tabID || state.providerTab === tabID)) await clear()
    }).catch(() => {})
  })
  api.alarms.onAlarm.addListener(alarm => {
    if (alarm.name === "device-expiry") enqueue(read).catch(() => {})
  })
}

if (typeof window === "undefined" && globalThis.chrome?.runtime?.id) installBridge(chrome)
