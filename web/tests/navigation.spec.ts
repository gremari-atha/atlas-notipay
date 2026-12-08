import { expect, test, type Page } from "@playwright/test"
import { randomBytes } from "node:crypto"
import AxeBuilder from "@axe-core/playwright"

test.use({ trace: "off" })

async function userSession(page: Page) {
  await page.context().addCookies([{ name: "atlas_session", value: process.env.TEST_CHECKOUT_SESSION!, url: process.env.TEST_ORIGIN! }])
}

test("Pengguna keeps the same task navigation, account controls and active destination across pages", async ({ page }) => {
  await userSession(page)
  for (const path of ["/masuk", "/mulai"]) {
    await page.goto(path)
    await expect(page).toHaveURL(/\/dashboard$/)
  }
  await page.goto("/dashboard")
  const nav = page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true })
  await expect(nav.getByRole("link", { name: "Ringkasan", exact: true })).toHaveAttribute("aria-current", "page")
  await nav.getByRole("link", { name: "Merchant", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Merchant", exact: true })).toBeVisible()
  await expect(nav.getByRole("link", { name: "Merchant", exact: true })).toHaveAttribute("aria-current", "page")
  await expect(page.getByRole("button", { name: "Keluar", exact: true })).toHaveCount(1)
  await expect(page.getByRole("contentinfo")).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Cara kerja", exact: true })).toHaveCount(0)
  await nav.getByRole("link", { name: "Kredit", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Kredit", exact: true })).toBeVisible()
  await expect(nav.getByRole("link", { name: "Kredit", exact: true })).toHaveAttribute("aria-current", "page")
  await nav.getByRole("link", { name: "Akun", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Akun Anda", exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Keluar", exact: true })).toHaveCount(1)
})

test("Atlas workspace has a full-height collapsible sidebar and compact shared component tokens", async ({ page }) => {
  await userSession(page)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto("/dashboard")
  const sidebar = page.locator("#workspace-sidebar")
  await expect(sidebar).toBeVisible()
  await expect(sidebar).toHaveCSS("height", "900px")
  expect((await sidebar.boundingBox())!.y).toBe(0)
  const nav = page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true })
  await expect(nav.locator("a svg")).toHaveCount(9)
  const content = page.getByRole("main")
  const before = (await content.boundingBox())!.width
  await page.getByRole("button", { name: "Tutup sidebar", exact: true }).click()
  await expect(sidebar).toBeHidden()
  expect((await content.boundingBox())!.width).toBeGreaterThan(before)
  await page.getByRole("button", { name: "Buka sidebar", exact: true }).click()
  await expect(sidebar).toBeVisible()
  await expect(nav.getByRole("link", { name: "Ringkasan", exact: true })).toHaveAttribute("aria-current", "page")
  await expect(page.getByRole("link", { name: "Buat pembayaran", exact: true })).toHaveCSS("border-radius", "6.4px")
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(sidebar).toBeHidden()
  await expect(page.getByRole("button", { name: "Buka menu", exact: true })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test("workspace dashboards and reference pages fit desktop and mobile in both themes", async ({ page }, info) => {
  test.setTimeout(120000)
  for (const role of ["user", "admin"]) {
    await page.context().clearCookies()
    if (role === "user") await userSession(page)
    else await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
    for (const path of role === "user" ? ["/dashboard", "/koneksi", "/transaksi"] : ["/admin", "/admin/pengguna"]) {
      await page.goto(path)
      for (const width of [390, 1024, 1440]) {
        await page.setViewportSize({ width, height: 900 })
        for (const theme of ["terang", "gelap"]) {
          await page.getByRole("button", { name: `Tema ${theme}`, exact: true }).click()
          await expect(page.locator('[data-slot="skeleton"]')).toHaveCount(0)
          await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
          expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), `${path} ${width} ${theme}`).toBe(true)
          expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze()).violations, `${path} ${width} ${theme}`).toEqual([])
          await page.screenshot({ path: info.outputPath(`${path.replaceAll("/", "-")}-${width}-${theme}.png`), fullPage: true })
        }
      }
    }
  }
})

test("Admin navigation is separate from Pengguna and old deep links keep their destination", async ({ page }) => {
  await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
  await page.goto("/")
  await expect(page.getByRole("main").getByRole("link", { name: "Daftar", exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: "Dashboard", exact: true })).toHaveCount(0)
  await page.goto("/dashboard")
  await expect(page).toHaveURL(/\/masuk$/)
  await page.goto("/admin/transaksi?kind=payment&status=active")
  const nav = page.getByRole("navigation", { name: "Navigasi Admin", exact: true })
  await expect(nav.getByRole("link", { name: "Transaksi", exact: true })).toHaveAttribute("aria-current", "page")
  await expect(nav.getByRole("link", { name: "Ringkasan", exact: true })).not.toHaveAttribute("aria-current", "page")
  await expect(page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true })).toHaveCount(0)
  await expect(page.getByRole("link", { name: "Cara kerja", exact: true })).toHaveCount(0)
  await nav.getByRole("link", { name: "Pengaturan global", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Pengaturan global", exact: true })).toBeVisible()
  await expect(nav.getByRole("link", { name: "Pengaturan global", exact: true })).toHaveAttribute("aria-current", "page")
  await page.context().clearCookies()
  await userSession(page)
  await page.goto("/admin/pengaturan")
  await expect(page).toHaveURL(/\/admin\/masuk$/)
  await page.goto("/dashboard#kredit")
  await expect(page.getByRole("heading", { name: "Mutasi Kredit", exact: true })).toBeInViewport()
  await page.goto("/transaksi/baru")
  await expect(page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Transaksi", exact: true })).toHaveAttribute("aria-current", "page")
})

test("a protected Pengguna page stops showing data after a failed session check and redirects after expiry", async ({ page }) => {
  await userSession(page)
  await page.goto("/merchant")
  await expect(page.getByRole("heading", { name: "Merchant", exact: true })).toBeVisible()
  // A rendered SSR heading alone does not mean visibility/focus listeners have
  // hydrated. The live bell confirms the client session lifecycle is running.
  await expect(page.getByRole("link", { name: /Notifikasi: \d+ belum dibaca/ })).toBeVisible()
  await page.route("**/api/v1/auth/me", route => route.fulfill({ status: 503, json: { error: { code: "database_unavailable" } } }))
  await page.evaluate(() => window.dispatchEvent(new Event("focus")))
  await expect(page.getByRole("heading", { name: "Akses akun belum tersedia", exact: true })).toBeVisible()
  await expect(page.getByRole("button", { name: "Keluar", exact: true })).toHaveCount(1)
  await expect(page.getByRole("heading", { name: "Merchant", exact: true })).toHaveCount(0)
  await expect.poll(() => new URL(page.url()).pathname).toBe("/merchant")
  await page.unroute("**/api/v1/auth/me")
  await page.getByRole("link", { name: "Coba muat ulang", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Merchant", exact: true })).toBeVisible()
  await page.getByRole("button", { name: "Tema gelap", exact: true }).click()
  await expect(page.locator("html")).toHaveClass("dark")
  await page.context().clearCookies()
  await page.context().addCookies([{ name: "atlas_session", value: "expired-session", url: process.env.TEST_ORIGIN! }])
  const expiredCheck = page.waitForResponse(response => response.url().endsWith("/api/v1/auth/me") && response.status() === 401)
  await page.evaluate(() => window.dispatchEvent(new Event("focus")))
  await expiredCheck
  await expect(page).toHaveURL(/\/masuk$/)
  await expect(page.getByRole("heading", { name: "Merchant", exact: true })).toHaveCount(0)
})

test("visual evidence compares page contexts and navigation on mobile and desktop", async ({ page, request }, info) => {
  test.setTimeout(90000)
  async function capture(name: string) {
    if (new URL(page.url()).pathname === "/admin/transaksi") {
      const filter = page.getByRole("button", { name: "Terapkan filter hasil transaksi", exact: true, includeHidden: true })
      await expect(filter).toBeEnabled()
      await expect(filter).toHaveCSS("opacity", "1")
    }
    await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations, name).toEqual([])
    await page.screenshot({ path: info.outputPath(`${name}.png`), fullPage: !name.includes("-menu-") })
  }
  const origin = process.env.TEST_ORIGIN!
  const email = `visual-navigation.${randomBytes(8).toString("hex")}@example.test`
  const headers = { Origin: origin }
  await page.request.post("/api/v1/auth/register", { headers, data: { email, password: "correct horse battery staple" } })
  const mail = await request.get(`${process.env.TEST_EMAIL_URL}/messages?to=${encodeURIComponent(email)}`, { headers: { Authorization: `Bearer ${process.env.TEST_EMAIL_KEY}` } })
  const token = new URL((await mail.json())[0].text.split("\n").find((line: string) => line.startsWith(origin))).searchParams.get("token")
  await page.request.post("/api/v1/auth/verify", { headers, data: { token } })
  const setupCookies = await page.context().cookies()
  for (const width of [360, 1440]) {
    await page.setViewportSize({ width, height: 900 })
    await page.context().clearCookies()
    await page.goto("/")
    await capture(`landing-guest-${width}`)
    await page.goto("/masuk")
    await capture(`login-${width}`)
    await page.context().addCookies(setupCookies)
    await page.goto("/onboarding")
    await capture(`onboarding-${width}`)
    await userSession(page)
    await page.goto("/")
    await capture(`landing-user-${width}`)
    for (const path of ["merchant", "kredit"]) {
      if (width === 360) {
        await page.goto(`/${path}`)
        await page.getByRole("button", { name: "Buka menu", exact: true }).click()
        await capture(`user-${path}-menu-${width}`)
        await page.keyboard.press("Escape")
      } else if (path === "merchant") await page.goto("/merchant")
      else {
        await page.getByRole("navigation", { name: "Navigasi Pengguna", exact: true }).getByRole("link", { name: "Kredit", exact: true }).click()
        await expect(page.getByRole("heading", { name: "Kredit", exact: true })).toBeVisible()
      }
      await capture(`user-${path}-${width}`)
    }
    await page.context().clearCookies()
    await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: origin }])
    for (const path of ["transaksi", "pengaturan"]) {
      if (width === 360) {
        await page.goto(`/admin/${path}`)
        await page.getByRole("button", { name: "Buka menu", exact: true }).click()
        await capture(`admin-${path}-menu-${width}`)
        await page.keyboard.press("Escape")
      } else if (path === "transaksi") await page.goto("/admin/transaksi")
      else {
        await page.getByRole("navigation", { name: "Navigasi Admin", exact: true }).getByRole("link", { name: "Pengaturan global", exact: true }).click()
        await expect(page.getByRole("heading", { name: "Pengaturan global", exact: true })).toBeVisible()
      }
      await capture(`admin-${path}-${width}`)
    }
  }
})

test("mobile menus manage focus and close on navigation in marketing, Pengguna and Admin contexts", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 900 })
  for (const role of ["marketing", "user", "admin"]) {
    await page.context().clearCookies()
    if (role === "user") await userSession(page)
    if (role === "admin") await page.context().addCookies([{ name: "atlas_admin_session", value: process.env.TEST_GRANT_ADMIN_SESSION!, url: process.env.TEST_ORIGIN! }])
    await page.goto(role === "marketing" ? "/" : role === "user" ? "/merchant" : "/admin/transaksi")
    const trigger = page.getByRole("button", { name: "Buka menu", exact: true })
    await trigger.focus()
    await page.keyboard.press("Enter")
    const menu = page.getByRole("dialog", { name: "Menu navigasi", exact: true })
    await expect(menu).toBeVisible()
    await expect.poll(() => menu.evaluate(element => element.contains(document.activeElement))).toBe(true)
    await page.keyboard.press("Shift+Tab")
    await expect.poll(() => menu.evaluate(element => element.contains(document.activeElement))).toBe(true)
    await page.keyboard.press("Escape")
    await expect(menu).toBeHidden()
    await expect(trigger).toBeFocused()
    await trigger.click()
    const target = role === "marketing" ? "Tarif & Kredit" : role === "user" ? "Kredit" : "Pengaturan global"
    await menu.getByRole("link", { name: target, exact: true }).click()
    await expect(menu).toBeHidden()
    await expect(page).toHaveURL(role === "marketing" ? /#kredit$/ : role === "user" ? /\/kredit$/ : /\/admin\/pengaturan$/)
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    if (role !== "marketing") {
      await expect(page.getByRole("heading", { level: 1 })).toBeFocused()
      await trigger.click()
      await expect(menu.getByRole("link", { name: target, exact: true })).toHaveAttribute("aria-current", "page")
      await expect(menu.getByRole("button", { name: role === "admin" ? "Keluar Admin" : "Keluar", exact: true })).toBeVisible()
      await page.keyboard.press("Escape")
      await expect(trigger).toBeFocused()
      const theme = page.getByRole("button", { name: "Tema gelap", exact: true })
      await theme.focus()
      // A later, non-menu navigation must not reuse the menu's focus request.
      await page.getByRole("navigation", { name: "Jalur halaman", exact: true }).getByRole("link", { name: role === "admin" ? "Dashboard Admin" : "Dashboard", exact: true }).evaluate((element: HTMLAnchorElement) => element.click())
      await expect(page).toHaveURL(role === "admin" ? /\/admin$/ : /\/dashboard$/)
      await expect(page.getByRole("heading", { name: role === "admin" ? "Dashboard Admin" : "Dashboard", exact: true })).toBeVisible()
      await expect(theme).toBeFocused()
    }
  }
})
