import { createServer } from "node:http"

const messages = []
const server = createServer(async (request, response) => {
  response.setHeader("Content-Type", "application/json")
  if (request.headers.authorization !== `Bearer ${process.env.FIXTURE_KEY}`) {
    response.writeHead(401).end('{}')
    return
  }
  if (request.method === "POST" && request.url === "/emails") {
    const chunks = []
    for await (const chunk of request) chunks.push(chunk)
    messages.push(JSON.parse(Buffer.concat(chunks).toString("utf8")))
    response.end(JSON.stringify({ id: `fixture-only-${messages.length}` }))
    return
  }
  if (request.method === "GET" && request.url.startsWith("/messages?")) {
    const recipient = new URL(request.url, "http://fixture").searchParams.get("to")
    response.end(JSON.stringify(messages.filter(message => message.to.includes(recipient))))
    return
  }
  response.writeHead(404).end('{}')
})
server.listen(0, "0.0.0.0", () => process.send({ port: server.address().port }))
process.on("SIGTERM", () => server.close(() => process.exit(0)))
