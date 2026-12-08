import { goPayConnection } from "./helpers/gopay"
import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import { mkdirSync } from "node:fs"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })

test("minimal user dashboard prioritizes five payments and centralizes Kredit history", async ({ page, request }, info) => {
  test.setTimeout(240000)
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email fixture")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `minimal.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Harian", code: "harian", provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })).status()).toBe(201)
  const directory = process.env.UX_EVIDENCE_ROOT ? `${process.env.UX_EVIDENCE_ROOT}/user` : process.env.UI_EVIDENCE_PHASE ? `../docs/evidence/31/${process.env.UI_EVIDENCE_PHASE}` : info.outputPath("visual")
  mkdirSync(directory, { recursive: true })
  async function capture(name: string) {
    await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
    await page.screenshot({ path: `${directory}/${name}.png`, fullPage: true })
  }
  await page.goto("/dashboard")
  await expect(page.getByText("Belum ada pembayaran pelanggan", { exact: true })).toBeVisible()
  await page.setViewportSize({ width: 360, height: 1000 })
  await capture("ringkasan-kosong-360")
  let id = ""
  for (let i = 0; i < 12; i++) {
    const response = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "harian", amount: 1000 + i, reference_id: `pesanan-${i}` } })
    expect(response.status()).toBe(201)
    id = (await response.json()).data.id
  }
  // Persist before/after evidence outside Playwright's per-run cleanup. Fixtures
  // contain synthetic data only, no tokens or once-visible secrets on these pages.
  for (const [name, url] of [["ringkasan", "/dashboard"], ["transaksi", "/transaksi"], ["detail", `/transaksi/${id}`], ["merchant", "/merchant"], ["kredit", "/kredit"], ["koneksi", "/koneksi"], ["api-key", "/api-key"], ["notifikasi", "/notifikasi"], ["akun", "/akun"], ["buat-pembayaran", "/transaksi/baru"]]) {
    await page.goto(url)
    if (name === "transaksi") await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(10)
    for (const width of [360, 768, 1440]) {
      await page.setViewportSize({ width, height: 1000 })
      await capture(`${name}-${width}`)
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      if (name === "transaksi") {
        const cell = page.getByRole("table", { name: "Daftar transaksi" }).locator("td").first()
        const availableWidth = await page.locator(".record-table").first().evaluate(element => element.getBoundingClientRect().width)
        await expect(cell).toHaveCSS("padding-top", availableWidth < 640 ? "0px" : "12px")
      }
      if (name === "kredit") {
        await expect(page.locator('[data-slot="tabs"]')).toHaveCSS("flex-direction", "column")
        expect(await page.getByRole("tabpanel").evaluate(element => element.getBoundingClientRect().width)).toBeGreaterThan(width === 360 ? 280 : 600)
      }
       for (const theme of ["Tema terang", "Tema gelap"]) {
        await page.getByRole("button", { name: theme, exact: true }).click()
        await page.evaluate(async () => { await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
         expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
         await capture(`${name}-${theme === "Tema terang" ? "terang" : "gelap"}-${width}`)
      }
      await page.getByRole("button", { name: "Tema terang", exact: true }).click()
    }
  }
  await page.goto("/dashboard")
  const recent = page.getByRole("region", { name: "Pembayaran terbaru", exact: true })
  await expect(recent.getByRole("table", { name: "Daftar transaksi" }).getByRole("row")).toHaveCount(6)
  await expect(page.getByTestId("credit-history")).toHaveCount(0)
  await expect(page.getByText("Merchant Anda", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: "Buat pembayaran", exact: true })).toBeVisible()
  await recent.getByRole("link", { name: /^Detail transaksi / }).first().click()
  await page.getByRole("link", { name: "Kembali ke ringkasan", exact: true }).click()
  await expect(page).toHaveURL(/\/dashboard$/)
  await recent.getByRole("link", { name: "Lihat semua", exact: true }).click()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(10)
  await page.goto("/dashboard")
  await page.getByRole("link", { name: "Lihat riwayat Kredit", exact: true }).click()
  await expect(page).toHaveURL(/\/kredit#riwayat$/)
  await expect(page.getByTestId("credit-history")).toContainText("+1.000 Kredit")
  await expect(page.getByRole("tab", { name: "Mutasi Kredit", exact: true })).toHaveAttribute("aria-selected", "true")
  for (const width of [360, 768, 1440]) { await page.setViewportSize({ width, height: 1000 }); await capture(`kredit-mutasi-${width}`) }
  await page.getByRole("tab", { name: "Beli Kredit", exact: true }).click()
  await page.getByRole("button", { name: "Rp25.000", exact: true }).click()
  await expect(page.getByLabel("Nominal pokok (Rp)", { exact: true })).toHaveValue("25000")
  await page.getByRole("tab", { name: "Riwayat pembelian", exact: true }).click()
  await page.goBack()
  await expect(page.getByLabel("Nominal pokok (Rp)", { exact: true })).toHaveValue("25000")
  await page.reload()
  await expect(page.getByLabel("Nominal pokok (Rp)", { exact: true })).toHaveValue("25000")
  await page.goto("/kredit#tidak-dikenal")
  await expect(page.getByRole("tab", { name: "Beli Kredit", exact: true })).toHaveAttribute("aria-selected", "true")
  // The SSR ledger is visible before hydration restores the purchase intent.
  // Audit the enabled button after its opacity transition, not a transient frame.
  const purchase = page.getByRole("button", { name: "Buat pembelian Kredit", exact: true })
  await expect(purchase).toBeEnabled()
  await expect(purchase).toHaveCSS("opacity", "1")
  await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  await page.goto("/dashboard")
  await page.route("**/api/v1/dashboard", route => route.fulfill({ status: 503, json: { error: { message: "Ringkasan sementara tidak tersedia." } } }))
  await page.getByRole("button", { name: "Perbarui dashboard", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Ringkasan sementara tidak tersedia.")
  await page.setViewportSize({ width: 360, height: 1000 })
  await capture("ringkasan-error-360")
  await page.unroute("**/api/v1/dashboard")
  await page.getByRole("button", { name: "Coba muat dashboard lagi", exact: true }).click()
  await expect(recent.getByRole("table", { name: "Daftar transaksi" }).getByRole("row")).toHaveCount(6)
})
