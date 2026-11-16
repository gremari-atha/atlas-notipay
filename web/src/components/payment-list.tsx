import { Link } from "@tanstack/react-router"
import { Badge } from "@/components/ui/badge"
import { rupiah, statusLabel } from "@/components/payment"
import type { Payment } from "@/lib/payment"

export function PaymentList({ payments, returnTo }: { payments: Payment[]; returnTo?: string }) {
  return <ul className="flex min-w-0 flex-col divide-y rounded-xl border bg-card">{payments.map(payment => <li key={payment.id} className="grid min-w-0 gap-3 p-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center">
    <div className="flex min-w-0 flex-col gap-1">
      <p className="break-words font-medium">{payment.kind === "credit_purchase" ? "Pembelian Kredit" : payment.reference_id || payment.description || "Pembayaran pelanggan"}</p>
      <p className="break-words text-sm text-muted-foreground">{payment.merchant_name} · <time dateTime={payment.created_at}>{new Date(payment.created_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</time></p>
    </div>
    <div className="flex flex-wrap items-center gap-3 sm:justify-end"><strong className="tabular-nums">{rupiah(payment.total)}</strong><Badge variant={payment.status === "success" ? "default" : "secondary"}>{statusLabel[payment.status]}</Badge><Link to="/transaksi/$id" params={{ id: payment.id }} search={returnTo ? { returnTo } : {}} aria-label={`Detail transaksi ${payment.id}`} className="text-sm underline underline-offset-4">Lihat detail</Link></div>
  </li>)}</ul>
}
