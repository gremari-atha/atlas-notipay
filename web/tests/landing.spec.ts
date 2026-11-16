import { expect, test } from "@playwright/test"
import { randomBytes } from "node:crypto"

test.use({ trace: "off" })

test("public policies describe implemented payment processing and external data recipients without production guarantees", async ({ page }) => {
  await page.goto("/privasi")
  const privacy = page.getByRole("main")
  await expect(privacy).not.toContainText("Pemrosesan pembayaran belum tersedia")
  await expect(privacy).toContainText("Worker mengakses ShopeePay")
  await expect(privacy).toContainText("Tujuan webhook yang dikonfigurasi Pengguna menerima event status pembayaran")
  await expect(privacy).toContainText("Log upaya webhook: 30 hari")
  await page.goto("/syarat")
  const terms = page.getByRole("main")
  await expect(terms).not.toContainText("Demo fondasi belum membuka akun atau pembayaran")
  await expect(terms).toContainText("Pengujian live terbatas")
  await expect(terms).toContainText("Atlas tidak menjanjikan SLA")
})

test("landing account actions agree with the server session in SSR and after hydration", async ({ browser }) => {
  const origin = process.env.TEST_ORIGIN!
  for (const javaScriptEnabled of [false, true]) for (const signedIn of [false, true]) {
    const context = await browser.newContext({ javaScriptEnabled })
    if (signedIn) await context.addCookies([{ name: "atlas_session", value: process.env.TEST_CHECKOUT_SESSION!, url: origin }])
    const page = await context.newPage()
    const response = await page.goto(origin)
    expect(response?.headers()["cache-control"]).toContain("no-store")
    const header = page.getByRole("banner")
    const main = page.getByRole("main")
    if (signedIn) {
      await expect(header.getByRole("link", { name: "Dashboard", exact: true })).toHaveAttribute("href", "/dashboard")
      await expect(main.getByRole("link", { name: "Dashboard", exact: true })).toHaveAttribute("href", "/dashboard")
      await expect(page.getByRole("link", { name: /^(Masuk|Daftar)$/ })).toHaveCount(0)
    } else {
      await expect(header.getByRole("link", { name: "Masuk", exact: true })).toBeVisible()
      await expect(main.getByRole("link", { name: "Daftar", exact: true })).toHaveAttribute("href", "/mulai")
    }
    await context.close()
  }
})

test("session refresh distinguishes loading, outages and invalid responses from guests, then recovers", async ({ page }) => {
  await page.context().addCookies([{ name: "atlas_session", value: process.env.TEST_CHECKOUT_SESSION!, url: process.env.TEST_ORIGIN! }])
  await page.goto("/")
  const main = page.getByRole("main")
  await expect(main.getByRole("link", { name: "Dashboard", exact: true })).toBeVisible()
  let release!: () => void
  let refreshing = false
  const delayed = new Promise<void>(resolve => { release = resolve })
  await page.route("**/api/v1/auth/me", async route => { refreshing = true; await delayed; await route.fulfill({ status: 503, json: { error: { code: "database_unavailable" } } }) })
  try {
    // The Dashboard link already exists in SSR; it does not prove that the
    // browser focus listener has mounted. Stop triggering once HTTP is observed.
    await expect.poll(async () => {
      if (!refreshing) await page.evaluate(() => window.dispatchEvent(new Event("focus")))
      return refreshing
    }, { timeout: 5000, intervals: [50, 100, 250] }).toBe(true)
    await expect(main.getByRole("status")).toHaveText("Memeriksa sesi…")
    await expect(page.getByRole("link", { name: /^(Masuk|Daftar|Dashboard)$/ })).toHaveCount(0)
  } finally { release() }
  await expect(main.getByText("Sesi belum dapat diperiksa.", { exact: true })).toBeVisible()
  await page.unroute("**/api/v1/auth/me")
  await page.route("**/api/v1/auth/me", route => route.fulfill({ status: 200, json: { data: { id: "not-an-account" } } }))
  await main.getByRole("button", { name: "Coba periksa sesi", exact: true }).click()
  await expect(main.getByText("Sesi belum dapat diperiksa.", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: /^(Masuk|Daftar|Dashboard)$/ })).toHaveCount(0)
  await page.unroute("**/api/v1/auth/me")
  await main.getByRole("button", { name: "Coba periksa sesi", exact: true }).click()
  await expect(main.getByRole("link", { name: "Dashboard", exact: true })).toBeVisible()
})

test("landing follows verification and setup, login redirects, cross-tab logout and expired sessions", async ({ page, request }) => {
  const origin = process.env.TEST_ORIGIN!
  const email = `navigation.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: origin }
  await page.goto("/")
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  await page.evaluate(() => window.dispatchEvent(new Event("focus")))
  await expect(page.getByRole("main").getByRole("link", { name: "Lanjutkan verifikasi", exact: true })).toHaveAttribute("href", "/verifikasi-email")
  await page.reload()
  await expect(page.getByRole("banner").getByRole("link", { name: "Lanjutkan verifikasi", exact: true })).toBeVisible()
  for (const path of ["/masuk", "/mulai", "/masuk?google_error=google_cancelled"]) {
    await page.goto(path)
    await expect(page).toHaveURL(/\/verifikasi-email$/)
  }
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(origin))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  await page.getByRole("link", { name: "Atlas Notipay — beranda", exact: true }).click()
  await expect(page).toHaveURL(`${origin}/`)
  await expect(page.getByRole("main").getByRole("link", { name: "Lanjutkan penyiapan", exact: true })).toHaveAttribute("href", "/onboarding")
  for (const path of ["/masuk", "/mulai"]) {
    await page.goto(path)
    await expect(page).toHaveURL(/\/onboarding$/)
  }
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Draf tetap di halaman")
  await page.evaluate(() => window.dispatchEvent(new Event("focus")))
  await expect(page.getByLabel("Nama Merchant", { exact: true })).toHaveValue("Draf tetap di halaman")
  await page.getByRole("button", { name: "Keluar", exact: true }).click()
  await expect(page).toHaveURL(/\/masuk$/)
  await page.getByLabel("Email", { exact: true }).fill(email)
  await page.getByLabel("Password", { exact: true }).fill("correct horse battery staple")
  await page.getByRole("button", { name: "Masuk", exact: true }).click()
  await expect(page).toHaveURL(/\/onboarding$/)
  await page.goto("/")
  const otherTab = await page.context().newPage()
  expect((await otherTab.request.post(`${origin}/api/v1/auth/logout`, { headers, data: {} })).ok()).toBe(true)
  await otherTab.close()
  await page.bringToFront()
  await page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")))
  await expect(page.getByRole("main").getByRole("link", { name: "Daftar", exact: true })).toBeVisible()
  await page.context().addCookies([{ name: "atlas_session", value: "expired-session", url: origin }])
  await page.reload()
  await expect(page.getByRole("banner").getByRole("link", { name: "Masuk", exact: true })).toBeVisible()
  await page.goto("/dashboard")
  await expect(page).toHaveURL(/\/masuk$/)
})

test("Caddy serves the persisted tariff in SSR and routes API errors without HTML fallback", async ({ browser, request }) => {
  const settings = await request.get("/api/v1/public/settings")
  expect(settings.status()).toBe(200)
  const { data } = await settings.json()
  expect(data.rate_percent).toBe(process.env.TEST_RATE_PERCENT ?? "0.500000")
  expect(data.payment_expiry_seconds).toBe(Number(process.env.TEST_EXPIRY_SECONDS ?? 900))

  const noJS = await browser.newContext({ javaScriptEnabled: false })
  const page = await noJS.newPage()
  await page.goto(process.env.TEST_ORIGIN ?? "http://127.0.0.1:8080")
  await expect(page.getByRole("heading", { name: "QRIS Anda. Alur pembayaran lebih tertata." })).toBeVisible()
  await expect(page.getByTestId("current-tariff")).toHaveText(`${data.rate_percent.replace(/0+$/, "").replace(/\.$/, "").replace(".", ",")}%`)
  await noJS.close()

  for (const path of ["/api", "/api/", "/api/not-a-route", "/api/v1/public/settings/unknown"]) {
    const response = await request.get(path)
    expect(response.status()).toBe(404)
    expect(response.headers()["content-type"]).toContain("application/json")
    const { error } = await response.json()
    expect(error.code).toBe("not_found")
    expect(error.request_id).toBeTruthy()
  }
  const logo = await request.get("/logo.svg")
  expect(logo.status()).toBe(200)
  expect(logo.headers()["content-type"]).toContain("image/svg+xml")
})

test("browser hydrates, loads same-origin styles/fonts, and refreshes the tariff through Go", async ({ page }) => {
  const errors: string[] = []
  const badAssets: string[] = []
  page.on("pageerror", error => errors.push(error.message))
  page.on("console", message => { if (message.type() === "error") errors.push(message.text()) })
  page.on("response", response => { if (response.url().includes("/assets/") && response.status() >= 400) badAssets.push(response.url()) })
  await page.goto("/")
  await page.evaluate(() => document.fonts.ready)
  await expect(page.getByTestId("current-tariff")).toBeVisible()
  const tariff = await page.getByTestId("current-tariff").textContent()
  const api = page.waitForResponse(response => response.url().endsWith("/api/v1/public/settings") && response.request().method() === "GET")
  await page.getByRole("button", { name: "Perbarui tarif" }).click()
  expect((await api).status()).toBe(200)
  await expect(page.getByTestId("current-tariff")).toHaveText(tariff!)
  expect(await page.locator("h1").evaluate(element => getComputedStyle(element).fontFamily)).toContain("Montserrat")
  expect(await page.locator("body").evaluate(element => getComputedStyle(element).fontFamily)).toContain("Inter")
  expect(badAssets).toEqual([])
  expect(errors).toEqual([])
})
