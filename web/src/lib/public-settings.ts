import { createIsomorphicFn } from "@tanstack/react-start"

export type PublicSettings = {
  rate_percent: string
  payment_expiry_seconds: number
  support_email?: string
}

// Only the server branch contains the internal address. Browser requests always
// use the public same-origin /api prefix; neither branch has database access.
const settingsURL = createIsomorphicFn()
  .server(() => {
    if (!process.env.API_INTERNAL_URL) throw new Error("API_INTERNAL_URL is required")
    return new URL("/api/v1/public/settings", process.env.API_INTERNAL_URL).toString()
  })
  .client(() => "/api/v1/public/settings")

export async function readPublicSettings(): Promise<PublicSettings> {
  const response = await fetch(settingsURL(), { cache: "no-store", signal: AbortSignal.timeout(3000) })
  if (!response.ok) throw new Error("Konfigurasi layanan belum tersedia.")
  const { data } = await response.json()
  if (
    !data || typeof data.rate_percent !== "string" || !/^\d+(\.\d+)?$/.test(data.rate_percent) ||
    !Number.isSafeInteger(data.payment_expiry_seconds) || data.payment_expiry_seconds <= 0 ||
    (data.support_email !== undefined && typeof data.support_email !== "string")
  ) throw new Error("Konfigurasi layanan tidak valid.")
  return data
}

// Formatting only: do not convert a precise tariff to a floating-point value.
export function formatRate(rate: string) {
  return `${rate.replace(/(\.\d*?)0+$/, "$1").replace(/\.$/, "").replace(".", ",")}%`
}
