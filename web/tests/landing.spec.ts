import { expect, test } from "@playwright/test"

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
