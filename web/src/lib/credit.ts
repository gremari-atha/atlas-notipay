export type CreditEntry = {
  id: string; kind: string; delta: number; balance_after: number; balance_after_exact: string; created_at: string
  adjustment_id?: string; payment_id?: string; source_reference?: string
}

export type CreditHistory = { balance: number; balance_exact: string; entries: CreditEntry[] }
