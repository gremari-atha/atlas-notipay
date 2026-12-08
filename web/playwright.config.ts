import { defineConfig, devices } from "@playwright/test"

export default defineConfig({
  testDir: "./tests",
  outputDir: `${process.env.TEST_RESULTS_ROOT ?? "test-results"}/${process.env.TEST_STAGE ?? "browser"}`,
  testMatch: process.env.TEST_OUTAGE ? "**/outage.spec.ts" : ["**/provider-session.spec.ts", "**/date-format.spec.ts", "**/navigation.spec.ts", "**/landing.spec.ts", "**/ui.spec.ts", "**/auth.spec.ts", "**/google.spec.ts", "**/password-reset.spec.ts", "**/admin.spec.ts", "**/admin-settings.spec.ts", "**/admin-operations.spec.ts", "**/dashboard.spec.ts", "**/user-dashboard.spec.ts", "**/payment.spec.ts", "**/payment-history.spec.ts", "**/merchant.spec.ts", "**/qris-image.spec.ts", "**/api-key.spec.ts", "**/webhook.spec.ts", "**/notification.spec.ts", "**/retention.spec.ts", "**/credit-purchase.spec.ts", "**/credit-adjustment.spec.ts", "**/admin-credit-grant.spec.ts", "**/account-restriction.spec.ts", "**/zz-admin-credit-batch.spec.ts"],
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: "list",
  use: { baseURL: process.env.TEST_ORIGIN ?? "http://127.0.0.1:8080", trace: "retain-on-failure" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
})
