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
  POSTGRES_PASSWORD: "disposable-deployment-test-password",
  SECRETS_ENCRYPTION_KEY: "0".repeat(64),
  ADMIN_TOKEN: "disposable-deployment-test-admin",
  IMAGE_TAG: tag,
  SITE_ADDRESS: "notipay.example.test",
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
  assert.deepEqual(Object.keys(services).sort(), ["api", "caddy", "postgres", "web", "worker"])
  assert.equal(services.api.image, `ghcr.io/gremari-atha/atlas-notipay-api:${tag}`)
  assert.equal(services.worker.image, services.api.image)
  assert.equal(services.web.image, `ghcr.io/gremari-atha/atlas-notipay-web:${tag}`)
  for (const [name, service] of Object.entries(services)) {
    assert.equal(service.build, undefined, name)
    assert.notEqual(service.pull_policy, "never", name)
    assert.ok(service.healthcheck, name)
    assert.equal(service.restart, "unless-stopped", name)
    if (name !== "caddy") assert.equal(service.ports, undefined, name)
  }
  assert.deepEqual(services.api.command, ["api"])
  assert.deepEqual(services.worker.command, ["worker"])
  assert.equal(services.worker.environment.SECRETS_ENCRYPTION_KEY, services.api.environment.SECRETS_ENCRYPTION_KEY)
  assert.deepEqual(Object.keys(services.web.environment).sort(), ["API_INTERNAL_URL", "HOST", "PORT"])
  assert.equal(services.web.environment.API_INTERNAL_URL, "http://api:8080")
  assert.equal(services.api.environment.APP_ORIGIN, env.APP_ORIGIN)
  assert.equal(networks.internal.internal, true)
  assert.deepEqual(Object.keys(services.postgres.networks), ["internal"])
  assert.deepEqual(Object.keys(services.web.networks), ["internal"])
  assert.ok(Object.hasOwn(services.api.networks, "edge"))
  assert.ok(Object.hasOwn(services.worker.networks, "edge"))
  assert.equal(services.worker.depends_on.api.condition, "service_healthy")
  assert.equal(services.api.depends_on.postgres.condition, "service_healthy")
  assert.deepEqual(services.caddy.ports.map(p => [p.target, String(p.published)]), [[80, "80"], [443, "443"]])
  assert.ok(services.caddy.volumes.some(v => v.type === "bind" && v.target === "/etc/caddy/Caddyfile" && v.read_only))
  assert.ok(services.postgres.volumes.some(v => v.source === "postgres_data" && v.target === "/var/lib/postgresql"))
  assert.deepEqual(Object.keys(volumes).sort(), ["caddy_config", "caddy_data", "postgres_data"])
})

test("server stack rejects missing version, origin, hostname, database password or encryption key", () => {
  for (const name of ["IMAGE_TAG", "SITE_ADDRESS", "APP_ORIGIN", "POSTGRES_PASSWORD", "SECRETS_ENCRYPTION_KEY"]) {
    const result = config({ [name]: "" })
    assert.ifError(result.error)
    assert.notEqual(result.status, 0, name)
    assert.ok(result.stderr.includes(name), result.stderr)
  }
})
