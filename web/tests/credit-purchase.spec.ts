import { createHash, randomBytes } from "node:crypto"
import { mkdirSync } from "node:fs"
import { totp } from "./helpers/totp.mjs"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })
const staticQRIS = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"

test("Admin configures Merchant Atlas and a user buys principal-only Kredit with one notification", async ({ page, request, browser }, info) => {
  test.skip(!process.env.TEST_ADMIN_SECRET || !process.env.TEST_PROVIDER_URL, "Requires disposable Admin and controlled provider stack")
  test.setTimeout(90000)
  await page.goto("/admin/masuk")
  await page.getByLabel("Token Admin", { exact: true }).fill(process.env.ADMIN_TOKEN!)
  // The ordinary Admin smoke consumes the current counter. A fresh next-step
  // authenticator code is in the accepted skew window, without waiting 30s.
  await page.getByLabel("Kode TOTP", { exact: true }).fill(totp(process.env.TEST_ADMIN_SECRET!, 1))
  await page.getByRole("button", { name: "Masuk Admin", exact: true }).click()
  await expect(page).toHaveURL(/\/admin$/)
  await page.getByRole("link", { name: "Konfigurasi Merchant Atlas", exact: true }).click()
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Merchant Atlas")
  await page.getByLabel("QRIS statis (teks)", { exact: true }).fill(staticQRIS)
  await page.getByLabel("Minimum Kode unik", { exact: true }).fill("7")
  await page.getByLabel("Maksimum Kode unik", { exact: true }).fill("999")
  await page.getByLabel("WhatsApp bantuan Atlas", { exact: true }).fill("+6289876543210")
  const existing = (await (await page.request.get("/api/v1/admin/atlas-merchant")).json()).data
  await page.getByText("Token ShopeePay lama (opsi transisi)", { exact: true }).click()
  if (!existing) await page.getByLabel("Token ShopeePay", { exact: true }).fill("synthetic-platform-token")
  await page.getByLabel("Alasan perubahan", { exact: true }).fill("Menyiapkan pembelian Kredit")
  await page.getByRole("button", { name: "Simpan Merchant Atlas", exact: true }).click()
  await expect(page.getByRole("status")).toContainText("Merchant Atlas tersimpan")
  await page.reload()
  await page.getByText("Token ShopeePay lama (opsi transisi)", { exact: true }).click()
  await expect(page.getByLabel("Token ShopeePay", { exact: true })).toBeVisible()
  await expect(page.getByLabel("Token ShopeePay", { exact: true })).toHaveValue("")
  expect(await page.content()).not.toContain("synthetic-platform-token")
  const atlas = (await (await page.request.get("/api/v1/admin/atlas-merchant")).json()).data
  const userContext = await browser.newContext()
  const user = await userContext.newPage()
  try {
    const origin = process.env.TEST_ORIGIN!
    const headers = { Origin: origin }
    const email = `credit.${randomBytes(8).toString("hex")}@example.test`
    expect((await user.request.post(`${origin}/api/v1/auth/register`, { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
    const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
    const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(origin))).searchParams.get("token")
    expect((await user.request.post(`${origin}/api/v1/auth/verify`, { headers, data: { token } })).ok()).toBe(true)
    expect((await user.request.post(`${origin}/api/v1/onboarding`, { headers, data: { name: "Toko Pengguna", code: "user", qris_payload: staticQRIS, provider: "shopeepay", provider_token: "synthetic-user-token", whatsapp: "+6281234567890" } })).status()).toBe(201)
    await user.goto(`${origin}/dashboard`)
    await user.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Kredit", exact: true }).click()
    await user.getByLabel("Nominal pokok (Rp)", { exact: true }).fill("10001")
    await user.getByRole("button", { name: "Buat pembelian Kredit", exact: true }).click()
    await expect(user.getByRole("alert").filter({ hasText: "Pembelian belum dipastikan" })).toContainText("kelipatan")
    await user.getByLabel("Nominal pokok (Rp)", { exact: true }).fill("50000")
    const keys: string[] = []
    await user.route("**/api/v1/dashboard/credit-purchases", async route => {
      if (route.request().method() !== "POST") return route.continue()
      keys.push(route.request().headers()["idempotency-key"])
      if (keys.length === 1) { await route.fetch(); await route.abort("failed") }
      else await route.continue()
    })
    await user.getByRole("button", { name: "Buat pembelian Kredit", exact: true }).click()
    await expect(user.getByRole("alert")).toContainText("pembelian yang sama")
    await user.getByRole("tab", { name: "Riwayat pembelian", exact: true }).click()
    await expect(user.getByRole("heading", { name: "Riwayat pembelian Kredit", exact: true })).toBeVisible()
    await user.getByRole("tab", { name: "Mutasi Kredit", exact: true }).click()
    await user.getByRole("tab", { name: "Beli Kredit", exact: true }).click()
    await expect(user.getByLabel("Nominal pokok (Rp)", { exact: true })).toHaveValue("50000")
    await user.reload()
    await expect(user.getByLabel("Nominal pokok (Rp)", { exact: true })).toBeDisabled()
    await user.getByRole("button", { name: "Buat pembelian Kredit", exact: true }).click()
    await expect(user).toHaveURL(/\/transaksi\/[A-Z2-7]+$/)
    expect(keys).toHaveLength(2)
    expect(keys[0]).toBe(keys[1])
    await user.getByRole("button", { name: "Rincian pembayaran", exact: true }).click()
    await expect(user.getByText("Biaya layanan Atlas: 0 Kredit.", { exact: false })).toBeVisible()
    const url = await user.getByLabel("Tautan pembayaran tersimpan").inputValue()
    const id = user.url().split("/").pop()!
    const payment = (await (await user.request.get(`${origin}/api/v1/dashboard/transactions/${id}`)).json()).data
    await user.goto(url)
    await expect(user.getByRole("navigation")).toHaveCount(0)
    await user.getByRole("button", { name: "Butuh bantuan" }).click()
    await expect(user.getByRole("link", { name: "Hubungi Atlas via WhatsApp", exact: true })).toHaveAttribute("href", "https://wa.me/6289876543210")
    await expect(user.getByRole("link", { name: "Hubungi Merchant via WhatsApp", exact: true })).toHaveCount(0)
    await expect(user.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
    await expect(user.getByText("Rp50.007", { exact: true })).toBeVisible()
    const axe = await new AxeBuilder({ page: user }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()
    expect(axe.violations).toEqual([])
    await user.getByRole("button", { name: "Butuh bantuan" }).click()
    for (const width of [360, 1440]) {
      await user.setViewportSize({ width, height: 900 })
      await user.screenshot({ path: info.outputPath(`credit-pending-${width}.png`), fullPage: true })
    }
    await page.goto(url) // The still-authenticated Admin also gets only the checkout shell.
    await expect(page.getByRole("navigation")).toHaveCount(0)
    const recordID = `atlas-${randomBytes(12).toString("hex")}`
    expect((await request.post(`${process.env.TEST_PROVIDER_URL}/records`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: {
      provider: "shopeepay", connection_id: atlas.connection.id, id: recordID, source_merchant_id: "synthetic-platform", outlet_id: "synthetic-outlet", outlet_name: "Merchant Atlas",
      amount: 50007, currency: "IDR", amount_basis: "gross", status: "success", raw_status: "synthetic_success", received_at: payment.created_at,
      raw_time: payment.created_at, time_meaning: "provider_received", time_precision: "1us",
      provenance: { kind: "synthetic", reference: "browser-ticket-19", body_sha256: createHash("sha256").update("controlled Atlas purchase, not live Shopee").digest("hex") },
    } })).ok()).toBe(true)
    await expect(user.getByText("Pembayaran berhasil dikonfirmasi.", { exact: true })).toBeVisible({ timeout: 25000 })
    await expect(user.getByText("50.000 Kredit ditambahkan", { exact: false })).toBeVisible()
    for (const width of [360, 1440]) {
      await user.setViewportSize({ width, height: 900 })
      await user.screenshot({ path: info.outputPath(`credit-success-${width}.png`), fullPage: true })
    }
    await user.reload()
    await expect(user.getByRole("img", { name: "QRIS pembayaran" })).toHaveCount(0)
    await user.goto(`${origin}/dashboard`)
    await expect(user.getByTestId("credit-balance")).toHaveText("51.000 Kredit")
    await user.getByRole("link", { name: "Lihat riwayat Kredit", exact: true }).click()
    await expect(user.getByTestId("credit-history").getByText("Pembelian Kredit", { exact: true })).toHaveCount(1)
    await user.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Kredit", exact: true }).click()
    await user.getByRole("tab", { name: "Riwayat pembelian", exact: true }).click()
    await expect(user.getByTestId("purchase-history").getByText("Pembayaran berhasil", { exact: false })).toBeVisible()
    if (process.env.UX_EVIDENCE_ROOT) {
      const directory = `${process.env.UX_EVIDENCE_ROOT}/purchases`
      mkdirSync(directory, { recursive: true })
      for (const width of [360, 768, 1440]) {
        await user.setViewportSize({ width, height: 900 })
        await user.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
        expect(await user.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
        expect((await new AxeBuilder({ page: user }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
        await user.screenshot({ path: `${directory}/riwayat-${width}.png`, fullPage: true })
      }
    }
    await user.getByTestId("purchase-history").getByRole("link", { name: /^Detail pembelian / }).first().click()
    await user.getByRole("link", { name: "Kembali ke Kredit", exact: true }).click()
    await expect(user).toHaveURL(/\/kredit#pembelian$/)
    await user.goto(`${origin}/notifikasi`)
    await expect(user.getByRole("heading", { name: "Pembelian Kredit berhasil", exact: true })).toHaveCount(1)
    await user.screenshot({ path: info.outputPath("credit-purchase-notification.png"), fullPage: true })
  } finally { await userContext.close() }
})
