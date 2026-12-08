// Normalized synthetic evidence only: this does NOT emulate a live provider wire API.
import { createServer } from "node:http"
import { performance } from "node:perf_hooks"

if (!process.env.FIXTURE_KEY) throw new Error("disposable control key required")
const connections = new Map()
let pageSize = 30
let released = false
const server = createServer(async (request, response) => {
  response.setHeader("Content-Type", "application/json")
  try {
    if (request.method !== "POST") return response.writeHead(404).end("{}")
    if (request.url !== "/search" && request.headers.authorization !== `Bearer ${process.env.FIXTURE_KEY}`) return response.writeHead(401).end("{}")
    const chunks = []
    let length = 0
    for await (const chunk of request) {
      length += chunk.length
      if (length > 8 * 1024 * 1024) return response.writeHead(413).end("{}")
      chunks.push(chunk)
    }
    const data = JSON.parse(Buffer.concat(chunks).toString("utf8"))
    if (request.url === "/configure") {
      if (!Number.isInteger(data.page_size) || data.page_size < 1 || data.page_size > 100) return response.writeHead(400).end("{}")
      connections.clear()
      pageSize = data.page_size
      released = false
      for (const c of data.connections) connections.set(c.id, { ...c, requests: 0, searches: 0, starts: [], intervals: [] })
      return response.end("{}")
    }
    if (request.url === "/release") {
      released = true
      return response.end("{}")
    }
    if (request.url === "/stats") {
      return response.end(JSON.stringify({ connections: Object.fromEntries([...connections].map(([id, c]) => [id, { behavior: c.behavior ?? "healthy", requests: c.requests, searches: c.searches, starts: c.starts, intervals_ms: c.intervals }])) }))
    }
    if (request.url !== "/search") return response.writeHead(404).end("{}")
    const c = connections.get(data.connection_id)
    if (!c) return response.writeHead(404).end("{}")
    c.requests++
    if (!data.cursor) {
      c.searches++
      const at = performance.now()
      if (c.lastStart !== undefined) c.intervals.push(at - c.lastStart)
      c.lastStart = at
      c.starts.push({ at: Date.now(), released })
    }
    if (!released && c.behavior === "rejected") return response.writeHead(401).end("{}")
    if (!released && c.behavior === "slow") {
      // Deliberately exceeds the production 20-second search budget.
      await new Promise(resolve => {
        const timer = setTimeout(resolve, 21000)
        response.once("close", () => { clearTimeout(timer); resolve() })
      })
      if (response.destroyed) return
    }
    const evidence = c.records.map(r => ({ ...r, status: released ? "success" : "processing" }))
    if (!released && c.behavior === "stuck") {
      return response.end(JSON.stringify({ records: evidence.slice(0, 1), next_cursor: "stuck", complete: false }))
    }
    const offset = Number(data.cursor || 0)
    if (!Number.isInteger(offset) || offset < 0) return response.writeHead(400).end("{}")
    const records = evidence.slice(offset, offset + pageSize)
    response.end(JSON.stringify({ records, next_cursor: records.length ? String(offset + records.length) : "", complete: records.length === 0 }))
  } catch {
    response.writeHead(400).end("{}")
  }
})
// Containers reach the host fixture through host-gateway; control endpoints are keyed.
server.listen(0, "0.0.0.0", () => process.send({ port: server.address().port }))
process.on("SIGTERM", () => { server.closeAllConnections(); server.close(() => process.exit(0)) })
