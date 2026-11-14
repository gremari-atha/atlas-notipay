import { createFileRoute, Link } from "@tanstack/react-router"
import { PaymentDetail, PaymentNotFound, PaymentUnavailable } from "@/components/payment"
import { readPayment } from "@/lib/payment"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/transaksi/$id")({
  beforeLoad: () => requireAccount("/dashboard"), loader: ({ params }) => readPayment({ data: params.id }),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Detail pembayaran — Atlas Notipay" }] }),
  errorComponent: PaymentUnavailable,
  component: DetailPage,
})

function DetailPage() {
  const payment = Route.useLoaderData()
  if (!payment) return <PaymentNotFound />
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><nav className="flex flex-wrap gap-4" aria-label="Transaksi"><Link to="/dashboard" className="underline">Dashboard</Link><Link to="/transaksi" className="underline">Riwayat transaksi</Link></nav><h1 className="section-heading">Detail pembayaran</h1><PaymentDetail initial={payment} /></main>
}
