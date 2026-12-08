import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { mkdir } from "node:fs/promises"

test.use({ trace: "off" })

test("Admin list filters and cursors survive reload and Back, with readable tables", async ({ page }) => {
  test.setTimeout(120000)
  test.skip(!process.env.TEST_WEBHOOK_SUMMARY_PAYMENT, "Requires isolated Admin fixtures")
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  const source = (await (await page.request.get(`/api/v1/admin/transactions/${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`)).json()).data
  await page.route("**/api/v1/admin/transactions?*", route => route.fulfill({ json: { data: { items: [source], next_cursor: new URL(route.request().url()).searchParams.get("cursor") ? "" : "synthetic-next" } } }))
  await page.goto("/admin/transaksi?kind=payment")
  await page.getByRole("region", { name: "Hasil transaksi", exact: true }).getByRole("button", { name: "Berikutnya", exact: true }).click()
  await expect.poll(() => new URL(page.url()).searchParams.get("cursor")).toBe("synthetic-next")
  await page.reload()
  await expect(page.getByRole("link", { name: "Selidiki transaksi", exact: true })).toBeVisible()
  await page.getByLabel("Status transaksi", { exact: true }).selectOption("expired")
  await page.getByRole("button", { name: "Terapkan filter hasil transaksi", exact: true }).click()
  await expect.poll(() => new URL(page.url()).searchParams.has("cursor")).toBe(false)
  await page.goBack()
  await expect.poll(() => new URL(page.url()).searchParams.get("cursor")).toBe("synthetic-next")
  await expect(page.getByLabel("Status transaksi", { exact: true })).toHaveValue("")
  await page.unroute("**/api/v1/admin/transactions?*")
  await page.goto("/admin/audit")
  await page.getByLabel("Tindakan audit", { exact: true }).selectOption("admin_totp_reset")
  await page.getByRole("button", { name: "Terapkan filter daftar audit", exact: true }).click()
  await expect.poll(() => new URL(page.url()).searchParams.get("action")).toBe("admin_totp_reset")
  await page.reload()
  await expect(page.getByLabel("Tindakan audit", { exact: true })).toHaveValue("admin_totp_reset")
  const directory = process.env.UX_EVIDENCE_ROOT ? `${process.env.UX_EVIDENCE_ROOT}/lists` : null
  if (directory) await mkdir(directory, { recursive: true })
  for (const [name, path, table] of [["transaksi", "/admin/transaksi?kind=payment", "Hasil transaksi"], ["audit", "/admin/audit", "Daftar audit"], ["pengguna", `/admin/pengguna?q=${encodeURIComponent(process.env.TEST_WEBHOOK_SUMMARY_EMAIL!)}`, "Daftar Pengguna"], ["koneksi", "/admin/operasional?connection_status=", "Hasil koneksi"]]) {
    await page.goto(path)
    if (name === "koneksi") await page.getByRole("tab", { name: "Koneksi provider", exact: true }).click()
    await expect(page.getByRole("table", { name: table, exact: true })).toBeVisible()
    for (const width of [360, 768, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      if (directory) await page.screenshot({ path: `${directory}/${name}-${width}.png`, fullPage: true })
    }
  }
})

test("Admin visual evidence for the operational workspace", async ({ page }) => {
  test.skip(!process.env.ADMIN_EVIDENCE_STAGE || !process.env.TEST_GRANT_ADMIN_SESSION, "Explicit before/after evidence capture only")
  test.setTimeout(240000)
  const stage = process.env.ADMIN_EVIDENCE_STAGE!
  const directory = process.env.UX_EVIDENCE_ROOT ? `${process.env.UX_EVIDENCE_ROOT}/admin` : `../docs/evidence/32/${stage}`
  await mkdir(directory, { recursive: true })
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
  for (const width of [1440, 768, 360]) {
    await page.setViewportSize({ width, height: 900 })
    for (const [name, path] of [
      ["ringkasan", "/admin"],
      ["transaksi", `/admin/transaksi/${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`],
      ["kredit", "/admin/kredit"],
      ["batch", "/admin/kredit-massal"],
      ["operasional", "/admin/operasional"],
      ["daftar-transaksi", "/admin/transaksi"],
      ["audit", "/admin/audit"],
      ["pengguna", "/admin/pengguna"],
      ["penyesuaian", "/admin/penyesuaian-kredit"],
      ["merchant-atlas", "/admin/merchant-atlas"],
      ["pengaturan", "/admin/pengaturan"],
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
      if (name === "operasional" && stage === "after") await expect(page.getByRole("tab", { name: "Koneksi provider", exact: true })).toBeEnabled()
      await settleVisualState()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      if (stage === "after") {
        for (const theme of ["Tema terang", "Tema gelap"]) {
          await page.getByRole("button", { name: theme, exact: true }).click()
          await settleVisualState()
          expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
          await page.screenshot({ path: `${directory}/${name}-${theme === "Tema terang" ? "terang" : "gelap"}-${width}.png`, fullPage: true })
        }
        await page.getByRole("button", { name: "Tema terang", exact: true }).click()
      }
      await page.screenshot({ path: `${directory}/${name}-${width}.png`, fullPage: true })
    }
  }
  if (stage === "after") {
    await page.getByRole("button", { name: "Tema gelap", exact: true }).click()
    for (const [name, path] of [["ringkasan", "/admin"], ["transaksi", `/admin/transaksi/${process.env.TEST_WEBHOOK_SUMMARY_PAYMENT}`], ["operasional", "/admin/operasional"]]) {
      await page.goto(path)
      await settleVisualState()
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      await page.screenshot({ path: `${directory}/${name}-dark-360.png`, fullPage: true })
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
  await expect(page.getByRole("region", { name: "Daftar audit", exact: true })).toContainText("Autentikator Admin direset")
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
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await page.getByRole("button", { name: "Event dan run webhook", exact: true }).click()
  await expect(page.getByRole("region", { name: "Hasil webhook", exact: true })).toContainText("Jendela retry berakhir")
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await page.getByRole("link", { name: "Periksa pengguna", exact: true }).click()
  await page.getByRole("link", { name: "Berikan Kredit kepada Pengguna", exact: true }).click()
  await expect(page.getByTestId("recipient-balance")).toBeVisible()
  await page.getByLabel("Jumlah Kredit", { exact: true }).fill("1")
  await page.getByLabel("Alasan internal", { exact: true }).fill("Uji rantai tindakan dan kembali")
  await page.getByRole("button", { name: "Berikan Kredit", exact: true }).click()
  await expect(page.getByTestId("grant-result")).toContainText("Pemberian berhasil")
  await page.getByRole("link", { name: "Periksa Pengguna setelah pemberian", exact: true }).click()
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
   await page.getByRole("tab", { name: "Run webhook", exact: true }).click()
   await page.getByRole("tab", { name: "Koneksi provider", exact: true }).click()
   await expect.poll(() => new URL(page.url()).searchParams.get("area")).toBe("connections")
   await page.reload()
   await expect(page.getByRole("tab", { name: "Koneksi provider", exact: true })).toHaveAttribute("aria-selected", "true")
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
   await expect(page.getByRole("dialog")).toContainText("Diagnostik telah dibersihkan setelah retensi 7 hari")
   await expect(page.getByRole("dialog")).toContainText("Diagnostik: expired")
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
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await page.getByRole("link", { name: "Periksa pengguna", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Pengguna dan pembatasan akun", exact: true })).toBeVisible()
  await expect(page.getByText(`Detail Pengguna: ${process.env.TEST_WEBHOOK_SUMMARY_EMAIL}`, { exact: true })).toBeVisible()
  await page.getByText("Riwayat Kredit (berhalaman dan berfilter)", { exact: true }).click()
  await expect(page.getByRole("region", { name: "Riwayat Kredit pengguna", exact: true })).toContainText("registration_bonus")
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await page.goto("/admin/audit")
  await expect(page.getByRole("heading", { name: "Audit terpadu", exact: true })).toBeVisible()
  await expect(page.getByRole("region", { name: "Daftar audit", exact: true })).toContainText("Autentikator Admin direset")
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
  await expect(page.getByRole("heading", { name: "Kegagalan webhook", exact: true })).toBeVisible()
  await expect(page.getByRole("table", { name: "Hasil webhook", exact: true }).getByRole("row")).toHaveCount(3)
  if (process.env.UX_EVIDENCE_ROOT) {
    const directory = `${process.env.UX_EVIDENCE_ROOT}/webhook`
    await mkdir(directory, { recursive: true })
    for (const width of [360, 768, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: `${directory}/kegagalan-${width}.png`, fullPage: true })
    }
  }
  await page.getByRole("link", { name: /^Buka transaksi / }).first().click()
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Riwayat webhook", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await page.getByRole("link", { name: "Kembali ke kegagalan webhook", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Kegagalan webhook", exact: true })).toBeVisible()
})
