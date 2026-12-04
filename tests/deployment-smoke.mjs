// Opt-in infrastructure test: real Traefik + external DB endpoint, no live secrets.
// Creates only randomly named resources and removes only those resources.
import assert from "node:assert/strict"
import { randomBytes } from "node:crypto"
import { mkdirSync, mkdtempSync, writeFileSync, rmSync } from "node:fs"
import { spawnSync } from "node:child_process"
import { request } from "node:https"
import { fileURLToPath } from "node:url"

const root = fileURLToPath(new URL("../", import.meta.url))
const id = `notipay-deploy-${randomBytes(6).toString("hex")}`
mkdirSync("/tmp/opencode", { recursive: true, mode: 0o700 })
const dir = mkdtempSync("/tmp/opencode/notipay-deploy-")
const proxyNetwork = `${id}-proxy`
const dbNetwork = `${id}-database`
const dbName = `${id}-database`
const proxyName = `${id}-traefik`
const host = "notipay.example.test"
const dbPassword = randomBytes(32).toString("hex")
const env = {
  PATH: process.env.PATH, HOME: process.env.HOME,
  DOCKER_HOST: "unix:///var/run/docker.sock",
  COMPOSE_PROJECT_NAME: id,
  IMAGE_TAG: "smoke",
  DATABASE_URL: "postgres://unused:unused@127.0.0.1/unused",
  APP_HOST: host, APP_ORIGIN: `https://${host}`,
  SECRETS_ENCRYPTION_KEY: randomBytes(32).toString("hex"),
  TRAEFIK_NETWORK: proxyNetwork, TRAEFIK_ROUTER_PREFIX: id,
  ADMIN_TOKEN: randomBytes(32).toString("hex"),
}
// This opt-in fixture requires the local Linux /var/run/docker.sock daemon.
if (process.env.DOCKER_CONFIG) env.DOCKER_CONFIG = process.env.DOCKER_CONFIG
const compose = ["compose", "--env-file", "/dev/null", "-p", id, "-f", `${dir}/stack.json`]
const created = { proxyNetwork: false, dbNetwork: false, database: false, proxy: false, stack: false }

function run(command, args, options = {}) {
  const result = spawnSync(command, args, { cwd: root, env, encoding: "utf8", timeout: 180000, ...options })
  if (result.error) throw result.error
  assert.equal(result.status, 0, `${command} ${args[0]} failed: ${result.stderr}`)
  return result.stdout.trim()
}
function docker(...args) { return run("docker", args) }
function save(name, data) { writeFileSync(`${dir}/${name}`, JSON.stringify(data), { mode: 0o600 }) }
function send(path, port, { headers = {}, method = "GET", body } = {}) {
  return new Promise((resolve, reject) => {
    // Test-only certificate; no production verification settings are changed.
    const req = request({ hostname: "127.0.0.1", port, path, method, servername: host, rejectUnauthorized: false, headers: { Host: host, ...headers } }, res => {
      const chunks = []
      res.on("data", chunk => chunks.push(chunk))
      res.on("end", () => resolve({ status: res.statusCode, headers: res.headers, body: Buffer.concat(chunks) }))
      res.on("error", reject)
    })
    req.setTimeout(10000, () => req.destroy(new Error("HTTP timeout")))
    req.on("error", reject)
    req.end(body)
  })
}
function get(path, port, headers = {}) { return send(path, port, { headers }) }

try {
  // Build exactly the application Dockerfiles, never the user's Compose stack.
  const apiImage = process.env.DEPLOYMENT_SMOKE_API_IMAGE || `${id}-api:smoke`
  const webImage = process.env.DEPLOYMENT_SMOKE_WEB_IMAGE || `${id}-web:smoke`
  if (!process.env.DEPLOYMENT_SMOKE_API_IMAGE) docker("build", "-t", apiImage, ".")
  if (!process.env.DEPLOYMENT_SMOKE_WEB_IMAGE) docker("build", "-t", webImage, "./web")
  docker("network", "create", proxyNetwork)
  created.proxyNetwork = true
  docker("network", "create", dbNetwork)
  created.dbNetwork = true
  const gateway = JSON.parse(docker("network", "inspect", proxyNetwork))[0].IPAM.Config[0].Gateway

  // DB is NOT attached to any app network. Its published host endpoint simulates
  // an external private DB, exercising outbound routing from API and worker.
  const pgImage = "postgres:18.6-bookworm"
  docker("run", "-d", "--name", dbName, "--network", dbNetwork,
    "--label", "traefik.enable=false",
    "-e", "POSTGRES_USER=notipay", "-e", `POSTGRES_PASSWORD=${dbPassword}`, "-e", "POSTGRES_DB=notipay",
    "-p", `${gateway}::5432`, "--health-cmd", "pg_isready -U notipay -d notipay",
    "--health-interval", "1s", "--health-retries", "30", pgImage)
  created.database = true
  const dbPort = JSON.parse(docker("inspect", dbName))[0].NetworkSettings.Ports["5432/tcp"][0].HostPort
  env.DATABASE_URL = `postgres://notipay:${dbPassword}@${gateway}:${dbPort}/notipay?sslmode=disable`

  run("openssl", ["req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
    "-subj", `/CN=${host}`, "-addext", `subjectAltName=DNS:${host}`,
    "-keyout", `${dir}/key.pem`, "-out", `${dir}/cert.pem`])
  save("tls.json", { tls: { certificates: [{ certFile: "/fixture/cert.pem", keyFile: "/fixture/key.pem" }] } })

  const model = JSON.parse(run("docker", ["compose", "--env-file", "/dev/null", "-f", "compose.production.yaml", "config", "--format", "json"]))
  model.services.api.image = apiImage
  model.services.worker.image = apiImage
  model.services.web.image = webImage
  // Test-only provider constraint keeps existing applications untouched. ACME is
  // never contacted: the supplied test certificate already covers the hostname.
  for (const service of [model.services.api, model.services.web]) service.labels["notipay.smoke"] = id
  save("stack.json", model)

  docker("run", "-d", "--name", proxyName, "--network", proxyNetwork,
    "--label", "traefik.enable=false",
    "-p", "127.0.0.1::80", "-p", "127.0.0.1::443",
    "-v", "/var/run/docker.sock:/var/run/docker.sock:ro", "-v", `${dir}:/fixture:ro`,
    "traefik:v3.7.6", "--entrypoints.web.address=:80", "--entrypoints.websecure.address=:443",
    "--providers.docker=true", "--providers.docker.exposedbydefault=false",
    `--providers.docker.constraints=Label(\`notipay.smoke\`,\`${id}\`)`,
    "--providers.file.filename=/fixture/tls.json",
    "--certificatesresolvers.myresolver.acme.caserver=http://127.0.0.1:9/directory",
    "--certificatesresolvers.myresolver.acme.storage=/tmp/acme.json",
    "--certificatesresolvers.myresolver.acme.httpchallenge.entrypoint=web",
    "--ping=true")
  created.proxy = true
  // No custom wait loop: Compose waits for real application readiness and DB.
  created.stack = true
  docker(...compose, "up", "--detach", "--no-build", "--pull", "never", "--wait", "--wait-timeout", "120")
  const proxy = JSON.parse(docker("inspect", proxyName))[0]
  const httpsPort = proxy.NetworkSettings.Ports["443/tcp"][0].HostPort
  const httpPort = proxy.NetworkSettings.Ports["80/tcp"][0].HostPort
  // Traefik's provider debounce can outlast application healthchecks. A single
  // fixed wait belongs only in this disposable test harness, not deployment code.
  await new Promise(resolve => setTimeout(resolve, 3000))

  for (const path of ["/health", "/api/health/live", "/api/health/ready", "/api/v1/public/settings", "/", "/masuk"]) {
    const res = await get(path, httpsPort)
    assert.equal(res.status, 200, path)
    assert.equal(res.headers["referrer-policy"], "no-referrer", path)
    assert.equal(res.headers["x-content-type-options"], "nosniff", path)
    assert.equal(res.headers.server, undefined, path)
    assert.ok(res.body.length, path)
  }
  for (const path of ["/api", "/api/unknown-path"]) {
    const res = await get(path, httpsPort)
    assert.equal(res.status, 404, path)
    assert.match(res.headers["content-type"], /application\/json/, path)
    assert.ok(JSON.parse(res.body).error, path)
  }
  const frontend404 = await get("/apix", httpsPort)
  assert.equal(frontend404.status, 404)
  assert.match(frontend404.headers["content-type"], /text\/html/)
  const compressed = await get("/", httpsPort, { "Accept-Encoding": "gzip" })
  assert.equal(compressed.headers["content-encoding"], "gzip")
  const redirect = run("curl", ["--silent", "--show-error", "--dump-header", "-", "--output", "/dev/null", "-H", `Host: ${host}`, `http://127.0.0.1:${httpPort}/api/unknown-path?test=1`])
  assert.match(redirect, /HTTP\/1\.1 30[18]/)
  assert.match(redirect, new RegExp(`location: https://${host}/api/unknown-path\\?test=1`, "i"))
  docker(...compose, "exec", "-T", "api", "/notipay", "healthcheck")
  docker(...compose, "exec", "-T", "worker", "/notipay", "healthcheck")
  const origin = `https://${host}`
  const post = (path, body, headers = {}) => send(path, httpsPort, {
    method: "POST", body: JSON.stringify(body),
    headers: { Origin: origin, "Content-Type": "application/json", ...headers },
  })
  const account = { email: "deployment-smoke@example.test", password: randomBytes(24).toString("hex") }
  // With no live email provider, registration persists the fixture account but
  // explicitly returns email_send_failed. No verification bypass is introduced.
  const registration = await post("/api/v1/auth/register", account)
  assert.equal(registration.status, 503)
  assert.equal(JSON.parse(registration.body).error.code, "email_send_failed")
  const login = await post("/api/v1/auth/login", account)
  assert.equal(login.status, 200)
  const setCookie = login.headers["set-cookie"].find(c => c.startsWith("atlas_session="))
  assert.match(setCookie, /; Secure/i)
  assert.match(setCookie, /; HttpOnly/i)
  const cookie = setCookie.split(";", 1)[0]
  const me = await get("/api/v1/auth/me", httpsPort, { Cookie: cookie })
  assert.equal(me.status, 200)
  assert.equal(JSON.parse(me.body).data.email, account.email)
  const signedInSSR = await get("/verifikasi-email", httpsPort, { Cookie: cookie })
  assert.equal(signedInSSR.status, 200)
  assert.ok(signedInSSR.body.includes(Buffer.from(account.email)), "SSR must forward the session to the private API alias")
  assert.match(signedInSSR.headers["cache-control"], /no-store/)
  const rejected = await post("/api/v1/auth/logout", {}, { Cookie: cookie, Origin: "https://other.example.test" })
  assert.equal(rejected.status, 403)
  assert.equal(JSON.parse(rejected.body).error.code, "origin_rejected")
  assert.equal((await post("/api/v1/auth/logout", {}, { Cookie: cookie })).status, 200)
  assert.equal((await get("/api/v1/auth/me", httpsPort, { Cookie: cookie })).status, 401)
  // Invalid OAuth callback still reaches Go and redirects to the public HTTPS
  // origin; it must not fall through to the frontend or the internal hostname.
  const callback = await get("/api/v1/auth/google/callback?state=invalid&code=invalid", httpsPort)
  assert.equal(callback.status, 303)
  assert.ok(callback.headers.location.startsWith(`${origin}/masuk?google_error=`))
  assert.equal(callback.headers["referrer-policy"], "no-referrer")
  const settings = await get("/api/v1/public/settings", httpsPort)
  docker(...compose, "stop", "worker", "web", "api")
  docker(...compose, "up", "--detach", "--no-build", "--pull", "never", "--wait", "--wait-timeout", "120")
  await new Promise(resolve => setTimeout(resolve, 3000))
  assert.deepEqual(JSON.parse((await get("/api/v1/public/settings", httpsPort)).body), JSON.parse(settings.body))
  docker(...compose, "exec", "-T", "worker", "/notipay", "healthcheck")
  console.log("Traefik routing/TLS/redirect/headers/compression, secure sessions/SSR/logout/OAuth callback, external-DB API/worker readiness and stop/up: OK")
  console.log("Controlled fixture only; not a test of the actual runner/private DB/TLS resolver.")
} finally {
  // Never remove unrelated networks, containers, volumes, or application data.
  if (created.stack) run("docker", [...compose, "down", "--remove-orphans"])
  for (const [flag, name] of [["proxy", proxyName], ["database", dbName]]) {
    if (created[flag]) run("docker", ["rm", "-f", "-v", name])
  }
  if (created.proxyNetwork) docker("network", "rm", proxyNetwork)
  if (created.dbNetwork) docker("network", "rm", dbNetwork)
  rmSync(dir, { recursive: true, force: true })
}
