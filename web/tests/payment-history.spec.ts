import { randomBytes } from "node:crypto"
import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

test("history searches duplicate references, pages without creating payments, and copies original snapshots", async ({ page, request, context }) => {
  test.skip(!process.env.TEST_EMAIL_URL, "Requires isolated email fixture")
  const headers = { Origin: process.env.TEST_ORIGIN! }
  const email = `history.${randomBytes(8).toString("hex")}@example.test`
  expect((await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })).status()).toBe(201)
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(process.env.TEST_ORIGIN!))).searchParams.get("token")
  expect((await page.request.post("/api/v1/auth/verify", { headers, data: { token } })).ok()).toBe(true)
  expect((await page.request.post("/api/v1/onboarding", { headers, data: { name: "Toko Historis", code: "history", provider: "shopeepay", provider_token: "private-history-token", whatsapp: "+6281234567890", qris_payload: "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50" } })).status()).toBe(201)
  await page.goto("/dashboard")
  await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Transaksi", exact: true }).click()
  await expect(page.getByText("Belum ada transaksi", { exact: true })).toBeVisible()
  const originals = []
  for (let i = 0; i < 12; i++) {
    const response = await page.request.post("/api/v1/dashboard/transactions", { headers: { ...headers, "Idempotency-Key": randomBytes(16).toString("hex") }, data: { merchant_code: "history", amount: 100, mode: i === 0 ? "qris_payload" : "payment_page", reference_id: i < 2 ? "order & 界" : `other-${i}` } })
    expect(response.status()).toBe(201)
    originals.push((await response.json()).data)
  }
  await page.reload()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(10)
  await page.getByLabel("Kode Merchant", { exact: true }).fill("draft-not-submitted")
  await page.getByRole("button", { name: "Reset filter", exact: true }).click()
  await expect(page.getByLabel("Kode Merchant", { exact: true })).toHaveValue("")
  await page.getByRole("button", { name: "Halaman berikutnya" }).click()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(2)
  const secondPage = page.url()
  const deepPage = new URL(secondPage)
  const cursorStack = JSON.parse(deepPage.searchParams.get("cursors")!) as string[]
  // A long browsing context must not silently reset to page one. Reusing this
  // fixture cursor avoids manufacturing 1,000 payments just to exercise URL state.
  deepPage.searchParams.set("cursors", JSON.stringify(["", ...Array(100).fill(cursorStack[1])]))
  await page.goto(deepPage.href)
  await expect(page.getByText("Halaman 101", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(2)
  await page.goto(secondPage)
  await page.getByRole("link", { name: /^Detail transaksi / }).first().click()
  await page.getByRole("link", { name: "Kembali ke hasil transaksi", exact: true }).click()
  await expect(page).toHaveURL(secondPage)
  await expect(page.getByText("Halaman 2", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(2)
  await page.getByRole("button", { name: "Halaman sebelumnya" }).click()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(10)
  await expect(page.getByLabel("Reference ID", { exact: true })).not.toBeVisible()
  const advanced = page.getByRole("button", { name: "Filter lanjutan", exact: true })
  await advanced.focus()
  await page.keyboard.press("Enter")
  await page.getByLabel("Reference ID", { exact: true }).fill("order & 界")
  await page.getByLabel("Kode Merchant", { exact: true }).fill("history")
  await page.getByLabel("Status", { exact: true }).selectOption("pending")
  await page.getByLabel("Dibuat sejak (WIB, inklusif)", { exact: true }).fill("2020-01-01T00:00")
  await page.getByLabel("Dibuat sebelum (WIB, eksklusif)", { exact: true }).fill("2099-01-01T00:00")
  const searchRequest = page.waitForRequest(req => req.method() === "GET" && req.url().includes("/api/v1/dashboard/transactions?"))
  await page.getByRole("button", { name: "Cari transaksi" }).click()
  expect(new URL((await searchRequest).url()).searchParams.get("created_from")).toBe("2020-01-01T00:00:00+07:00")
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(2)
  await expect(page.getByLabel("Filter aktif")).toContainText("order & 界")
  const filteredURL = page.url()
  await page.getByRole("link", { name: /^Detail transaksi / }).first().click()
  await page.goBack()
  await expect(page).toHaveURL(filteredURL)
  await expect(page.getByLabel("Reference ID", { exact: true })).toHaveValue("order & 界")
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(2)
  await expect(page.getByRole("button", { name: "Halaman berikutnya" })).toBeDisabled()
  const axe = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()
  expect(axe.violations).toEqual([])
  for (const width of [360, 1440]) { await page.setViewportSize({ width, height: 900 }); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true) }
  await page.getByLabel("ID transaksi", { exact: true }).fill("missing")
  await page.getByRole("button", { name: "Cari transaksi" }).click()
  await expect(page.getByText("Tidak ada transaksi sesuai filter", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Reset filter" }).click()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(10)
  // Control only the browser transport. A failed read is not an empty history.
  let release!: () => void
  const delayed = new Promise<void>(resolve => { release = resolve })
  await page.route("**/api/v1/dashboard/transactions?**", async route => {
    await delayed
    await route.fulfill({ status: 503, json: { error: { code: "database_unavailable", message: "Riwayat sementara tidak tersedia." } } })
  })
  await page.getByRole("button", { name: "Cari transaksi" }).click()
  await expect(page.getByText("Memuat riwayat transaksi…", { exact: true })).toBeVisible()
  release()
  await expect(page.getByRole("alert")).toContainText("Riwayat sementara tidak tersedia.")
  await expect(page.getByText("Belum ada transaksi", { exact: true })).toHaveCount(0)
  await page.unroute("**/api/v1/dashboard/transactions?**")
  await page.getByRole("button", { name: "Coba lagi", exact: true }).click()
  await expect(page.getByRole("link", { name: /^Detail transaksi / })).toHaveCount(10)
  await page.getByRole("button", { name: "Filter lanjutan", exact: true }).click()
  await page.getByLabel("ID transaksi", { exact: true }).fill(originals[0].id)
  await page.getByRole("button", { name: "Cari transaksi" }).click()
  await page.getByRole("link", { name: `Detail transaksi ${originals[0].id}`, exact: true }).click()
  await expect(page.getByLabel("Payload QRIS tersimpan")).not.toBeVisible()
  const technical = page.getByRole("button", { name: "Teknis dan integrasi", exact: true })
  await technical.focus()
  await page.keyboard.press("Enter")
  await expect(page.getByText("Mode: qris_payload", { exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Rincian pembayaran", exact: true }).click()
  await expect(page.getByText("Reference ID: order & 界", { exact: true })).toBeVisible()
  await expect(page.getByText("Belum ada bukti provider yang dikaitkan.", { exact: true })).toBeVisible()
  await context.grantPermissions(["clipboard-read", "clipboard-write"])
  for (const [button, expected] of [["Salin payment link", originals[0].payment_url], ["Salin payload QRIS", originals[0].qris_payload]]) {
    await page.getByRole("button", { name: button, exact: true }).click()
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(expected)
  }
  const afterCopy = (await (await page.request.get("/api/v1/dashboard/transactions?limit=100")).json()).data
  expect(afterCopy.items.map((item: { id: string }) => item.id).sort()).toEqual(originals.map(item => item.id).sort())
  for (const width of [360, 1440]) { await page.setViewportSize({ width, height: 900 }); expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true) }
  await page.goto("/transaksi/AAAAAAAAAAAAAAAAAAAAAAAAAA")
  await expect(page.getByRole("heading", { name: "Pembayaran tidak ditemukan", exact: true })).toBeVisible()
})
