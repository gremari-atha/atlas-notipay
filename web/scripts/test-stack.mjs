import { fork, spawn, spawnSync } from "node:child_process"
import { once } from "node:events"
import { randomBytes } from "node:crypto"
import { totp } from "../tests/helpers/totp.mjs"
import { fileURLToPath } from "node:url"
import { mkdtempSync, rmSync } from "node:fs"

const root = fileURLToPath(new URL("../../", import.meta.url))
const project = `atlas-notipay-test-${randomBytes(6).toString("hex")}`
const fixtureKey = randomBytes(32).toString("hex")
const fixture = fork(fileURLToPath(new URL("./email-fixture.mjs", import.meta.url)), { env: { ...process.env, FIXTURE_KEY: fixtureKey }, stdio: ["ignore", "inherit", "inherit", "ipc"] })
const [{ port: emailPort }] = await once(fixture, "message")
const googleFixture = fork(fileURLToPath(new URL("./google-fixture.mjs", import.meta.url)), { env: { ...process.env, FIXTURE_KEY: fixtureKey }, stdio: ["ignore", "inherit", "inherit", "ipc"] })
const [{ port: googlePort }] = await once(googleFixture, "message")
const providerFixture = fork(fileURLToPath(new URL("./provider-fixture.mjs", import.meta.url)), { env: { ...process.env, FIXTURE_KEY: fixtureKey }, stdio: ["ignore", "inherit", "inherit", "ipc"] })
const [{ port: providerPort }] = await once(providerFixture, "message")
const webhookFixture = fork(fileURLToPath(new URL("./webhook-fixture.mjs", import.meta.url)), { env: { ...process.env, FIXTURE_KEY: fixtureKey }, stdio: ["ignore", "inherit", "inherit", "ipc"] })
const [{ port: webhookPort }] = await once(webhookFixture, "message")
const workerDir = mkdtempSync("/tmp/opencode/atlas-browser-worker-")
let fixtureWorker
const env = {
  ...process.env,
  COMPOSE_PROJECT_NAME: project,
  POSTGRES_PASSWORD: randomBytes(32).toString("hex"),
  SECRETS_ENCRYPTION_KEY: randomBytes(32).toString("hex"),
  ADMIN_TOKEN: randomBytes(32).toString("hex"),
  SITE_ADDRESS: ":80",
  HTTP_BIND: "127.0.0.1",
  HTTP_PORT: "0",
  HTTPS_BIND: "127.0.0.1",
  HTTPS_PORT: "0",
  SUPPORT_EMAIL: "support@example.test",
  TEST_STAGE: "initial",
  BUILDKIT_PROGRESS: "quiet",
  APP_ORIGIN: "http://localhost:8080",
  RESEND_API_KEY: fixtureKey,
  RESEND_FROM: "Atlas <atlas@example.test>",
  RESEND_API_URL: `http://host.docker.internal:${emailPort}/emails`,
  TEST_EMAIL_URL: `http://127.0.0.1:${emailPort}`,
  TEST_EMAIL_KEY: fixtureKey,
  GOOGLE_CLIENT_ID: "fixture-client",
  GOOGLE_CLIENT_SECRET: fixtureKey,
  GOOGLE_ISSUER_URL: `http://host.docker.internal:${googlePort}`,
  TEST_GOOGLE_URL: `http://127.0.0.1:${googlePort}`,
  TEST_PROVIDER_URL: `http://127.0.0.1:${providerPort}`,
  SYNTHETIC_PROVIDER_URL: `http://127.0.0.1:${providerPort}/search`,
  TEST_WEBHOOK_URL: `http://127.0.0.1:${webhookPort}`,
}

function run(command, args, options = {}) {
  const result = spawnSync(command, args, { cwd: root, env, stdio: "inherit", ...options })
  if (result.error) throw result.error
  if (result.status !== 0) throw new Error(`${command} ${args[0]} failed (${result.status})`)
  return result.stdout?.trim()
}

function compose(...args) {
  return run("docker", ["compose", "--project-name", project, "--file", "compose.yaml", "--file", "web/tests/compose.fixture.yaml", ...args])
}

function publicOrigin() {
  const published = run("docker", ["compose", "--project-name", project, "--file", "compose.yaml", "port", "caddy", "80"], { encoding: "utf8", stdio: "pipe" })
  return `http://${published}`
}

function browserTests() {
  run("npm", ["run", "test:browser", ...(process.argv.length > 2 ? ["--", ...process.argv.slice(2)] : [])], { cwd: fileURLToPath(new URL("../", import.meta.url)) })
}

async function startFixtureWorker() {
  const address = run("docker", ["compose", "--project-name", project, "--file", "compose.yaml", "--file", "web/tests/compose.fixture.yaml", "port", "postgres", "5432"], { encoding: "utf8", stdio: "pipe" })
  if (!/^127\.0\.0\.1:\d+$/.test(address)) throw new Error("Synthetic worker requires a published loopback PostgreSQL port")
  fixtureWorker = spawn(`${workerDir}/worker`, [], { cwd: root, env: { ...env, DATABASE_URL: `postgres://notipay:${env.POSTGRES_PASSWORD}@${address}/notipay?sslmode=disable` }, stdio: ["ignore", "pipe", "inherit"] })
  const ready = once(fixtureWorker.stdout, "data")
  await Promise.race([ready, once(fixtureWorker, "exit").then(() => { throw new Error("Synthetic worker exited before ready") })])
}

async function stopFixtureWorker() {
  if (!fixtureWorker || fixtureWorker.exitCode !== null) return
  const stopped = once(fixtureWorker, "exit")
  fixtureWorker.kill("SIGTERM")
  await stopped
  fixtureWorker = undefined
}

function adminEnrollment(command) {
  // Capture the operator-only URI, never echo it into logs or browser traces.
  const output = run("docker", ["compose", "--project-name", project, "--file", "compose.yaml", "exec", "-T", "api", "/notipay", command], { encoding: "utf8", stdio: "pipe" })
  const enrollment = new URL(output)
  env.TEST_ADMIN_SECRET = enrollment.searchParams.get("secret")
  if (!env.TEST_ADMIN_SECRET) throw new Error("CLI enrollment fixture missing")
}

async function grantAdminSession() {
  // A disposable session for grant browser tests avoids consuming the current
  // or next counter reserved by the existing login and purchase journeys.
  let response
  for (let attempt = 0; attempt < 2; attempt++) {
    const code = totp(env.TEST_ADMIN_SECRET, -1)
    response = await fetch(`${env.TEST_ORIGIN}/api/v1/admin/auth/login`, {
      method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json" }, body: JSON.stringify({ token: env.ADMIN_TOKEN, code }),
    })
    if (response.status !== 401) break
    // The previous-window code can expire in transit at the 30s boundary.
    // Recompute once, without waiting or consuming the counters for UI tests.
  }
  if (!response.ok) throw new Error(`Grant Admin fixture login failed (${response.status})`)
  env.TEST_GRANT_ADMIN_SESSION = response.headers.get("set-cookie").split(";")[0].split("=")[1]
}

async function expiredLinkFixture() {
  const email = `expired.${randomBytes(8).toString("hex")}@example.test`
  const response = await fetch(`${env.TEST_ORIGIN}/api/v1/auth/register`, {
    method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json" },
    body: JSON.stringify({ email, password: "correct horse battery staple" }),
  })
  if (response.status !== 201) throw new Error(`Expired-link fixture registration failed (${response.status})`)
  // Arrange time at the database boundary, not through a production test API.
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `UPDATE email_verifications SET created_at=now()-interval '25 hours', expires_at=now()-interval '1 hour' WHERE user_id=(SELECT id FROM users WHERE email='${email}')`)
  const mail = await fetch(`${env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${fixtureKey}` } })
  const messages = await mail.json()
  env.TEST_EXPIRED_EMAIL = email
  env.TEST_EXPIRED_LINK = messages[0].text.split("\n").find(line => line.startsWith(env.TEST_ORIGIN))
  const resetEmail = `reset.${email}`
  const resetAccount = await fetch(`${env.TEST_ORIGIN}/api/v1/auth/register`, {
    method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json" }, body: JSON.stringify({ email: resetEmail, password: "correct horse battery staple" }),
  })
  if (resetAccount.status !== 201) throw new Error(`Expired-reset fixture registration failed (${resetAccount.status})`)
  const reset = await fetch(`${env.TEST_ORIGIN}/api/v1/auth/forgot-password`, {
    method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json" }, body: JSON.stringify({ email: resetEmail }),
  })
  if (reset.status !== 200) throw new Error(`Expired-reset fixture request failed (${reset.status})`)
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `UPDATE password_resets SET created_at=now()-interval '2 hours', expires_at=now()-interval '1 hour' WHERE user_id=(SELECT id FROM users WHERE email='${resetEmail}')`)
  const resetDelivery = await fetch(`${env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(resetEmail)}`, { headers: { Authorization: `Bearer ${fixtureKey}` } })
  const resetMessages = await resetDelivery.json()
  env.TEST_EXPIRED_RESET_LINK = resetMessages.find(message => message.subject === "Reset password Atlas Notipay").text.split("\n").find(line => line.startsWith(env.TEST_ORIGIN))
}

async function paymentFixture() {
  const email = `checkout.${randomBytes(8).toString("hex")}@example.test`
  let cookie = ""
  async function post(path, data, extra = {}) {
    const response = await fetch(`${env.TEST_ORIGIN}/api/v1/${path}`, {
      method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json", Cookie: cookie, ...extra }, body: JSON.stringify(data),
    })
    if (!response.ok) throw new Error(`Payment fixture ${path} failed (${response.status})`)
    if (response.headers.get("set-cookie")) cookie = response.headers.get("set-cookie").split(";")[0]
    return (await response.json()).data
  }
  await post("auth/register", { email, password: "correct horse battery staple" })
  const delivery = await fetch(`${env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${fixtureKey}` } })
  const messages = await delivery.json()
  const token = new URL(messages[0].text.split("\n").find(line => line.startsWith(env.TEST_ORIGIN))).searchParams.get("token")
  await post("auth/verify", { token })
  const connection = await post("provider-auth", { provider: "gopay", access_token: "synthetic-access", merchant_id: "synthetic-account" }, { "Idempotency-Key": randomBytes(16).toString("hex") })
  await post("onboarding", { name: "Toko Fixture", code: "checkout", provider: "gopay", connection_id: connection.connection_id, whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" })
  const payment = await post("dashboard/transactions", { merchant_code: "checkout", amount: 25001 }, { "Idempotency-Key": randomBytes(16).toString("hex") })
  env.TEST_PAYMENT_URL = payment.payment_url
  const pendingCallback = await post("dashboard/transactions", { merchant_code: "checkout", amount: 25100, mode: "payment_page", callback_url: `${env.TEST_ORIGIN}/callback-fixture?order=pending` }, { "Idempotency-Key": randomBytes(16).toString("hex") })
  env.TEST_PENDING_CALLBACK_PAYMENT_URL = pendingCallback.payment_url
  // Insert immutable overdue fixture snapshots as after downtime. The production
  // deadline worker produces final results, not a forced-success test endpoint.
  function overdue(amount, callbackURL = "") {
    const id = randomBytes(16).toString("hex")
    const publicToken = randomBytes(20).toString("hex").toUpperCase().replaceAll("0", "A").replaceAll("1", "B").replaceAll("8", "C").replaceAll("9", "D")
    const url = `${env.TEST_ORIGIN}/pay/${publicToken}`
    compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `BEGIN;
      INSERT INTO payments(id,user_id,merchant_id,connection_id,public_token,status,status_version,amount,unique_code,total,snapshot,created_at,expires_at,checking_ends_at)
      SELECT '${id}',user_id,merchant_id,connection_id,'${publicToken}','pending',1,${amount},0,${amount},
        snapshot || jsonb_build_object('id','${id}','amount',${amount},'unique_code',0,'total',${amount},'fee',0,'qris_payload','','payment_url','${url}','callback_url','${callbackURL}','created_at',now()-interval '20 minutes','expires_at',now()-interval '5 minutes','checking_ends_at',now()-interval '3 minutes'),
        now()-interval '20 minutes',now()-interval '5 minutes',now()-interval '3 minutes' FROM payments WHERE id='${payment.id}';
      INSERT INTO payment_allocations(connection_id,total,payment_id) SELECT connection_id,total,id FROM payments WHERE id='${id}';
      INSERT INTO payment_deadline_jobs(payment_id,due_at) VALUES('${id}',now()-interval '5 minutes'); COMMIT;`)
    return { id, url }
  }
  env.TEST_EXPIRED_PAYMENT_URL = overdue(1).url
  const callback = overdue(2, `${env.TEST_ORIGIN}/callback-fixture?order=a%26b%3D%2B%20%E7%95%8C&tag=one&tag=two&status=success&transaction_id=spoof`)
  env.TEST_CALLBACK_PAYMENT_URL = callback.url
  env.TEST_CALLBACK_PAYMENT_ID = callback.id
  // Inbox presentation fixture for future producers. Production incident and
  // balance triggers are exercised separately through the real worker/HTTP seam.
  env.TEST_NOTIFICATION_EMAIL = email
  env.TEST_CHECKOUT_SESSION = cookie.split("=")[1]
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,link,object_type,object_id,created_at)
    SELECT 'inbox-${payment.id}-'||n,user_id,'admin_message','inbox-fixture/${payment.id}/'||n,
      'Pesan inbox '||lpad(n::text,2,'0'),'Isi teks biasa <script>tidak dijalankan</script>.',
      CASE WHEN n=23 THEN '/koneksi#connection-removed' ELSE '/transaksi/${payment.id}' END,
      CASE WHEN n=23 THEN 'connection' ELSE 'payment' END,
      CASE WHEN n=23 THEN 'removed' ELSE '${payment.id}' END,now()-n*interval '1 second'
    FROM payments CROSS JOIN generate_series(1,23) n WHERE id='${payment.id}'`)
}

async function webhookSummaryFixture() {
  const email = `webhook-summary.${randomBytes(8).toString("hex")}@example.test`
  let cookie = ""
  async function post(path, data) {
    const response = await fetch(`${env.TEST_ORIGIN}/api/v1/${path}`, { method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json", Cookie: cookie, "Idempotency-Key": randomBytes(16).toString("hex") }, body: JSON.stringify(data) })
    if (!response.ok) throw new Error(`Webhook summary fixture ${path} failed (${response.status})`)
    if (response.headers.get("set-cookie")) cookie = response.headers.get("set-cookie").split(";")[0]
    return (await response.json()).data
  }
  await post("auth/register", { email, password: "correct horse battery staple" })
  const delivery = await fetch(`${env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${fixtureKey}` } })
  const token = new URL((await delivery.json())[0].text.split("\n").find(line => line.startsWith(env.TEST_ORIGIN))).searchParams.get("token")
  await post("auth/verify", { token })
  const connection = await post("provider-auth", { provider: "gopay", access_token: "synthetic-access", merchant_id: "synthetic-account" })
  await post("onboarding", { name: "Toko Webhook Ringkasan", code: "webhook-summary", provider: "gopay", connection_id: connection.connection_id, whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" })
  const payment = await post("dashboard/transactions", { merchant_code: "webhook-summary", amount: 100 })
  // Arrange restart-overdue runs, not final statuses or notifications. Production
  // claims, deadlines and the summary job must produce both observable outcomes.
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `INSERT INTO webhook_runs(id,event_id,created_at,deadline,next_attempt_at,kind)
    SELECT '${payment.id}-overdue-'||n,e.id,now()-interval '2 hours',date_trunc('hour',now())-interval '1 hour',now()-interval '1 hour','manual'
    FROM payment_events e CROSS JOIN generate_series(1,2) n WHERE e.payment_id='${payment.id}'`)
  env.TEST_WEBHOOK_SUMMARY_EMAIL = email
  env.TEST_WEBHOOK_SUMMARY_PAYMENT = payment.id
}

async function retentionFixture() {
  const email = `retention.${randomBytes(8).toString("hex")}@example.test`
  let cookie = ""
  async function post(path, data) {
    const response = await fetch(`${env.TEST_ORIGIN}/api/v1/${path}`, { method: "POST", headers: { Origin: env.TEST_ORIGIN, "Content-Type": "application/json", Cookie: cookie, "Idempotency-Key": randomBytes(16).toString("hex") }, body: JSON.stringify(data) })
    if (!response.ok) throw new Error(`Retention fixture ${path} failed (${response.status})`)
    if (response.headers.get("set-cookie")) cookie = response.headers.get("set-cookie").split(";")[0]
    return (await response.json()).data
  }
  await post("auth/register", { email, password: "correct horse battery staple" })
  const delivery = await fetch(`${env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${fixtureKey}` } })
  const token = new URL((await delivery.json())[0].text.split("\n").find(line => line.startsWith(env.TEST_ORIGIN))).searchParams.get("token")
  await post("auth/verify", { token })
  const connection = await post("provider-auth", { provider: "gopay", access_token: "synthetic-access", merchant_id: "synthetic-account" })
  const merchant = await post("onboarding", { name: "Toko Retensi", code: "retention", provider: "gopay", connection_id: connection.connection_id, whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" })
  const payment = await post("dashboard/transactions", { merchant_code: "retention", amount: 100 })
  // Arrange old operational records only. The production retention job, not
  // fixture SQL, must remove payloads and publish the persisted pruning markers.
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `BEGIN;
    INSERT INTO webhook_runs(id,event_id,created_at,deadline,next_attempt_at,attempts,status,failure_summarized)
      SELECT '${payment.id}-old-run',id,now()-interval '32 days',date_trunc('hour',now())-interval '31 days',now()-interval '31 days',1,'failed',true FROM payment_events WHERE payment_id='${payment.id}';
    INSERT INTO webhook_attempts(run_id,number,generation,started_at,finished_at,destination,configuration_version,http_status,outcome)
      VALUES('${payment.id}-old-run',1,1,now()-interval '32 days',now()-interval '32 days','https://receiver.example.test/webhook',1,503,'http_error');
    INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,object_type,object_id,failure_window,created_at)
      SELECT '${payment.id}-link',user_id,'webhook_failed','retention-link/${payment.id}','Log webhook lama','Detail upaya mengikuti retensi.','merchant',merchant_id,date_trunc('hour',now())-interval '31 days',now() FROM payments WHERE id='${payment.id}';
    INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,created_at)
      SELECT '${payment.id}-old-notice',user_id,'admin_message','retention-old/${payment.id}','Pesan yang sudah lewat retensi','Pesan lama.',now()-interval '91 days' FROM payments WHERE id='${payment.id}';
    UPDATE provider_connections SET diagnostic='{"source":"synthetic"}',diagnostic_recorded_at=now()-interval '8 days',diagnostic_expires_at=now()-interval '1 day' WHERE id='${merchant.connection.id}';
    UPDATE retention_jobs SET due_at=now(); COMMIT;`)
  env.TEST_RETENTION_EMAIL = email
  env.TEST_RETENTION_PAYMENT = payment.id
  env.TEST_RETENTION_CONNECTION = merchant.connection.id
}

async function adjustmentFixture() {
  // An immutable overdue purchase, as after downtime; only the production
  // deadline worker may finalize it. No forced-success or test-only HTTP API.
  const email = `adjustment.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: env.TEST_ORIGIN, "Content-Type": "application/json" }
  let cookie = ""
  async function post(path, data) {
    const response = await fetch(`${env.TEST_ORIGIN}/api/v1/${path}`, { method: "POST", headers: { ...headers, Cookie: cookie, "Idempotency-Key": randomBytes(16).toString("hex") }, body: JSON.stringify(data) })
    if (!response.ok) throw new Error(`Adjustment fixture ${path} failed (${response.status})`)
    if (response.headers.get("set-cookie")) cookie = response.headers.get("set-cookie").split(";")[0]
    return (await response.json()).data
  }
  await post("auth/register", { email, password: "correct horse battery staple" })
  const mail = await fetch(`${env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${fixtureKey}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find(line => line.startsWith(env.TEST_ORIGIN))).searchParams.get("token")
  await post("auth/verify", { token })
  const qris = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"
  const connection = await post("provider-auth", { provider: "gopay", access_token: "synthetic-access", merchant_id: "synthetic-account" })
  await post("onboarding", { name: "Penerima Penyesuaian", code: "adjustment", qris_payload: qris, provider: "gopay", connection_id: connection.connection_id, whatsapp: "+6281234567890" })
  const adminHeaders = { ...headers, Cookie: `atlas_admin_session=${env.TEST_GRANT_ADMIN_SESSION}` }
  const atlas = await fetch(`${env.TEST_ORIGIN}/api/v1/admin/atlas-merchant`, { headers: adminHeaders })
  if (!(await atlas.json()).data) {
    const imported = await fetch(`${env.TEST_ORIGIN}/api/v1/admin/provider-auth`, { method: "POST", headers: { ...adminHeaders, "Idempotency-Key": randomBytes(16).toString("hex") }, body: JSON.stringify({ provider: "gopay", access_token: "synthetic-access", merchant_id: "synthetic-platform" }) })
    if (!imported.ok) throw new Error(`Platform session fixture failed (${imported.status})`)
    const connectionID = (await imported.json()).data.connection_id
    const configured = await fetch(`${env.TEST_ORIGIN}/api/v1/admin/atlas-merchant`, { method: "PUT", headers: adminHeaders, body: JSON.stringify({ name: "Merchant Atlas", code: "atlas", qris_payload: qris, provider: "gopay", connection_id: connectionID, whatsapp: "+6289876543210", unique_code_min: 7, unique_code_max: 999, reason: "Fixture pembelian Kredit" }) })
    if (!configured.ok) throw new Error(`Adjustment Atlas fixture failed (${configured.status})`)
  }
  const identifier = () => randomBytes(20).toString("hex").toUpperCase().replaceAll("0", "A").replaceAll("1", "B").replaceAll("8", "C").replaceAll("9", "D")
  const id = identifier(), publicToken = identifier()
  // Build only the overdue fixture. Creating a live template purchase here
  // would lock Atlas QRIS fields in the independent configuration journey.
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `BEGIN;
    INSERT INTO payments(id,user_id,merchant_id,connection_id,public_token,kind,status,status_version,amount,unique_code,total,snapshot,created_at,expires_at,checking_ends_at)
      SELECT '${id}',u.id,m.id,m.connection_id,'${publicToken}','credit_purchase','pending',1,10000,7,10007,
        jsonb_build_object('id','${id}','kind','credit_purchase','merchant_code',m.code,'merchant_name',m.name,'whatsapp',m.whatsapp,'outlet_filter',m.outlet_filter,
          'mode','payment_page','description','Pembelian Kredit','amount',10000,'unique_code',7,'total',10007,'rate_percent','0.000000','fee',0,'qris_payload','',
          'payment_url','${env.TEST_ORIGIN}/pay/${publicToken}','created_at',now()-interval '20 minutes','expires_at',now()-interval '5 minutes','checking_ends_at',now()-interval '3 minutes'),
        now()-interval '20 minutes',now()-interval '5 minutes',now()-interval '3 minutes' FROM users u CROSS JOIN merchants m WHERE u.email='${email}' AND m.owner_kind='atlas';
    INSERT INTO payment_deadline_jobs(payment_id,due_at) VALUES('${id}',now()-interval '5 minutes'); COMMIT;`)
  env.TEST_ADJUSTMENT_EMAIL = email
  env.TEST_ADJUSTMENT_PURCHASE_ID = id
  env.TEST_ADJUSTMENT_TOTAL = "10007"
}

function bulkRecipientFixture() {
  // Bounded-page UI fixture. Business behavior and snapshot races are covered by
  // the HTTP/production-worker suite, not assertions against private tables.
  const prefix = `bulk-page-${randomBytes(8).toString("hex")}`
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", `
    INSERT INTO users(id,email,login_method,google_subject,email_verified_at,created_at)
      SELECT '${prefix}-'||n,'${prefix}-'||n||'@example.test','google','${prefix}-'||n,now(),now() FROM generate_series(1,153) n;
    INSERT INTO credit_accounts(user_id) SELECT id FROM users WHERE id LIKE '${prefix}-%';
    DROP TRIGGER IF EXISTS browser_snapshot_delay ON admin_credit_batch_recipients;
    CREATE OR REPLACE FUNCTION browser_snapshot_delay() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
      IF NEW.user_id='${prefix}-101' THEN PERFORM pg_sleep(3); END IF; RETURN NEW; END $$;
    CREATE TRIGGER browser_snapshot_delay BEFORE INSERT ON admin_credit_batch_recipients FOR EACH ROW EXECUTE FUNCTION browser_snapshot_delay();`)
}

try {
  run("go", ["build", "-o", `${workerDir}/worker`, "./tests/fixtures/settlement-worker"])
  compose("up", "--build", "--detach", "--wait", "--wait-timeout", "120")
  env.TEST_ORIGIN = publicOrigin()
  env.APP_ORIGIN = env.TEST_ORIGIN
  compose("up", "--detach", "--wait", "api")
  await startFixtureWorker()
  adminEnrollment("admin-totp-init")
  adminEnrollment("admin-totp-reset")
  await expiredLinkFixture()
  await paymentFixture()
  await grantAdminSession()
  await adjustmentFixture()
  await webhookSummaryFixture()
  await retentionFixture()
  bulkRecipientFixture()
  console.log(`\nBrowser smoke via Caddy: ${env.TEST_ORIGIN}`)
  browserTests()

  if (process.env.TEST_SINGLE_STAGE !== "1") {
    // Use the production Admin boundary, then prove the changed configuration
    // survives a full PostgreSQL/API/worker/web restart.
    const settingsHeaders = { Origin: env.TEST_ORIGIN, "Content-Type": "application/json", Cookie: `atlas_admin_session=${env.TEST_GRANT_ADMIN_SESSION}` }
    const currentSettings = await fetch(`${env.TEST_ORIGIN}/api/v1/admin/settings`, { headers: settingsHeaders })
    if (!currentSettings.ok) throw new Error(`Read settings before restart failed (${currentSettings.status})`)
    const { data: current } = await currentSettings.json()
    const savedSettings = await fetch(`${env.TEST_ORIGIN}/api/v1/admin/settings`, {
      method: "PUT", headers: settingsHeaders,
      body: JSON.stringify({ rate_percent: "0.875", payment_expiry_seconds: 1200, version: current.version, reason: "Bukti persistensi setelah restart stack" }),
    })
    if (!savedSettings.ok) throw new Error(`Save settings before restart failed (${savedSettings.status})`)
    await stopFixtureWorker()
    compose("stop", "api", "worker", "web")
    compose("restart", "postgres")
    compose("up", "--detach", "--wait", "--wait-timeout", "120")
    compose("restart", "caddy")
    env.TEST_ORIGIN = publicOrigin()
    env.APP_ORIGIN = env.TEST_ORIGIN
    compose("up", "--detach", "--wait", "api")
    await startFixtureWorker()
    await expiredLinkFixture()
    await paymentFixture()
    env.TEST_RATE_PERCENT = "0.875000"
    env.TEST_EXPIRY_SECONDS = "1200"
    env.TEST_STAGE = "restarted"
    adminEnrollment("admin-totp-reset")
    await grantAdminSession()
    await adjustmentFixture()
    await webhookSummaryFixture()
    await retentionFixture()
    bulkRecipientFixture()
    console.log("\nChecking changed configuration after PostgreSQL/API/worker/web restart")
    browserTests()
  }

  // Focused UI work can opt into just the relevant real-outage scenario without
  // implicitly running the unrelated marketing/auth/admin browser suite.
  if (process.env.TEST_SINGLE_STAGE !== "1" || process.env.TEST_OUTAGE_GREP) {
    await stopFixtureWorker()
    compose("stop", "postgres")
    env.TEST_OUTAGE = "1"
    env.TEST_STAGE = "outage"
    console.log("\nChecking real database outage without falling back to a hard-coded tariff")
    run("npm", ["run", "test:browser", ...(process.env.TEST_OUTAGE_GREP ? ["--", "--grep", process.env.TEST_OUTAGE_GREP] : [])], { cwd: fileURLToPath(new URL("../", import.meta.url)) })
  }
} catch (error) {
  compose("logs", "--tail", "60")
  console.error(error.message)
  process.exitCode = 1
} finally {
  await stopFixtureWorker()
  fixture.kill("SIGTERM")
  googleFixture.kill("SIGTERM")
  providerFixture.kill("SIGTERM")
  webhookFixture.kill("SIGTERM")
  rmSync(workerDir, { recursive: true, force: true })
  // This unique test project owns these containers and volumes, never dev data.
  compose("down", "--volumes", "--remove-orphans")
}
