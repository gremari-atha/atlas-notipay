import { randomBytes } from "node:crypto"
import { expect, type APIRequestContext, type Page } from "@playwright/test"

// Explicit synthetic GoPay import through the real encrypted-session boundary.
// No provider traffic: OTP wire/discovery is covered by the Go transport tests.
export async function goPayConnection(request: APIRequestContext, headers: Record<string, string>, merchant = "synthetic-account", admin = false, connection?: string) {
  const response = await request.post(`/api/v1/${admin ? "admin/" : ""}provider-auth`, {
    headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") },
    data: { provider: "gopay", access_token: "synthetic-access", merchant_id: merchant, connection_id: connection, same_account_confirmed: !!connection },
  })
  expect(response.status()).toBe(200)
  return (await response.json()).data.connection_id as string
}

// Exercise Atlas's phone/OTP/scope UI with controlled responses; the final
// connection is persisted by the real API, not a fake onboarding success.
export async function connectGoPayUI(page: Page, merchant = "synthetic-account", admin = false, connection?: string) {
  const base = `/api/v1/${admin ? "admin/" : ""}provider-auth`
  const handler: Parameters<Page["route"]>[1] = async route => {
    const path = new URL(route.request().url()).pathname
    const view = { id: "synthetic-otp-attempt", provider: "gopay", state: "awaiting_challenge", failure: "" }
    if (path.endsWith("/verify")) {
      await route.fulfill({ json: { data: { ...view, state: "selecting_merchant", merchants: [{ id: merchant, name: "GoPay synthetic outlet" }] } } })
    } else if (path.endsWith("/select_merchant")) {
      const id = await goPayConnection(page.request, { Origin: process.env.TEST_ORIGIN! }, merchant, admin, connection)
      await route.fulfill({ json: { data: { ...view, state: "complete", connection_id: id } } })
    } else {
      expect(route.request().postDataJSON().provider).toBe("gopay")
      await route.fulfill({ json: { data: view } })
    }
  }
  await page.route(`**${base}**`, handler)
  await page.getByLabel("Nomor akun GoPay Merchant", { exact: true }).fill("081234567890")
  if (connection) await page.getByLabel("Konfirmasi akun untuk hubungkan ulang", { exact: true }).fill("AKUN SAMA")
  await page.getByRole("button", { name: connection ? "Hubungkan ulang" : "Hubungkan akun", exact: true }).click()
  await page.getByLabel("OTP GoPay", { exact: true }).fill("123456")
  await page.getByRole("button", { name: "Verifikasi OTP", exact: true }).click()
  await page.getByLabel("Pilih merchant/outlet GoPay", { exact: true }).selectOption(merchant)
  await page.getByRole("button", { name: "Gunakan pilihan", exact: true }).click()
  await expect(page.getByText("Sesi provider tersimpan.", { exact: false })).toBeVisible()
  await page.unroute(`**${base}**`, handler)
}
