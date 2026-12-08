import { randomBytes } from "node:crypto"
import { fileURLToPath } from "node:url"
import { expect, test, type Page, type APIRequestContext, type Route } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"
import { editMerchant } from "./helpers/merchant-ui"

test.use({ trace: "off" })

const payload = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"
const fixture = (name: string) => fileURLToPath(new URL(`./fixtures/qris/${name}`, import.meta.url))
const headers = () => ({ Origin: process.env.TEST_ORIGIN! })

async function verifiedAccount(page: Page, request: APIRequestContext) {
  const email = `qris-image.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers: headers(), data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const messages = await mail.json()
  const link = messages[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))
  expect((await page.request.post("/api/v1/auth/verify", { headers: headers(), data: { token: new URL(link).searchParams.get("token") } })).status()).toBe(200)
}

test("QRIS image onboarding saves the same canonical payload as text input", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  await verifiedAccount(page, request)
  await page.goto("/onboarding")
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Toko gambar")
  await page.getByLabel("Kode Merchant", { exact: true }).fill("gambar")
  await page.getByText("Token ShopeePay lama (opsi transisi)", { exact: true }).click()
  await page.getByLabel("Token ShopeePay", { exact: true }).fill("fixture-only")
  await page.getByLabel("WhatsApp", { exact: true }).fill("081234567890")
  await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture("valid.png"))
  await expect(page.getByLabel("QRIS statis (teks)", { exact: true })).toHaveValue(payload)
  await page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true }).click()
  await expect(page).toHaveURL(/\/dashboard$/)
  const imageMerchant = (await (await page.request.get("/api/v1/dashboard/merchants")).json()).data[0]
  const textResponse = await page.request.post("/api/v1/dashboard/merchants", { headers: headers(), data: {
    name: "Toko teks", code: "teks", provider: "shopeepay", qris_payload: payload, connection_id: imageMerchant.connection.id, whatsapp: "081234567890",
  } })
  expect(textResponse.status()).toBe(201)
  const textMerchant = (await textResponse.json()).data
  expect(imageMerchant.qris_payload).toBe(payload)
  for (const key of ["qris_payload", "whatsapp", "unique_code_min", "unique_code_max", "configuration_ready"]) {
    expect(imageMerchant[key]).toEqual(textMerchant[key])
  }
})

test("an ambiguous image requires explicit candidate selection and never silently submits the previous payload", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  await verifiedAccount(page, request)
  await page.goto("/onboarding")
  const text = page.getByLabel("QRIS statis (teks)", { exact: true })
  const save = page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true })
  await text.fill(payload)
  await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture("ambiguous.png"))
  await expect(page.getByLabel("Kandidat QR", { exact: true })).toBeVisible()
  await expect(text).toHaveValue(payload)
  await expect(save).toBeDisabled()
  await page.getByLabel("Kandidat QR", { exact: true }).selectOption("not a QRIS payload")
  await expect(page.getByLabel("Pratinjau kandidat QR", { exact: true })).toHaveValue("not a QRIS payload")
  await expect(save).toBeDisabled()
  await page.getByRole("button", { name: "Gunakan kandidat", exact: true }).click()
  await expect(text).toHaveValue("not a QRIS payload")
  await expect(save).toBeEnabled()
  await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture("ambiguous.png"))
  await page.getByLabel("Kandidat QR", { exact: true }).selectOption(payload)
  await page.getByRole("button", { name: "Gunakan kandidat", exact: true }).click()
  await expect(text).toHaveValue(payload)
})

test("unreadable, unsupported and oversized images preserve the saved Merchant and require correction", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  await verifiedAccount(page, request)
  const created = await page.request.post("/api/v1/onboarding", { headers: headers(), data: {
    name: "Saved shop", code: "saved", provider: "shopeepay", provider_token: "fixture-only", whatsapp: "+6281234567890", qris_payload: payload,
  } })
  expect(created.status()).toBe(201)
  const merchant = (await created.json()).data
  await page.goto("/merchant")
  await editMerchant(page, "saved")
  const image = page.getByLabel("Gambar QRIS", { exact: true })
  const text = page.getByLabel("QRIS statis (teks)", { exact: true })
  const save = page.getByRole("button", { name: "Simpan perubahan", exact: true })
  for (const input of [
    { file: { name: "image.svg", mimeType: "image/svg+xml", buffer: Buffer.from("<svg/>") }, message: /PNG\/JPEG/ },
    { file: { name: "large.png", mimeType: "image/png", buffer: Buffer.alloc(5 * 1024 * 1024 + 1) }, message: /5 MiB/ },
    { file: fixture("oversized-dimensions.png"), message: /16 megapiksel/ },
    { file: { name: "broken.png", mimeType: "image/png", buffer: Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]) }, message: /rusak|tidak dapat dibaca/ },
    { file: fixture("no-qr.png"), message: /Tidak ada QR/ },
  ]) {
    await image.setInputFiles(input.file)
    await expect(page.getByRole("alert")).toContainText(input.message)
    await expect(image).toHaveAttribute("aria-invalid", "true")
    await expect(text).toHaveValue(payload)
    await expect(save).toBeDisabled()
    // Enter/requestSubmit must not bypass the disabled submit button.
    await page.locator("#merchant-form").evaluate((form: HTMLFormElement) => form.requestSubmit())
    const stored = (await (await page.request.get(`/api/v1/dashboard/merchants/${merchant.id}`)).json()).data
    expect(stored.qris_payload).toBe(payload)
    await page.getByRole("button", { name: "Gunakan teks", exact: true }).click()
    await expect(save).toBeEnabled()
    await expect(page.getByRole("alert")).toHaveCount(0)
  }
})

for (const mobile of [false, true]) {
  test.describe(mobile ? "mobile image correction" : "desktop image correction", () => {
    test.use(mobile ? { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true } : { viewport: { width: 1440, height: 900 } })

    test("invalid decoded QRIS still goes through backend validation before corrected onboarding completes without provider requests", async ({ page, request, context }) => {
      test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
      const urls: string[] = []
      context.on("request", request => urls.push(request.url()))
      await verifiedAccount(page, request)
      await page.goto("/onboarding")
      await page.getByLabel("Nama Merchant", { exact: true }).fill("Toko koreksi")
      await page.getByLabel("Kode Merchant", { exact: true }).fill("koreksi")
      await page.getByText("Token ShopeePay lama (opsi transisi)", { exact: true }).click()
      await page.getByLabel("Token ShopeePay", { exact: true }).fill("fixture-only")
      await page.getByLabel("WhatsApp", { exact: true }).fill("081234567890")
      const text = page.getByLabel("QRIS statis (teks)", { exact: true })
      const save = page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true })
      for (const [name, expected, message] of [
        ["invalid-crc.png", payload.slice(0, -4) + "0000", /CRC/],
        ["dynamic.png", "00020101021226330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163041AB9", /statis/],
        ["malformed.png", "not a QRIS payload", /TLV|QRIS/],
      ] as const) {
        await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture(name))
        await expect(text).toHaveValue(expected)
        await expect(save).toBeEnabled()
        const response = page.waitForResponse(response => response.url().endsWith("/api/v1/onboarding") && response.request().method() === "POST")
        await save.click()
        const rejected = await response
        expect(rejected.status()).toBe(400)
        expect((await rejected.json()).error.fields.qris_payload).toMatch(message)
        await expect(text).toHaveAttribute("aria-invalid", "true")
        await expect(page.getByLabel("Nama Merchant", { exact: true })).toHaveValue("Toko koreksi")
        expect((await (await page.request.get("/api/v1/dashboard/merchants")).json()).data).toEqual([])
      }
      // Text corrections use the very same canonical field; switching back to
      // a JPEG/PNG must replace the draft with the exact original payload.
      await text.fill(payload)
      await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture(mobile ? "valid.jpg" : "valid.png"))
      await expect(text).toHaveValue(payload)
      await expect(save).toBeEnabled()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      const response = page.waitForResponse(response => response.url().endsWith("/api/v1/onboarding") && response.request().method() === "POST")
      await save.click()
      const saved = await response
      expect(saved.status()).toBe(201)
      const body = saved.request().postDataJSON()
      expect(body.qris_payload).toBe(payload)
      expect(Object.keys(body).sort()).toEqual(["code", "name", "outlet_filter", "provider", "provider_token", "qris_payload", "unique_code_max", "unique_code_min", "webhook_url", "whatsapp"].sort())
      await expect(page).toHaveURL(/\/dashboard$/)
      const merchant = (await (await page.request.get("/api/v1/dashboard/merchants")).json()).data[0]
      expect(merchant.qris_payload).toBe(payload)
      const provider = await request.get(`${process.env.TEST_PROVIDER_URL}/searches?connection_id=${merchant.connection.id}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
      expect((await provider.json()).count).toBe(0)
      expect(urls.some(url => new URL(url).pathname.endsWith(".wasm"))).toBe(true)
      expect(urls.filter(url => new URL(url).origin !== process.env.TEST_ORIGIN)).toEqual([])
    })
  })
}

test("switching to text or another image cancels a slow decode without overwriting the current draft", async ({ page, request, context }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  await verifiedAccount(page, request)
  await page.goto("/onboarding")
  const text = page.getByLabel("QRIS statis (teks)", { exact: true })
  const image = page.getByLabel("Gambar QRIS", { exact: true })
  const save = page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true })
  for (const action of ["button", "typing", "another image"]) {
    let held!: Route
    let notify!: () => void
    const requested = new Promise<void>(resolve => { notify = resolve })
    await context.route("**/*.wasm", route => { held = route; notify() }, { times: 1 })
    await image.setInputFiles(fixture("invalid-crc.png"))
    await requested
    await expect(page.getByRole("status")).toContainText("Membaca gambar")
    await expect(save).toBeDisabled()
    if (action === "button") {
      await page.getByRole("button", { name: "Gunakan teks", exact: true }).click()
      await text.fill(payload)
    } else if (action === "typing") {
      await text.fill(payload + "manual correction")
    } else {
      await image.setInputFiles(fixture("valid.jpg"))
      await expect(text).toHaveValue(payload)
    }
    await held.continue().catch(() => {}) // The cancelled worker may already have aborted its request.
    await expect(save).toBeEnabled()
    await expect(text).toHaveValue(action === "typing" ? payload + "manual correction" : payload)
    await expect(page.getByRole("status")).toHaveCount(0)
  }
})

test("decoder asset failures and the bounded timeout are actionable and retain the text draft", async ({ page, request, context }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  await verifiedAccount(page, request)
  await page.clock.install()
  await page.goto("/onboarding")
  const text = page.getByLabel("QRIS statis (teks)", { exact: true })
  const image = page.getByLabel("Gambar QRIS", { exact: true })
  await text.fill(payload)
  // Block both streaming compilation and its ArrayBuffer fetch fallback.
  const unavailable = (route: Route) => route.abort("failed")
  await context.route("**/*.wasm", unavailable)
  await image.setInputFiles(fixture("valid.png"))
  await expect(page.getByRole("alert").filter({ hasText: /Coba lagi|tempel payload teks/ })).toBeVisible()
  await expect(text).toHaveValue(payload)
  await page.getByRole("button", { name: "Gunakan teks", exact: true }).click()
  await context.unroute("**/*.wasm", unavailable)
  let held!: Route
  let notify!: () => void
  const requested = new Promise<void>(resolve => { notify = resolve })
  await context.route("**/*.wasm", route => { held = route; notify() }, { times: 1 })
  await image.setInputFiles(fixture("valid.png"))
  await requested
  await page.clock.fastForward(15001)
  await expect(page.getByRole("alert").filter({ hasText: "Dekode terlalu lama" })).toBeVisible()
  await expect(text).toHaveValue(payload)
  await expect(page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true })).toBeDisabled()
  await held.abort().catch(() => {})
  await page.getByRole("button", { name: "Gunakan teks", exact: true }).click()
  await expect(page.getByRole("button", { name: "Simpan Merchant & buka dashboard", exact: true })).toBeEnabled()
})

test("Merchant create and edit use images while active payments keep both QRIS inputs locked", async ({ page, request }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email/provider fixtures")
  await verifiedAccount(page, request)
  const original = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0164120002zh0102店铺6304F8E8"
  const onboarding = await page.request.post("/api/v1/onboarding", { headers: headers(), data: {
    name: "Original shop", code: "original", provider: "shopeepay", provider_token: "fixture-only", whatsapp: "+6281234567890", qris_payload: original,
  } })
  expect(onboarding.status()).toBe(201)
  const first = (await onboarding.json()).data
  await page.goto("/merchant")
  await page.getByRole("link", { name: "Tambah Merchant", exact: true }).click()
  await page.getByLabel("Nama Merchant", { exact: true }).fill("Image shop")
  await page.getByLabel("Kode Merchant", { exact: true }).fill("image")
  await page.getByLabel("Koneksi provider", { exact: true }).selectOption(first.connection.id)
  await page.getByLabel("WhatsApp", { exact: true }).fill("081234567890")
  await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture("valid.jpg"))
  await expect(page.getByLabel("QRIS statis (teks)", { exact: true })).toHaveValue(payload)
  await page.getByRole("button", { name: "Simpan Merchant", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Image shop", exact: true })).toBeVisible()
  await editMerchant(page, "original")
  const text = page.getByLabel("QRIS statis (teks)", { exact: true })
  await expect(text).toHaveValue(original)
  await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture("dynamic.png"))
  await expect(text).not.toHaveValue(original)
  await page.getByRole("button", { name: "Simpan perubahan", exact: true }).click()
  await expect(text).toHaveAttribute("aria-invalid", "true")
  expect((await (await page.request.get(`/api/v1/dashboard/merchants/${first.id}`)).json()).data.qris_payload).toBe(original)
  await page.getByLabel("Gambar QRIS", { exact: true }).setInputFiles(fixture("valid.png"))
  await expect(text).toHaveValue(payload)
  await page.getByRole("button", { name: "Simpan perubahan", exact: true }).click()
  await expect(page.getByRole("button", { name: "Opsi original", exact: true })).toBeEnabled()
  expect((await (await page.request.get(`/api/v1/dashboard/merchants/${first.id}`)).json()).data.qris_payload).toBe(payload)
  const payment = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers(), "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "original", amount: 1000 } })
  expect(payment.status()).toBe(201)
  await page.reload()
  await editMerchant(page, "original")
  await expect(page.getByLabel("Gambar QRIS", { exact: true })).toBeDisabled()
  await expect(text).toBeDisabled()
  await expect(page.getByRole("button", { name: "Gunakan teks", exact: true })).toBeDisabled()
})
