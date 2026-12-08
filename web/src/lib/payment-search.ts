export const paymentFilterNames = ["kind", "merchant_code", "id", "reference_id", "status", "created_from", "created_before"] as const
export type PaymentFilters = Partial<Record<typeof paymentFilterNames[number], string>>
export type PaymentSearch = PaymentFilters & { cursors?: string[] }

export function validatePaymentSearch(search: Record<string, unknown>): PaymentSearch {
  const result: PaymentSearch = {}
  for (const key of paymentFilterNames) {
    const value = search[key]
    if (typeof value === "string" && value.length > 0 && value.length <= 128) result[key] = value
  }
  if (result.kind && !["payment", "credit_purchase"].includes(result.kind)) delete result.kind
  if (result.status && !["active", "pending", "verifying", "success", "expired"].includes(result.status)) delete result.status
  if (Array.isArray(search.cursors) && search.cursors.length > 0 && search.cursors[0] === "" && search.cursors.every(value => typeof value === "string" && value.length <= 2048)) result.cursors = search.cursors
  return result
}

// Only known user destinations can be used as a return link, never an external
// URL supplied in a detail query string.
export function paymentReturnTo(value: unknown): string {
  return typeof value === "string" && (value === "/dashboard" || ["/kredit", "/kredit#isi", "/kredit#pembelian", "/kredit#riwayat", "/webhook-gagal"].includes(value) || value === "/transaksi" || value.startsWith("/transaksi?") || value.startsWith("/webhook-gagal?")) ? value : "/transaksi"
}
