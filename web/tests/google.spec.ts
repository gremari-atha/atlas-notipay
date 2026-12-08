import { randomBytes } from "node:crypto"
import { expect, test, type Page } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

async function googleLogin(page: Page, email: string, destination = "/onboarding") {
  await page.goto("/masuk")
  await page.getByRole("button", { name: "Lanjutkan dengan Google", exact: true }).click()
  await expect(page).toHaveURL(new RegExp(`^${process.env.TEST_GOOGLE_URL}/authorize`))
  const authorize = new URL(page.url())
  expect(authorize.searchParams.get("redirect_uri")).toBe(`${process.env.TEST_ORIGIN}/api/v1/auth/google/callback`)
  await page.getByLabel("Email", { exact: true }).fill(email)
  const callback = page.waitForResponse(response => new URL(response.url()).pathname === "/api/v1/auth/google/callback")
  await page.getByRole("button", { name: "Use verified fixture identity", exact: true }).click()
  const response = await callback
  expect(response.status()).toBe(303)
  expect(response.headers()["referrer-policy"]).toBe("no-referrer")
  expect(response.headers()["cache-control"]).toBe("no-store")
  await expect(page).toHaveURL(`${process.env.TEST_ORIGIN}${destination}`)
}

test("Google identity receives one bonus, completes onboarding and returns to its dashboard", async ({ page, browser }) => {
  test.skip(!process.env.TEST_GOOGLE_URL, "Requires controlled, signed Google fixture; not a live test")
  const email = `google.${randomBytes(8).toString("hex")}+shop@example.test`
  await googleLogin(page, email)
  await page.goto("/")
  await expect(page.getByRole("main").getByRole("link", { name: "Lanjutkan penyiapan", exact: true })).toHaveAttribute("href", "/onboarding")
  await page.getByRole("main").getByRole("link", { name: "Lanjutkan penyiapan", exact: true }).click()
  await expect(page.getByTestId("credit-balance")).toHaveText("1.000 Kredit")
  const second = await browser.newContext()
  const otherPage = await second.newPage()
  try {
    await googleLogin(otherPage, email)
    await expect(otherPage.getByLabel("Nama Merchant", { exact: true })).toHaveValue("")
    await page.getByLabel("Nama Merchant", { exact: true }).fill("Toko Google")
    await page.getByLabel("Kode Merchant", { exact: true }).fill("google_01")
    await page.getByLabel("QRIS statis (teks)", { exact: true }).fill("00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50")
    await page.getByText("Token ShopeePay lama (opsi transisi)", { exact: true }).click()
    await page.getByLabel("Token ShopeePay", { exact: true }).fill("fixture-google-provider-not-live")
    await page.getByLabel("WhatsApp", { exact: true }).fill("081234567890")
    await page.getByRole("button", { name: "Simpan Merchant & buka dashboard" }).click()
    await expect(page).toHaveURL(/\/dashboard$/)
    await expect(page.getByText("Google", { exact: true })).toBeVisible()
    await expect(page.getByText(email, { exact: true })).toBeVisible()
    await page.getByRole("link", { name: "Lihat riwayat Kredit", exact: true }).click()
    await expect(page).toHaveURL(/\/kredit#riwayat$/)
    await expect(page.getByText("Bonus registrasi", { exact: true })).toBeVisible()
    await page.getByRole("button", { name: "Keluar", exact: true }).click()
    await expect(page).toHaveURL(/\/masuk$/)
    await page.goto("/dashboard")
    await expect(page).toHaveURL(/\/masuk$/)
    await otherPage.reload()
    await expect(otherPage).toHaveURL(/\/dashboard$/)
    await googleLogin(page, email, "/dashboard")
    await page.goto("/")
    await expect(page.getByRole("main").getByRole("link", { name: "Dashboard", exact: true })).toHaveAttribute("href", "/dashboard")
    const credits = (await (await page.request.get("/api/v1/credits")).json()).data
    expect(credits.balance).toBe(1000)
    expect(credits.entries).toHaveLength(1)
  } finally { await second.close() }
})

test("Google cancellation explains how to retry", async ({ page }) => {
  test.skip(!process.env.TEST_GOOGLE_URL, "Requires controlled, signed Google fixture; not a live test")
  await page.goto("/mulai")
  await page.getByRole("button", { name: "Lanjutkan dengan Google", exact: true }).click()
  await page.getByRole("button", { name: "Cancel fixture login", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Login Google dibatalkan")
})

test("Unverified Google email receives no access or reserved login method", async ({ page }) => {
  test.skip(!process.env.TEST_GOOGLE_URL, "Requires controlled, signed Google fixture; not a live test")
  const email = `rejected.${randomBytes(8).toString("hex")}@example.test`
  await page.goto("/masuk")
  await page.getByRole("button", { name: "Lanjutkan dengan Google", exact: true }).click()
  await page.getByLabel("Email", { exact: true }).fill(email)
  await page.getByRole("button", { name: "Use unverified fixture identity", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Email Google belum terverifikasi")
  expect((await page.request.get("/api/v1/auth/me")).status()).toBe(401)
  const registration = await page.request.post("/api/v1/auth/register", { headers: { Origin: process.env.TEST_ORIGIN! }, data: { email, password: "correct horse battery staple" } })
  expect(registration.status()).toBe(201)
})

test("Invalid Google callback displays an accessible error and retry action", async ({ page }) => {
  test.skip(!process.env.TEST_GOOGLE_URL, "Requires controlled, signed Google fixture; not a live test")
  await page.goto("/api/v1/auth/google/callback?state=invalid&code=not-a-code&email=attacker@example.test")
  await expect(page.getByRole("alert")).toContainText("Login Google tidak valid atau kedaluwarsa")
  const axe = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze()
  expect(axe.violations).toEqual([])
  await expect(page.getByRole("button", { name: "Lanjutkan dengan Google", exact: true })).toBeEnabled()
})

test("Google method conflict preserves password login and explains recovery", async ({ page }) => {
  test.skip(!process.env.TEST_GOOGLE_URL, "Requires controlled, signed Google fixture; not a live test")
  const email = `password.${randomBytes(8).toString("hex")}@example.test`
  const registration = await page.request.post("/api/v1/auth/register", { headers: { Origin: process.env.TEST_ORIGIN! }, data: { email, password: "correct horse battery staple" } })
  expect(registration.status()).toBe(201)
  await page.request.post("/api/v1/auth/logout", { headers: { Origin: process.env.TEST_ORIGIN! }, data: {} })
  await googleLogin(page, email, "/masuk?google_error=login_method_mismatch")
  await expect(page.getByRole("alert")).toContainText("Masuk dengan password Anda")
  await page.getByLabel("Email", { exact: true }).fill(email)
  await page.getByLabel("Password", { exact: true }).fill("correct horse battery staple")
  await page.getByRole("button", { name: "Masuk", exact: true }).click()
  await expect(page).toHaveURL(/\/verifikasi-email$/)
})
