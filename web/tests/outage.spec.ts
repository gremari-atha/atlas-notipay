import { expect, test } from "@playwright/test"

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
