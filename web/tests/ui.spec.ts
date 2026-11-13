import { expect, test } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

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
