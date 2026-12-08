import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { captureUX } from "./ux-evidence"

test.use({ trace: "off" })

// Run after the individual journeys: the all-verified action intentionally
// changes every existing account, including shared fixtures from other files.
test("Admin selects several recipients, recovers lost submission, and inspects persistent bulk results", async ({ page, browser, request }, info) => {
  test.setTimeout(120000)
  test.skip(!process.env.TEST_GRANT_ADMIN_SESSION, "Requires disposable Admin stack")
  const origin = process.env.TEST_ORIGIN!
  const contexts = await Promise.all([browser.newContext(), browser.newContext()])
  const emails: string[] = []
  try {
    for (const context of contexts) {
      const email = `batch.${randomBytes(8).toString("hex")}@example.test`
      emails.push(email)
      expect((await context.request.post(`${origin}/api/v1/auth/register`, { headers: { Origin: origin }, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
      const delivery = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
      const token = new URL((await delivery.json())[0].text.split("\n").find((line: string) => line.startsWith(origin))).searchParams.get("token")
      expect((await context.request.post(`${origin}/api/v1/auth/verify`, { headers: { Origin: origin }, data: { token } })).ok()).toBe(true)
    }
    await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: origin, httpOnly: true, sameSite: "Lax" }])
    await page.goto("/admin")
    await page.getByRole("link", { name: "Pemberian Kredit massal", exact: true }).click()
    await expect(page.getByText("Belum ada batch", { exact: true })).not.toBeVisible()
    await page.getByRole("button", { name: "Riwayat batch tersimpan", exact: true }).click()
    if (process.env.TEST_STAGE === "initial") await expect(page.getByText("Belum ada batch", { exact: true })).toBeVisible()
    await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
    for (const email of emails) {
      await page.getByLabel("Cari Pengguna", { exact: true }).fill(email)
      await page.getByRole("button", { name: "Cari", exact: true }).click()
      await page.getByRole("button", { name: `Tambahkan ${email}`, exact: true }).click()
    }
    await expect(page.getByTestId("batch-selected")).toContainText("2 penerima")
    await page.getByLabel("Jumlah Kredit", { exact: true }).fill("200")
    await page.getByLabel("Alasan internal", { exact: true }).fill("Alasan batch privat")
    await expect(page.getByLabel("Judul pesan (opsional)", { exact: true })).toBeVisible()
    await page.getByLabel("Judul pesan (opsional)", { exact: true }).fill("Bonus <img src=x>")
    await page.getByRole("button", { name: "Mulai batch", exact: true }).click()
    await expect(page.getByRole("alert").filter({ hasText: "Tindakan belum dipastikan" })).toContainText("judul dan isi")
    await page.getByLabel("Isi pesan (opsional)", { exact: true }).fill("Terima kasih <script>teks</script>")
    const keys: string[] = []
    await page.route("**/api/v1/admin/credit-batches", async route => {
      if (route.request().method() !== "POST") return route.continue()
      keys.push(route.request().headers()["idempotency-key"])
      if (keys.length === 1) { await route.fetch(); await route.abort("failed") }
      else await route.continue()
    })
    await page.getByRole("button", { name: "Mulai batch", exact: true }).click()
    await expect(page.getByRole("alert").filter({ hasText: "Tindakan belum dipastikan" })).toContainText("key yang sama")
    await page.reload()
    await expect(page.getByLabel("Jumlah Kredit", { exact: true })).toBeDisabled()
    await page.getByRole("button", { name: "Mulai batch", exact: true }).click()
    await expect(page.getByTestId("batch-progress")).toContainText("Selesai: 2")
    await expect(page.getByTestId("batch-progress")).toContainText("Sisa: 0")
    expect(keys).toHaveLength(2)
    expect(keys[0]).toBe(keys[1])
    const id = await page.getByTestId("batch-id").innerText()
    await expect(page.getByTestId("batch-results")).not.toBeVisible()
    await page.getByRole("button", { name: "Hasil per penerima", exact: true }).click()
    await expect(page.getByTestId("batch-results")).toContainText(emails[0])
    await expect(page.getByTestId("batch-results")).toContainText("1.200 Kredit")
    await page.reload()
    await expect(page.getByTestId("batch-id")).toHaveText(id)
    for (const context of contexts) {
      const response = await context.request.get(`${origin}/api/v1/credits`)
      const credits = (await response.json()).data
      expect(credits.balance_exact).toBe("1200")
      expect(credits.entries.filter((e: { kind: string }) => e.kind === "admin_grant")).toHaveLength(1)
    }
    expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
    await page.setViewportSize({ width: 390, height: 844 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    await page.screenshot({ path: info.outputPath("bulk-grant-mobile.png"), fullPage: true })
    await captureUX(page, "batch-hasil")

    // Same form supports an unbounded verified audience and no message.
    await page.getByRole("button", { name: "Batch baru", exact: true }).click()
    await page.getByRole("button", { name: "Semua terverifikasi", exact: true }).click()
    await page.getByLabel("Jumlah Kredit", { exact: true }).fill("1")
    await page.getByLabel("Alasan internal", { exact: true }).fill("Seluruh snapshot awal")
    await page.getByRole("button", { name: "Mulai batch", exact: true }).click()
    await page.getByRole("button", { name: "Hasil per penerima", exact: true }).click()
    // A database-boundary fixture pauses a later snapshot chunk. User ID order
    // differs from verification sequence, so cursors must not be retained yet.
    await expect(page.getByRole("button", { name: "Penerima berikutnya", exact: true })).toBeDisabled()
    await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
    await expect(page.getByTestId("batch-progress")).toContainText("Batch selesai", { timeout: 30000 })
    await expect(page.getByTestId("batch-progress")).toContainText("Tanpa pesan")
    await page.getByRole("button", { name: "Hasil per penerima", exact: true }).click()
    await expect(page.getByTestId("batch-results").locator("tbody tr")).toHaveCount(50)
    await page.getByRole("button", { name: "Penerima berikutnya", exact: true }).click()
    await expect.poll(() => page.getByTestId("batch-results").locator("tbody tr").count()).toBeGreaterThan(50)
    await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
    const allID = await page.getByTestId("batch-id").innerText()
    await page.getByRole("button", { name: "Batch baru", exact: true }).click()
    await page.getByRole("button", { name: "Riwayat batch tersimpan", exact: true }).click()
    await page.getByRole("button", { name: `Buka batch ${allID}`, exact: true }).click()
    await expect(page.getByTestId("batch-id")).toHaveText(allID)

    const userID = (await (await contexts[0].request.get(`${origin}/api/v1/auth/me`)).json()).data.id
    for (let i = 0; i < 51; i++) {
      const created = await page.request.post(`${origin}/api/v1/admin/credit-batches`, {
        headers: { Origin: origin, "Idempotency-Key": `history-${randomBytes(16).toString("hex")}` },
        data: { audience: "selected", user_ids: [userID], amount: 1, reason: "Halaman riwayat" },
      })
      expect(created.status()).toBe(201)
    }
    await page.getByRole("button", { name: "Batch baru", exact: true }).click()
    const history = page.getByRole("region", { name: "Riwayat batch", exact: true })
    await page.getByRole("button", { name: "Riwayat batch tersimpan", exact: true }).click()
    await expect(history.locator("tbody tr")).toHaveCount(50)
    let release!: () => void
    const gate = new Promise<void>(resolve => { release = resolve })
    let historyRequests = 0
    await page.route("**/api/v1/admin/credit-batches?*", async route => {
      if (new URL(route.request().url()).searchParams.get("cursor")) { historyRequests++; await gate }
      await route.continue()
    })
    const next = page.getByRole("button", { name: "Batch berikutnya", exact: true })
    await next.dblclick()
    await expect(next).toBeDisabled()
    await expect(history.getByText("Memuat riwayat batch…", { exact: true })).toBeVisible()
    release()
    await expect.poll(() => history.locator("tbody tr").count()).toBeGreaterThan(50)
    expect(historyRequests).toBe(1)
    const labels = await history.locator("tbody button").evaluateAll(buttons => buttons.map(button => button.getAttribute("aria-label")))
    expect(new Set(labels).size).toBe(labels.length)
  } finally { await Promise.all(contexts.map(context => context.close())) }
})
