import { createServerFn } from "@tanstack/react-start"
import { getRequestHeader, setResponseHeader } from "@tanstack/react-start/server"
import { AuthError } from "@/lib/session"
import type { ProviderConnection } from "@/lib/merchant"

type JSONValue = string | number | boolean | null | JSONValue[] | { [key: string]: JSONValue }

export type PublicPayment = {
	 kind?: "payment" | "credit_purchase"
  merchant_name: string; description: string; whatsapp: string
  amount: number; unique_code: number; total: number; qris_payload: string
  created_at: string; expires_at: string; checking_ends_at: string
  status: "pending" | "verifying" | "success" | "expired"; status_version: number; server_now: string
  return_url?: string
}
export type Payment = PublicPayment & {
  id: string; merchant_code: string; outlet_filter: string; mode: "payment_page" | "qris_payload"
  rate_percent: string; fee: number; payment_url: string
  callback_url?: string; reference_id: string; metadata?: { [key: string]: JSONValue }
  provider_evidence?: ProviderEvidence
  connection?: ProviderConnection
  credit_adjustment?: { id: string; delta: number; ledger_id: string; created_at: string }
}
export type ProviderEvidence = {
  provider: string; connection_id: string; id: string; source_merchant_id: string
  outlet_id: string; outlet_name: string; amount: number; currency: "IDR"; amount_basis: "gross"
  status: "success"; raw_status: string; received_at: string; raw_time: string; time_meaning: "provider_received"; time_precision: string
  raw_amount?: string; payment_method?: number; transaction_type?: number; service?: number
  semantics_reference?: string; source_identity_verified: boolean
  provenance: { kind: "synthetic" | "authorized_capture" | "provider_http"; reference: string; body_sha256: string }
}
export type PaymentInput = { merchant_code: string; amount: number; description: string }

function validIdentifier(data: unknown): data is string {
  return typeof data === "string" && /^[A-Z2-7]{20,128}$/.test(data)
}

function identifier(data: string) {
  if (!validIdentifier(data)) throw new Error("Pembayaran tidak ditemukan.")
  return data
}

export const readPayment = createServerFn({ method: "GET" }).validator((data: string) => validIdentifier(data) ? data : null).handler(async ({ data }): Promise<Payment | null> => {
  setResponseHeader("Cache-Control", "private, no-store")
  if (data === null) return null
  if (!process.env.API_INTERNAL_URL) throw new Error("Pembayaran belum dapat dimuat.")
  const response = await fetch(new URL(`/api/v1/dashboard/transactions/${encodeURIComponent(data)}`, process.env.API_INTERNAL_URL), {
    headers: { Cookie: getRequestHeader("Cookie") ?? "" }, cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (response.status === 404) return null
  if (!response.ok) throw new Error("Pembayaran belum dapat dimuat atau akses belum tersedia.")
  return (await response.json()).data
})

export const readPublicPayment = createServerFn({ method: "GET" }).validator(identifier).handler(async ({ data }): Promise<PublicPayment> => {
  setResponseHeader("Cache-Control", "no-store")
  setResponseHeader("Referrer-Policy", "no-referrer")
  if (!process.env.API_INTERNAL_URL) throw new Error("Pembayaran belum dapat dimuat.")
  const response = await fetch(new URL(`/api/v1/public/payments/${encodeURIComponent(data)}`, process.env.API_INTERNAL_URL), {
    cache: "no-store", signal: AbortSignal.timeout(5000),
  })
  if (!response.ok) throw new Error("Pembayaran tidak ditemukan atau layanan belum tersedia.")
  return (await response.json()).data
})

export async function createPayment(key: string, input: PaymentInput): Promise<Payment> {
  let response: Response
  try {
    response = await fetch("/api/v1/dashboard/transactions", {
      method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "Idempotency-Key": key },
      body: JSON.stringify(input), signal: AbortSignal.timeout(10000),
    })
  } catch { throw new AuthError("network_error", "Koneksi terputus. Coba lagi dengan key yang sama; pembayaran yang sudah tersimpan tidak dibuat ulang.") }
  const result = await response.json()
  if (!response.ok) throw new AuthError(result.error.code, result.error.message, result.error.fields)
  return result.data
}
