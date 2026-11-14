import type { AdminUser } from "@/lib/admin-credit-grant"
import type { CreditHistory } from "@/lib/credit"
export { adminRequest as restrictionRequest } from "@/lib/admin-request"

export const restrictionLabels = { block: "Blokir transaksi", unblock: "Buka blokir transaksi", freeze: "Bekukan akses akun", unfreeze: "Buka pembekuan akses" }
export type RestrictionAction = keyof typeof restrictionLabels
export type RestrictionInput = { action: RestrictionAction; reason: string }
export type Restriction = RestrictionInput & { id: string; user_id: string; changed: boolean; payments_blocked: boolean; access_frozen: boolean; created_at: string }
export type AccountDetail = { user: AdminUser; credits: CreditHistory; restrictions: Restriction[] }
