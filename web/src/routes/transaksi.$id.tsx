import { createFileRoute, Link } from "@tanstack/react-router"
import { PaymentDetail, PaymentUnavailable } from "@/components/payment"
import { readPayment } from "@/lib/payment"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/transaksi/$id")({
  beforeLoad: () => requireAccount("/dashboard"), loader: ({ params }) => readPayment({ data: params.id }),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Detail pembayaran — Atlas Notipay" }] }),
  errorComponent: PaymentUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/dashboard" className="underline">Dashboard</Link><h1 className="section-heading">Detail pembayaran</h1><PaymentDetail initial={Route.useLoaderData()} /></main>,
})
