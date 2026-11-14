export { adminRequest as grantRequest } from "@/lib/admin-request"
import type { CreditHistory } from "@/lib/credit"
export type AdminUser = {
  id: string; email: string; login_method: string; balance: number; balance_exact: string
  email_verified: boolean; onboarding_complete: boolean; payments_blocked: boolean; access_frozen: boolean
}
export type UserPage = { items: AdminUser[]; next_cursor: string }
export type UserDetail = { user: AdminUser; credits: CreditHistory }
export type GrantInput = { user_id: string; amount: number; reason: string; title: string; body: string }
export type Grant = GrantInput & { id: string; email: string; status: "success"; ledger_id: string; balance_after: number; balance_after_exact: string; created_at: string }
