import { Link } from "@tanstack/react-router"
import { formatDateTime } from "@/lib/date-format"
import { Badge } from "@/components/ui/badge"
import { rupiah, statusLabel } from "@/components/payment"
import type { Payment } from "@/lib/payment"
import { RecordTable } from "@/components/record-table"

export function PaymentList({ payments, returnTo, table = false, compact = false }: { payments: Payment[]; returnTo?: string; table?: boolean; compact?: boolean }) {
  const title = (payment: Payment) => payment.kind === "credit_purchase" ? "Pembelian Kredit" : payment.reference_id || payment.description || `Pembayaran ${payment.id.slice(-8)}`
  const detail = (payment: Payment) => <Link to="/transaksi/$id" params={{ id: payment.id }} search={returnTo ? { returnTo } : {}} aria-label={`Detail transaksi ${payment.id}`} className="text-sm underline underline-offset-4">Lihat detail</Link>
  if (table) return <RecordTable label="Daftar transaksi" columns={compact ? ["Pembayaran / Merchant", "Dibuat", "Total pembayaran", "Status", "Aksi"] : ["Pembayaran / referensi", "Merchant", "Dibuat", "Total pembayaran", "Status", "Aksi"]} rows={payments.map(payment => ({ id: payment.id, cells: [
    <span className="flex flex-col gap-1"><span className="font-medium">{title(payment)}</span>{compact && <span className="text-muted-foreground">{payment.merchant_name}</span>}</span>, ...(!compact ? [payment.merchant_name] : []),
    <time dateTime={payment.created_at} className="inline-block min-w-32">{formatDateTime(payment.created_at)}</time>,
    <strong className="block text-right tabular-nums">{rupiah(payment.total)}</strong>,
    <Badge variant={payment.status === "success" ? "default" : "secondary"}>{statusLabel[payment.status]}</Badge>, detail(payment),
  ] }))} />
  return <ul className="flex min-w-0 flex-col divide-y rounded-xl border bg-card">{payments.map(payment => <li key={payment.id} className="grid min-w-0 gap-3 p-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center">
    <div className="flex min-w-0 flex-col gap-1">
      <p className="break-words font-medium">{title(payment)}</p>
      <p className="break-words text-sm text-muted-foreground">{payment.merchant_name} · <time dateTime={payment.created_at}>{formatDateTime(payment.created_at)}</time></p>
    </div>
    <div className="flex flex-wrap items-center gap-3 sm:justify-end"><strong className="tabular-nums">{rupiah(payment.total)}</strong><Badge variant={payment.status === "success" ? "default" : "secondary"}>{statusLabel[payment.status]}</Badge><Link to="/transaksi/$id" params={{ id: payment.id }} search={returnTo ? { returnTo } : {}} aria-label={`Detail transaksi ${payment.id}`} className="text-sm underline underline-offset-4">Lihat detail</Link></div>
  </li>)}</ul>
}
