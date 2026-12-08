import { goPayConnection, connectGoPayUI } from "./helpers/gopay"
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
  if (!existing) await connectGoPayUI(page, "synthetic-platform", true)
  await page.getByLabel("Alasan perubahan", { exact: true }).fill("Menyiapkan pembelian Kredit")
  await page.getByRole("button", { name: "Simpan Merchant Atlas", exact: true }).click()
  await expect(page.getByRole("status")).toContainText("Merchant Atlas tersimpan")
  await page.reload()
  await expect(page.locator('input[name="provider_token"]')).toHaveCount(0)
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
    expect((await user.request.post(`${origin}/api/v1/onboarding`, { headers, data: { name: "Toko Pengguna", code: "user", qris_payload: staticQRIS, provider: "gopay", connection_id: await goPayConnection(user.request, headers), whatsapp: "+6281234567890" } })).status()).toBe(201)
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
      provider: "gopay", connection_id: atlas.connection.id, id: recordID, source_merchant_id: "synthetic-platform", outlet_id: "synthetic-outlet", outlet_name: "Merchant Atlas",
      amount: 50007, currency: "IDR", amount_basis: "gross", status: "success", raw_status: "synthetic_success", received_at: payment.created_at,
      raw_time: payment.created_at, time_meaning: "provider_received", time_precision: "1us",
      provenance: { kind: "synthetic", reference: "browser-ticket-19", body_sha256: createHash("sha256").update("controlled Atlas purchase, not a live provider").digest("hex") },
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

test("Admin selects an internal connection without login and owner sees shared usage", async ({ page, request, browser }, info) => {
  test.skip(!process.env.TEST_ADMIN_SECRET || !process.env.TEST_PROVIDER_URL, "Requires isolated stack")
  test.setTimeout(90000)
  const origin = process.env.TEST_ORIGIN!
  const headers = { Origin: origin }
  const context = await browser.newContext()
  const owner = await context.newPage()
  try {
    let adminAuthCalls = 0
    await page.route("**/api/v1/admin/provider-auth**", async route => { adminAuthCalls++; await route.continue() })
    const email = `internal.${randomBytes(8).toString("hex")}@example.test`
    expect((await owner.request.post(`${origin}/api/v1/auth/register`, { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
    const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
    const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(origin))).searchParams.get("token")
    expect((await owner.request.post(`${origin}/api/v1/auth/verify`, { headers, data: { token } })).ok()).toBe(true)
    const connectionID = await goPayConnection(owner.request, headers, "synthetic-internal")
    expect((await owner.request.post(`${origin}/api/v1/onboarding`, { headers, data: { name: "Toko Internal", code: "internal", qris_payload: staticQRIS, provider: "gopay", connection_id: connectionID, whatsapp: "+6281234567890" } })).status()).toBe(201)
    await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: origin }])
    await page.goto("/admin/merchant-atlas")
    const existing = (await (await page.request.get("/api/v1/admin/atlas-merchant")).json()).data
    await page.getByRole("button", { name: "Koneksi akun internal", exact: true }).click()
    const search = page.getByLabel("Email akun internal", { exact: true })
    await search.fill(email)
    await search.focus()
    await page.keyboard.press("Enter")
    const me = (await (await owner.request.get(`${origin}/api/v1/auth/me`)).json()).data
    await page.getByLabel("Pilih akun internal", { exact: true }).selectOption(me.id)
    await page.getByLabel("Pilih koneksi GoPay", { exact: true }).selectOption(connectionID)
    await page.getByLabel("Konfirmasi penggunaan koneksi", { exact: true }).selectOption("confirmed")
    // Picking is not persisting; cancel leaves the old source unchanged.
    expect((await (await page.request.get("/api/v1/admin/atlas-merchant")).json()).data).toEqual(existing)
    await page.getByRole("link", { name: "Batalkan perubahan", exact: true }).click()
    await page.getByRole("button", { name: "Koneksi akun internal", exact: true }).click()
    await expect(page.getByLabel("Pilih akun internal", { exact: true })).toHaveCount(0)
    await page.getByLabel("Email akun internal", { exact: true }).fill(email)
    // A failed search can be retried without selecting an account implicitly.
    await page.route("**/api/v1/admin/users?q=*", route => route.abort("failed"))
    await page.getByRole("button", { name: "Cari akun internal", exact: true }).click()
    await expect(page.getByText("Respons belum dipastikan.", { exact: false })).toBeVisible()
    await page.unroute("**/api/v1/admin/users?q=*")
    await page.getByLabel("Email akun internal", { exact: true }).focus()
    await page.keyboard.press("Enter")
    await expect(page.getByLabel("Pilih akun internal", { exact: true })).toHaveValue("")
    await page.getByLabel("Pilih akun internal", { exact: true }).selectOption(me.id)
    await page.getByLabel("Pilih koneksi GoPay", { exact: true }).selectOption(connectionID)
    const confirmation = page.getByLabel("Konfirmasi penggunaan koneksi", { exact: true })
    await confirmation.focus()
    await page.keyboard.press("ArrowDown")
    await expect(confirmation).toHaveValue("confirmed")
    await page.keyboard.press("Tab")
    await expect(page.getByRole("button", { name: "Simpan Merchant Atlas", exact: true })).toBeFocused()
    for (const width of [360, 1440]) {
      await page.setViewportSize({ width, height: 1000 })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      await page.evaluate(() => scrollTo(0, 0))
      await page.screenshot({ path: info.outputPath(`internal-picker-${width}.png`), fullPage: true })
    }
    await page.getByLabel("Alasan perubahan", { exact: true }).fill("Gunakan akun internal pengelola")
    if (!existing) {
      await page.getByLabel("QRIS statis (teks)", { exact: true }).fill(staticQRIS)
      await page.getByLabel("WhatsApp bantuan Atlas", { exact: true }).fill("+6289876543210")
    }
    await page.route("**/api/v1/admin/atlas-merchant", async route => {
      if (route.request().method() !== "PUT") return route.continue()
      await route.fetch()
      await route.abort("failed")
    })
    await page.getByRole("button", { name: "Simpan Merchant Atlas", exact: true }).click()
    await expect(page.getByRole("alert")).toContainText("Muat ulang")
    await page.unroute("**/api/v1/admin/atlas-merchant")
    await page.reload()
    await expect(page.getByText(`Dipakai bersama akun internal: ${email}`, { exact: true })).toBeVisible()
    await expect(page.getByLabel("Nomor akun GoPay Merchant", { exact: true })).toHaveCount(0)
    expect((await (await page.request.get("/api/v1/admin/atlas-merchant")).json()).data.connection.id).toBe(connectionID)
    expect(adminAuthCalls).toBe(0)
    expect((await (await owner.request.get(`${origin}/api/v1/provider-connections`)).json()).data).toHaveLength(1)
    // Only the save response is a display fixture; SSR reads deliberately bypass
    // browser interception. No real provider logout or backend state mutation.
    await page.route("**/api/v1/admin/atlas-merchant", async route => {
      if (route.request().method() !== "PUT") return route.continue()
      const response = await route.fetch()
      const body = await response.json()
      await route.fulfill({ json: { data: { ...body.data, configuration_ready: false, connection: { ...body.data.connection, auth_state: "reauth_required" } } } })
    })
    await page.getByLabel("Alasan perubahan", { exact: true }).fill("Periksa arahan pemulihan sesi")
    await page.getByRole("button", { name: "Simpan Merchant Atlas", exact: true }).click()
    await expect(page.getByText("Koneksi belum siap. Periksa akun internal", { exact: false })).toBeVisible()
    await expect(page.getByLabel("Nomor akun GoPay Merchant", { exact: true })).toHaveCount(0)
    await page.unroute("**/api/v1/admin/atlas-merchant")
    await page.reload()
    for (const width of [360, 1440]) {
      await page.setViewportSize({ width, height: 1000 })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      await page.evaluate(() => scrollTo(0, 0))
      await page.screenshot({ path: info.outputPath(`internal-source-${width}.png`), fullPage: true })
    }
    await owner.goto(`${origin}/koneksi`)
    await expect(owner.getByText("Juga digunakan oleh Merchant Atlas", { exact: true })).toBeVisible()
    const purchase = await owner.request.post(`${origin}/api/v1/dashboard/credit-purchases`, { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { amount: 10000 } })
    expect(purchase.status()).toBe(201)
    const topup = (await purchase.json()).data
    const saleResponse = await owner.request.post(`${origin}/api/v1/dashboard/transactions`, { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "internal", amount: 10000 } })
    expect(saleResponse.status()).toBe(201)
    const sale = (await saleResponse.json()).data
    expect(sale.total).not.toBe(topup.total)
    await page.reload()
    await expect(page.getByRole("button", { name: "Koneksi khusus Atlas", exact: true })).toBeDisabled()
    await expect(page.getByRole("button", { name: "Ganti koneksi internal", exact: true })).toBeDisabled()
    for (const payment of [sale, topup]) {
      expect((await request.post(`${process.env.TEST_PROVIDER_URL}/records`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` }, data: {
        provider: "gopay", connection_id: connectionID, id: `shared-${payment.id}`, source_merchant_id: "synthetic-internal", outlet_id: "synthetic-outlet", outlet_name: "Merchant Atlas",
        amount: Number(payment.total), currency: "IDR", amount_basis: "gross", status: "success", raw_status: "synthetic_success", received_at: payment.created_at,
        raw_time: payment.created_at, time_meaning: "provider_received", time_precision: "1us",
        provenance: { kind: "synthetic", reference: "shared-browser", body_sha256: createHash("sha256").update("controlled shared evidence").digest("hex") },
      } })).ok()).toBe(true)
      await expect.poll(async () => (await (await owner.request.get(`${origin}/api/v1/dashboard/transactions/${payment.id}`)).json()).data.status, { timeout: 25000 }).toBe("success")
    }
    expect((await (await owner.request.get(`${origin}/api/v1/credits`)).json()).data.balance).toBe(10950)
    await page.reload()
    await expect(page.getByRole("button", { name: "Koneksi khusus Atlas", exact: true })).toBeEnabled()
    // Returning to an existing dedicated session also needs no provider login.
    if (existing?.connection_source === "dedicated") {
      await page.getByRole("button", { name: "Koneksi khusus Atlas", exact: true }).click()
      await page.getByRole("button", { name: "Pilih koneksi khusus Atlas yang tersedia", exact: true }).click()
      await page.getByLabel("Koneksi khusus Atlas tersimpan", { exact: true }).selectOption(existing.connection.id)
      await page.getByLabel("Alasan perubahan", { exact: true }).fill("Kembali ke sumber dedicated tersimpan")
      await page.getByRole("button", { name: "Simpan Merchant Atlas", exact: true }).click()
      await expect(page.getByRole("status")).toContainText("Merchant Atlas tersimpan")
      expect(adminAuthCalls).toBe(0)
    }
  } finally { await context.close() }
})
