export type BatchInput = { audience: "selected" | "all_verified"; user_ids: string[]; amount: number; reason: string; title: string; body: string }
export type Batch = Omit<BatchInput, "user_ids"> & {
  id: string; created_at: string; snapshot_done: boolean
  total: number; succeeded: number; failed: number; remaining: number
  status: "snapshotting" | "running" | "completed" | "completed_with_errors"
}
export type BatchRecipient = {
  user_id: string; email: string; status: "pending" | "success" | "failed"
  ledger_id: string | null; balance_after_exact: string | null
  attempts: number; error_code: string; next_attempt_at: string | null; processed_at: string | null
}
export type BatchResults = { items: BatchRecipient[]; next_cursor: string }
export type BatchPage = { items: Batch[]; next_cursor: string }
