import type { Payment } from "@/lib/payment"
import { formatDateTime } from "@/lib/date-format"
import type { CreditEntry } from "@/lib/credit"
import type { ProviderConnection } from "@/lib/merchant"
import type { WebhookRun } from "@/components/webhook-history"
import type { Adjustment } from "@/lib/credit-adjustment"

export type PlatformSummary = {
  user_count: number; payment_count: number; active_payment_count: number; successful_payment_count: number
  payment_principal_exact: string; payment_total_exact: string; purchase_count: number; purchase_principal_exact: string; purchase_total_exact: string
  service_fees_exact: string; grants_exact: string; adjustments_exact: string; registration_bonus_exact: string; credit_balance_exact: string
  problem_connection_count: number; failed_webhook_count: number; failed_batch_recipient_count: number
}
export type TransactionResult = { payment: Payment; user_id: string; email: string; provider: string; connection_id: string }
export type TransactionInspection = TransactionResult & {
  merchant_id: string; postings: CreditEntry[]
  adjustment?: Adjustment
  events: { id: string; status_version: number; occurred_at: string; body: string }[]
}
export type ConnectionDiagnostic = Omit<ProviderConnection, "token" | "credential_incident"> & {
  user_id: string; email: string; owner_kind: string; last_attempt_at: string | null; last_success_at: string | null; last_failure_at: string | null; incident_open: boolean
}
export type Job = { id: string; kind: string; status: string; due_at: string; attempts: number; lease_until: string | null; user_id: string; payment_id: string; event_id: string; batch_id: string; last_completed_at: string | null; last_cleaned: number; total_cleaned: number }
export type RunInspection = WebhookRun & { event_id: string; payment_id: string; merchant_id: string; user_id: string }
export const operationTime = (value: string | null) => formatDateTime(value, true)
export const exactNumber = (value: string) => BigInt(value).toLocaleString("id-ID")
export const transactionLink = (id: string, returnTo?: string) => `/admin/transaksi/${encodeURIComponent(id)}${returnTo ? `?${new URLSearchParams({ returnTo: adminReturnTo(returnTo) })}` : ""}`
export function userLink(id: string, context: { returnTo?: string; q?: string } = {}) {
  const params = new URLSearchParams({ user_id: id })
  if (context.q) params.set("q", context.q)
  if (context.returnTo) params.set("returnTo", adminReturnTo(context.returnTo))
  return `/admin/pengguna?${params}`
}
export const queryStrings = (search: Record<string, unknown>, names: string[]) => Object.fromEntries(names.flatMap(name => typeof search[name] === "string" && search[name].length <= (name === "returnTo" ? 4096 : name === "cursor" || name.endsWith("_cursor") ? 2048 : 512) ? [[name, search[name]]] : [])) as Record<string, string>

// Only known Admin object/list destinations may become return links.
export function adminReturnTo(value: unknown) {
  if (typeof value !== "string" || value.length > 4096) return "/admin/transaksi"
  try {
    const url = new URL(value, "https://atlas.invalid")
    if (url.origin === "https://atlas.invalid" && (/^\/admin\/transaksi(?:\/[^/]+)?$/.test(url.pathname) || url.pathname === "/admin/pengguna")) return url.pathname + url.search
  } catch { /* Invalid context falls back to the transaction list. */ }
  return "/admin/transaksi"
}
