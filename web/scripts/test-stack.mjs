import { spawnSync } from "node:child_process"
import { randomBytes } from "node:crypto"
import { fileURLToPath } from "node:url"

const root = fileURLToPath(new URL("../../", import.meta.url))
const project = `atlas-notipay-test-${randomBytes(6).toString("hex")}`
const env = {
  ...process.env,
  COMPOSE_PROJECT_NAME: project,
  POSTGRES_PASSWORD: randomBytes(32).toString("hex"),
  SITE_ADDRESS: ":80",
  HTTP_BIND: "127.0.0.1",
  HTTP_PORT: "0",
  HTTPS_BIND: "127.0.0.1",
  HTTPS_PORT: "0",
  SUPPORT_EMAIL: "support@example.test",
  TEST_STAGE: "initial",
  BUILDKIT_PROGRESS: "quiet",
}

function run(command, args, options = {}) {
  const result = spawnSync(command, args, { cwd: root, env, stdio: "inherit", ...options })
  if (result.error) throw result.error
  if (result.status !== 0) throw new Error(`${command} ${args[0]} failed (${result.status})`)
  return result.stdout?.trim()
}

function compose(...args) {
  return run("docker", ["compose", "--project-name", project, "--file", "compose.yaml", ...args])
}

function publicOrigin() {
  const published = run("docker", ["compose", "--project-name", project, "--file", "compose.yaml", "port", "caddy", "80"], { encoding: "utf8", stdio: "pipe" })
  return `http://${published}`
}

function browserTests() {
  run("npm", ["run", "test:browser", ...(process.argv.length > 2 ? ["--", ...process.argv.slice(2)] : [])], { cwd: fileURLToPath(new URL("../", import.meta.url)) })
}

try {
  compose("up", "--build", "--detach", "--wait", "--wait-timeout", "120")
  env.TEST_ORIGIN = publicOrigin()
  console.log(`\nBrowser smoke via Caddy: ${env.TEST_ORIGIN}`)
  browserTests()

  // Fixture setup only: no admin mutation endpoint is added just for tests.
  compose("exec", "-T", "postgres", "psql", "-U", "notipay", "-d", "notipay", "-v", "ON_ERROR_STOP=1", "-c", "UPDATE global_settings SET rate_percent=0.875, payment_expiry_seconds=1200 WHERE singleton")
  compose("stop", "api", "worker", "web")
  compose("restart", "postgres")
  compose("up", "--detach", "--wait", "--wait-timeout", "120")
  compose("restart", "caddy")
  env.TEST_ORIGIN = publicOrigin()
  env.TEST_RATE_PERCENT = "0.875000"
  env.TEST_EXPIRY_SECONDS = "1200"
  env.TEST_STAGE = "restarted"
  console.log("\nChecking changed configuration after PostgreSQL/API/worker/web restart")
  browserTests()

  compose("stop", "postgres")
  env.TEST_OUTAGE = "1"
  env.TEST_STAGE = "outage"
  console.log("\nChecking real database outage without falling back to a hard-coded tariff")
  run("npm", ["run", "test:browser"], { cwd: fileURLToPath(new URL("../", import.meta.url)) })
} catch (error) {
  compose("logs", "--tail", "60")
  console.error(error.message)
  process.exitCode = 1
} finally {
  // This unique test project owns these containers and volumes, never dev data.
  compose("down", "--volumes", "--remove-orphans")
}
