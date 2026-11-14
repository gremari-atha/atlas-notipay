import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { AuthError, type Account } from "@/lib/session"
import type { Payment } from "@/lib/payment"

export type ProviderConnection = {
  id: string; provider: "shopeepay"; status: "untested" | "healthy" | "temporary_failure" | "credentials_rejected"; token: string
  last_checked_at: string | null; last_failure: "" | "temporary" | "credential_rejected" | "incomplete" | "unclassified"
  diagnostic: { http_status: number; failure: string; codes: string[]; body: { redacted: boolean; code?: number; record_count?: number; list?: { amount?: string; status?: number; createTime?: number; paymentMethod?: number; transactionType?: number; service?: number }[] } } | null
  diagnostic_state: "unavailable" | "available" | "expired"
  diagnostic_recorded_at: string | null; diagnostic_expires_at: string | null
}

export type Merchant = {
  id: string
  name: string
  code: string
  connection: ProviderConnection
  outlet_filter: string
  unique_code_min: string
  unique_code_max: string
  whatsapp: string
  webhook_url: string
  webhook_secret: string
  archived: boolean
}

export type Dashboard = {
  user: Account
  merchants: Merchant[]
  payments: Payment[]
  credits: {
    balance: number
    entries: { id: string; kind: string; delta: number; balance_after: number; created_at: string }[]
  }
}

export const readDashboard = createServerFn({ method: "GET" }).handler(async (): Promise<Dashboard> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Dashboard belum tersedia.")
  const response = await fetch(new URL("/api/v1/dashboard", process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" },
    cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (!response.ok) throw new Error("Dashboard belum tersedia atau akses akun dibatasi.")
  return (await response.json()).data
})

export async function saveFirstMerchant(values: FormData) {
  const input: Record<string, string> = {}
  for (const name of ["name", "code", "qris_payload", "provider_token", "outlet_filter", "whatsapp", "webhook_url"]) {
    input[name] = String(values.get(name) ?? "")
  }
  input.provider = "shopeepay"
  // Keep range integers exact all the way to Go's int64 decoder. Number() would
  // silently round values above 2^53. Only validated digit literals enter JSON.
  const bounds = ["unique_code_min", "unique_code_max"].map(name => {
    const raw = String(values.get(name) ?? "").trim()
    if (!/^[0-9]{1,19}$/.test(raw) || BigInt(raw) > 9223372036854775807n) {
      throw new AuthError("validation_error", "Periksa rentang Kode unik.", { [name]: "Isi bilangan bulat dari 0 hingga 9223372036854775807." })
    }
    return `"${name}":${BigInt(raw).toString()}`
  })
  const body = `${JSON.stringify(input).slice(0, -1)},${bounds.join(",")}}`
  let response: Response
  try {
    response = await fetch("/api/v1/onboarding", {
      method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" },
      body, signal: AbortSignal.timeout(10000),
    })
  } catch {
    throw new AuthError("network_error", "Koneksi terputus. Muat ulang untuk memeriksa hasil penyimpanan; Merchant yang sudah tersimpan tidak dibuat ulang.")
  }
  const result = await response.json()
  if (!response.ok) throw new AuthError(result.error.code, result.error.message, result.error.fields)
}
