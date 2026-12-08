import { totp } from "./helpers/totp.mjs"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

// Enrollment material and login credentials must not enter retained traces.
test.use({ trace: "off" })

test("Admin requires both factors, can inspect audit separately, and logs out", async ({ page, browser }) => {
  test.skip(!process.env.TEST_ADMIN_SECRET, "Requires CLI enrollment in the disposable test stack")
  const origin = process.env.TEST_ORIGIN!
  await page.goto("/admin")
  await expect(page).toHaveURL(/\/admin\/masuk$/)
  await expect(page.getByRole("heading", { name: "Masuk Admin", exact: true })).toBeVisible()
  await page.getByLabel("Token Admin", { exact: true }).fill("wrong-fixture-token")
  await page.getByLabel("Kode TOTP", { exact: true }).fill("123456")
  await page.getByRole("button", { name: "Masuk Admin", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("tidak valid")
  await page.getByLabel("Token Admin", { exact: true }).fill(process.env.ADMIN_TOKEN!)
  await page.getByLabel("Kode TOTP", { exact: true }).fill(totp(process.env.TEST_ADMIN_SECRET!))
  await page.getByRole("button", { name: "Masuk Admin", exact: true }).click()
  await expect(page).toHaveURL(/\/admin$/)
  await expect(page.getByRole("heading", { name: "Dashboard Admin", exact: true })).toBeVisible()
  const authenticated = (await (await page.request.get("/api/v1/admin/dashboard")).json()).data
  expect(authenticated.authenticated).toBe(true)
  expect(authenticated.totp_initialized).toBe(true)
  expect(authenticated.generation).toBeGreaterThan(0)
  await expect(page.getByText("Generasi autentikasi", { exact: true })).toHaveCount(0)
  await page.getByRole("link", { name: "Lihat semua audit", exact: true }).click()
  await page.getByLabel("Tindakan audit", { exact: true }).selectOption("admin_totp_reset")
  await page.getByRole("button", { name: "Terapkan filter daftar audit", exact: true }).click()
  await expect(page.getByRole("region", { name: "Daftar audit", exact: true })).toContainText("Autentikator Admin direset")
  await page.goto("/admin")
  const markup = await page.content()
  expect(markup.includes(process.env.ADMIN_TOKEN!)).toBe(false)
  expect(markup.includes(process.env.TEST_ADMIN_SECRET!)).toBe(false)
  expect(markup.includes("otpauth://")).toBe(false)
  const axe = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze()
  expect(axe.violations).toEqual([])
  const oldState = await page.context().storageState()
  const cookie = oldState.cookies.find(cookie => cookie.name === "atlas_admin_session")!
  expect(cookie.httpOnly).toBe(true)
  expect(cookie.sameSite).toBe("Lax")
  expect((await page.request.get("/api/v1/auth/me")).status()).toBe(401)
  const dashboard = await page.reload()
  expect(dashboard?.headers()["cache-control"]).toContain("no-store")
  await expect(page.getByRole("heading", { name: "Dashboard Admin", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Keluar Admin", exact: true }).click()
  await expect(page).toHaveURL(/\/admin\/masuk$/)
  await page.goto("/admin")
  await expect(page).toHaveURL(/\/admin\/masuk$/)
  const replay = await browser.newContext({ storageState: oldState })
  try { expect((await replay.request.get(`${origin}/api/v1/admin/dashboard`)).status()).toBe(401) }
  finally { await replay.close() }
})
