import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { captureUX } from "./ux-evidence"

test.use({ trace: "off" })

test("Admin edits precise global settings and the public tariff refreshes without changing old forms", async ({ page, browser }, info) => {
  test.setTimeout(120000)
  test.skip(!process.env.TEST_GRANT_ADMIN_SESSION, "Requires disposable Admin session")
  const origin = process.env.TEST_ORIGIN!
  const visitorContext = await browser.newContext()
  const visitor = await visitorContext.newPage()
  await visitor.goto(`${origin}/admin/pengaturan`)
  await expect(visitor).toHaveURL(/\/admin\/masuk$/)
  await visitor.goto(`${origin}/`)
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: origin, httpOnly: true, sameSite: "Lax" }])
  const original = (await (await page.request.get("/api/v1/admin/settings")).json()).data
  const stale = await page.context().newPage()
  try {
    await page.goto("/admin")
    await page.getByRole("link", { name: "Pengaturan global", exact: true }).click()
    await expect(page.getByRole("heading", { name: "Pengaturan global", exact: true })).toBeVisible()
    await expect(page.getByLabel("Tarif biaya layanan (%)", { exact: true })).toHaveValue(original.rate_percent)
    await expect(page.getByLabel("Batas pembayaran (detik)", { exact: true })).toHaveValue(String(original.payment_expiry_seconds))
    await stale.goto(`${origin}/admin/pengaturan`)
    await page.getByLabel("Tarif biaya layanan (%)", { exact: true }).fill("1")
    await page.getByLabel("Alasan perubahan", { exact: true }).fill("Draf yang dibatalkan")
    await expect(page.getByRole("button", { name: "Batalkan perubahan", exact: true })).toBeVisible()
    await page.getByRole("button", { name: "Batalkan perubahan", exact: true }).click()
    await expect(page.getByLabel("Tarif biaya layanan (%)", { exact: true })).toHaveValue(original.rate_percent)
    await expect(page.getByLabel("Alasan perubahan", { exact: true })).toHaveValue("")
    await page.getByLabel("Tarif biaya layanan (%)", { exact: true }).fill("0.1234567")
    await page.getByLabel("Batas pembayaran (detik)", { exact: true }).fill("-1")
    await page.getByLabel("Alasan perubahan", { exact: true }).fill("Perubahan tarif browser")
    await page.getByRole("button", { name: "Simpan pengaturan", exact: true }).click()
    await expect(page.getByLabel("Tarif biaya layanan (%)", { exact: true })).toHaveAttribute("aria-invalid", "true")
    await expect(page.getByLabel("Batas pembayaran (detik)", { exact: true })).toHaveAttribute("aria-invalid", "true")
    await page.getByLabel("Tarif biaya layanan (%)", { exact: true }).fill("0.875001")
    await page.getByLabel("Batas pembayaran (detik)", { exact: true }).fill("75")
    await page.getByRole("button", { name: "Simpan pengaturan", exact: true }).click()
    await expect(page.getByRole("status")).toContainText("Pengaturan tersimpan")
    await page.reload()
    await expect(page.getByLabel("Tarif biaya layanan (%)", { exact: true })).toHaveValue("0.875001")
    await visitor.getByRole("button", { name: "Perbarui tarif", exact: true }).click()
    await expect(visitor.getByTestId("current-tariff")).toHaveText("0,875001%")
    await expect(visitor.getByText("Transaksi memakai tarif saat dibuat.", { exact: true })).toBeVisible()
    // A separate no-JS request proves SSR reads the very same persistent source.
    const ssr = await browser.newContext({ javaScriptEnabled: false })
    try {
      const publicPage = await ssr.newPage()
      await publicPage.goto(origin)
      await expect(publicPage.getByTestId("current-tariff")).toHaveText("0,875001%")
    } finally { await ssr.close() }
    await stale.getByLabel("Alasan perubahan", { exact: true }).fill("Form lama")
    await stale.getByRole("button", { name: "Simpan pengaturan", exact: true }).click()
    await expect(stale.getByRole("alert")).toContainText("sudah berubah")
    await page.setViewportSize({ width: 390, height: 844 })
    expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
    await page.screenshot({ path: info.outputPath("admin-settings-mobile.png"), fullPage: true })
    await captureUX(page, "pengaturan")
    await page.getByLabel("Tarif biaya layanan (%)", { exact: true }).fill("0")
    await page.getByLabel("Alasan perubahan", { exact: true }).fill("Tarif nol")
    // A committed change with a lost response is resolved by reloading, never
    // blind overwriting whatever configuration is now current.
    await page.route("**/api/v1/admin/settings", async route => {
      if (route.request().method() !== "PUT") return route.continue()
      await route.fetch()
      await route.abort("failed")
    })
    await page.getByRole("button", { name: "Simpan pengaturan", exact: true }).click()
    await expect(page.getByRole("alert")).toContainText("Muat ulang")
    await expect(page.getByRole("button", { name: "Simpan pengaturan", exact: true })).toBeDisabled()
    await page.unroute("**/api/v1/admin/settings")
    await page.reload()
    await expect(page.getByLabel("Tarif biaya layanan (%)", { exact: true })).toHaveValue("0.000000")
    await visitor.reload()
    await expect(visitor.getByTestId("current-tariff")).toHaveText("0%")
    await page.goto("/admin/audit")
    await page.getByRole("button", { name: "Filter audit lanjutan", exact: true }).click()
    await page.getByLabel("Tindakan (kode tepat)", { exact: true }).fill("global_settings_updated")
    await page.getByRole("button", { name: "Terapkan filter daftar audit", exact: true }).click()
    await page.getByRole("button", { name: "Kode dan alasan audit", exact: true }).first().click()
    await expect(page.getByRole("dialog")).toContainText("Tarif nol")
  } finally {
    const current = (await (await page.request.get("/api/v1/admin/settings")).json()).data
    const restored = await page.request.put("/api/v1/admin/settings", { headers: { Origin: origin }, data: { rate_percent: original.rate_percent, payment_expiry_seconds: original.payment_expiry_seconds, version: current.version, reason: "Pulihkan konfigurasi fixture browser" } })
    expect(restored.ok()).toBe(true)
    await stale.close()
    await visitorContext.close()
  }
})
