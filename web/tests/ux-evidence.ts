import { mkdir } from "node:fs/promises"
import { expect, type Page } from "@playwright/test"
import AxeBuilder from "@axe-core/playwright"

// Only synthetic, non-secret states belong in these captures.
export async function captureUX(page: Page, name: string) {
  if (!process.env.UX_EVIDENCE_ROOT) return
  const directory = `${process.env.UX_EVIDENCE_ROOT}/${name}`
  await mkdir(directory, { recursive: true })
  for (const theme of ["terang", "gelap"] as const) {
    await page.getByRole("button", { name: theme === "terang" ? "Tema terang" : "Tema gelap", exact: true }).click()
    for (const width of [360, 768, 1440]) {
       await page.setViewportSize({ width, height: 900 })
       await page.evaluate(() => scrollTo(0, 0))
      await page.evaluate(async () => { await document.fonts.ready; await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {}))) })
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      expect((await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze()).violations).toEqual([])
      await page.screenshot({ path: `${directory}/${theme}-${width}.png`, fullPage: true })
    }
  }
}
