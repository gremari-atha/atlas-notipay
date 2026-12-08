import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

// Recovery credentials/passwords must never be retained in failure traces,
// even though this suite only uses isolated, disposable fixture identities.
test.use({ trace: "off" })

test("account identity and forgotten password recovery revoke sessions and allow login again", async ({ page, request, browser }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires the controlled email fixture, not live delivery")
  const email = `reset.${randomBytes(8).toString("hex")}@example.test`
  const origin = process.env.TEST_ORIGIN!
  const registration = await page.request.post("/api/v1/auth/register", { headers: { Origin: origin }, data: { email, password: "correct horse battery staple" } })
  expect(registration.status()).toBe(201)
  await page.goto("/akun")
  await expect(page.getByRole("heading", { name: "Akun Anda", exact: true })).toBeVisible()
  await expect(page.getByText(email, { exact: true })).toBeVisible()
  await expect(page.getByText("Email dan password", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Pengelolaan password", exact: true }).click()
  await expect(page.getByRole("button", { name: "Kirim tautan reset", exact: true })).toBeVisible()
  const oldSession = await page.context().storageState()
  const recovery = await browser.newContext()
  try {
    const recoveryPage = await recovery.newPage()
    await recoveryPage.goto(`${origin}/masuk`)
    await recoveryPage.getByRole("link", { name: "Lupa password?", exact: true }).click()
    await recoveryPage.getByLabel("Email", { exact: true }).fill(email)
    await recoveryPage.getByRole("button", { name: "Kirim tautan reset", exact: true }).click()
    await expect(recoveryPage.getByRole("alert")).toContainText("Jika email terdaftar")
    const delivery = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
    const messages = await delivery.json()
    const resetMail = messages.find((mail: { subject: string }) => mail.subject === "Reset password Atlas Notipay")
    expect(resetMail.text).toContain("1 jam")
    const link = resetMail.text.split("\n").find((line: string) => line.startsWith(`${origin}/reset-password?token=`))
    const response = await recoveryPage.goto(link)
    expect(response?.headers()["referrer-policy"]).toBe("no-referrer")
    expect(response?.headers()["cache-control"]).toContain("no-store")
    // Scanners/GET must not consume a recovery credential.
    await recoveryPage.reload()
    await recoveryPage.getByLabel("Password baru", { exact: true }).fill("short")
    await recoveryPage.getByRole("button", { name: "Simpan password baru", exact: true }).click()
    await expect(recoveryPage.getByLabel("Password baru", { exact: true })).toHaveAttribute("aria-invalid", "true")
    await recoveryPage.getByLabel("Password baru", { exact: true }).fill("a completely new password")
    const axe = await new AxeBuilder({ page: recoveryPage }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze()
    expect(axe.violations).toEqual([])
    await recoveryPage.getByRole("button", { name: "Simpan password baru", exact: true }).click()
    await expect(recoveryPage.getByRole("alert")).toContainText("Password berhasil diganti")
    await page.reload()
    await expect(page).toHaveURL(/\/masuk$/)
    const replay = await browser.newContext({ storageState: oldSession })
    try { expect((await replay.request.get(`${origin}/api/v1/auth/me`)).status()).toBe(401) }
    finally { await replay.close() }
    await recoveryPage.getByRole("link", { name: "Masuk kembali", exact: true }).click()
    await recoveryPage.getByLabel("Email", { exact: true }).fill(email)
    await recoveryPage.getByLabel("Password", { exact: true }).fill("correct horse battery staple")
    await recoveryPage.getByRole("button", { name: "Masuk", exact: true }).click()
    await expect(recoveryPage.getByRole("alert")).toContainText("Email atau password salah")
    await recoveryPage.getByLabel("Password", { exact: true }).fill("a completely new password")
    await recoveryPage.getByRole("button", { name: "Masuk", exact: true }).click()
    await expect(recoveryPage).toHaveURL(/\/verifikasi-email$/)
    await recoveryPage.goto(link)
    await recoveryPage.getByLabel("Password baru", { exact: true }).fill("yet another new password")
    await recoveryPage.getByRole("button", { name: "Simpan password baru", exact: true }).click()
    await expect(recoveryPage.getByRole("alert")).toContainText("sudah digunakan")
    await expect(recoveryPage.getByRole("link", { name: "Minta tautan baru", exact: true })).toBeVisible()
  } finally { await recovery.close() }
})

test("invalid and expired reset links offer a clear new-link recovery path", async ({ page }) => {
  test.skip(!process.env.TEST_EXPIRED_RESET_LINK, "Requires the expired reset-link database fixture")
  await page.goto("/reset-password")
  await expect(page.getByRole("alert")).toContainText("Tautan reset tidak valid")
  await expect(page.getByRole("button", { name: "Simpan password baru", exact: true })).toBeDisabled()
  for (const link of ["/reset-password?token=invalid", process.env.TEST_EXPIRED_RESET_LINK!]) {
    await page.goto(link)
    await page.getByLabel("Password baru", { exact: true }).fill("a completely new password")
    await page.getByRole("button", { name: "Simpan password baru", exact: true }).click()
    await expect(page.getByRole("alert")).toContainText("kedaluwarsa, atau sudah digunakan")
    await page.getByRole("link", { name: "Minta tautan baru", exact: true }).click()
    await expect(page).toHaveURL(/\/lupa-password$/)
  }
  await page.getByLabel("Email", { exact: true }).fill("invalid-email")
  await page.getByRole("button", { name: "Kirim tautan reset", exact: true }).click()
  await expect(page.getByLabel("Email", { exact: true })).toHaveAttribute("aria-invalid", "true")
})

test("password account can request its own reset and sees issuance errors without losing identity", async ({ page }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires controlled Resend HTTP fixture")
  const email = `account-reset.${randomBytes(8).toString("hex")}@example.test`
  const registration = await page.request.post("/api/v1/auth/register", { headers: { Origin: process.env.TEST_ORIGIN! }, data: { email, password: "correct horse battery staple" } })
  expect(registration.status()).toBe(201)
  const response = await page.goto("/akun")
  expect(response?.headers()["cache-control"]).toContain("no-store")
  await expect(page.getByLabel("Email", { exact: true })).toHaveCount(0)
  await page.getByRole("button", { name: "Pengelolaan password", exact: true }).click()
  await page.getByRole("button", { name: "Kirim tautan reset", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Jika email terdaftar")
  await page.getByRole("button", { name: "Kirim tautan reset", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Tunggu satu menit")
  await page.getByRole("button", { name: "Tutup dialog", exact: true }).click()
  await expect(page.getByText(email, { exact: true })).toBeVisible()
  expect((await page.request.get("/api/v1/auth/me")).status()).toBe(200)
})

test("Google account exposes its real method without password management and rejects reset", async ({ page, request }) => {
  test.skip(!process.env.TEST_GOOGLE_URL || !process.env.TEST_EMAIL_URL, "Requires the signed Google and Resend HTTP fixtures")
  const email = `google-reset.${randomBytes(8).toString("hex")}@example.test`
  await page.goto("/masuk")
  await page.getByRole("button", { name: "Lanjutkan dengan Google", exact: true }).click()
  await page.getByLabel("Email", { exact: true }).fill(email)
  await page.getByRole("button", { name: "Use verified fixture identity", exact: true }).click()
  await expect(page).toHaveURL(/\/onboarding$/)
  await page.getByRole("link", { name: "Akun", exact: true }).click()
  await expect(page.getByText(email, { exact: true })).toBeVisible()
  await expect(page.getByText("Google", { exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Kirim tautan reset", exact: true })).toHaveCount(0)
  await expect(page.getByText("Kelola keamanan akun melalui Google", { exact: false })).toBeVisible()
  await page.goto("/lupa-password")
  await page.getByLabel("Email", { exact: true }).fill(email)
  await page.getByRole("button", { name: "Kirim tautan reset", exact: true }).click()
  await expect(page.getByRole("alert")).toContainText("Email ini menggunakan metode login Google")
  const delivery = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  expect(await delivery.json()).toEqual([])
  const me = (await (await page.request.get("/api/v1/auth/me")).json()).data
  expect(me.login_method).toBe("google")
})
