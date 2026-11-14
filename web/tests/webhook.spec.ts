import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test("transaction detail retains events without a URL and displays real delivery attempts", async ({ page, request }) => {
  test.setTimeout(60000)
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated fixture stack")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `webhook.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  const merchantResponse = await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Webhook", code: "webhook", provider: "shopeepay", provider_token: "private-webhook-token", whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })
  expect(merchantResponse.status()).toBe(201)
  const merchant = (await merchantResponse.json()).data
  const create = async () => {
    const response = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "webhook", amount: 100 } })
    expect(response.status()).toBe(201)
    return (await response.json()).data
  }
  const noURL = await create()
  await page.goto(`/transaksi/${noURL.id}`)
  await expect(page.getByRole("heading", { name: "Riwayat webhook", exact: true })).toBeVisible()
  await expect(page.getByText("Tidak ada run otomatis: URL belum tersedia saat event dibuat.", { exact: true })).toBeVisible()
  await expect(page.getByText("payment.pending", { exact: true })).toBeVisible()
  await page.goto("/merchant")
  await page.getByRole("button", { name: "Buat / rotasi secret webhook webhook", exact: true }).click()
  const secret = await page.getByLabel("Secret webhook baru webhook", { exact: true }).inputValue()
  expect(secret.length).toBeGreaterThanOrEqual(32)
  await page.reload()
  await expect(page.getByLabel("Secret webhook baru webhook", { exact: true })).toHaveCount(0)
  expect(await page.content()).not.toContain(secret)

  const fixtureID = randomBytes(16).toString("hex")
  const receiver = `${process.env.TEST_WEBHOOK_URL}/receive/${fixtureID}`
  expect((await request.post(`${process.env.TEST_WEBHOOK_URL}/configure`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: { id: fixtureID, secret } })).ok()).toBe(true)
  expect((await page.request.patch(`/api/v1/dashboard/merchants/${merchant.id}`, { headers, data: { webhook_url: receiver } })).ok()).toBe(true)
  const payment = await create()
  await page.goto(`/transaksi/${payment.id}`)
  await expect(page.getByText("Diterima (2xx)", { exact: true })).toBeVisible({ timeout: 25000 })
  await expect(page.getByText("HTTP 503 · http_error", { exact: true })).toBeVisible()
  await expect(page.getByText("HTTP 204 · accepted", { exact: true })).toBeVisible()
  await expect(page.getByText(receiver, { exact: true })).toHaveCount(2)
  await expect(page.getByText(/Versi konfigurasi: /)).toHaveCount(2)
  await page.getByText("Body event asli", { exact: true }).click()
  await expect(page.getByLabel("Body event immutable")).toContainText(payment.id)
  expect(await page.content()).not.toContain(secret)
  const axe = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()
  expect(axe.violations).toEqual([])
  for (const width of [360, 1440]) { await page.setViewportSize({ width, height: 900 }); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true) }
  await page.goto(`/transaksi/${noURL.id}`)
  await expect(page.getByText("Tidak ada run otomatis: URL belum tersedia saat event dibuat.", { exact: true })).toBeVisible()
  await page.route("**/api/v1/dashboard/transactions/*/events", route => route.fulfill({ status: 503, json: { error: { message: "Riwayat sementara tidak tersedia." } } }))
  await page.reload()
  await expect(page.getByRole("alert")).toContainText("Riwayat sementara tidak tersedia.")
  await expect(page.getByText("Tidak ada run otomatis: URL belum tersedia saat event dibuat.", { exact: true })).toHaveCount(0)
})
