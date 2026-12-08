import { expect, test } from "@playwright/test"
import { formatDate, formatDateTime, inputWIB } from "../src/lib/date-format"
import { calendarBounds, periodBounds } from "../src/lib/payment-period"
import { paymentReturnTo } from "../src/lib/payment-search"
import { queryStrings } from "../src/lib/admin-operations"
import { merchantReturnTo } from "../src/lib/merchant-navigation"

test.use({ trace: "off" })

test("Merchant editors only return to their filtered list", () => {
  for (const value of [null, "https://example.test/merchant", "//example.test/merchant", "/akun", "/merchant/baru"]) expect(merchantReturnTo(value)).toBe("/merchant")
  expect(merchantReturnTo("/merchant?q=toko+%26+outlet&scope=archived&next=https://example.test#secret")).toBe("/merchant?q=toko+%26+outlet&scope=archived")
  expect(merchantReturnTo("/merchant?scope=invalid")).toBe("/merchant")
})

test("operational cursor prefixes preserve the same opaque cursor budget", () => {
  const cursor = "opaque".repeat(200)
  expect(queryStrings({ cursor, webhook_cursor: cursor, connection_cursor: cursor }, ["cursor", "webhook_cursor", "connection_cursor"])).toEqual({ cursor, webhook_cursor: cursor, connection_cursor: cursor })
  expect(queryStrings({ job_cursor: "x".repeat(2049) }, ["job_cursor"])).toEqual({})
})

test("payment detail return destinations reject external and unknown paths", () => {
  for (const value of ["https://example.test", "//example.test", "/transaksi/../akun", "/kredit?next=https://example.test", "/kredit#unknown"]) expect(paymentReturnTo(value)).toBe("/transaksi")
  expect(paymentReturnTo("/transaksi?status=pending&cursors=%5B%22%22%5D")).toContain("status=pending")
  for (const value of ["/kredit#isi", "/kredit#pembelian", "/kredit#riwayat"]) expect(paymentReturnTo(value)).toBe(value)
})

test("calendar periods preserve inclusive days and freeze Jakarta boundaries", () => {
  expect(calendarBounds("2026-12-04", "2026-12-06")).toEqual({ created_from: "2026-12-04T00:00:00+07:00", created_before: "2026-12-07T00:00:00+07:00" })
  expect(calendarBounds("2026-12-31", "2026-12-31").created_before).toBe("2027-01-01T00:00:00+07:00")
  const now = new Date("2026-12-31T17:30:00Z")
  expect(periodBounds("today", now)).toEqual({ created_from: "2027-01-01T00:00:00+07:00", created_before: "2027-01-02T00:00:00+07:00" })
  expect(periodBounds("week", now).created_from).toBe("2026-12-26T00:00:00+07:00")
  expect(periodBounds("month", now).created_from).toBe("2027-01-01T00:00:00+07:00")
  expect(periodBounds("month", now).created_before).toBe("2027-02-01T00:00:00+07:00")
})

test("human dates use Jakarta across midnight, month and year boundaries", () => {
  for (const zone of ["UTC", "Asia/Jakarta", "America/Los_Angeles"]) {
    const previous = process.env.TZ
    process.env.TZ = zone
    try {
      expect(formatDateTime("2026-12-04T07:30:00Z")).toBe("4 Desember 2026, 14.30 WIB")
      expect(formatDateTime("2026-12-31T17:00:00Z")).toBe("1 Januari 2027, 00.00 WIB")
      expect(formatDate("2026-11-30T17:00:00Z")).toBe("1 Desember 2026")
      expect(formatDateTime("2026-12-04T07:30:15Z", true)).toBe("4 Desember 2026, 14.30.15 WIB")
      expect(inputWIB("2026-12-03T17:30:00Z")).toBe("2026-12-04T00:30")
    } finally { if (previous === undefined) delete process.env.TZ; else process.env.TZ = previous }
  }
  expect(formatDateTime(null)).toBe("Belum tersedia")
  expect(formatDateTime("invalid")).toBe("Waktu tidak valid")
})

test("checkout dates remain identical after hydration in different browser timezones", async ({ browser, request }) => {
  test.skip(!process.env.TEST_PAYMENT_URL, "Requires synthetic checkout fixture")
  const paymentURL = process.env.TEST_PAYMENT_URL!
  const token = new URL(paymentURL).pathname.split("/").pop()
  const data = (await (await request.get(`${process.env.TEST_ORIGIN}/api/v1/public/payments/${token}`)).json()).data
  for (const timezoneId of ["UTC", "Asia/Jakarta", "America/Los_Angeles"]) {
    const context = await browser.newContext({ timezoneId })
    try {
      const page = await context.newPage()
      const errors: string[] = []
      page.on("pageerror", error => errors.push(error.message))
      await page.goto(paymentURL)
      await page.getByRole("button", { name: "Detail pembayaran", exact: true }).click()
      await expect(page.locator("time")).toContainText(formatDateTime(data.expires_at))
      expect(errors).toEqual([])
    } finally { await context.close() }
  }
})
