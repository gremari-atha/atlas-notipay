import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"

export type CreditEntry = {
  id: string; kind: string; source_id: string; delta: number; balance_after: number; balance_after_exact: string; created_at: string
  adjustment_id?: string; payment_id?: string; source_reference?: string
}

export type CreditHistory = { balance: number; balance_exact: string; entries: CreditEntry[] }

export const readCredits = createServerFn({ method: "GET" }).handler(async (): Promise<CreditHistory> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Riwayat Kredit belum tersedia.")
  const response = await fetch(new URL("/api/v1/credits", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (!response.ok) throw new Error("Riwayat Kredit belum dapat dimuat.")
  return (await response.json()).data
})
