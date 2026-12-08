import { goPayConnection } from "./helpers/gopay"
import { createHash, randomBytes } from "node:crypto"
import { readFileSync } from "node:fs"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { prepareZXingModule, readBarcodes } from "zxing-wasm/reader"

prepareZXingModule({ overrides: { wasmBinary: Uint8Array.from(readFileSync(new URL("../node_modules/zxing-wasm/dist/reader/zxing_reader.wasm", import.meta.url))).buffer } })
test.use({ trace: "off" })

test("checkout has a standalone payment shell for guests", async ({ page }, info) => {
  test.skip(!process.env.TEST_PAYMENT_URL || !process.env.TEST_EXPIRED_PAYMENT_URL, "Requires persisted payment fixtures")
  for (const [state, url] of [["pending", process.env.TEST_PAYMENT_URL!], ["expired", process.env.TEST_EXPIRED_PAYMENT_URL!]]) {
    await page.goto(url)
    if (state === "pending") await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
    else await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toBeVisible()
    for (const width of [360, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      await page.screenshot({ path: info.outputPath(`${state}-${width}.png`), fullPage: true })
    }
  }
  await expect(page.getByRole("navigation")).toHaveCount(0)
  await expect(page.getByRole("link", { name: /Atlas Notipay|Masuk|Mulai|Akun/ })).toHaveCount(0)
  await expect(page.locator("footer")).toHaveCount(0)
})

const staticQRIS = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"

test("payer sees total first and opens payment details and help with the keyboard", async ({ page }) => {
  test.skip(!process.env.TEST_PAYMENT_URL, "Requires persisted payment fixture")
  await page.goto(process.env.TEST_PAYMENT_URL!)
  await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
  await expect(page.getByText("Rp25.001", { exact: true })).toBeVisible()
  await expect(page.getByText("Menunggu pembayaran", { exact: true })).toHaveCount(1)
  await expect(page.getByText("Nominal pokok", { exact: true })).not.toBeVisible()
  const details = page.getByRole("button", { name: "Detail pembayaran" })
  await details.focus()
  await page.keyboard.press("Enter")
  await expect(details).toHaveAttribute("aria-expanded", "true")
  await expect(page.getByText("Nominal pokok", { exact: true })).toBeVisible()
  await expect(page.getByText("Kode unik", { exact: true })).toBeVisible()
  await page.keyboard.press("Enter")
  await expect(details).toBeFocused()
  await expect(page.getByText("Nominal pokok", { exact: true })).not.toBeVisible()
  const help = page.getByRole("button", { name: "Butuh bantuan" })
  await help.focus()
  await page.keyboard.press("Space")
  await expect(help).toHaveAttribute("aria-expanded", "true")
  await expect(page.getByText("Pindai QRIS", { exact: false })).toBeVisible()
  await page.keyboard.press("Tab")
  const contact = page.getByRole("link", { name: "Hubungi Merchant via WhatsApp" })
  await expect(contact).toBeFocused()
  await expect(contact).toHaveAttribute("href", "https://wa.me/6281234567890")
  expect(await page.locator("main").innerText()).not.toMatch(/API|webhook|signature|namespace|callback/)
})

test("checkout loading and connection errors keep the payment shell and let the payer retry", async ({ page, context }, info) => {
  test.skip(!process.env.TEST_PAYMENT_URL || !process.env.TEST_CHECKOUT_SESSION || !process.env.TEST_GRANT_ADMIN_SESSION, "Requires persisted payment and session fixtures")
  const path = `/api/v1/public/payments/${process.env.TEST_PAYMENT_URL!.split("/").pop()}`
  for (const role of ["guest", "user", "admin"]) {
    await context.clearCookies()
    if (role !== "guest") await context.addCookies([{ name: role === "admin" ? "atlas_admin_session" : "atlas_session", value: role === "admin" ? process.env.TEST_GRANT_ADMIN_SESSION! : process.env.TEST_CHECKOUT_SESSION!, url: process.env.TEST_ORIGIN! }])
    let release!: () => void
    const gate = new Promise<void>(resolve => { release = resolve })
    let failing = true
    await page.route(`**${path}`, async route => {
      await gate
      if (failing) await route.abort("failed")
      else await route.continue()
    })
    await page.goto(process.env.TEST_PAYMENT_URL!)
    await expect(page.getByText("Menyiapkan QRIS…", { exact: true })).toBeVisible()
    await expect(page.getByRole("navigation")).toHaveCount(0)
    await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toHaveCount(0)
    release()
    await expect(page.getByRole("alert")).toContainText("Koneksi")
    await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toHaveCount(0)
    if (role === "guest") await page.screenshot({ path: info.outputPath("connection-error.png"), fullPage: true })
    failing = false
    await page.getByRole("button", { name: "Coba lagi", exact: true }).click()
    await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
    await expect(page.getByRole("alert")).toHaveCount(0)
    await page.unroute(`**${path}`)
  }
})

test("payer can retry a QRIS image failure without changing the payment or its deadline", async ({ page }) => {
  test.skip(!process.env.TEST_PAYMENT_URL, "Requires persisted payment fixture")
  let failed = true
  await page.route("**/api/v1/public/payments/*/qris.png*", route => failed ? route.abort("failed") : route.continue())
  await page.goto(process.env.TEST_PAYMENT_URL!)
  await expect(page.getByRole("alert")).toContainText("QRIS belum dapat dimuat")
  await expect(page.getByRole("button", { name: "Butuh bantuan" })).toBeVisible()
  failed = false
  await page.getByRole("button", { name: "Coba muat QRIS", exact: true }).click()
  await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
  await expect.poll(() => page.getByRole("img", { name: "QRIS pembayaran" }).evaluate((image: HTMLImageElement) => image.complete && image.naturalWidth > 0)).toBe(true)
  await expect(page.getByRole("alert")).toHaveCount(0)
  await expect(page).toHaveURL(process.env.TEST_PAYMENT_URL!)
})

test.describe("session-independent checkout", () => {
  test("guests, users and Admin see only payment navigation, including invalid links", async ({ page, context }) => {
    test.skip(!process.env.TEST_PAYMENT_URL || !process.env.TEST_GRANT_ADMIN_SESSION, "Requires payment and login fixtures")
    const dashboardRequests: string[] = []
    page.on("request", request => { if (/\/api\/v1\/(dashboard|auth\/me|admin)/.test(request.url())) dashboardRequests.push(request.url()) })
    for (const role of ["guest", "user", "admin"]) {
      await context.clearCookies()
      if (role === "user") expect((await page.request.post("/api/v1/auth/login", { headers: { Origin: process.env.TEST_ORIGIN! }, data: { email: process.env.TEST_NOTIFICATION_EMAIL, password: "correct horse battery staple" } })).ok()).toBe(true)
      if (role === "admin") await context.addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
      for (const url of [process.env.TEST_PAYMENT_URL!, "/pay/invalid", `/pay/${"Z".repeat(32)}`, "/pay/"]) {
        await page.goto(url)
        if (url === process.env.TEST_PAYMENT_URL) await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
        else await expect(page.getByRole("heading", { name: "Link pembayaran tidak ditemukan", exact: true })).toBeVisible()
        await expect(page.getByRole("navigation")).toHaveCount(0)
        await expect(page.getByRole("link", { name: /beranda|daftar|masuk|dashboard|riwayat transaksi/i })).toHaveCount(0)
        await expect(page.locator("footer")).toHaveCount(0)
      }
    }
    expect(dashboardRequests).toEqual([])
  })
})

test("synthetic provider settlement updates the payer and persists evidence and one service fee after reload", async ({ page, request, browser }) => {
  test.skip(!process.env.TEST_PROVIDER_URL, "Requires isolated synthetic provider worker")
  const email = `settlement.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  const onboarded = await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Settlement", code: "settlement", qris_payload: staticQRIS, provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", unique_code_min: 7, unique_code_max: 7 } })
  const merchant = (await onboarded.json()).data
  const created = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "settlement", amount: 25100, callback_url: `${process.env.TEST_ORIGIN}/callback-fixture?order=settled` } })
  const payment = (await created.json()).data
  const context = await browser.newContext()
  const payer = await context.newPage()
  await payer.route("**/callback-fixture?**", route => route.fulfill({ contentType: "text/html", body: "<h1>Aplikasi Merchant</h1>" }))
  try {
    await payer.goto(payment.payment_url)
    await expect(payer.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
    const id = `0009007199254740993-${randomBytes(4).toString("hex")}`
    const seeded = await request.post(`${process.env.TEST_PROVIDER_URL}/records`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: {
      provider: "gopay", connection_id: merchant.connection.id, id, source_merchant_id: "synthetic-account", outlet_id: "synthetic-outlet", outlet_name: "Toko Settlement",
      amount: 25107, currency: "IDR", amount_basis: "gross", status: "success", raw_status: "synthetic_success", received_at: payment.created_at,
      raw_time: payment.created_at, time_meaning: "provider_received", time_precision: "1us",
      provenance: { kind: "synthetic", reference: "browser-fixture-ticket-09", body_sha256: createHash("sha256").update("synthetic browser evidence, not a live provider").digest("hex") },
    } })
    expect(seeded.ok()).toBe(true)
    await expect(payer.getByText("Pembayaran berhasil dikonfirmasi.", { exact: true })).toBeVisible({ timeout: 25000 })
    await expect(payer.getByRole("img", { name: "QRIS pembayaran" })).toHaveCount(0)
    await payer.reload()
    await expect(payer.getByText("Pembayaran berhasil dikonfirmasi.", { exact: true })).toBeVisible()
    expect(await payer.content()).not.toContain(id) // Provider evidence stays owner-only.
    const projection = (await (await payer.request.get(`${process.env.TEST_ORIGIN}/api/v1/public/payments/${payment.payment_url.split("/").pop()}`)).json()).data
    for (const privateField of ["provider_evidence", "connection", "fee", "metadata"]) expect(projection).not.toHaveProperty(privateField)
    const back = payer.getByRole("link", { name: "Kembali sekarang", exact: true })
    const returned = new URL((await back.getAttribute("href"))!)
    expect(returned.searchParams.get("status")).toBe("success")
    expect(returned.searchParams.get("transaction_id")).toBe(payment.id)
    await back.click()
    await expect(payer.getByRole("heading", { name: "Aplikasi Merchant" })).toBeVisible()
    await page.goto(`/transaksi/${payment.id}`)
    await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
    await page.getByRole("button", { name: "Bukti provider", exact: true }).click()
    await expect(page.getByText(id, { exact: true })).toBeVisible()
    await expect(page.getByText("Bukti uji sintetis — bukan verifikasi provider live", { exact: true })).toBeVisible()
    const fee = process.env.TEST_STAGE === "restarted" ? 220 : 126
    await page.getByRole("dialog").last().getByRole("button", { name: "Tutup dialog", exact: true }).click()
    await page.getByRole("dialog").last().getByRole("button", { name: "Tutup dialog", exact: true }).click()
    await page.getByRole("button", { name: "Rincian pembayaran", exact: true }).click()
    await expect(page.getByText(`Biaya layanan tersimpan: ${fee} Kredit`, { exact: false })).toBeVisible()
    await page.reload()
    await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
    await page.getByRole("button", { name: "Bukti provider", exact: true }).click()
    await expect(page.getByText(id, { exact: true })).toBeVisible()
    await page.goto("/dashboard")
    await expect(page.getByTestId("credit-balance")).toHaveText(process.env.TEST_STAGE === "restarted" ? "780 Kredit" : "874 Kredit")
    await page.getByRole("link", { name: "Lihat riwayat Kredit", exact: true }).click()
    await expect(page.getByTestId("credit-history").getByText("Biaya layanan", { exact: true })).toHaveCount(1)
    await expect(page.getByTestId("credit-history").getByText(`-${fee} Kredit`, { exact: true })).toBeVisible()
    await page.reload()
    await expect(page.getByTestId("credit-history").getByText("Biaya layanan", { exact: true })).toHaveCount(1)
  } finally { await context.close() }
})

test("dashboard retries a lost payment response with one intent and shares a public QRIS", async ({ page, request, browser }, info) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email fixture")
  const email = `payment.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Pembayar", code: "payment", qris_payload: staticQRIS, provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", unique_code_min: 7, unique_code_max: 7 } })).status()).toBe(201)
  await page.goto("/dashboard")
  await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Transaksi", exact: true }).click()
  await page.getByRole("link", { name: "Buat pembayaran", exact: true }).click()
  await page.getByLabel("Nominal pokok (Rp)").fill("25100")
  await page.getByRole("button", { name: "Tambah deskripsi", exact: true }).click()
  await page.getByLabel("Deskripsi publik").fill("Pesanan pembayar")
  const keys: string[] = []
  await page.route("**/api/v1/dashboard/transactions", async route => {
    keys.push(route.request().headers()["idempotency-key"])
    if (keys.length === 1) { await route.fetch(); await route.abort("failed") }
    else await route.continue()
  })
  await page.getByRole("button", { name: "Buat pembayaran", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("pembayaran yang sama")
  await page.reload()
  await expect(page.getByLabel("Nominal pokok (Rp)", { exact: true })).toHaveValue("25100")
  await page.getByRole("button", { name: "Periksa pembayaran yang sama", exact: true }).click()
  await expect(page).toHaveURL(/\/transaksi\/[A-Z2-7]+$/)
  expect(keys).toHaveLength(2)
  expect(keys[0]).toBeTruthy()
  expect(keys[1]).toBe(keys[0])
  await expect(page.getByText("Rp25.107", { exact: true }).filter({ visible: true })).toBeVisible()
  await page.getByRole("button", { name: "Teknis dan integrasi", exact: true }).click()
  await expect(page.getByLabel("Payload QRIS tersimpan")).toHaveValue(/000201010212/)
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  const publicURL = await page.getByLabel("Tautan pembayaran tersimpan").inputValue()
  await expect(page.getByText("Bagikan tautan kepada Pembayar, lalu pantau status di halaman ini. Status diperbarui otomatis.", { exact: true })).toBeVisible()
  await page.evaluate(() => { Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText: async () => { throw new Error("Denied") } } }) })
  await page.getByRole("button", { name: "Salin tautan pembayaran", exact: true }).click()
  await expect(page.getByRole("status").filter({ hasText: "Clipboard belum tersedia" })).toBeVisible()
  await expect(page.getByLabel("Tautan pembayaran tersimpan")).toHaveValue(publicURL)
  const context = await browser.newContext()
  const payer = await context.newPage()
  await payer.goto(publicURL)
  await expect(payer.getByRole("heading", { name: "Toko Pembayar", exact: true })).toBeVisible()
  await expect(payer.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
  await expect(payer.getByText("Rp25.107", { exact: true })).toBeVisible()
  await expect(payer.getByRole("navigation")).toHaveCount(0)
  await expect(payer.getByText("Pesanan pembayar", { exact: true })).not.toBeVisible()
  await payer.getByRole("button", { name: "Detail pembayaran" }).click()
  await expect(payer.getByText("Pesanan pembayar", { exact: true })).toBeVisible()
  await expect(payer.getByText("Rp25.100", { exact: true })).toBeVisible()
  await expect(payer.getByText("Rp7", { exact: true })).toBeVisible()
  await payer.getByRole("button", { name: "Detail pembayaran" }).click()
  await payer.getByRole("button", { name: "Butuh bantuan" }).click()
  await expect(payer.getByRole("link", { name: "Hubungi Merchant via WhatsApp" })).toHaveAttribute("href", /https:\/\/wa.me\/6281234567890/)
  expect(await payer.content()).not.toContain("fixture-payment-secret")
  const axe = await new AxeBuilder({ page: payer }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()
  expect(axe.violations).toEqual([])
  await payer.getByRole("button", { name: "Butuh bantuan" }).click()
  for (const colorScheme of ["light", "dark"] as const) {
    await payer.emulateMedia({ colorScheme })
    // Re-run the bootstrap as there is deliberately no theme-control toolbar on checkout.
    await payer.reload()
    const qr = payer.getByRole("img", { name: "QRIS pembayaran" })
    await expect(qr).toBeVisible()
    for (const width of [360, 1440]) {
      await payer.setViewportSize({ width, height: 900 })
      expect(await payer.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      const decoded = await readBarcodes(await qr.screenshot(), { formats: ["QRCode"] })
      expect(decoded).toHaveLength(1)
      expect(decoded[0].text).toContain("540525107")
      await payer.screenshot({ path: info.outputPath(`qris-${colorScheme}-${width}.png`), fullPage: true })
    }
    expect((await new AxeBuilder({ page: payer }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  }
  await payer.screenshot({ path: info.outputPath("public-payment.png"), fullPage: true })
  await context.close()
})

test("public checkout hides QRIS at server expiry despite stale pending and fetch failures; polling respects visibility and finality", async ({ page }, info) => {
  test.skip(!process.env.TEST_PAYMENT_URL, "Requires persistent payment fixture")
  // Only the browser's status transport is controlled; the SSR page and initial
  // QR image come from the real persisted payment through Caddy.
  const token = process.env.TEST_PAYMENT_URL!.split("/").pop()!
  const path = `/api/v1/public/payments/${token}`
  const response = await page.request.get(path)
  const actual = (await response.json()).data
  let calls = 0
  let failing = false
  let terminal = false
  // Future server anchor removes real SSR transport latency from this precise
  // deadline assertion; the browser wall clock remains deliberately wrong.
  const server = Date.parse(actual.server_now) + 5000
  await page.clock.install({ time: new Date("2040-01-01T00:00:00Z") })
  await page.clock.pauseAt(new Date("2040-01-01T00:00:01Z"))
  await page.route(`**${path}`, async route => {
    calls++
    if (failing) return route.abort("failed")
    await route.fulfill({ json: { data: { ...actual, server_now: new Date(server).toISOString(), expires_at: new Date(server + 25000).toISOString(), checking_ends_at: new Date(server + 145000).toISOString(), status: terminal ? "expired" : "pending", status_version: terminal ? 3 : 1 } } })
  })
  await page.goto(process.env.TEST_PAYMENT_URL!)
  await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
  await expect.poll(() => calls).toBe(1)
  // A wildly wrong browser wall clock must not expire the payment.
  await page.clock.runFor(10000)
  await expect.poll(() => calls).toBe(2)
  await page.evaluate(() => { Object.defineProperty(document, "visibilityState", { configurable: true, value: "hidden" }); document.dispatchEvent(new Event("visibilitychange")) })
  await page.clock.runFor(10000)
  expect(calls).toBe(2)
  failing = true
  await page.evaluate(() => { Object.defineProperty(document, "visibilityState", { configurable: true, value: "visible" }); document.dispatchEvent(new Event("visibilitychange")) })
  await expect.poll(() => calls).toBe(3)
  await expect(page.getByRole("alert")).toContainText("Koneksi")
  await page.clock.runFor(4999)
  await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toBeVisible()
  await page.clock.runFor(1)
  await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toHaveCount(0)
  await expect(page.getByText("Masih memeriksa pembayaran tepat waktu.", { exact: true })).toBeVisible()
  await expect(page.getByRole("region", { name: "Status pembayaran" }).getByRole("status")).toHaveCount(1)
  await page.screenshot({ path: info.outputPath("verifying-network-error.png"), fullPage: true })
  await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toHaveCount(0)
  failing = false; terminal = true
  await page.clock.runFor(10000)
  await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toBeVisible()
  const stopped = calls
  await page.clock.runFor(30000)
  expect(calls).toBe(stopped)
})

test("a real overdue payment reaches an unconfirmed public result without login", async ({ page }) => {
  test.skip(!process.env.TEST_EXPIRED_PAYMENT_URL, "Requires overdue PostgreSQL fixture")
  await page.goto(process.env.TEST_EXPIRED_PAYMENT_URL!)
  await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toBeVisible()
  await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Hubungi Merchant via WhatsApp" })).toBeVisible()
  const token = process.env.TEST_EXPIRED_PAYMENT_URL!.split("/").pop()
  const response = await page.request.get(`/api/v1/public/payments/${token}/qris.png`)
  expect(response.status()).toBe(410)
  const status = await page.request.get(`/api/v1/public/payments/${token}`)
  expect((await status.json()).data.status).toBe("expired")
  expect(await page.content()).not.toContain("uang pasti tidak")
  await expect(page.getByRole("link", { name: "Kembali sekarang" })).toHaveCount(0)
})

test("a persisted final result stays visible for five seconds before an encoded callback", async ({ page }) => {
  test.skip(!process.env.TEST_CALLBACK_PAYMENT_URL, "Requires overdue callback fixture")
  await page.route("**/callback-fixture?**", route => route.fulfill({ contentType: "text/html", body: "<h1>Aplikasi Merchant</h1>" }))
  await page.clock.install({ time: new Date("2040-01-01T00:00:00Z") })
  await page.clock.pauseAt(new Date("2040-01-01T00:00:01Z"))
  await page.goto(process.env.TEST_CALLBACK_PAYMENT_URL!)
  await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toBeVisible()
  const back = page.getByRole("link", { name: "Kembali sekarang", exact: true })
  await expect(back).toBeVisible()
  // Wait for hydration's effect while timers remain paused, then tick exactly.
  await expect(page.getByText("Kembali otomatis dalam 5 detik.", { exact: true })).toBeVisible()
  const href = new URL((await back.getAttribute("href"))!)
  expect(href.searchParams.get("order")).toBe("a&b=+ 界")
  expect(href.searchParams.getAll("tag")).toEqual(["one", "two"])
  expect(href.searchParams.getAll("status")).toEqual(["expired"])
  expect(href.searchParams.getAll("transaction_id")).toEqual([process.env.TEST_CALLBACK_PAYMENT_ID])
  await page.clock.runFor(4000)
  await expect(page).toHaveURL(process.env.TEST_CALLBACK_PAYMENT_URL!)
  await page.clock.runFor(1000)
  await expect(page).toHaveURL(href.toString())
  await expect(page.getByRole("heading", { name: "Aplikasi Merchant" })).toBeVisible()
})

test("payer can return immediately after seeing a persisted final result", async ({ page }) => {
  test.skip(!process.env.TEST_CALLBACK_PAYMENT_URL, "Requires overdue callback fixture")
  await page.route("**/callback-fixture?**", route => route.fulfill({ contentType: "text/html", body: "<h1>Aplikasi Merchant</h1>" }))
  await page.goto(process.env.TEST_CALLBACK_PAYMENT_URL!)
  await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toBeVisible()
  await page.getByRole("link", { name: "Kembali sekarang", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Aplikasi Merchant" })).toBeVisible()
})

test("pending and verifying checkout never redirect even if a stale transport includes a return URL", async ({ page }) => {
  test.skip(!process.env.TEST_PENDING_CALLBACK_PAYMENT_URL, "Requires pending callback fixture")
  const checkout = process.env.TEST_PENDING_CALLBACK_PAYMENT_URL!
  const path = `/api/v1/public/payments/${checkout.split("/").pop()}`
  const actual = (await (await page.request.get(path)).json()).data
  await page.clock.install()
  await page.route(`**${path}`, route => route.fulfill({ json: { data: { ...actual, status: "verifying", status_version: 2, qris_payload: "", return_url: `${process.env.TEST_ORIGIN}/callback-fixture?status=success` } } }))
  await page.goto(checkout)
  await expect(page.getByText("Masih memeriksa pembayaran tepat waktu.", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: "Kembali sekarang" })).toHaveCount(0)
  await page.clock.runFor(10000)
  await expect(page).toHaveURL(checkout)
})
