import { goPayConnection } from "./helpers/gopay"
import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { editMerchant, merchantAction } from "./helpers/merchant-ui"

test.use({ trace: "off", screenshot: "off" })

test("owner repairs webhook URL and secret and safely replays a retained event", async ({ page, request }) => {
  test.setTimeout(90000)
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated fixture stack")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `recovery.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Recovery", code: "recovery", provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })).status()).toBe(201)
  const created = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "recovery", amount: 25100 } })
  expect(created.status()).toBe(201)
  const payment = (await created.json()).data
  const eventsPath = `/api/v1/dashboard/transactions/${payment.id}/events`
  const originalEvent = (await (await page.request.get(eventsPath)).json()).data[0]
  const credits = (await (await page.request.get("/api/v1/credits")).json()).data
  await page.goto(`/transaksi/${payment.id}`)
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByText("Konfigurasi webhook belum lengkap", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Kirim ulang event versi 1", exact: true }).click()
  await expect(page.getByText("Run manual", { exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Kirim ulang event versi 1", exact: true })).toBeDisabled()
  await expect(page.getByText("Run aktif sudah tersedia; tidak membuat run identik tambahan.", { exact: true })).toBeVisible()
  const fixtureID = randomBytes(16).toString("hex")
  const receiver = `${process.env.TEST_WEBHOOK_URL}/receive/${fixtureID}`
  const configure = async (secret: string) => expect((await request.post(`${process.env.TEST_WEBHOOK_URL}/configure`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: { id: fixtureID, secret, fail_first: false } })).ok()).toBe(true)
  await configure("incorrect-secret")
  await page.getByRole("link", { name: "Perbaiki konfigurasi webhook", exact: true }).click()
  await editMerchant(page, "recovery")
  await page.getByLabel("URL webhook (opsional)", { exact: true }).fill(receiver)
  await page.getByRole("button", { name: "Simpan perubahan", exact: true }).click()
  await expect(page.getByRole("button", { name: "Opsi recovery", exact: true })).toBeEnabled()
  await page.goto(`/transaksi/${payment.id}`)
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByText("HTTP 401 · http_error", { exact: true })).toBeVisible({ timeout: 25000 })
  await page.getByRole("link", { name: "Perbaiki konfigurasi webhook", exact: true }).click()
  await merchantAction(page, "recovery", "Kelola secret webhook")
  await page.getByRole("button", { name: "Buat / rotasi secret webhook recovery", exact: true }).click()
  const secret = await page.getByLabel("Secret webhook baru recovery", { exact: true }).inputValue()
  await configure(secret)
  await page.getByRole("button", { name: "Tutup secret", exact: true }).click()
  await page.getByRole("button", { name: "Tutup pengelolaan secret", exact: true }).click()
  await page.goto(`/transaksi/${payment.id}`)
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByText("Diterima (2xx)", { exact: true })).toBeVisible({ timeout: 35000 })
  await expect(page.getByRole("button", { name: "Kirim ulang event versi 1", exact: true })).toBeEnabled()
  // Lose the response after the server committed; retry must keep its key even
  // if the worker has already delivered the new run by the time we retry.
  let lostKey = ""
  await page.route(`${eventsPath}/*/replay`, async route => {
    lostKey = route.request().headers()["idempotency-key"]
    await route.fetch()
    await route.abort("failed")
    await page.unroute(`${eventsPath}/*/replay`)
  })
  await page.getByRole("button", { name: "Kirim ulang event versi 1", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Hasil kirim ulang belum dipastikan")
  // Closing technical details must not discard an unresolved replay intent.
  const integration = page.getByRole("button", { name: "Teknis dan integrasi", exact: true })
  await page.getByRole("dialog").last().getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await expect(page.getByRole("button", { name: "Pastikan hasil kirim ulang versi 1", exact: true })).not.toBeVisible()
  await integration.click()
  await expect(page.getByRole("button", { name: "Pastikan hasil kirim ulang versi 1", exact: true })).toBeVisible()
  // A temporary history outage must not discard the unresolved replay intent.
  await page.route(`**${eventsPath}`, route => route.fulfill({ status: 503, json: { error: { message: "Riwayat pemulihan sementara tidak tersedia." } } }))
  await page.getByRole("button", { name: "Muat ulang riwayat webhook", exact: true }).click()
  await expect(page.getByRole("alert").filter({ hasText: "Riwayat pemulihan sementara tidak tersedia." })).toBeVisible()
  await expect.poll(async () => (await (await page.request.get(eventsPath)).json()).data[0].runs.filter((run: { status: string }) => run.status === "delivered").length).toBe(2)
  await page.unroute(`**${eventsPath}`)
  await page.getByRole("button", { name: "Muat ulang riwayat webhook", exact: true }).click()
  await expect(page.getByRole("button", { name: "Pastikan hasil kirim ulang versi 1", exact: true })).toBeVisible()
  const retry = page.waitForRequest(request => request.url().endsWith("/replay"))
  await page.getByRole("button", { name: "Pastikan hasil kirim ulang versi 1", exact: true }).click()
  expect((await retry).headers()["idempotency-key"]).toBe(lostKey)
  await expect(page.getByRole("alert")).toHaveCount(0)
  await expect(page.getByText("Run manual", { exact: true })).toHaveCount(2)
  const finalEvent = (await (await page.request.get(eventsPath)).json()).data[0]
  expect(finalEvent.id).toBe(originalEvent.id)
  expect(finalEvent.body).toBe(originalEvent.body)
  expect(finalEvent.runs).toHaveLength(2)
  expect((await (await page.request.get("/api/v1/credits")).json()).data).toEqual(credits)
  expect((await (await page.request.get(`/api/v1/dashboard/transactions/${payment.id}`)).json()).data.status).toBe("pending")
  expect(await page.content()).not.toContain(secret)
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  for (const width of [360, 1440]) { await page.setViewportSize({ width, height: 900 }); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true) }
})

test("transaction detail retains events without a URL and displays real delivery attempts", async ({ page, request }) => {
  test.setTimeout(60000)
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated fixture stack")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `webhook.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  const merchantResponse = await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Webhook", code: "webhook", provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })
  expect(merchantResponse.status()).toBe(201)
  const merchant = (await merchantResponse.json()).data
  const create = async () => {
    const response = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "webhook", amount: 100 } })
    expect(response.status()).toBe(201)
    return (await response.json()).data
  }
  const noURL = await create()
  await page.goto(`/transaksi/${noURL.id}`)
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Riwayat webhook", exact: true })).toBeVisible()
  await expect(page.getByText("Tidak ada run otomatis: URL belum tersedia saat event dibuat.", { exact: true })).toBeVisible()
  await expect(page.getByText("payment.pending", { exact: true })).toBeVisible()
  await page.getByRole("link", { name: "Perbaiki konfigurasi webhook", exact: true }).click()
  await merchantAction(page, "webhook", "Kelola secret webhook")
  await page.getByRole("button", { name: "Buat / rotasi secret webhook webhook", exact: true }).click()
  const secret = await page.getByLabel("Secret webhook baru webhook", { exact: true }).inputValue()
  expect(secret.length).toBeGreaterThanOrEqual(32)
  await page.keyboard.press("Escape")
  await expect(page.getByLabel("Secret webhook baru webhook", { exact: true })).toBeVisible()
  expect(await page.evaluate(value => !JSON.stringify([localStorage, sessionStorage]).includes(value), secret)).toBe(true)
  await page.evaluate(() => history.back())
  await expect(page.getByRole("alertdialog")).toContainText("Secret webhook sudah disimpan?")
  await page.getByRole("button", { name: "Tetap di sini", exact: true }).click()
  expect(await page.getByLabel("Secret webhook baru webhook", { exact: true }).inputValue() === secret).toBe(true)
  let beforeUnload = false
  page.once("dialog", async dialog => { beforeUnload = dialog.type() === "beforeunload"; await dialog.dismiss() })
  await page.evaluate(() => location.reload())
  await expect.poll(() => beforeUnload).toBe(true)
  await expect(page.getByLabel("Secret webhook baru webhook", { exact: true })).toBeVisible()
  page.once("dialog", dialog => dialog.accept())
  await page.reload()
  await expect(page.getByLabel("Secret webhook baru webhook", { exact: true })).toHaveCount(0)
  expect(await page.content()).not.toContain(secret)

  const fixtureID = randomBytes(16).toString("hex")
  const receiver = `${process.env.TEST_WEBHOOK_URL}/receive/${fixtureID}`
  expect((await request.post(`${process.env.TEST_WEBHOOK_URL}/configure`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: { id: fixtureID, secret } })).ok()).toBe(true)
  expect((await page.request.patch(`/api/v1/dashboard/merchants/${merchant.id}`, { headers, data: { webhook_url: receiver } })).ok()).toBe(true)
  const payment = await create()
  await page.goto(`/transaksi/${payment.id}`)
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByText("Diterima (2xx)", { exact: true })).toBeVisible({ timeout: 25000 })
  await expect(page.getByText("HTTP 503 · http_error", { exact: true })).toBeVisible()
  await expect(page.getByText("HTTP 204 · accepted", { exact: true })).toBeVisible()
  await expect(page.getByText(receiver, { exact: true })).toHaveCount(2)
  await expect(page.getByText(/Versi konfigurasi: /)).toHaveCount(2)
  await page.getByRole("button", { name: "Body event asli", exact: true }).click()
  await expect(page.getByLabel("Body event immutable")).toContainText(payment.id)
  expect(await page.content()).not.toContain(secret)
  const axe = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()
  expect(axe.violations).toEqual([])
  for (const width of [360, 1440]) { await page.setViewportSize({ width, height: 900 }); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true) }
  await page.goto(`/transaksi/${noURL.id}`)
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByText("Tidak ada run otomatis: URL belum tersedia saat event dibuat.", { exact: true })).toBeVisible()
  await page.route("**/api/v1/dashboard/transactions/*/events", route => route.fulfill({ status: 503, json: { error: { message: "Riwayat sementara tidak tersedia." } } }))
  await page.reload()
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Riwayat sementara tidak tersedia.")
  await expect(page.getByText("Tidak ada run otomatis: URL belum tersedia saat event dibuat.", { exact: true })).not.toBeVisible()
})
