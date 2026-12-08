import { goPayConnection } from "./helpers/gopay"
import { randomBytes } from "node:crypto"
import { expect, test, type APIRequestContext, type Browser, type Page } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })
const password = "correct horse battery staple"
const qris = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"

test.beforeEach(() => test.skip(!process.env.TEST_GRANT_ADMIN_SESSION, "Requires disposable authenticated Admin stack"))

async function restrictionUser(browser: Browser, request: APIRequestContext) {
  const origin = process.env.TEST_ORIGIN!
  const context = await browser.newContext()
  const user = await context.newPage()
  const email = `restriction.${randomBytes(8).toString("hex")}@example.test`
  try {
    const headers = { Origin: origin }
    expect((await user.request.post(`${origin}/api/v1/auth/register`, { headers, data: { email, password } })).status()).toBe(201)
    const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
    const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(origin))).searchParams.get("token")
    expect((await user.request.post(`${origin}/api/v1/auth/verify`, { headers, data: { token } })).ok()).toBe(true)
    expect((await user.request.post(`${origin}/api/v1/onboarding`, { headers, data: { name: "Toko Dibatasi", code: "restricted", qris_payload: qris, provider: "gopay", connection_id: await goPayConnection(user.request, headers), whatsapp: "+6281234567890" } })).status()).toBe(201)
    const accepted = await user.request.post(`${origin}/api/v1/dashboard/transactions`, { headers: { ...headers, "Idempotency-Key": randomBytes(12).toString("hex") }, data: { merchant_code: "restricted", amount: 10000 } })
    expect(accepted.status()).toBe(201)
    const payment = (await accepted.json()).data
    return { origin, context, user, email, payment }
  } catch (error) { await context.close(); throw error }
}

async function inspectUser(page: Page, origin: string, email: string) {
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: origin, httpOnly: true, sameSite: "Lax" }])
  await page.goto("/admin")
  await page.getByRole("link", { name: "Pengguna dan pembatasan akun", exact: true }).click()
  await page.getByLabel("Cari Pengguna", { exact: true }).fill(email)
  await page.getByRole("button", { name: "Cari", exact: true }).click()
  await page.getByRole("button", { name: `Periksa ${email}`, exact: true }).click()
}

test("Admin recovers one restriction after a lost response and reload without duplicating the action", async ({ page, request, browser }) => {
  const { origin, context, email } = await restrictionUser(browser, request)
  try {
    await inspectUser(page, origin, email)
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi tidak diblokir")
    await page.getByRole("button", { name: "Blokir transaksi", exact: true }).click()
    await page.getByRole("button", { name: "Ya, lanjutkan", exact: true }).click()
    await expect(page.getByRole("alertdialog")).toHaveCount(0)
    await expect(page.getByLabel("Alasan internal", { exact: true })).toHaveAttribute("aria-invalid", "true")
    await page.getByLabel("Alasan internal", { exact: true }).fill("Catatan privat untuk pembatasan")
    const block = page.getByRole("button", { name: "Blokir transaksi", exact: true })
    await block.click()
    await page.getByRole("button", { name: "Batal", exact: true }).click()
    await expect(block).toBeFocused()
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi tidak diblokir")
    const keys: string[] = []
    await page.route("**/api/v1/admin/users/*/restrictions", async route => {
      keys.push(route.request().headers()["idempotency-key"])
      if (keys.length === 1) { await route.fetch(); await route.abort("failed") }
      else await route.continue()
    })
    await page.getByRole("button", { name: "Blokir transaksi", exact: true }).click()
    await page.getByRole("button", { name: "Ya, lanjutkan", exact: true }).click()
    await expect(page.getByRole("alert")).toContainText("key yang sama")
    await page.reload()
    await page.getByRole("button", { name: "Ulangi tindakan yang sama", exact: true }).click()
    await expect(page.getByTestId("restriction-result")).toContainText("Blokir transaksi")
    expect(keys).toHaveLength(2)
    expect(keys[0]).toBe(keys[1])
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi diblokir")
    await page.getByRole("button", { name: "Riwayat pembatasan", exact: true }).click()
    await expect(page.getByTestId("restriction-history").locator("li")).toHaveCount(1)
  } finally { await context.close() }
})

test("Account restriction controls are accessible and fit a mobile viewport", async ({ page, request, browser }, info) => {
  test.setTimeout(90000)
  const { origin, context, user, email } = await restrictionUser(browser, request)
  try {
    await inspectUser(page, origin, email)
    for (const width of [390, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      for (const theme of ["terang", "gelap"]) {
        await page.getByRole("button", { name: `Tema ${theme}`, exact: true }).click()
        await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
        expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze()).violations).toEqual([])
        await expect(page.getByLabel("Alasan internal", { exact: true })).toBeVisible()
        await page.screenshot({ path: info.outputPath(`detail-pengguna-${width}-${theme}.png`), fullPage: true })
      }
    }
    await page.setViewportSize({ width: 1440, height: 900 })
    const id = (await (await user.request.get(`${origin}/api/v1/auth/me`)).json()).data.id
    await expect(page.getByText(`ID: ${id}`, { exact: false })).not.toBeVisible()
    await page.getByRole("button", { name: "Identitas Pengguna", exact: true }).click()
    await expect(page.getByText(`ID: ${id}`, { exact: false })).toBeVisible()
    await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
    await expect(page.getByText("Belum ada tindakan pembatasan", { exact: true })).not.toBeVisible()
    await page.getByRole("button", { name: "Riwayat pembatasan", exact: true }).click()
    await expect(page.getByText("Belum ada tindakan pembatasan", { exact: true })).toBeVisible()
    await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
    await page.goBack()
    await expect(page.getByLabel("Cari Pengguna", { exact: true })).toHaveValue(email)
    await expect(page.getByRole("region", { name: "Hasil pencarian", exact: true })).toContainText(email)
    await page.goForward()
    await expect(page.getByLabel("Alasan internal", { exact: true })).toBeVisible()
    await page.getByRole("link", { name: "Berikan Kredit kepada Pengguna", exact: true }).click()
    await expect(page.getByTestId("recipient-balance")).toHaveText("1.000 Kredit")
    await expect(page.getByText(`Penerima: ${email}`, { exact: true })).toBeVisible()
    await page.getByRole("link", { name: "Kembali ke Pengguna", exact: true }).click()
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi tidak diblokir")
    await expect(page.getByLabel("Cari Pengguna", { exact: true })).toHaveCount(0)
    await page.getByRole("button", { name: "Kembali ke pencarian Pengguna", exact: true }).click()
    await expect(page.getByLabel("Cari Pengguna", { exact: true })).toHaveValue(email)
    await expect(page.getByRole("region", { name: "Hasil pencarian", exact: true })).toContainText(email)
    expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
    await page.setViewportSize({ width: 390, height: 844 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
    await page.screenshot({ path: info.outputPath("account-restrictions-mobile.png"), fullPage: true })
  } finally { await context.close() }
})

test("Independent Admin restrictions reject user access until new login, preserving payment history and notifications", async ({ page, request, browser }) => {
  const { origin, context, user, email, payment } = await restrictionUser(browser, request)
  try {
    await user.goto(`${origin}/transaksi/baru`)
    await inspectUser(page, origin, email)
    await page.getByLabel("Alasan internal", { exact: true }).fill("Blokir privat")
    await page.getByRole("button", { name: "Blokir transaksi", exact: true }).click()
    await page.getByRole("button", { name: "Ya, lanjutkan", exact: true }).click()
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi diblokir")
    // This page loaded before the block; its enabled form cannot bypass Go.
    await user.getByLabel("Nominal pokok (Rp)", { exact: true }).fill("10000")
    await user.getByRole("button", { name: "Buat pembayaran", exact: true }).click()
    await expect(user.getByRole("alert")).toContainText("diblokir")
    await user.goto(`${origin}/dashboard`)
    await expect(user.getByTestId("credit-balance")).toHaveText("1.000 Kredit")
    await user.goto(payment.payment_url)
    await expect(user.getByText("Toko Dibatasi", { exact: true }).first()).toBeVisible()
    await page.getByLabel("Alasan internal", { exact: true }).fill("Pemeriksaan akses privat")
    await page.getByRole("button", { name: "Bekukan akses akun", exact: true }).click()
    await page.getByRole("button", { name: "Ya, lanjutkan", exact: true }).click()
    await expect(page.getByTestId("restriction-state")).toContainText("Akses dibekukan")
    await user.goto(`${origin}/dashboard`)
    await expect(user).toHaveURL(/\/masuk$/)
    await user.getByLabel("Email", { exact: true }).fill(email)
    await user.getByLabel("Password", { exact: true }).fill(password)
    await user.getByRole("button", { name: "Masuk", exact: true }).click()
    await expect(user.getByRole("alert")).toContainText("dibekukan")
    await page.getByLabel("Alasan internal", { exact: true }).fill("Buka akses, blokir tetap berlaku")
    await page.getByRole("button", { name: "Buka pembekuan akses", exact: true }).click()
    await page.getByRole("button", { name: "Ya, lanjutkan", exact: true }).click()
    await expect(page.getByTestId("restriction-state")).toContainText("Akses aktif")
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi diblokir")
    await user.goto(`${origin}/dashboard`)
    await expect(user).toHaveURL(/\/masuk$/) // Old session was not resurrected.
    await user.getByLabel("Email", { exact: true }).fill(email)
    await user.getByLabel("Password", { exact: true }).fill(password)
    await user.getByRole("button", { name: "Masuk", exact: true }).click()
    await expect(user).toHaveURL(/\/dashboard$/)
    await user.goto(`${origin}/notifikasi`)
    await expect(user.getByRole("heading", { name: "Akses akun dibekukan", exact: true })).toHaveCount(1)
    await expect(user.getByRole("heading", { name: "Pembekuan akses akun dibuka", exact: true })).toHaveCount(1)
    expect(await user.content()).not.toContain("Pemeriksaan akses privat")
    await page.getByLabel("Alasan internal", { exact: true }).fill("Pulihkan transaksi")
    await page.getByRole("button", { name: "Buka blokir transaksi", exact: true }).click()
    await page.getByRole("button", { name: "Ya, lanjutkan", exact: true }).click()
    await expect(page.getByTestId("restriction-state")).toContainText("Transaksi tidak diblokir")
    await user.goto(`${origin}/transaksi/baru`)
    await user.getByLabel("Nominal pokok (Rp)", { exact: true }).fill("10000")
    await user.getByRole("button", { name: "Buat pembayaran", exact: true }).click()
    await expect(user).toHaveURL(/\/transaksi\//)
    await page.getByRole("button", { name: "Riwayat pembatasan", exact: true }).click()
    await expect(page.getByTestId("restriction-history").locator("li")).toHaveCount(4)
  } finally { await context.close() }
})
