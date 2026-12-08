import { goPayConnection } from "./helpers/gopay"
import { randomBytes } from "node:crypto"
import { mkdirSync } from "node:fs"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

// Credentials must not enter traces or failure screenshots.
test.use({ trace: "off", screenshot: "off" })

test("create and copy an API key once, reload without readback, then revoke integration access", async ({ page, request, context }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email fixture")
  const email = `api-key.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const messages = await mail.json()
  const link = messages[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token: new URL(link).searchParams.get("token") } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/onboarding", { headers, data: {
    name: "Integration shop", code: "integration", provider: "gopay", connection_id: await goPayConnection(page.request, headers), whatsapp: "+6281234567890",
    qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50",
  } })).status()).toBe(201)
  await page.goto("/dashboard")
  await page.getByRole("link", { name: "API key", exact: true }).click()
  await expect(page.getByRole("heading", { name: "API key", exact: true })).toBeVisible()
  await expect(page.getByLabel("Nama API key", { exact: true })).not.toBeVisible()
  await page.getByRole("button", { name: "Buat key bernama", exact: true }).click()
  await page.getByLabel("Nama API key", { exact: true }).fill("Production")
  await page.getByRole("button", { name: "Buat API key", exact: true }).click()
  const secretInput = page.getByLabel("API key baru", { exact: true })
  await expect(secretInput).toBeVisible()
  await page.evaluate(() => Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText: async () => { throw new Error("Denied") } } }))
  await page.getByRole("button", { name: "Salin API key", exact: true }).click()
  await expect(page.getByRole("status")).toContainText("secara manual")
  await expect(secretInput).toBeVisible()
  await page.evaluate(() => { delete (navigator as unknown as { clipboard?: unknown }).clipboard })
  const secret = await secretInput.inputValue()
  // Avoid assertion output containing credential values.
  expect(secret.startsWith("atlas_") && secret.length >= 40).toBe(true)
  await context.grantPermissions(["clipboard-read", "clipboard-write"])
  await page.getByRole("button", { name: "Salin API key", exact: true }).click()
  await expect(page.getByRole("status")).toContainText("API key disalin")
  expect(await page.evaluate(async value => (await navigator.clipboard.readText()) === value, secret)).toBe(true)
  const auth = { Authorization: `Bearer ${secret}` }
  expect((await request.get("/api/v1/merchants", { headers: auth })).status()).toBe(200)
  expect((await (await request.get("/api/v1/credit-balance", { headers: auth })).json()).data.balance).toBe(1000)
  expect(await page.evaluate(value => !JSON.stringify([localStorage, sessionStorage]).includes(value), secret)).toBe(true)
  await page.getByRole("button", { name: "Buat key bernama", exact: true }).click()
  await expect(secretInput).toBeVisible()
  await page.getByRole("link", { name: "Merchant", exact: true }).click()
  await expect(page.getByRole("alertdialog")).toContainText("API key sudah disimpan?")
  await page.getByRole("button", { name: "Tetap di sini", exact: true }).click()
  await expect(page).toHaveURL(/\/api-key$/)
  await expect(secretInput).toBeVisible()
  expect(await secretInput.inputValue() === secret).toBe(true)
  page.once("dialog", dialog => dialog.accept())
  await page.reload()
  await expect(page.getByRole("heading", { name: "Production", exact: true })).toBeVisible()
  await expect(secretInput).toHaveCount(0)
  expect((await page.content()).includes(secret)).toBe(false)
  const listed = await page.request.get("/api/v1/dashboard/api-keys")
  expect(listed.headers()["cache-control"]).toBe("no-store")
  expect((await listed.text()).includes(secret)).toBe(false)
  await page.getByRole("button", { name: "Cabut Production", exact: true }).click()
  await page.getByRole("button", { name: "Batal", exact: true }).click()
  await expect(page.getByRole("button", { name: "Cabut Production", exact: true })).toBeFocused()
  await page.getByRole("button", { name: "Cabut Production", exact: true }).click()
  await page.getByRole("button", { name: "Ya, cabut akses", exact: true }).click()
  await expect(page.getByText("Dicabut", { exact: true })).toBeVisible()
  expect((await request.get("/api/v1/credit-balance", { headers: auth })).status()).toBe(401)
  await page.reload()
  await expect(page.getByRole("heading", { name: "Production", exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Cabut Production", exact: true })).toHaveCount(0)
  if (process.env.UX_EVIDENCE_ROOT) {
    const directory = `${process.env.UX_EVIDENCE_ROOT}/keys`
    mkdirSync(directory, { recursive: true })
    for (const width of [360, 768, 1440]) {
      await page.setViewportSize({ width, height: 900 })
      await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: `${directory}/dicabut-${width}.png`, fullPage: true })
    }
  }
  await page.setViewportSize({ width: 360, height: 900 })
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
})
