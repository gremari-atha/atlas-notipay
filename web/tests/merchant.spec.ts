import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })

test("manage shared Merchants, rotate a masked token, and archive without losing dashboard or payment history", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  const email = `merchants.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const messages = await mail.json()
  const link = messages[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token: new URL(link).searchParams.get("token") } })).ok()).toBe(true)
  const payload = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"
  const onboarding = await page.request.post("/api/v1/onboarding", { headers, data: { name: "First shop", code: "first", qris_payload: payload, provider: "shopeepay", provider_token: "fixture-secret-first", whatsapp: "+6281234567890" } })
  const first = (await onboarding.json()).data
  await page.goto("/dashboard")
  await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Merchant", exact: true }).click()
  await expect(page.getByRole("heading", { name: "First shop", exact: true })).toBeVisible()
  await expect(page.getByText("Rentang Kode unik", { exact: true })).not.toBeVisible()
  await expect(page.getByRole("button", { name: "Buat / rotasi secret webhook first", exact: true })).not.toBeVisible()
  await page.getByRole("button", { name: "Tambah Merchant", exact: true }).click()
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Second shop")
  await page.getByLabel("Kode Merchant", { exact: true }).fill("second")
  await page.getByLabel("QRIS statis (teks)", { exact: true }).fill(payload)
  await page.getByLabel("Koneksi provider", { exact: true }).selectOption(first.connection.id)
  await expect(page.getByLabel("Token ShopeePay", { exact: true })).toHaveCount(0)
  await page.getByLabel("WhatsApp", { exact: true }).fill("081399999999")
  await page.getByRole("button", { name: "Simpan Merchant", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Second shop", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Ubah second", exact: true }).click()
  await expect(page.getByLabel("Kode Merchant", { exact: true })).toHaveAttribute("readonly", "")
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Second updated")
  await page.getByRole("button", { name: "Simpan perubahan", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Second updated", exact: true })).toBeVisible()
  const payment = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(12).toString("hex") }, data: { merchant_code: "second", amount: 1000 } })
  const savedPayment = (await payment.json()).data
  await page.reload()
  await page.getByRole("button", { name: "Ubah second", exact: true }).click()
  await expect(page.getByLabel("QRIS statis (teks)", { exact: true })).toBeDisabled()
  await expect(page.getByLabel("Koneksi provider", { exact: true })).toBeDisabled()
  await expect(page.getByLabel("Filter outlet (opsional)", { exact: true })).toBeDisabled()
  await page.getByRole("button", { name: "Batal", exact: true }).click()
  await expect(page.getByRole("button", { name: "Ubah second", exact: true })).toBeFocused()
  await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Koneksi provider", exact: true }).click()
  await expect(page.getByText("first, second", { exact: true })).toBeVisible()
  await expect(page.getByLabel("Token ShopeePay baru", { exact: true })).not.toBeVisible()
  await page.getByRole("button", { name: "Ganti token first, second", exact: true }).click()
  await page.getByLabel("Token ShopeePay baru", { exact: true }).fill("fixture-secret-rotated")
  await page.getByLabel("Konfirmasi akun provider", { exact: true }).fill("AKUN SAMA")
  await page.getByRole("button", { name: "Perbarui token", exact: true }).click()
  await expect(page.getByRole("status")).toContainText("belum membuktikan pemulihan")
  await expect(page.getByLabel("Token ShopeePay baru", { exact: true })).toHaveValue("")
  await page.reload()
  expect(await page.content()).not.toContain("fixture-secret-rotated")
  expect(await page.content()).not.toContain("fixture-secret-first")
  await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Merchant", exact: true }).click()
  for (const code of ["first", "second"]) {
    await page.getByRole("button", { name: `Rincian Merchant ${code}`, exact: true }).click()
    await page.getByRole("button", { name: `Arsipkan ${code}`, exact: true }).click()
    await page.getByRole("button", { name: "Ya, arsipkan", exact: true }).click()
    await expect(page.getByRole("button", { name: `Arsipkan ${code}`, exact: true })).toHaveCount(0)
  }
  await page.getByRole("link", { name: "Dashboard", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Dashboard", exact: true })).toBeVisible()
  await page.goto(`/transaksi/${savedPayment.id}`)
  await page.getByRole("button", { name: "Rincian pembayaran", exact: true }).click()
  await expect(page.getByText("Second updated", { exact: true })).toBeVisible()
  await page.goto("/merchant")
  await page.setViewportSize({ width: 360, height: 900 })
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
})

test("management keeps Merchants and connection choices beyond the first API page accessible", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  test.setTimeout(60000)
  const email = `merchant-pages.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const messages = await mail.json()
  const link = messages[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  await page.request.post("/api/v1/auth/verify", { headers, data: { token: new URL(link).searchParams.get("token") } })
  let latest
  for (let i = 0; i < 101; i++) {
    const response = await page.request.post(i === 0 ? "/api/v1/onboarding" : "/api/v1/dashboard/merchants", { headers, data: {
      name: `Shop ${i}`, code: `shop-${i}`, provider: "shopeepay", provider_token: "fixture-only", whatsapp: "+6281234567890",
      qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50",
    } })
    expect(response.status()).toBe(201)
    latest = (await response.json()).data
  }
  await page.goto("/merchant")
  await expect(page.getByRole("heading", { name: "Shop 100", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Ubah shop-100", exact: true }).click()
  await expect(page.getByLabel("Koneksi provider", { exact: true })).toHaveValue(latest.connection.id)
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Last shop updated")
  await page.getByRole("button", { name: "Simpan perubahan", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Last shop updated", exact: true })).toBeVisible()
  await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Koneksi provider", exact: true }).click()
  await expect(page.getByRole("heading", { name: "ShopeePay · shop-100", exact: true })).toBeVisible()
  const lastConnection = page.locator(`#connection-${latest.connection.id}`)
  await lastConnection.getByRole("button", { name: "Diagnostik koneksi", exact: true }).click()
  await expect(lastConnection).toContainText(latest.connection.id)
})
