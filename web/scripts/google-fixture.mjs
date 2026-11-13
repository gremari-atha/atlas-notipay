// Controlled identity adapter for the isolated browser harness, never deployment.
import { createServer } from "node:http"
import { generateKeyPairSync, randomBytes, createHash, sign } from "node:crypto"

const { privateKey, publicKey } = generateKeyPairSync("rsa", { modulusLength: 2048 })
const key = { ...publicKey.export({ format: "jwk" }), kid: "browser-fixture", alg: "RS256", use: "sig" }
const pending = new Map()
const codes = new Map()
let issuer, publicURL
const json = (res, status, body) => { res.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" }); res.end(JSON.stringify(body)) }

const server = createServer(async (req, res) => {
  const url = new URL(req.url, issuer)
  res.setHeader("Cache-Control", "no-store")
  if (url.pathname === "/.well-known/openid-configuration") return json(res, 200, {
    issuer, authorization_endpoint: `${publicURL}/authorize`, token_endpoint: `${issuer}/token`, jwks_uri: `${issuer}/keys`, id_token_signing_alg_values_supported: ["RS256"],
  })
  if (url.pathname === "/keys") return json(res, 200, { keys: [key] })
  if (url.pathname === "/authorize") {
    const flow = randomBytes(24).toString("hex")
    pending.set(flow, { params: url.searchParams, expires: Date.now() + 600000 })
    res.writeHead(200, { "Content-Type": "text/html; charset=utf-8" })
    return res.end(`<!doctype html><html lang="en"><title>Controlled Google fixture — NOT live Google</title><body><h1>Controlled Google fixture — NOT live Google</h1><form method="post" action="/consent"><input type="hidden" name="flow" value="${flow}"><label>Email <input name="email" type="email" required></label><button name="action" value="verified">Use verified fixture identity</button><button name="action" value="unverified">Use unverified fixture identity</button><button name="action" value="cancel" formnovalidate>Cancel fixture login</button></form></body></html>`)
  }
  let body = ""
  for await (const chunk of req) { body += chunk; if (body.length > 16384) return json(res, 413, { error: "too_large" }) }
  const form = new URLSearchParams(body)
  if (url.pathname === "/consent" && req.method === "POST") {
    const flow = pending.get(form.get("flow"))
    pending.delete(form.get("flow"))
    if (!flow || flow.expires < Date.now()) return json(res, 400, { error: "expired_fixture" })
    const q = flow.params
    const redirect = new URL(q.get("redirect_uri"))
    redirect.searchParams.set("state", q.get("state"))
    if (form.get("action") === "cancel") redirect.searchParams.set("error", "access_denied")
    else {
      const code = randomBytes(32).toString("hex")
      const email = (form.get("email") ?? "").trim().toLowerCase()
      codes.set(code, { email, verified: form.get("action") === "verified", params: q, expires: Date.now() + 600000 })
      redirect.searchParams.set("code", code)
    }
    res.writeHead(303, { Location: redirect.href }); return res.end()
  }
  if (url.pathname === "/token" && req.method === "POST") {
    const code = codes.get(form.get("code"))
    codes.delete(form.get("code"))
    const basic = Buffer.from((req.headers.authorization ?? "").replace(/^Basic /, ""), "base64").toString()
    if (!code || code.expires < Date.now() || basic !== `fixture-client:${process.env.FIXTURE_KEY}` || form.get("redirect_uri") !== code.params.get("redirect_uri") || code.params.get("code_challenge_method") !== "S256" || createHash("sha256").update(form.get("code_verifier") ?? "").digest("base64url") !== code.params.get("code_challenge")) return json(res, 400, { error: "invalid_grant" })
    const now = Math.floor(Date.now() / 1000)
    const claims = { iss: issuer, aud: "fixture-client", sub: createHash("sha256").update(code.email).digest("hex"), email: code.email, email_verified: code.verified, nonce: code.params.get("nonce"), iat: now, exp: now + 3600 }
    const unsigned = [Buffer.from(JSON.stringify({ alg: "RS256", kid: key.kid })).toString("base64url"), Buffer.from(JSON.stringify(claims)).toString("base64url")].join(".")
    return json(res, 200, { access_token: "fixture-unused", token_type: "Bearer", id_token: `${unsigned}.${sign("RSA-SHA256", Buffer.from(unsigned), privateKey).toString("base64url")}` })
  }
  json(res, 404, { error: "not_found" })
})
server.listen(0, "0.0.0.0", () => {
  const { port } = server.address()
  issuer = `http://host.docker.internal:${port}`
  publicURL = `http://127.0.0.1:${port}`
  process.send?.({ port })
})
process.on("SIGTERM", () => server.close(() => process.exit(0)))
