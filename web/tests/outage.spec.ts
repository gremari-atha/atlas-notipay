import { expect, test } from "@playwright/test"
test.use({ trace: "off" })

test("session outage stays unknown in SSR and does not redirect login or expose private pages", async ({ browser }) => {
  test.setTimeout(90000)
  for (const javaScriptEnabled of [false, true]) {
    const context = await browser.newContext({ javaScriptEnabled })
    await context.addCookies([{ name: "atlas_session", value: process.env.TEST_CHECKOUT_SESSION!, url: process.env.TEST_ORIGIN! }])
    const page = await context.newPage()
    await page.goto(process.env.TEST_ORIGIN!)
    await expect(page.getByRole("main").getByText("Sesi belum dapat diperiksa.", { exact: true })).toBeVisible()
    await expect(page.getByRole("link", { name: /^(Masuk|Daftar|Dashboard)$/ })).toHaveCount(0)
    if (javaScriptEnabled) {
      await page.getByRole("main").getByRole("button", { name: "Coba periksa sesi", exact: true }).click()
      await expect(page.getByRole("main").getByText("Sesi belum dapat diperiksa.", { exact: true })).toBeVisible()
    }
    await page.goto(`${process.env.TEST_ORIGIN}/masuk`)
    await expect(page).toHaveURL(/\/masuk$/)
    await expect(page.getByRole("heading", { name: "Akses akun belum tersedia", exact: true })).toBeVisible()
    await expect(page.getByLabel("Password", { exact: true })).toHaveCount(0)
    await page.goto(`${process.env.TEST_ORIGIN}/dashboard`)
    await expect(page.getByRole("heading", { name: "Akses akun belum tersedia", exact: true })).toBeVisible()
    await expect(page.getByTestId("summary-active")).toHaveCount(0)
    await context.addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
    await page.goto(`${process.env.TEST_ORIGIN}/admin/transaksi`)
    await expect(page.getByRole("heading", { name: "Akses Admin belum tersedia", exact: true })).toBeVisible()
    await expect(page.getByRole("button", { name: "Keluar Admin", exact: true })).toHaveCount(1)
    await context.close()
  }
})

test("checkout service errors keep payment-only actions for guests and signed-in accounts", async ({ page, context }, info) => {
  test.skip(!process.env.TEST_PAYMENT_URL || !process.env.TEST_GRANT_ADMIN_SESSION, "Requires checkout fixtures")
  for (const role of ["guest", "user", "admin"]) {
    await context.clearCookies()
    const cookie = role === "admin" ? process.env.TEST_GRANT_ADMIN_SESSION : role === "user" ? process.env.TEST_CHECKOUT_SESSION : null
    if (cookie) await context.addCookies([{ name: role === "admin" ? "atlas_admin_session" : "atlas_session", value: cookie, url: process.env.TEST_ORIGIN! }])
    await page.goto(process.env.TEST_PAYMENT_URL!)
    await expect(page.getByRole("heading", { name: "Pembayaran belum dapat dimuat", exact: true })).toBeVisible()
    await expect(page.getByRole("navigation")).toHaveCount(0)
    await expect(page.getByRole("link", { name: /beranda|daftar|masuk|dashboard/i })).toHaveCount(0)
    await expect(page.getByRole("link", { name: "Coba lagi", exact: true })).toHaveAttribute("href", "")
    await expect(page.getByRole("img", { name: "QRIS pembayaran" })).toHaveCount(0)
    await expect(page.getByText("Pembayaran tidak terkonfirmasi dalam batas waktu.", { exact: true })).toHaveCount(0)
    if (role === "guest") for (const width of [360, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      await page.screenshot({ path: info.outputPath(`service-error-${width}.png`), fullPage: true })
    }
  }
})

test("database outage keeps liveness separate and never invents a marketing tariff", async ({ page, request, browser }) => {
  const failure = await request.get("/api/v1/public/settings")
  expect(failure.status()).toBe(503)
  expect((await failure.json()).error.code).toBe("database_unavailable")
  expect((await request.get("/api/health/ready")).status()).toBe(503)
  expect((await request.get("/api/health/live")).status()).toBe(200)
  expect((await request.get("/health")).status()).toBe(200)

  const noJS = await browser.newContext({ javaScriptEnabled: false })
  const serverPage = await noJS.newPage()
  await serverPage.goto(process.env.TEST_ORIGIN!)
  await expect(serverPage.getByText("Tarif belum dapat dimuat")).toBeVisible()
  await expect(serverPage.getByTestId("current-tariff")).toHaveCount(0)
  await noJS.close()

  await page.goto("/")
  const retry = page.waitForResponse(response => response.url().endsWith("/api/v1/public/settings"))
  await page.getByRole("button", { name: "Perbarui tarif" }).click()
  expect((await retry).status()).toBe(503)
  await expect(page.getByText("Tarif belum dapat dimuat")).toBeVisible()
  await expect(page.getByTestId("current-tariff")).toHaveCount(0)
})
