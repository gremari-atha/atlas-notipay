import { test } from "node:test"
import assert from "node:assert/strict"
import { fork } from "node:child_process"
import { once } from "node:events"

test("controlled provider paginates, withholds success, recovers faults, and counts requests per connection", async () => {
  const child = fork(new URL("./provider.mjs", import.meta.url), { env: { ...process.env, FIXTURE_KEY: "disposable-test-key" }, stdio: ["ignore", "ignore", "inherit", "ipc"] })
  try {
    const [{ port }] = await Promise.race([once(child, "message"), once(child, "exit").then(() => { throw new Error("fixture exited before ready") })])
    const base = `http://127.0.0.1:${port}`
    const control = async (path, body) => {
      const res = await fetch(base + path, { method: "POST", headers: { Authorization: "Bearer disposable-test-key", "Content-Type": "application/json" }, body: JSON.stringify(body) })
      assert.equal(res.status, 200)
      return res.json()
    }
    const search = async (connection, cursor = "") => {
      const res = await fetch(base + "/search", { method: "POST", body: JSON.stringify({ connection_id: connection, cursor }) })
      return { status: res.status, body: await res.json() }
    }
    const forbidden = await fetch(base + "/configure", { method: "POST", body: "{}" })
    assert.equal(forbidden.status, 401)
    await control("/configure", { page_size: 2, connections: [
      { id: "dense", records: [{ id: "001" }, { id: "002" }, { id: "003" }] },
      { id: "stuck", behavior: "stuck", records: [{ id: "x" }] },
      { id: "rejected", behavior: "rejected", records: [] },
    ] })
    const first = (await search("dense")).body
    assert.equal(first.records.length, 2)
    assert.equal(first.records[0].status, "processing")
    assert.equal(first.next_cursor, "2")
    const short = (await search("dense", "2")).body
    assert.equal(short.records.length, 1)
    assert.equal(short.complete, false, "a short page is not a terminal response")
    assert.equal((await search("dense", "3")).body.complete, true)
    assert.equal((await search("stuck")).body.next_cursor, "stuck")
    assert.equal((await search("stuck", "stuck")).body.records[0].id, "x")
    assert.equal((await search("rejected")).status, 401)
    await control("/release", {})
    assert.equal((await search("dense")).body.records[0].status, "success")
    assert.equal((await search("rejected")).status, 200)
    const stats = await control("/stats", {})
    assert.equal(stats.connections.dense.requests, 4)
    assert.equal(stats.connections.dense.searches, 2)
    assert.equal(stats.connections.stuck.requests, 2)
    assert.equal(stats.connections.rejected.requests, 2)
    assert.equal(JSON.stringify(stats).includes("disposable-test-key"), false)
  } finally {
    if (child.exitCode === null) {
      const exited = once(child, "exit")
      child.kill("SIGTERM")
      await exited
    }
  }
})
