import type { Page } from "@playwright/test"

export async function merchantAction(page: Page, code: string, action: string) {
  await page.getByRole("button", { name: `Opsi ${code}`, exact: true }).click()
  await page.getByRole("menuitem", { name: action, exact: true }).click()
}
export const editMerchant = (page: Page, code: string) => merchantAction(page, code, "Edit Merchant")
