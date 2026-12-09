import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { AuthError, type Account } from "@/lib/session"
import type { Payment } from "@/lib/payment"
import type { CreditHistory } from "@/lib/credit"

export type ProviderConnection = {
  // Reads retain removed-provider names for historical records only.
  id: string; provider: string; status: "untested" | "healthy" | "temporary_failure" | "credentials_rejected"; token: string
  auth_state?: "legacy" | "ready" | "refreshing" | "reauth_required" | "temporary_failure"
  source_merchant_id?: string; source_store_id?: string
  last_checked_at: string | null; last_failure: "" | "temporary" | "credential_rejected" | "incomplete" | "unclassified"
  diagnostic: { source?: string; http_status: number; failure: string; codes: string[]; body: { redacted: boolean; code?: number; record_count?: number; content_type?: string; root_type?: string; requested_from?: number; expected_total?: number; fields?: Record<string, { type: string; value?: number; outside_bounds?: boolean }>; list?: { amount?: string; status?: number; createTime?: number; paymentMethod?: number; transactionType?: number; service?: number }[] } | null } | null
  diagnostic_state: "unavailable" | "available" | "expired"
  diagnostic_recorded_at: string | null; diagnostic_expires_at: string | null
  merchant_codes?: string[]
  used_by_atlas?: boolean
  credential_incident: { id: string; opened_at: string } | null
}

export type Merchant = {
  id: string
  name: string
  code: string
  qris_payload: string
  connection: ProviderConnection
  outlet_filter: string
  unique_code_min: string
  unique_code_max: string
  whatsapp: string
  webhook_url: string
  webhook_secret: string
  archived: boolean
  has_active_payments: boolean
  configuration_ready: boolean
  unready_reason: "" | "archived" | "credentials_rejected" | "unsupported_provider" | "connection_unavailable"
  connection_source?: "dedicated" | "internal_user"
  connection_owner_id?: string
  connection_owner_email?: string
}

export type Dashboard = {
  user: Account
  merchants: Merchant[]
  payments: Payment[]
  credits: CreditHistory
  summary: DashboardSummary
}

export type DashboardSummary = {
  balance_exact: string
  payment_count: number
  active_count: number
  success_count: number
  success_amount_exact: string
  success_total_exact: string
  problem_connection_count: number
  active_merchant_count: number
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
  await merchantRequest("/api/v1/onboarding", "POST", merchantFormBody(values))
}

export function merchantFormBody(values: FormData, editing = false, extraFields: Record<string, string | boolean> = {}) {
  const input: Record<string, string> = {}
  for (const name of ["name", "code", "qris_payload", "outlet_filter", "whatsapp", "webhook_url", "connection_id"]) {
    if (!values.has(name)) continue
    input[name] = String(values.get(name) ?? "")
  }
  if (!editing) {
    input.provider = "gopay"
  }
  // Keep range integers exact all the way to Go's int64 decoder. Number() would
  // silently round values above 2^53. Only validated digit literals enter JSON.
  const bounds = ["unique_code_min", "unique_code_max"].map(name => {
    const raw = String(values.get(name) ?? "").trim()
    if (!/^[0-9]{1,19}$/.test(raw) || BigInt(raw) > 9223372036854775807n) {
      throw new AuthError("validation_error", "Periksa rentang Kode unik.", { [name]: "Isi bilangan bulat dari 0 hingga 9223372036854775807." })
    }
    return `"${name}":${BigInt(raw).toString()}`
  })
  return `${JSON.stringify({ ...input, ...extraFields }).slice(0, -1)},${bounds.join(",")}}`
}

export async function merchantRequest<T>(path: string, method: "POST" | "PATCH" | "PUT", body: string): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      method, credentials: "same-origin", headers: { "Content-Type": "application/json" },
      body, signal: AbortSignal.timeout(10000),
    })
  } catch {
    throw new AuthError("network_error", "Koneksi terputus. Muat ulang untuk memeriksa hasil penyimpanan; Merchant yang sudah tersimpan tidak dibuat ulang.")
  }
  const result = await response.json()
  if (!response.ok) throw new AuthError(result.error.code, result.error.message, result.error.fields)
  return result.data
}

export const readMerchantManagement = createServerFn({ method: "GET" }).handler(async (): Promise<{ merchants: Merchant[]; connections: ProviderConnection[] }> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (!process.env.API_INTERNAL_URL) throw new Error("Konfigurasi belum tersedia.")
  const [merchants, connections] = await Promise.all(["dashboard/merchants", "provider-connections"].map(async resource => {
    const items: (Merchant | ProviderConnection)[] = []
    let after = ""
    do {
      const url = new URL(`/api/v1/${resource}`, process.env.API_INTERNAL_URL)
      if (after) url.searchParams.set("after", after)
      const response = await fetch(url, {
        headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
      })
      if (!response.ok) throw new Error("Konfigurasi belum tersedia atau akses akun dibatasi.")
      const page: (Merchant | ProviderConnection)[] = (await response.json()).data
      items.push(...page)
      if (page.length < 100) break
      after = page[page.length - 1].id
    } while (after)
    return items
  }))
  return { merchants: merchants as Merchant[], connections: connections as ProviderConnection[] }
})
