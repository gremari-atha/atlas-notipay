import type { Payment } from "@/lib/payment"
import { AuthError } from "@/lib/session"

export type AdjustmentInput = { user_id: string; delta: number; reason: string; source_reference: string; payment_id: string; provider_id: string; payment_reviewed: boolean }
export type Adjustment = AdjustmentInput & { id: string; actor: "admin"; email: string; provider: string; connection_id: string; ledger_id: string; balance_after_exact: string; created_at: string }
export type PurchaseInspection = { payment: Payment; user_id: string; email: string; provider: string; connection_id: string }
export type PurchaseSearch = { items: PurchaseInspection[]; next_cursor: string }

export async function adjustmentRequest<T>(path: string, input?: AdjustmentInput, key?: string): Promise<T> {
  try {
    const response = await fetch(`/api/v1/admin/${path}`, { method: input ? "POST" : "GET", credentials: "same-origin", cache: "no-store", headers: input ? { "Content-Type": "application/json", "Idempotency-Key": key! } : undefined, body: input ? JSON.stringify(input) : undefined, signal: AbortSignal.timeout(10000) })
    const body = await response.json()
    if (!response.ok) throw new AuthError(body.error.code, body.error.message, body.error.fields)
    return body.data
  } catch (error) {
    if (error instanceof AuthError) throw error
    throw new AuthError("network_error", "Respons belum dipastikan. Ulangi dengan input dan key yang sama; penyesuaian tersimpan tidak dibuat ulang.")
  }
}
