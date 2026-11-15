import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })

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
  await page.getByRole("link", { name: /^Selidiki transaksi / }).click()
  await expect(page.getByRole("heading", { name: "Snapshot transaksi", exact: true })).toBeVisible()
  await expect(page.getByText("Event dan run webhook", { exact: true })).toBeVisible()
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
  await expect(page.getByRole("heading", { name: "Riwayat webhook", exact: true })).toBeVisible()
})
