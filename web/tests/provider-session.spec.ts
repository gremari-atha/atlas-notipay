import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

// Browser automation tests Atlas UI only. Provider responses are local fixtures;
// this test never opens or authenticates a real provider portal.
test.use({ trace: "off", screenshot: "off" })

test("Shopee and GoPay OTP scope UI work before onboarding without manual tokens", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires disposable email/database fixtures")
  const email = `provider-ui.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: process.env.TEST_ORIGIN! }
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const link = (await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token: new URL(link).searchParams.get("token") } })).ok()).toBe(true)
  let starts = 0
  let verifications = 0
  let goPay = false
  let goPayExchanges = 0
  async function ownerDeviceFixture() {
    await expect(page.getByRole("button", { name: "Hubungkan akun", exact: true })).toBeDisabled()
    await page.getByRole("button", { name: "Siapkan perangkat ShopeePay", exact: true }).click()
    const bridge = page.locator("[data-shopee-device-pairing]")
    // Synthetic extension delivery into Atlas only; never a provider page.
    await bridge.evaluate(node => {
      const pairing = JSON.parse(node.getAttribute("data-shopee-device-pairing")!)
      const data = { nonce: pairing.nonce, device_report: "fixture-browser-report", device_report_at: Date.now(), device_user_agent: navigator.userAgent }
      const wrong = node.dispatchEvent(new CustomEvent("atlas:shopee-device-report", { detail: { ...data, nonce: "wrong-attempt" }, cancelable: true }))
      if (!wrong) throw new Error("Accepted a different pairing")
      const stale = node.dispatchEvent(new CustomEvent("atlas:shopee-device-report", { detail: { ...data, device_report_at: Date.now() - 121000 }, cancelable: true }))
      if (!stale) throw new Error("Accepted expired report")
      if (node.dispatchEvent(new CustomEvent("atlas:shopee-device-report", { detail: data, cancelable: true }))) throw new Error("Report not accepted")
      if (!node.dispatchEvent(new CustomEvent("atlas:shopee-device-report", { detail: data, cancelable: true }))) throw new Error("Report replay accepted")
    })
    await expect(page.getByRole("button", { name: "Hubungkan akun", exact: true })).toBeEnabled()
    expect(await page.content()).not.toContain("fixture-browser-report")
  }
  await page.route("**/api/v1/provider-auth**", async route => {
    const req = route.request()
    const body = req.postDataJSON()
    const path = new URL(req.url()).pathname
    if (body?.provider === "gopay") goPay = true
    if (goPay) {
      const view = { id: "gopay-ui-attempt", provider: "gopay", state: "awaiting_challenge", failure: "", merchants: null as unknown, stores: null }
      if (path.endsWith("/verify")) {
        expect(body.otp).toBe("654321")
        goPayExchanges++
        Object.assign(view, { state: "selecting_merchant", merchants: [{ id: "fixture-merchant", name: "GoPay fixture outlet" }] })
      } else if (path.endsWith("/select_merchant")) {
        expect(body.merchant_id).toBe("fixture-merchant")
        // Browser tests only the OTP UI. Persist an explicit synthetic import
        // through the real Go API for the downstream onboarding/reload checks.
        // Go OTP wire, encrypted persistence and restart are covered by Go tests.
        const imported = await page.request.post("/api/v1/provider-auth", { headers: { ...headers, "Idempotency-Key": `fixture-ui-${randomBytes(8).toString("hex")}` }, data: { provider: "gopay", access_token: "fixture-gopay-access", refresh_token: "fixture-gopay-refresh", merchant_id: "fixture-merchant" } })
        expect(imported.ok()).toBe(true)
        await route.fulfill({ json: await imported.json() })
        return
      } else {
        expect(body.phone).toBe("081234567890")
        expect(body.access_token).toBeUndefined()
        expect(body.refresh_token).toBeUndefined()
        expect(body.password).toBeUndefined()
      }
      await route.fulfill({ json: { data: view } })
      return
    }
    const view = { id: "fixture-attempt", provider: "shopeepay", state: "awaiting_challenge", failure: "", merchants: null as unknown, stores: null as unknown }
    if (path.endsWith("/verify")) {
      expect(body.otp).toBe("123456")
      verifications++
      if (verifications === 1) Object.assign(view, { state: "failed", failure: "recovery_required", failure_detail: { stage: "account_sso", cause: "unsafe_redirect", http_status: 302, redirect: { reason: "disallowed_route", host: "partner", route: "login", hop: 2 } } })
      else Object.assign(view, { state: "selecting_merchant", merchants: [{ id: "merchant-1", name: "Fixture merchant" }] })
    } else if (path.endsWith("/select_merchant")) {
      expect(body.merchant_id).toBe("merchant-1")
      Object.assign(view, { state: "selecting_store", stores: [{ id: "store-1", name: "Fixture outlet" }] })
    } else if (path.endsWith("/select_store")) {
      expect(body.store_id).toBe("store-1")
      Object.assign(view, { state: "complete", connection_id: "fixture-ui-only" })
    } else {
      starts++
      expect(req.headers()["idempotency-key"]).toBeTruthy()
      expect(body.phone).toBe("081234567890")
      expect(body.device_report).toBe("fixture-browser-report")
      expect(body.device_report_at).toBeGreaterThan(Date.now() - 120000)
      expect(body.device_user_agent).toContain("Mozilla")
    }
    await route.fulfill({ json: { data: view } })
  })
  await page.goto("/onboarding")
  await ownerDeviceFixture()
  await page.getByLabel("Nomor akun ShopeePay", { exact: true }).fill("081234567890")
  await page.getByLabel("Password Shopee (jika diminta)", { exact: true }).fill("fixture-temporary-password")
  await page.getByRole("button", { name: "Hubungkan akun", exact: true }).click()
  await page.getByLabel("OTP ShopeePay", { exact: true }).fill("123456")
  await page.getByRole("button", { name: "Verifikasi OTP", exact: true }).click()
  await expect(page.getByText("OTP mungkin sudah digunakan", { exact: false })).toBeVisible()
  await expect(page.getByText("Diagnosis aman: tahap account_sso · sebab unsafe_redirect · HTTP 302 · redirect disallowed_route · host partner · rute login · hop 2", { exact: false })).toBeVisible()
  await expect(page.getByRole("button", { name: "Verifikasi OTP", exact: true })).toHaveCount(0)
  await page.getByRole("button", { name: "Mulai autentikasi baru", exact: true }).click()
  await ownerDeviceFixture()
  await page.getByLabel("Nomor akun ShopeePay", { exact: true }).fill("081234567890")
  await page.getByRole("button", { name: "Hubungkan akun", exact: true }).click()
  await page.getByLabel("OTP ShopeePay", { exact: true }).fill("123456")
  await page.getByRole("button", { name: "Verifikasi OTP", exact: true }).click()
  await expect(page.getByRole("button", { name: "Gunakan pilihan", exact: true })).toBeDisabled()
  await page.getByLabel("Pilih merchant ShopeePay", { exact: true }).selectOption("merchant-1")
  await page.getByRole("button", { name: "Gunakan pilihan", exact: true }).click()
  await page.getByLabel("Pilih outlet ShopeePay", { exact: true }).selectOption("store-1")
  await page.getByRole("button", { name: "Gunakan pilihan", exact: true }).click()
  await expect(page.getByText("Sesi provider tersimpan.", { exact: false })).toBeVisible()
  expect(starts).toBe(2)
  expect(await page.content()).not.toContain("fixture-temporary-password")
  // Reload drops the Shopee UI-only result. GoPay also uses phone/OTP; no
  // provider network access is allowed from this browser fixture.
  await page.reload()
  await page.getByLabel("Provider akun", { exact: true }).selectOption("gopay")
  await expect(page.getByLabel("Nomor akun ShopeePay", { exact: true })).toHaveCount(0)
  await expect(page.getByLabel("Access token GoPay", { exact: true })).toHaveCount(0)
  await expect(page.getByLabel("Refresh token GoPay", { exact: true })).toHaveCount(0)
  await page.getByLabel("Nomor akun GoPay Merchant", { exact: true }).fill("081234567890")
  await page.getByRole("button", { name: "Hubungkan akun", exact: true }).click()
  await page.getByLabel("OTP GoPay", { exact: true }).fill("654321")
  await page.getByRole("button", { name: "Verifikasi OTP", exact: true }).click()
  await expect(page.getByRole("button", { name: "Gunakan pilihan", exact: true })).toBeDisabled()
  await page.getByLabel("Pilih merchant/outlet GoPay", { exact: true }).selectOption("fixture-merchant")
  await page.getByRole("button", { name: "Gunakan pilihan", exact: true }).click()
  await expect(page.getByText("Sesi provider tersimpan.", { exact: false })).toBeVisible()
  expect(goPayExchanges).toBe(1)
  for (const secret of ["fixture-gopay-access", "fixture-gopay-refresh"]) expect(await page.content()).not.toContain(secret)
  await page.getByLabel("Nama Merchant", { exact: true }).fill("GoPay fixture shop")
  await page.getByLabel("Kode Merchant", { exact: true }).fill("gopay-fixture")
  await page.getByLabel("QRIS statis (teks)", { exact: true }).fill("00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50")
  await page.getByLabel("WhatsApp", { exact: true }).fill("081234567890")
  expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
  await page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true }).click()
  await expect(page).toHaveURL(/\/dashboard$/)
  await page.goto("/merchant")
  await expect(page.getByText("GoPay · Belum diuji", { exact: true })).toBeVisible()
})
