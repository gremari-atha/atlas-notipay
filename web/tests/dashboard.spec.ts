import { goPayConnection } from "./helpers/gopay"
import { createHash, randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })

test("dashboard summarizes real activity and drills into payments, connections and Kredit on mobile and desktop", async ({ page, request }) => {
  test.setTimeout(90000)
  test.skip(!process.env.TEST_PROVIDER_URL, "Requires isolated email/provider fixtures")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `dashboard.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  const onboarded = await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Ringkasan", code: "summary", provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })
  expect(onboarded.status()).toBe(201)
  const merchant = (await onboarded.json()).data
  await page.goto("/dashboard")
  const summary = page.getByRole("region", { name: "Ringkasan seluruh waktu", exact: true })
  await expect(page.getByText("Belum ada pembayaran pelanggan", { exact: true })).toBeVisible()
  await expect(page.getByTestId("summary-active")).toHaveText("0")
  await page.getByRole("button", { name: "Tentang angka ringkasan", exact: true }).click()
  await expect(page.getByTestId("summary-success-amount")).toHaveText("Rp0")
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await expect(page.getByText("Koneksi perlu perhatian", { exact: true })).toHaveCount(0)
  await summary.getByRole("link", { name: "Beli Kredit", exact: true }).click()
  await expect(page).toHaveURL(/\/kredit$/)
  await page.goto("/dashboard")
  await summary.getByRole("link", { name: "Lihat riwayat Kredit", exact: true }).click()
  await expect(page).toHaveURL(/\/kredit#riwayat$/)
  await expect(page.getByRole("heading", { name: "Mutasi Kredit", exact: true })).toBeInViewport()
  expect((await request.post(`${process.env.TEST_PROVIDER_URL}/failure`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: { connection_id: merchant.connection.id, status: 401 } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "summary", amount: 100 } })).status()).toBe(201)
  await expect.poll(async () => (await (await page.request.get("/api/v1/dashboard")).json()).data.summary?.problem_connection_count, { timeout: 25000 }).toBe(1)
  await page.goto("/dashboard")
  await expect(page.getByTestId("summary-active")).toHaveText("1")
  await expect(page.getByTestId("summary-problems")).toHaveText("1")
  expect(await page.getByTestId("summary-problems").evaluate(element => !!(element.compareDocumentPosition(document.querySelector('[data-testid="credit-balance"]')!) & Node.DOCUMENT_POSITION_FOLLOWING))).toBe(true)
  const active = summary.getByRole("link", { name: "Lihat transaksi aktif", exact: true })
  await active.focus()
  await expect(active).toBeFocused()
  await page.keyboard.press("Enter")
  await expect(page).toHaveURL(/\/transaksi\?kind=payment&status=active$/)
  await expect(page.getByLabel("Filter aktif")).toContainText("Pembayaran pelanggan")
  await expect(page.getByLabel("Filter aktif")).toContainText("Aktif (menunggu dan pengecekan)")
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(1)
  await page.getByRole("button", { name: "Reset filter", exact: true }).click()
  await expect(page.getByLabel("Jenis transaksi", { exact: true })).toHaveValue("")
  await expect(page.getByLabel("Status", { exact: true })).toHaveValue("")
  await page.goto("/dashboard")
  await summary.getByRole("link", { name: "Lihat transaksi sukses", exact: true }).click()
  await expect(page.getByLabel("Status", { exact: true })).toHaveValue("success")
  await expect(page.getByText("Tidak ada transaksi sesuai filter", { exact: true })).toBeVisible()
  await page.goto("/dashboard")
  await summary.getByRole("link", { name: "Periksa masalah koneksi", exact: true }).click()
  await expect(page).toHaveURL(/\/koneksi$/)
  await expect(page.getByText("Insiden kredensial masih terbuka", { exact: true })).toBeVisible()
  expect((await page.request.post(`/api/v1/dashboard/merchants/${merchant.id}/archive`, { headers, data: {} })).ok()).toBe(true)
  await page.goto("/dashboard")
  await expect(summary).toContainText("Tidak ada Merchant aktif")
  await expect(page.getByTestId("summary-active")).toHaveText("1")
  for (const width of [360, 1440]) {
    await page.setViewportSize({ width, height: 900 })
    for (const theme of ["Tema terang", "Tema gelap"]) {
      await page.getByRole("button", { name: theme, exact: true }).click()
      await expect(page.locator("html")).toHaveClass(theme === "Tema gelap" ? "dark" : "light")
      // Buttons and badges transition foreground/background independently. Audit
      // the selected theme, not an intermediate interpolated color pair.
      await page.evaluate(async () => {
        await document.fonts.ready
        await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {})))
      })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
    }
  }
  // A failed refresh is not an empty or zero-valued summary; retry reads real data.
  let release!: () => void
  const delayed = new Promise<void>(resolve => { release = resolve })
  await page.route("**/api/v1/dashboard", async route => {
    await delayed
    await route.fulfill({ status: 503, json: { error: { message: "Ringkasan sementara tidak tersedia." } } })
  })
  await page.getByRole("button", { name: "Perbarui dashboard", exact: true }).click()
  await expect(page.getByText("Memuat ringkasan dashboard…", { exact: true })).toBeVisible()
  release()
  await expect(page.getByRole("alert").filter({ hasText: "Ringkasan sementara tidak tersedia." })).toBeVisible()
  await expect(page.getByTestId("summary-active")).toHaveCount(0)
  await page.unroute("**/api/v1/dashboard")
  await page.getByRole("button", { name: "Coba muat dashboard lagi", exact: true }).click()
  await expect(page.getByTestId("summary-active")).toHaveText("1")
})

test("successful principal stays distinct from total and a negative Kredit balance does not hide the dashboard", async ({ page, request }) => {
  test.setTimeout(90000)
  test.skip(!process.env.TEST_PROVIDER_URL, "Requires isolated email/provider fixtures")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `dashboard-negative.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  const onboarded = await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Nominal", code: "principal", unique_code_min: 7, unique_code_max: 999, provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })
  expect(onboarded.status()).toBe(201)
  const merchant = (await onboarded.json()).data
  // Each payment is affordable at creation. Accepted payments do not reserve
  // Kredit, so their later settlements may legitimately leave a negative balance.
  const payments = []
  for (let i = 0; i < 3; i++) {
    const created = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "principal", amount: 100000 } })
    expect(created.status()).toBe(201)
    payments.push((await created.json()).data)
  }
  for (const [index, payment] of payments.entries()) {
    expect((await request.post(`${process.env.TEST_PROVIDER_URL}/records`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: {
      provider: "gopay", connection_id: merchant.connection.id, id: randomBytes(16).toString("hex"), source_merchant_id: "synthetic-account", outlet_id: "synthetic-outlet", outlet_name: "Toko Nominal",
      amount: 100007 + index, currency: "IDR", amount_basis: "gross", status: "success", raw_status: "synthetic_success", received_at: payment.created_at,
      raw_time: payment.created_at, time_meaning: "provider_received", time_precision: "1us",
      provenance: { kind: "synthetic", reference: "browser-ticket-25", body_sha256: createHash("sha256").update("synthetic dashboard evidence, not a live provider").digest("hex") },
    } })).ok()).toBe(true)
    await expect.poll(async () => (await (await page.request.get(`/api/v1/dashboard/transactions/${payment.id}`)).json()).data.status, { timeout: 25000 }).toBe("success")
  }
  await page.goto("/dashboard")
  const summary = page.getByRole("region", { name: "Ringkasan seluruh waktu", exact: true })
  await page.getByRole("button", { name: "Tentang angka ringkasan", exact: true }).click()
  await expect(page.getByTestId("summary-success-amount")).toHaveText("Rp300.000")
  await expect(page.getByRole("dialog")).toContainText("Total pembayaran berhasil termasuk Kode unik: Rp300.024.")
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await expect(summary).toContainText("Kredit perlu diisi")
  await expect(summary).toContainText("Isi Kredit sebelum membuat pembayaran baru. Transaksi aktif dan riwayat tetap tersedia.")
  await expect(page.getByTestId("credit-balance")).toContainText("-")
  await summary.getByRole("link", { name: "Lihat transaksi sukses", exact: true }).click()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(3)
  await page.goto("/dashboard")
  await summary.getByRole("link", { name: "Beli Kredit", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Kredit", exact: true })).toBeVisible()
})
