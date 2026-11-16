import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { mkdir } from "node:fs/promises"

test.use({ trace: "off" })

test("Admin visual evidence for the operational workspace", async ({ page }) => {
  test.skip(!process.env.ADMIN_EVIDENCE_STAGE || !process.env.TEST_GRANT_ADMIN_SESSION, "Explicit before/after evidence capture only")
  test.setTimeout(90000)
  const stage = process.env.ADMIN_EVIDENCE_STAGE!
  await mkdir(`../docs/evidence/32/${stage}`, { recursive: true })
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  async function settleVisualState() {
    await expect(page.getByRole("main")).not.toContainText("Memuat")
    // Hydration enables disclosure triggers with an opacity transition. Audit
    // their settled, interactive state, not an intermediate animation frame.
    for (const trigger of await page.locator("main [data-slot=collapsible-trigger]:visible").all()) {
      await expect(trigger).toBeEnabled()
      await expect(trigger).toHaveCSS("opacity", "1")
    }
    await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
  }
  for (const width of [1440, 360]) {
    await page.setViewportSize({ width, height: 900 })
    for (const [name, path] of [
      ["ringkasan", "/admin"],
      ["transaksi", `/admin/transaksi/${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`],
      ["kredit", "/admin/kredit"],
      ["batch", "/admin/kredit-massal"],
      ["operasional", "/admin/operasional"],
    ]) {
      await page.goto(path)
      if (name === "kredit") {
        await page.getByLabel("Cari Pengguna", { exact: true }).fill(process.env.TEST_WEBHOOK_SUMMARY_EMAIL!)
        await page.getByRole("button", { name: "Cari", exact: true }).click()
        await page.getByRole("button", { name: `Pilih ${process.env.TEST_WEBHOOK_SUMMARY_EMAIL}`, exact: true }).click()
        await expect(page.getByLabel("Jumlah Kredit", { exact: true })).toBeVisible()
      }
      if (name === "batch") await expect(page.getByLabel("Cari Pengguna", { exact: true })).toBeEnabled()
      if (name === "transaksi" && stage === "after") await expect(page.getByRole("button", { name: "Bukti provider", exact: true })).toBeEnabled()
      if (name === "operasional" && stage === "after") await expect(page.getByRole("button", { name: "Koneksi provider", exact: true })).toBeEnabled()
      await settleVisualState()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      if (stage === "after") expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      await page.screenshot({ path: `../docs/evidence/32/${stage}/${name}-${width}.png`, fullPage: true })
    }
  }
  if (stage === "after") {
    await page.getByRole("button", { name: "Tema gelap", exact: true }).click()
    for (const [name, path] of [["ringkasan", "/admin"], ["transaksi", `/admin/transaksi/${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`], ["operasional", "/admin/operasional"]]) {
      await page.goto(path)
      await settleVisualState()
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      await page.screenshot({ path: `../docs/evidence/32/${stage}/${name}-dark-360.png`, fullPage: true })
    }
  }
})

test("Admin starts with key metrics and actions rather than authentication internals or a long audit", async ({ page }) => {
  test.skip(!process.env.TEST_GRANT_ADMIN_SESSION, "Requires disposable authenticated Admin stack")
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  await page.goto("/admin")
  await expect(page.getByRole("heading", { name: "Ringkasan platform", exact: true })).toBeVisible()
  await expect(page.getByText("Keadaan autentikasi", { exact: true })).toHaveCount(0)
  await expect(page.getByText("Generasi autentikasi", { exact: true })).toHaveCount(0)
  await expect(page.getByRole("region", { name: "Aktivitas terbaru", exact: true }).getByRole("listitem")).toHaveCount(3)
  await page.getByRole("link", { name: "Lihat semua audit", exact: true }).click()
  await expect(page.getByRole("region", { name: "Daftar audit", exact: true })).toContainText("admin_totp_reset")
})

test("Admin opens transaction evidence deliberately and returns to the same search", async ({ page }) => {
  test.skip(!process.env.TEST_WEBHOOK_SUMMARY_PAYMENT, "Requires production transaction and webhook fixtures")
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  await page.goto("/admin/transaksi?kind=payment")
  await page.getByLabel("Email, ID transaksi, ID Pengguna, atau Reference ID", { exact: true }).fill(process.env.TEST_WEBHOOK_SUMMARY_PAYMENT!)
  await page.getByRole("button", { name: "Terapkan filter hasil transaksi", exact: true }).click()
  await page.getByRole("link", { name: "Selidiki transaksi", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Ringkasan transaksi", exact: true })).toBeVisible()
  await expect(page.getByText("Toko Webhook Ringkasan", { exact: true })).toBeVisible()
  await expect(page.getByRole("region", { name: "Hasil webhook", exact: true })).toHaveCount(0)
  const evidence = page.getByRole("button", { name: "Bukti provider", exact: true })
  await evidence.focus()
  await page.keyboard.press("Enter")
  await expect(page.getByText("Belum ada bukti pencocokan otomatis.", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Event dan run webhook", exact: true }).click()
  await expect(page.getByRole("region", { name: "Hasil webhook", exact: true })).toContainText("Jendela retry berakhir")
  await page.getByRole("link", { name: "Periksa pengguna", exact: true }).click()
  await page.getByRole("link", { name: "Berikan Kredit kepada Pengguna", exact: true }).click()
  await expect(page.getByTestId("recipient-balance")).toBeVisible()
  await page.getByRole("link", { name: "Kembali ke Pengguna", exact: true }).click()
  await expect(page.getByRole("link", { name: "Kembali ke transaksi", exact: true })).toBeVisible()
  await page.getByRole("link", { name: "Kembali ke transaksi", exact: true }).click()
  await page.getByRole("link", { name: "Kembali ke hasil transaksi", exact: true }).click()
  await expect(page.getByLabel("Email, ID transaksi, ID Pengguna, atau Reference ID", { exact: true })).toHaveValue(process.env.TEST_WEBHOOK_SUMMARY_PAYMENT!)
  await expect(page.getByLabel("Jenis transaksi", { exact: true })).toHaveValue("payment")
})

test("Changing a transaction filter drops a cursor inherited from an earlier search", async ({ page }) => {
  test.skip(!process.env.TEST_WEBHOOK_SUMMARY_PAYMENT, "Requires authenticated transaction fixture")
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  const source = (await (await page.request.get(`/api/v1/admin/transactions/${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`)).json()).data
  await page.route("**/api/v1/admin/transactions?*", route => route.fulfill({ json: { data: { items: [source], next_cursor: "" } } }))
  await page.goto("/admin/transaksi?kind=payment&cursor=old-page")
  await page.getByLabel("Email, ID transaksi, ID Pengguna, atau Reference ID", { exact: true }).fill(process.env.TEST_WEBHOOK_SUMMARY_PAYMENT!)
  await page.getByRole("button", { name: "Terapkan filter hasil transaksi", exact: true }).click()
  await page.getByRole("link", { name: "Selidiki transaksi", exact: true }).click()
  const back = page.getByRole("link", { name: "Kembali ke hasil transaksi", exact: true })
  await expect(back).not.toHaveAttribute("href", /old-page/)
  await back.click()
  await expect(page.getByLabel("Email, ID transaksi, ID Pengguna, atau Reference ID", { exact: true })).toHaveValue(process.env.TEST_WEBHOOK_SUMMARY_PAYMENT!)
})

test("Operational investigation distinguishes loading, read failure, empty results and pruned diagnostics", async ({ page }) => {
  test.skip(!process.env.TEST_GRANT_ADMIN_SESSION, "Requires disposable authenticated Admin stack")
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  let mode = "failure"
  let release!: () => void
  const gate = new Promise<void>(resolve => { release = resolve })
  try {
  await page.route("**/api/v1/admin/operations/connections?*", async route => {
    if (mode === "failure") { await gate; return route.fulfill({ status: 503, json: { error: { message: "Sumber diagnostik tidak dapat dibaca." } } }) }
    return route.fulfill({ json: { data: { items: mode === "empty" ? [] : [{
      id: "retained-connection", email: "operator-fixture@example.test", user_id: "retained-user", owner_kind: "user", provider: "shopeepay", status: "temporary_failure", incident_open: false,
      last_attempt_at: null, last_checked_at: null, last_success_at: null, last_failure_at: null, last_failure: "temporary", diagnostic: null, diagnostic_state: "expired", diagnostic_recorded_at: "2026-11-01T00:00:00Z", diagnostic_expires_at: "2026-11-08T00:00:00Z",
    }], next_cursor: "" } } })
  })
  await page.goto("/admin/operasional", { waitUntil: "domcontentloaded" })
  await expect(page.getByRole("region", { name: "Hasil pekerjaan", exact: true })).toHaveCount(0)
  await expect(page.getByRole("region", { name: "Hasil koneksi", exact: true })).toHaveCount(0)
  await page.getByRole("button", { name: "Koneksi provider", exact: true }).click()
  const connections = page.getByRole("region", { name: "Hasil koneksi", exact: true })
  await expect(connections.getByRole("status")).toHaveText("Memuat hasil koneksi…")
  await expect(connections).not.toContainText("Tidak ada koneksi")
  release()
  await expect(connections.getByRole("alert")).toContainText("Ini bukan hasil kosong")
  mode = "empty"
  await connections.getByRole("button", { name: "Muat ulang hasil koneksi", exact: true }).click()
  await expect(connections).toContainText("Tidak ada koneksi sesuai filter")
  mode = "expired"
  await connections.getByRole("button", { name: "Muat ulang hasil koneksi", exact: true }).click()
  await expect(connections).toContainText("Gangguan sementara")
  await expect(connections.getByText("retained-connection", { exact: false })).toHaveCount(0)
  await connections.getByRole("button", { name: "Investigasi koneksi", exact: true }).click()
  await expect(connections).toContainText("Diagnostik telah dibersihkan setelah retensi 7 hari")
  await expect(connections).toContainText("Diagnostik: expired")
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  } finally { release() }
})

test("Admin investigates a final webhook failure and the recipient opens its grouped inbox link", async ({ page }) => {
  test.setTimeout(90000)
  test.skip(!process.env.TEST_WEBHOOK_SUMMARY_EMAIL, "Requires production worker with overdue webhook fixture")
  const origin = process.env.TEST_ORIGIN!
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: origin }])
  await page.goto("/admin")
  await expect(page.getByRole("heading", { name: "Ringkasan platform", exact: true })).toBeVisible()
  await page.getByRole("link", { name: "Selidiki webhook gagal", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Operasional", exact: true })).toBeVisible()
  await expect(page.getByRole("region", { name: "Hasil webhook", exact: true })).toContainText("Jendela retry berakhir")
  await page.goto(`/admin/transaksi?q=${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`)
  await page.getByRole("link", { name: "Selidiki transaksi", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Ringkasan transaksi", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Event dan run webhook", exact: true }).click()
  await expect(page.getByRole("region", { name: "Hasil webhook", exact: true })).toContainText("Jendela retry berakhir")
  await page.getByRole("link", { name: "Periksa pengguna", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Pengguna dan pembatasan akun", exact: true })).toBeVisible()
  await expect(page.getByText(`Detail Pengguna: ${process.env.TEST_WEBHOOK_SUMMARY_EMAIL}`, { exact: true })).toBeVisible()
  await page.getByText("Riwayat Kredit (berhalaman dan berfilter)", { exact: true }).click()
  await expect(page.getByRole("region", { name: "Riwayat Kredit pengguna", exact: true })).toContainText("registration_bonus")
  await page.goto("/admin/audit")
  await expect(page.getByRole("heading", { name: "Audit terpadu", exact: true })).toBeVisible()
  await expect(page.getByRole("region", { name: "Daftar audit", exact: true })).toContainText("admin_totp_reset")
  for (const width of [360, 1440]) {
    await page.setViewportSize({ width, height: 900 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  }
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  expect((await page.request.post("/api/v1/auth/login", { headers: { Origin: origin }, data: { email: process.env.TEST_WEBHOOK_SUMMARY_EMAIL, password: "correct horse battery staple" } })).ok()).toBe(true)
  await expect.poll(async () => (await (await page.request.get("/api/v1/dashboard/notifications")).json()).data.items.filter((n: { kind: string }) => n.kind === "webhook_failed").length).toBe(1)
  await page.goto("/notifikasi")
  const notice = page.getByRole("listitem").filter({ has: page.getByRole("heading", { name: "Ringkasan webhook gagal", exact: true }) })
  await expect(notice).toContainText("2 run webhook gagal")
  await notice.getByRole("link", { name: "Buka objek terkait", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Webhook gagal", exact: true })).toBeVisible()
  await expect(page.getByRole("region", { name: "Hasil webhook", exact: true }).getByRole("article")).toHaveCount(2)
  await page.getByRole("link", { name: /^Buka transaksi / }).first().click()
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Riwayat webhook", exact: true })).toBeVisible()
})
