import { AuthError } from "@/lib/session"

export type CreditHistory = {
  balance: number; balance_exact: string
  entries: { id: string; kind: string; delta: number; balance_after: number; balance_after_exact: string; created_at: string }[]
}
export type AdminUser = {
  id: string; email: string; login_method: string; balance: number; balance_exact: string
  email_verified: boolean; onboarding_complete: boolean; payments_blocked: boolean; access_frozen: boolean
}
export type UserPage = { items: AdminUser[]; next_cursor: string }
export type UserDetail = { user: AdminUser; credits: CreditHistory }
export type GrantInput = { user_id: string; amount: number; reason: string; title: string; body: string }
export type Grant = GrantInput & { id: string; email: string; status: "success"; ledger_id: string; balance_after: number; balance_after_exact: string; created_at: string }

export async function grantRequest<T>(path: string, input?: GrantInput, key?: string): Promise<T> {
  try {
    const response = await fetch(`/api/v1/admin/${path}`, {
      method: input ? "POST" : "GET", credentials: "same-origin", cache: "no-store",
      headers: input ? { "Content-Type": "application/json", "Idempotency-Key": key! } : undefined,
      body: input ? JSON.stringify(input) : undefined, signal: AbortSignal.timeout(10000),
    })
    const body = await response.json()
    if (!response.ok) throw new AuthError(body.error.code, body.error.message, body.error.fields)
    return body.data
  } catch (error) {
    if (error instanceof AuthError) throw error
    throw new AuthError("network_error", "Respons belum dipastikan. Ulangi dengan input dan key yang sama; pemberian tersimpan tidak dibuat ulang.")
  }
}
