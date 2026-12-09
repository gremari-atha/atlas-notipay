import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { goPayConnection } from "./helpers/gopay"

// Atlas UI only. Never opens or authenticates a real provider portal.
test.use({ trace: "off", screenshot: "off" })

test("GoPay OTP failure requires a fresh attempt and explicit scope before onboarding", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires disposable email/database fixtures")
  const email = `provider-ui.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const link = (await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token: new URL(link).searchParams.get("token") } })).ok()).toBe(true)
  let starts = 0
  let verifications = 0
  await page.route("**/api/v1/provider-auth**", async route => {
    const req = route.request()
    const body = req.postDataJSON()
    const path = new URL(req.url()).pathname
    const view = { id: "gopay-ui-attempt", provider: "gopay", state: "awaiting_challenge", failure: "" }
    if (path.endsWith("/verify")) {
      expect(body.otp).toBe("654321")
      verifications++
      if (verifications === 1) {
        await route.fulfill({ json: { data: { ...view, state: "failed", failure: "recovery_required", failure_detail: { stage: "merchant_discovery", cause: "unsafe_redirect", http_status: 302 } } } })
      } else {
        await route.fulfill({ json: { data: { ...view, state: "selecting_merchant", merchants: [{ id: "fixture-merchant", name: "GoPay fixture outlet" }] } } })
      }
    } else if (path.endsWith("/select_merchant")) {
      expect(body.merchant_id).toBe("fixture-merchant")
      const id = await goPayConnection(page.request, headers, "fixture-merchant")
      await route.fulfill({ json: { data: { ...view, state: "complete", connection_id: id } } })
    } else {
      starts++
      expect(req.headers()["idempotency-key"]).toBeTruthy()
      expect(body.provider).toBe("gopay")
      expect(body.phone).toBe("081234567890")
      for (const field of ["access_token", "refresh_token", "password", "device_report"]) expect(body[field]).toBeUndefined()
      await route.fulfill({ json: { data: view } })
    }
  })
  await page.goto("/onboarding")
  await expect(page.getByLabel("Provider akun", { exact: true })).toHaveCount(0)
  await expect(page.locator('input[name="provider_token"]')).toHaveCount(0)
  for (let attempt = 0; attempt < 2; attempt++) {
    await page.getByLabel("Nomor akun GoPay Merchant", { exact: true }).fill("081234567890")
    await page.getByRole("button", { name: "Hubungkan akun", exact: true }).click()
    await page.getByLabel("OTP GoPay", { exact: true }).fill("654321")
    await page.getByRole("button", { name: "Verifikasi OTP", exact: true }).click()
    if (attempt === 0) {
      await expect(page.getByText("OTP mungkin sudah digunakan", { exact: false })).toBeVisible()
      await expect(page.getByText("Diagnosis aman: tahap merchant_discovery · sebab unsafe_redirect · HTTP 302", { exact: false })).toBeVisible()
      await expect(page.getByRole("button", { name: "Verifikasi OTP", exact: true })).toHaveCount(0)
      await page.getByRole("button", { name: "Mulai autentikasi baru", exact: true }).click()
    }
  }
  await expect(page.getByRole("button", { name: "Gunakan pilihan", exact: true })).toBeDisabled()
  await page.getByLabel("Pilih merchant/outlet GoPay", { exact: true }).selectOption("fixture-merchant")
  await page.getByRole("button", { name: "Gunakan pilihan", exact: true }).click()
  await expect(page.getByText("Sesi provider tersimpan.", { exact: false })).toBeVisible()
  expect(starts).toBe(2)
  expect(verifications).toBe(2)
  expect(await page.content()).not.toContain("synthetic-access")
  // Reload must recover the persisted connection, not repeat OTP or lose scope.
  await page.reload()
  await page.getByLabel("Koneksi akun yang sudah terhubung", { exact: true }).selectOption({ index: 1 })
  await page.getByLabel("Nama Merchant", { exact: true }).fill("GoPay fixture shop")
  await page.getByLabel("Kode Merchant", { exact: true }).fill("gopay-fixture")
  await page.getByLabel("QRIS statis (teks)", { exact: true }).fill("00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50")
  await page.getByLabel("WhatsApp", { exact: true }).fill("081234567890")
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  await page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true }).click()
  await expect(page).toHaveURL(/\/dashboard$/)
  await page.goto("/merchant")
  await expect(page.getByText("GoPay · Belum diuji", { exact: true })).toBeVisible()
})

test("connection diagnostics explain incomplete feeds without exposing credentials", async ({ page, request }) => {
  test.skip(!process.env.TEST_PROVIDER_URL, "Requires disposable provider worker")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `feed-diagnostic.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const link = (await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token: new URL(link).searchParams.get("token") } })).ok()).toBe(true)
  const connection = await goPayConnection(page.request, headers)
  expect((await page.request.post("/api/v1/onboarding", { headers, data: { name: "Feed diagnostic", code: "feed-diagnostic", provider: "gopay", connection_id: connection, whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })).status()).toBe(201)
  expect((await request.post(`${process.env.TEST_PROVIDER_URL}/diagnostic`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: { connection_id: connection } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "feed-diagnostic", amount: 1000 } })).status()).toBe(201)
  await expect.poll(async () => (await (await page.request.get(`/api/v1/provider-connections/${connection}`)).json()).data.last_failure, { timeout: 25000 }).toBe("incomplete")
  await page.goto("/koneksi")
  await page.getByRole("button", { name: "Detail koneksi", exact: true }).click()
  await expect(page.getByText("Pencarian belum lengkap; hasil parsial tidak dipakai.", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Diagnostik koneksi", exact: true }).click()
  await expect(page.getByText("Diagnostik respons tersanitasi · HTTP 200", { exact: true })).toBeVisible()
  await expect(page.getByText("Struktur respons: transactions = field tidak tersedia", { exact: false })).toBeVisible()
  await expect(page.getByText("(transactions_missing)", { exact: true })).toBeVisible()
  await expect(page.getByText("Halaman kosong sebelum seluruh transaksi terfilter ditemukan", { exact: false })).toBeVisible()
  await expect(page.getByText("(search_empty_before_total)", { exact: true })).toBeVisible()
  expect(await page.content()).not.toContain("synthetic-access")
  for (const width of [360, 1440]) {
    await page.setViewportSize({ width, height: 900 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  }
})
