import { test } from "node:test"
import assert from "node:assert/strict"
import { spawnSync } from "node:child_process"
import { fileURLToPath } from "node:url"

const root = fileURLToPath(new URL("../", import.meta.url))
const tag = `sha-${"a".repeat(40)}`
const env = {
  // Do not read the developer's .env or Compose override environment.
  PATH: process.env.PATH,
  HOME: process.env.HOME,
  DATABASE_URL: "postgres://notipay:disposable-test-password@10.0.0.10:5432/notipay?sslmode=require",
  SECRETS_ENCRYPTION_KEY: "0".repeat(64),
  ADMIN_TOKEN: "disposable-deployment-test-admin",
  IMAGE_TAG: tag,
  APP_HOST: "notipay.example.test",
  APP_ORIGIN: "https://notipay.example.test",
}

function config(overrides = {}) {
  return spawnSync("docker", ["compose", "--env-file", "/dev/null", "-f", "compose.production.yaml", "config", "--format", "json"], {
    cwd: root, env: { ...env, ...overrides }, encoding: "utf8",
  })
}

test("server stack pulls a matching API/worker/web version without building or exposing internals", () => {
  const result = config()
  assert.ifError(result.error)
  assert.equal(result.status, 0, result.stderr)
  const { services, networks, volumes } = JSON.parse(result.stdout)
  assert.deepEqual(Object.keys(services).sort(), ["api", "web", "worker"])
  assert.equal(services.api.image, `ghcr.io/gremari-atha/atlas-notipay-api:${tag}`)
  assert.equal(services.worker.image, services.api.image)
  assert.equal(services.web.image, `ghcr.io/gremari-atha/atlas-notipay-web:${tag}`)
  for (const [name, service] of Object.entries(services)) {
    assert.equal(service.build, undefined, name)
    assert.notEqual(service.pull_policy, "never", name)
    assert.ok(service.healthcheck, name)
    assert.equal(service.restart, "unless-stopped", name)
    assert.equal(service.ports, undefined, name)
    assert.equal(service.volumes, undefined, name)
    assert.equal(service.network_mode, undefined, name)
  }
  assert.deepEqual(services.api.command, ["api"])
  assert.deepEqual(services.worker.command, ["worker"])
  assert.equal(services.worker.environment.SECRETS_ENCRYPTION_KEY, services.api.environment.SECRETS_ENCRYPTION_KEY)
  assert.deepEqual(Object.keys(services.web.environment).sort(), ["API_INTERNAL_URL", "HOST", "PORT"])
  assert.equal(services.web.environment.API_INTERNAL_URL, "http://notipay-api-internal:8080")
  assert.equal(services.api.environment.APP_ORIGIN, env.APP_ORIGIN)
  assert.equal(services.api.environment.DATABASE_URL, env.DATABASE_URL)
  assert.equal(services.worker.environment.DATABASE_URL, env.DATABASE_URL)
  assert.equal(networks.app.internal, true)
  assert.notEqual(networks.egress.internal, true)
  assert.equal(networks.traefik.external, true)
  assert.equal(networks.traefik.name, "traefik-public")
  assert.deepEqual(Object.keys(services.web.networks).sort(), ["app", "traefik"])
  assert.deepEqual(Object.keys(services.api.networks).sort(), ["app", "traefik"])
  assert.deepEqual(Object.keys(services.worker.networks).sort(), ["app", "egress"])
  assert.ok(services.api.networks.app.aliases.includes("notipay-api-internal"))
  assert.equal(services.worker.labels["traefik.enable"], "false")
  assert.equal(services.worker.depends_on.api.condition, "service_healthy")
  assert.equal(services.api.depends_on, undefined)
  assert.equal(volumes, undefined)
})

test("Traefik owns same-origin API/web routing, TLS and redirects without stripping API prefixes", () => {
  const result = config()
  assert.equal(result.status, 0, result.stderr)
  const { services } = JSON.parse(result.stdout)
  const api = services.api.labels
  const web = services.web.labels
  assert.equal(api["traefik.http.routers.notipay-api.rule"], "Host(`notipay.example.test`) && (Path(`/api`) || PathPrefix(`/api/`))")
  assert.equal(web["traefik.http.routers.notipay-web.rule"], "Host(`notipay.example.test`)")
  assert.ok(Number(api["traefik.http.routers.notipay-api.priority"]) > Number(web["traefik.http.routers.notipay-web.priority"]))
  for (const [name, labels, port] of [["api", api, "8080"], ["web", web, "3000"]]) {
    assert.equal(labels["traefik.enable"], "true")
    assert.equal(labels["traefik.docker.network"], "traefik-public")
    assert.equal(labels[`traefik.http.routers.notipay-${name}.entrypoints`], "websecure")
    assert.equal(labels[`traefik.http.routers.notipay-${name}.tls`], "true")
    assert.equal(labels[`traefik.http.routers.notipay-${name}.tls.certresolver`], "myresolver")
    assert.equal(labels[`traefik.http.routers.notipay-${name}.service`], `notipay-${name}`)
    assert.equal(labels[`traefik.http.services.notipay-${name}.loadbalancer.server.port`], port)
    assert.equal(labels[`traefik.http.routers.notipay-${name}.middlewares`], "notipay-security,notipay-compress")
    assert.ok(!JSON.stringify(labels).toLowerCase().includes("stripprefix"))
  }
  assert.equal(api["traefik.http.middlewares.notipay-security.headers.referrerpolicy"], "no-referrer")
  assert.equal(api["traefik.http.middlewares.notipay-security.headers.contenttypenosniff"], "true")
  assert.equal(api["traefik.http.middlewares.notipay-security.headers.customresponseheaders.Server"], "")
  assert.equal(api["traefik.http.middlewares.notipay-compress.compress"], "true")
  assert.equal(web["traefik.http.routers.notipay-http.rule"], "Host(`notipay.example.test`)")
  assert.equal(web["traefik.http.routers.notipay-http.entrypoints"], "web")
  assert.equal(web["traefik.http.routers.notipay-http.middlewares"], "notipay-https")
  assert.equal(web["traefik.http.routers.notipay-http.service"], "noop@internal")
  assert.equal(web["traefik.http.middlewares.notipay-https.redirectscheme.scheme"], "https")
})

test("Traefik names can be changed for existing infrastructure or a second deployment", () => {
  const result = config({ TRAEFIK_NETWORK: "proxy-existing", TRAEFIK_ROUTER_PREFIX: "notipay-stage", TRAEFIK_HTTP_ENTRYPOINT: "http", TRAEFIK_HTTPS_ENTRYPOINT: "https", TRAEFIK_CERT_RESOLVER: "acme-existing" })
  assert.equal(result.status, 0, result.stderr)
  const { services, networks } = JSON.parse(result.stdout)
  assert.equal(networks.traefik.name, "proxy-existing")
  for (const name of ["api", "web"]) {
    const labels = services[name].labels
    assert.equal(labels["traefik.docker.network"], "proxy-existing")
    assert.equal(labels[`traefik.http.routers.notipay-stage-${name}.entrypoints`], "https")
    assert.equal(labels[`traefik.http.routers.notipay-stage-${name}.tls.certresolver`], "acme-existing")
    assert.equal(labels[`traefik.http.routers.notipay-stage-${name}.middlewares`], "notipay-stage-security,notipay-stage-compress")
    assert.ok(Object.keys(labels).every(key => !key.includes("routers.notipay-api") && !key.includes("routers.notipay-web")))
  }
  assert.equal(services.web.labels["traefik.http.routers.notipay-stage-http.entrypoints"], "http")
})

test("server stack rejects missing version, origin, hostname, database URL or encryption key", () => {
  for (const name of ["IMAGE_TAG", "APP_HOST", "APP_ORIGIN", "DATABASE_URL", "SECRETS_ENCRYPTION_KEY"]) {
    const result = config({ [name]: "" })
    assert.ifError(result.error)
    assert.notEqual(result.status, 0, name)
    assert.ok(result.stderr.includes(name), result.stderr)
  }
})
