// Controlled receiver, never linked into production. Verifies exact wire bytes.
import { createServer } from "node:http"
import { createHmac, timingSafeEqual } from "node:crypto"

const receivers = new Map()
const server = createServer(async (request, response) => {
  const chunks = []
  for await (const chunk of request) chunks.push(chunk)
  const body = Buffer.concat(chunks)
  if (request.method === "POST" && request.url === "/configure" && request.headers.authorization === `Bearer ${process.env.FIXTURE_KEY}`) {
    const { id, secret, fail_first = true } = JSON.parse(body.toString("utf8"))
    receivers.set(id, { secret, attempts: 0, fail_first })
    return response.end("{}")
  }
  const receiver = receivers.get(request.url?.split("/receive/")[1])
  if (!receiver || request.method !== "POST") return response.writeHead(404).end()
  const timestamp = request.headers["x-atlas-timestamp"]
  const signature = request.headers["x-atlas-signature"]
  if (!/^\d+$/.test(timestamp ?? "") || Math.abs(Date.now() / 1000 - Number(timestamp)) > 300 || !/^v1=[0-9a-f]{64}$/.test(signature ?? "")) return response.writeHead(400).end()
  const expected = createHmac("sha256", Buffer.from(receiver.secret, "utf8")).update(`${timestamp}.`).update(body).digest()
  if (!timingSafeEqual(expected, Buffer.from(signature.slice(3), "hex")) || JSON.parse(body.toString("utf8")).id !== request.headers["x-atlas-event-id"]) return response.writeHead(401).end()
  response.writeHead(++receiver.attempts === 1 && receiver.fail_first ? 503 : 204).end()
})
server.listen(0, "127.0.0.1", () => process.send({ port: server.address().port }))
process.on("SIGTERM", () => server.close(() => process.exit(0)))
