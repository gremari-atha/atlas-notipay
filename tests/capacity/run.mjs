// Repeatable single-origin load with real API/worker/PostgreSQL and synthetic
// normalized provider evidence. Never reads .env.local or contacts live providers.
import assert from "node:assert/strict"
import { execFile, fork, spawnSync } from "node:child_process"
import { randomBytes } from "node:crypto"
import { once } from "node:events"
import { mkdirSync, writeFileSync } from "node:fs"
import { availableParallelism, totalmem, platform, release } from "node:os"
import { resolve } from "node:path"
import { performance } from "node:perf_hooks"
import { fileURLToPath } from "node:url"
import { setTimeout as delay } from "node:timers/promises"
import { promisify } from "node:util"
import { totp } from "../../web/tests/helpers/totp.mjs"

const root = fileURLToPath(new URL("../../", import.meta.url))
const duration = Number(process.env.CAPACITY_SECONDS ?? 120)
if (!Number.isInteger(duration) || duration < 60 || duration > 600) throw new Error("CAPACITY_SECONDS must be 60–600")
const profiles = (process.env.CAPACITY_CONNECTIONS ?? "1,10,100").split(",").map(Number)
if (profiles.some(n => ![1, 10, 100].includes(n))) throw new Error("CAPACITY_CONNECTIONS must select 1,10,100")
const output = resolve(process.env.CAPACITY_OUTPUT ?? "/tmp/opencode/ticket-28-capacity.json")
const project = `atlas-capacity-${randomBytes(6).toString("hex")}`
const key = randomBytes(32).toString("hex")
const children = []
const env = {
  // Deliberately whitelist instead of inheriting deployment credentials.
  PATH: process.env.PATH, HOME: process.env.HOME, DOCKER_HOST: process.env.DOCKER_HOST,
  COMPOSE_PROJECT_NAME: project, POSTGRES_PASSWORD: randomBytes(32).toString("hex"),
  SECRETS_ENCRYPTION_KEY: randomBytes(32).toString("hex"), ADMIN_TOKEN: randomBytes(32).toString("hex"),
  SITE_ADDRESS: ":80", HTTP_BIND: "127.0.0.1", HTTP_PORT: "0", HTTPS_BIND: "127.0.0.1", HTTPS_PORT: "0",
  APP_ORIGIN: "http://localhost:8080", RESEND_API_KEY: key, RESEND_FROM: "Atlas <atlas@example.test>",
  GOOGLE_CLIENT_ID: "", GOOGLE_CLIENT_SECRET: "", SUPPORT_EMAIL: "", BUILDKIT_PROGRESS: "quiet",
}
const report = {
  kind: "controlled-normalized-provider-not-live", started_at: new Date().toISOString(),
  environment: { platform: platform(), release: release(), logical_cpus: availableParallelism(), host_memory_bytes: totalmem(), node: process.version },
  configuration: { active_payments: 1000, connections: profiles, steady_seconds: duration, payment_poll_seconds: 10, notification_poll_seconds: 30, payment_clients: 100, notification_clients: 10, provider_page_size: 30, worker_concurrency: 4, api_pool_max: 10, worker_pool_max: 4 },
  profiles: [], passed: false,
}
const exec = promisify(execFile)
async function runAsync(command, args) {
  try {
    const { stdout } = await exec(command, args, { cwd: root, env, maxBuffer: 8 * 1024 * 1024, timeout: 30000 })
    return stdout.trim()
  } catch { throw new Error(`${command} ${args[0]} metrics command failed`) }
}
function composeAsync(...args) {
  return runAsync("docker", ["compose", "--env-file", "/dev/null", "-p", project, "-f", "compose.yaml", "-f", "tests/capacity/compose.yaml", ...args])
}
function run(command, args, options = {}) {
  const result = spawnSync(command, args, { cwd: root, env, encoding: "utf8", stdio: "pipe", timeout: 600000, ...options })
  if (result.error || result.status !== 0) throw new Error(`${command} ${args[0]} failed (${result.status})`)
  return result.stdout.trim()
}
function compose(...args) {
  return run("docker", ["compose", "--env-file", "/dev/null", "-p", project, "-f", "compose.yaml", "-f", "tests/capacity/compose.yaml", ...args])
}
async function fixture(relative) {
  const child = fork(new URL(relative, import.meta.url), { env: { PATH: env.PATH, FIXTURE_KEY: key }, stdio: ["ignore", "inherit", "inherit", "ipc"] })
  children.push(child)
  const [{ port }] = await Promise.race([once(child, "message", { signal: AbortSignal.timeout(10000) }), once(child, "exit").then(() => { throw new Error("controlled fixture failed to start") })])
  return port
}
function summary(values) {
  if (!values.length) return { count: 0 }
  const sorted = [...values].sort((a, b) => a - b)
  const percentile = q => sorted[Math.min(sorted.length - 1, Math.ceil(sorted.length * q) - 1)]
  return { count: values.length, min: sorted[0], p50: percentile(.5), p95: percentile(.95), max: sorted.at(-1) }
}
let origin, workerOrigin, providerOrigin, mailOrigin
async function control(path, body = {}) {
  const response = await fetch(providerOrigin + path, { method: "POST", headers: { Authorization: `Bearer ${key}` }, body: JSON.stringify(body), signal: AbortSignal.timeout(10000) })
  assert.equal(response.status, 200, `provider control ${path}`)
  return response.json()
}
async function api(path, { method = "GET", body, cookie = "", idempotency, status = 200, timeout = 15000 } = {}) {
  const start = performance.now()
  const response = await fetch(origin + "/api/v1/" + path, {
    method, headers: { Origin: origin, Cookie: cookie, "Content-Type": "application/json", ...(idempotency ? { "Idempotency-Key": idempotency } : {}) },
    body: body === undefined ? undefined : JSON.stringify(body), signal: AbortSignal.timeout(timeout),
  })
  const result = await response.json()
  assert.equal(response.status, status, `${method} ${path.split("?")[0]}: ${result.error?.code ?? "unexpected status"}`)
  return { data: result.data, cookie: response.headers.get("set-cookie")?.split(";")[0], ms: performance.now() - start }
}
async function collect(path, cookie, deadline = performance.now() + 30000) {
  const items = [], cursors = new Set([""])
  let cursor = ""
  for (let page = 0; page < 100; page++) {
    assert.ok(performance.now() < deadline, "HTTP pagination exceeded its overall deadline")
    const result = (await api(`${path}${path.includes("?") ? "&" : "?"}cursor=${encodeURIComponent(cursor)}`, { cookie, timeout: Math.max(1, Math.ceil(Math.min(15000, deadline - performance.now()))) })).data
    items.push(...result.items)
    cursor = result.next_cursor
    if (!cursor) return items
    assert.ok(!cursors.has(cursor), "HTTP pagination repeated a cursor")
    cursors.add(cursor)
  }
  throw new Error("HTTP pagination exceeded 100 pages")
}
const qris = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"
async function owner(profile) {
  const email = `capacity-${profile}@example.test`
  const registered = await api("auth/register", { method: "POST", body: { email, password: "disposable capacity password" }, status: 201 })
  const messages = await fetch(`${mailOrigin}/messages?to=${email}`, { headers: { Authorization: `Bearer ${key}` }, signal: AbortSignal.timeout(10000) }).then(r => r.json())
  const token = new URL(messages[0].text.split("\n").find(line => line.startsWith(origin))).searchParams.get("token")
  await api("auth/verify", { method: "POST", cookie: registered.cookie, body: { token } })
  return registered.cookie
}
async function sql(query) {
  return JSON.parse(await composeAsync("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-At", "-v", "ON_ERROR_STOP=1", "-c", query))
}
async function resources() {
  const ids = (await composeAsync("ps", "-q")).split("\n").filter(Boolean)
  const containers = (await runAsync("docker", ["stats", "--no-stream", "--format", "{{json .}}", ...ids])).split("\n").map(line => {
    const r = JSON.parse(line)
    return { name: r.Name.replace(project, "profile"), cpu: r.CPUPerc, memory: r.MemUsage, pids: r.PIDs }
  })
  return {
    containers,
    worker: await fetch(workerOrigin + "/metrics", { signal: AbortSignal.timeout(5000) }).then(r => {
      assert.equal(r.status, 200, "worker instrumentation unavailable")
      return r.json()
    }),
    database: await sql(`SELECT json_build_object('bytes',pg_database_size(current_database()),'connections',(SELECT count(*) FROM pg_stat_activity WHERE datname=current_database()),'active',(SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND state='active'),'waiting',(SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock'),'backends',(SELECT json_agg(json_build_object('state',state,'wait_type',wait_event_type,'count',n)) FROM (SELECT state,wait_event_type,count(*) n FROM pg_stat_activity WHERE datname=current_database() GROUP BY state,wait_event_type) s),'provider_due_lag_seconds',(SELECT COALESCE(max(extract(epoch FROM now()-due_at)),0) FROM connection_jobs j JOIN provider_connections c ON c.id=j.connection_id WHERE c.status<>'credentials_rejected' AND j.due_at<now() AND EXISTS(SELECT 1 FROM payments p WHERE p.connection_id=j.connection_id AND p.status IN ('pending','verifying'))))`),
  }
}
async function profile(count, adminCookie) {
  console.log(`Capacity: 1000 active payments / ${count} connections`)
  const cookie = await owner(count)
  const connections = [], merchants = [], payments = []
  for (let i = 0; i < count; i++) {
    const session = (await api("provider-auth", { method: "POST", cookie, idempotency: `capacity-session-${i}`, body: { provider: "gopay", access_token: "disposable-synthetic-only", merchant_id: "controlled" } })).data
    const body = { name: `Capacity ${count}/${i}`, code: `capacity-${i}`, provider: "gopay", connection_id: session.connection_id, whatsapp: "+6281234567890", qris_payload: qris }
    const m = (await api(i === 0 ? "onboarding" : "dashboard/merchants", { method: "POST", body, cookie, status: 201 })).data
    merchants.push(m)
    connections.push({ id: m.connection.id, behavior: count === 100 && i >= 97 ? ["stuck", "slow", "rejected"][i - 97] : "healthy", records: [] })
  }
  // A second Merchant shares every connection: load must still be per connection.
  for (let i = 0; i < count; i++) {
    merchants.push((await api("dashboard/merchants", { method: "POST", cookie, status: 201, body: { name: `Shared ${i}`, code: `shared-${i}`, connection_id: connections[i].id, provider: "gopay", whatsapp: "+6281234567890", qris_payload: qris } })).data)
  }
  // Keep fixture setup outside the measured window; no provider calls yet.
  compose("stop", "worker")
  const creation = []
  for (let i = 0; i < 1000; i++) {
    const result = await api("dashboard/transactions", { method: "POST", cookie, status: 201, idempotency: `capacity-${i}`, body: { merchant_code: merchants[i % merchants.length].code, amount: 100, mode: i % 2 ? "qris_payload" : "payment_page" } })
    payments.push(result.data)
    creation.push(result.ms)
    const c = connections[i % count]
    c.records.push({ provider: "gopay", connection_id: c.id, id: `capacity-evidence-${i}`, source_merchant_id: "controlled", outlet_id: "fixture", outlet_name: "Fixture", amount: result.data.total, currency: "IDR", amount_basis: "gross", raw_status: "synthetic_success", received_at: result.data.created_at, raw_time: result.data.created_at, time_meaning: "provider_received", time_precision: "1ns", provenance: { kind: "synthetic", reference: "ticket-28-capacity", body_sha256: "a".repeat(64) } })
  }
  const providerBegan = performance.now()
  await control("/configure", { page_size: 30, connections })
  compose("up", "-d", "--wait", "worker")
  workerOrigin = `http://${compose("port", "worker", "8080")}`
  const began = performance.now()
  const windowEnd = began + duration * 1000
  const latencies = { payment: [], notification: [], history: [] }, errors = [], samples = []
  let apiAttempts = 0
  const measured = { connections: count, merchants: merchants.length, active_payments: 1000, browserless_payments: 900, samples, errors, passed: false }
  report.profiles.push(measured)
  let active = true
  async function polling(kind, interval, path, offset = 0) {
    let tick = began + offset
    while (active && tick < windowEnd) {
      await delay(Math.max(0, Math.min(tick, windowEnd) - performance.now()))
      if (!active || performance.now() >= windowEnd) break
      apiAttempts++
      try { latencies[kind].push((await api(path, { cookie })).ms) } catch (error) { errors.push({ kind, error: error.message }) }
      tick += interval
    }
  }
  // 100 visible payment pages, ten inbox tabs; 900 payments have no browser.
  const load = payments.slice(0, 100).map((p, i) => polling("payment", 10000, "public/payments/" + new URL(p.payment_url).pathname.split("/").at(-1), i * 100))
  for (let i = 0; i < 10; i++) load.push(polling("notification", 30000, "dashboard/notifications?limit=20", i * 3000))
  load.push(polling("history", 10000, "dashboard/transactions?limit=100"))
  while (performance.now() < windowEnd) {
    const elapsed = performance.now() - began
    try { samples.push({ elapsed_ms: elapsed, ...await resources() }) }
    catch (error) { samples.push({ elapsed_ms: elapsed, error: error.message }); errors.push({ kind: "metrics", error: error.message }) }
    await delay(Math.max(0, Math.min(windowEnd, began + samples.length * 10000) - performance.now()))
  }
  active = false
  await Promise.all(load)
  const drainedSeconds = (performance.now() - began) / 1000
  Object.assign(measured, { steady_seconds: duration, client_drain_seconds: drainedSeconds - duration, api_requests: apiAttempts, creation_latency_ms: summary(creation), api_latency_ms: Object.fromEntries(Object.entries(latencies).map(([k, v]) => [k, summary(v)])), api_requests_per_second: apiAttempts / duration })
  // Paginate through all 1000 observed payments; do not infer setup success.
  const seen = new Set()
  for (const p of await collect("dashboard/transactions?limit=100", cookie)) {
    assert.equal(p.status, "pending"); assert.ok(!seen.has(p.id)); seen.add(p.id)
  }
  assert.equal(seen.size, 1000)
  const steadyProvider = await control("/stats")
  measured.steady_provider = steadyProvider
  measured.provider_observation_seconds = (performance.now() - providerBegan) / 1000
  measured.provider_requests_per_second = Object.values(steadyProvider.connections).reduce((n, c) => n + c.requests, 0) / measured.provider_observation_seconds
  measured.provider_search_intervals_ms = summary(connections.filter(c => c.behavior === "healthy").flatMap(c => steadyProvider.connections[c.id].intervals_ms))
  measured.provider_interval_target_ms = 10000
  for (const c of connections) assert.ok(steadyProvider.connections[c.id].searches > 0, "every active connection must be polled")
  if (count === 100) {
    for (const c of connections.filter(c => c.behavior !== "healthy")) {
      const state = (await api(`provider-connections/${c.id}`, { cookie })).data
      assert.equal(state.status, c.behavior === "rejected" ? "credentials_rejected" : "temporary_failure", `fault ${c.behavior} must be visible`)
      if (c.behavior === "rejected") {
        const i = connections.indexOf(c)
        await api("dashboard/transactions", { method: "POST", cookie, idempotency: "rejected-new-payment", status: 409, body: { merchant_code: merchants[i].code, amount: 100 } })
      }
    }
  }
  const recoveryStart = performance.now()
  await control("/release")
  for (const c of connections.filter(c => c.behavior === "rejected")) {
    await api("provider-auth", { method: "POST", cookie, idempotency: `recover-${c.id}`, body: { provider: "gopay", access_token: "rotated-disposable-only", merchant_id: "controlled", connection_id: c.id, same_account_confirmed: true } })
  }
  let successes = 0
  const settlement = []
  const recoverySamples = []
  let nextRecoverySample = recoveryStart
  while (performance.now() - recoveryStart < 180000) {
    const results = await collect("dashboard/transactions?limit=100&status=success", cookie, recoveryStart + 180000)
    successes = new Set(results.map(p => p.id)).size
    assert.equal(successes, results.length, "success pagination duplicated payments")
    settlement.push({ elapsed_ms: performance.now() - recoveryStart, successes })
    if (successes === 1000) break
    if (performance.now() >= nextRecoverySample) {
      try { recoverySamples.push({ elapsed_ms: performance.now() - recoveryStart, ...await resources() }) }
      catch (error) { recoverySamples.push({ error: error.message }); errors.push({ kind: "recovery_metrics", error: error.message }) }
      nextRecoverySample = performance.now() + 10000
    }
    await delay(2000)
  }
  const settlementMs = performance.now() - recoveryStart
  const reconcileBegan = performance.now()
  Object.assign(measured, { settlement, recovery_samples: recoverySamples, settlement_ms: settlementMs, settlement_complete: successes === 1000 })
  const credits = (await api("credits", { cookie })).data
  const user = (await api("auth/me", { cookie })).data
  // Admin history has stable pagination; reconcile all fees, not the 100-row user preview.
  const ledger = await collect(`admin/users/${user.id}/credits`, adminCookie)
  const provider = await control("/stats")
  const eventIDs = new Set(), evidenceIDs = new Set()
  let eventCount = 0
  for (const p of payments) {
    const detail = (await api(`dashboard/transactions/${p.id}`, { cookie })).data
    assert.equal(detail.status, "success")
    assert.equal(detail.expires_at, p.expires_at)
    assert.equal(detail.total, p.total)
    assert.ok(detail.provider_evidence)
    const evidenceID = `${detail.provider_evidence.connection_id}/${detail.provider_evidence.id}`
    assert.ok(!evidenceIDs.has(evidenceID), "provider identity must be consumed once")
    evidenceIDs.add(evidenceID)
    const events = (await api(`dashboard/transactions/${p.id}/events`, { cookie })).data
    assert.equal(events.length, 2, "one pending and one success event")
    for (const [i, event] of events.entries()) {
      assert.ok(!eventIDs.has(event.id), "event identity must be unique")
      eventIDs.add(event.id)
      const body = JSON.parse(event.body).payment
      assert.equal(body.status_version, i + 1)
      assert.equal(body.status, i === 0 ? "pending" : "success")
      eventCount++
    }
  }
  const result = Object.assign(measured, { provider, reconciliation_ms: performance.now() - reconcileBegan, reconciliation: { successes, balance: credits.balance_exact, ledger_entries: ledger.length, fees: ledger.filter(e => e.kind === "service_fee").length, ledger_sum: ledger.reduce((sum, e) => sum + BigInt(e.delta_exact ?? e.delta), 0n).toString(), events: eventCount, unique_provider_consumptions: evidenceIDs.size } })
  assert.equal(errors.length, 0, "API load errors")
  assert.equal(successes, 1000, "all accepted payments must settle, including browserless and recovered connections")
  assert.equal(credits.balance_exact, "0", "1000 one-Credit fees against 1000 bonus")
  assert.equal(result.reconciliation.fees, 1000)
  assert.equal(result.reconciliation.ledger_sum, "0")
  assert.equal(ledger.length, 1001)
  measured.passed = true
  console.log(`Reconciled: ${count} connections, 1000 successes, 1000 fees, balance 0`)
}

try {
  const mailPort = await fixture("../../web/scripts/email-fixture.mjs")
  const providerPort = await fixture("./provider.mjs")
  mailOrigin = `http://127.0.0.1:${mailPort}`
  providerOrigin = `http://127.0.0.1:${providerPort}`
  env.RESEND_API_URL = `http://host.docker.internal:${mailPort}/emails`
  env.SYNTHETIC_PROVIDER_URL = `http://host.docker.internal:${providerPort}/search`
  report.environment.go = run("go", ["version"])
  report.environment.docker = run("docker", ["version", "--format", "{{.Server.Version}}"])
  compose("up", "--build", "-d", "--wait", "--wait-timeout", "180")
  origin = `http://${compose("port", "caddy", "80")}`
  env.APP_ORIGIN = origin
  compose("up", "-d", "--wait", "api")
  const enrollment = new URL(compose("exec", "-T", "api", "/notipay", "admin-totp-init"))
  const admin = await api("admin/auth/login", { method: "POST", body: { token: env.ADMIN_TOKEN, code: totp(enrollment.searchParams.get("secret")) } })
  for (const n of profiles) await profile(n, admin.cookie)
  report.passed = true
} catch (error) {
  report.error = error.message
  process.exitCode = 1
  console.error(error.message)
} finally {
  report.finished_at = new Date().toISOString()
  mkdirSync(resolve(output, ".."), { recursive: true })
  writeFileSync(output, JSON.stringify(report, null, 2) + "\n", { mode: 0o600 })
  for (const child of children) child.kill("SIGTERM")
  // Only this random test project's disposable containers/volumes are removed.
  try { compose("down", "--volumes", "--remove-orphans") } catch { process.exitCode = 1 }
  console.log(`Capacity report: ${output}`)
}
