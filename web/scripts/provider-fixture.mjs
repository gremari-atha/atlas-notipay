// Synthetic normalized evidence, NOT provider traffic or a production endpoint.
import { createServer } from "node:http"

const records = new Map()
const searches = new Map()
const failures = new Map()
const diagnostics = new Set()
const server = createServer(async (request, response) => {
  response.setHeader("Content-Type", "application/json")
  const url = new URL(request.url, "http://fixture.test")
  if (request.method === "GET" && url.pathname === "/searches" && request.headers.authorization === `Bearer ${process.env.FIXTURE_KEY}`) {
    return response.end(JSON.stringify({ count: searches.get(url.searchParams.get("connection_id")) ?? 0 }))
  }
  if (request.method !== "POST") return response.writeHead(404).end("{}")
  const chunks = []
  for await (const chunk of request) chunks.push(chunk)
  const data = JSON.parse(Buffer.concat(chunks).toString("utf8"))
  if (request.url === "/diagnostic" && request.headers.authorization === `Bearer ${process.env.FIXTURE_KEY}`) {
    diagnostics.add(data.connection_id)
    return response.end("{}")
  }
  if (request.url === "/failure" && request.headers.authorization === `Bearer ${process.env.FIXTURE_KEY}`) {
    if (![200, 401, 503].includes(data.status)) return response.writeHead(400).end("{}")
    failures.set(data.connection_id, data.status)
    return response.end("{}")
  }
  if (request.url === "/records" && request.headers.authorization === `Bearer ${process.env.FIXTURE_KEY}`) {
    if (data.provenance?.kind !== "synthetic") return response.writeHead(400).end("{}")
    records.set(data.connection_id, data)
    return response.end("{}")
  }
  if (request.url === "/search") {
    searches.set(data.connection_id, (searches.get(data.connection_id) ?? 0) + 1)
    if (diagnostics.has(data.connection_id)) {
      // Fixed, non-sensitive health fixture. Search must reject this incomplete
      // page; real wire parsing and precise failure codes are tested in Go.
      return response.end(JSON.stringify({ complete: false, records: [], next_cursor: "same", diagnostic: { source: "gopay_http", http_status: 200, failure: "incomplete", codes: ["transactions_missing", "search_empty_before_total"], body: null } }))
    }
    const status = failures.get(data.connection_id) ?? 200
    if (status !== 200) return response.writeHead(status).end("{}")
    const record = records.get(data.connection_id)
    return response.end(JSON.stringify({ complete: true, records: record ? [record] : [] }))
  }
  response.writeHead(404).end("{}")
})
server.listen(0, "127.0.0.1", () => process.send({ port: server.address().port }))
process.on("SIGTERM", () => server.close(() => process.exit(0)))
