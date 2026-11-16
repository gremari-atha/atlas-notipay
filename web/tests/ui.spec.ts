import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

for (const scheme of ["light", "dark"] as const) {
  test(`primary action keeps WCAG AA contrast while hovered in ${scheme} mode`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: scheme })
    await page.goto("/masuk")
    const action = page.getByRole("button", { name: "Masuk", exact: true })
    await action.hover()
    await page.evaluate(async () => { await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
    const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa"]).analyze()
    expect(result.violations).toEqual([])
  })
}

test("saved theme is never replaced by the opposite system theme during hydration", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" })
  await page.addInitScript(() => {
    localStorage.setItem("atlas-theme", "dark")
    const history: string[] = []
    Object.defineProperty(window, "themeHistory", { value: history })
    new MutationObserver(records => {
      for (const record of records) {
        if (record.target === document.documentElement) {
          history.push(record.oldValue ?? "", document.documentElement.className)
        }
      }
    }).observe(document, { subtree: true, attributes: true, attributeFilter: ["class"], attributeOldValue: true })
  })
  await page.goto("/")
  await expect(page.getByRole("button", { name: "Tema gelap" })).toHaveAttribute("aria-pressed", "true")
  const history = await page.evaluate(() => Reflect.get(window, "themeHistory") as string[])
  expect(history).not.toContain("light")
})

test("theme supports keyboard selection, persistence, and live system changes", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" })
  await page.goto("/")
  await page.keyboard.press("Tab")
  await expect(page.getByRole("link", { name: "Lewati ke konten" })).toBeFocused()
  await page.keyboard.press("Enter")
  await expect(page).toHaveURL(/#main$/)

  await page.getByRole("button", { name: "Tema terang" }).focus()
  await page.keyboard.press("Space")
  await expect(page.getByRole("button", { name: "Tema terang" })).toHaveAttribute("aria-pressed", "true")
  await page.keyboard.press("ArrowRight")
  await page.keyboard.press("Space")
  await expect(page.getByRole("button", { name: "Tema gelap" })).toHaveAttribute("aria-pressed", "true")
  await expect(page.locator("html")).toHaveClass("dark")
  await page.reload()
  await expect(page.locator("html")).toHaveClass("dark")
  await expect(page.getByRole("button", { name: "Tema gelap" })).toHaveAttribute("aria-pressed", "true")
  await page.getByRole("button", { name: "Tema sistem" }).click()
  await expect(page.locator("html")).toHaveClass("light")
  await page.emulateMedia({ colorScheme: "dark" })
  await expect(page.locator("html")).toHaveClass("dark")
  await page.getByRole("button", { name: "Tema terang" }).click()
  await expect(page.locator("html")).toHaveClass("light")
})

for (const width of [360, 768, 1440]) {
  test(`landing and information pages fit a ${width}px viewport`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 })
    for (const path of ["/", "/syarat", "/privasi", "/mulai"]) {
      await page.goto(path)
      await expect(page.locator("h1")).toBeVisible()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
    }
    await expect(page.getByRole("link", { name: "Hubungi Atlas: support@example.test" })).toHaveAttribute("href", "mailto:support@example.test")
  })
}

for (const scheme of ["light", "dark"] as const) {
  test(`initial surfaces have no detected WCAG A/AA violations in ${scheme} mode`, async ({ page }, info) => {
    await page.emulateMedia({ colorScheme: scheme })
    for (const path of ["/", "/syarat", "/privasi", "/mulai"]) {
      await page.goto(path)
      await page.evaluate(() => document.fonts.ready)
      const results = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze()
      expect(results.violations, `${path} (${scheme})`).toEqual([])
      if (path === "/") await page.screenshot({ path: info.outputPath(`landing-${scheme}.png`), fullPage: true })
    }
  })
}
