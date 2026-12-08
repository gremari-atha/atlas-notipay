import { goPayConnection, connectGoPayUI } from "./helpers/gopay"
import { randomBytes } from "node:crypto"
import { mkdirSync } from "node:fs"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })

test("inbox and bell share read state, repair links, real recovery and visible-tab polling", async ({ page, request }) => {
  test.setTimeout(90000)
  test.skip(!process.env.TEST_PROVIDER_URL, "Requires isolated provider worker")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `notifications.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  const onboarded = await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Inbox", code: "inbox", provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })
  const connection = (await onboarded.json()).data.connection.id
  const failure = async (status: number) => expect((await request.post(`${process.env.TEST_PROVIDER_URL}/failure`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: { connection_id: connection, status } })).ok()).toBe(true)
  await failure(401)
  expect((await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "inbox", amount: 100 } })).status()).toBe(201)
  const base = "/api/v1/dashboard/notifications"
  await expect.poll(async () => (await (await page.request.get(base)).json()).data.unread_count, { timeout: 25000 }).toBe(1)
  await page.clock.install()
  let countReads = 0
  page.on("request", req => { if (new URL(req.url()).pathname === `${base}/unread-count`) countReads++ })
  await page.goto("/dashboard")
  const bell = page.getByRole("link", { name: "Notifikasi: 1 belum dibaca", exact: true })
  await expect(bell).toBeVisible()
  await expect(page.getByRole("alert").filter({ hasText: "Koneksi perlu perhatian" })).toBeVisible()
  const initial = countReads
  await page.clock.runFor(29000)
  expect(countReads).toBe(initial)
  await page.clock.runFor(1000)
  await expect.poll(() => countReads).toBe(initial + 1)
  await page.evaluate(() => { Object.defineProperty(document, "visibilityState", { configurable: true, value: "hidden" }); document.dispatchEvent(new Event("visibilitychange")) })
  await page.clock.runFor(60000)
  expect(countReads).toBe(initial + 1)
  await page.evaluate(() => { Object.defineProperty(document, "visibilityState", { configurable: true, value: "visible" }); document.dispatchEvent(new Event("visibilitychange")) })
  await expect.poll(() => countReads).toBe(initial + 2)
  await bell.click()
  await expect(page.getByRole("heading", { name: "Notifikasi", exact: true })).toBeVisible()
  await expect(page.getByRole("heading", { name: "Kredensial provider ditolak", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Tandai dibaca", exact: true }).click()
  await expect(page.getByRole("link", { name: "Notifikasi: 0 belum dibaca", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Semua", exact: true }).click()
  const longBody = "Pesan sintetis panjang untuk dibaca lengkap. ".repeat(12)
  await page.route(`**${base}?**`, async route => {
    const response = await route.fetch()
    const body = await response.json()
    if (body.data.items[0]) body.data.items[0].body = longBody
    await route.fulfill({ response, json: body })
  })
  await page.getByRole("button", { name: "Muat ulang inbox", exact: true }).click()
  const full = page.getByRole("button", { name: "Baca pesan lengkap", exact: true })
  await expect(full).toBeVisible()
  await full.focus(); await page.keyboard.press("Enter")
  await page.clock.runFor(1000)
  await expect(page.getByText(longBody, { exact: true })).toBeVisible()
  if (process.env.UX_EVIDENCE_ROOT) {
    const directory = `${process.env.UX_EVIDENCE_ROOT}/inbox`
    mkdirSync(directory, { recursive: true })
    for (const width of [360, 768, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: `${directory}/pesan-${width}.png`, fullPage: true })
    }
  }
  await page.unroute(`**${base}?**`)
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await page.getByRole("button", { name: "Belum dibaca", exact: true }).click()
  await expect(page.getByText("Tidak ada notifikasi belum dibaca", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Semua", exact: true }).click()
  await page.getByRole("link", { name: "Buka objek terkait", exact: true }).click()
  await expect(page).toHaveURL(new RegExp(`/koneksi#connection-${connection}$`))
  await expect(page.getByText("Insiden kredensial masih terbuka", { exact: true })).toBeVisible()
  await failure(200)
  await page.getByRole("button", { name: "Hubungkan ulang akun provider", exact: true }).click()
  await connectGoPayUI(page, "synthetic-account", false, connection)
  await expect(page.getByText("Sesi GoPay tersimpan; belum membuktikan pemulihan koneksi.", { exact: false })).toBeVisible()
  await expect.poll(async () => (await (await page.request.get(base)).json()).data.unread_count, { timeout: 25000 }).toBe(1)
  await page.goto("/notifikasi")
  await expect(page.getByRole("heading", { name: "Koneksi provider pulih", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Tandai semua dibaca", exact: true }).click()
  await expect(page.getByRole("link", { name: "Notifikasi: 0 belum dibaca", exact: true })).toBeVisible()
  await page.reload()
  await expect(page.getByRole("button", { name: "Tandai dibaca", exact: true })).toHaveCount(0)
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  for (const width of [360, 1440]) { await page.setViewportSize({ width, height: 900 }); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true) }
  await page.goto("/")
  const stopped = countReads
  await page.clock.runFor(60000)
  expect(countReads).toBe(stopped)
  await expect(page.getByRole("link", { name: /Notifikasi:/ })).toHaveCount(0)
})

test("inbox paginates retained messages, handles unavailable objects and recovers from fetch errors", async ({ page }) => {
  test.skip(!process.env.TEST_NOTIFICATION_EMAIL, "Requires persistent inbox fixture")
  const base = "/api/v1/dashboard/notifications"
  expect((await page.request.post("/api/v1/auth/login", { headers: { Origin: process.env.TEST_ORIGIN! }, data: { email: process.env.TEST_NOTIFICATION_EMAIL, password: "correct horse battery staple" } })).ok()).toBe(true)
  await page.goto("/notifikasi")
  const list = page.getByRole("list", { name: "Daftar notifikasi", exact: true })
  await expect(list.getByRole("listitem")).toHaveCount(20)
  await expect(page.getByRole("link", { name: "Notifikasi: 23 belum dibaca", exact: true })).toBeVisible()
  await expect(page.getByRole("heading", { name: "Pesan inbox 01", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Berikutnya", exact: true }).click()
  await expect(list.getByRole("listitem")).toHaveCount(3)
  await expect(page.getByRole("button", { name: "Berikutnya", exact: true })).toBeDisabled()
  const missing = list.getByRole("listitem").filter({ has: page.getByRole("heading", { name: "Pesan inbox 23", exact: true }) })
  await expect(missing).toContainText("Objek terkait tidak tersedia atau data diagnostik telah dibersihkan.")
  await expect(missing.getByRole("link")).toHaveCount(0)
  await page.getByRole("button", { name: "Sebelumnya", exact: true }).click()
  await expect(list.getByRole("listitem")).toHaveCount(20)
  await expect(list.getByText("Isi teks biasa <script>tidak dijalankan</script>.", { exact: true })).toHaveCount(20)
  await list.getByRole("button", { name: "Tandai dibaca", exact: true }).first().click()
  await expect(page.getByRole("link", { name: "Notifikasi: 22 belum dibaca", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Belum dibaca", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Pesan inbox 01", exact: true })).toHaveCount(0)
  await page.route(`**${base}?**`, route => route.abort("failed"))
  await page.getByRole("button", { name: "Muat ulang inbox", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Inbox belum dapat dimuat")
  await expect(list).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Notifikasi: jumlah belum tersedia", exact: true })).toBeVisible()
  await page.unroute(`**${base}?**`)
  await page.getByRole("button", { name: "Muat ulang inbox", exact: true }).click()
  await expect(list.getByRole("listitem")).toHaveCount(20)
  await page.getByRole("button", { name: "Tandai semua dibaca", exact: true }).click()
  await expect(page.getByText("Tidak ada notifikasi belum dibaca", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: "Notifikasi: 0 belum dibaca", exact: true })).toBeVisible()
})
