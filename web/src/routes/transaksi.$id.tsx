import { createFileRoute } from "@tanstack/react-router"
import { PaymentDetail, PaymentNotFound, PaymentUnavailable } from "@/components/payment"
import { readPayment } from "@/lib/payment"
import { requireAccount } from "@/lib/session"
import { paymentReturnTo } from "@/lib/payment-search"

export const Route = createFileRoute("/transaksi/$id")({
  validateSearch: (search: Record<string, unknown>): { returnTo?: string } => ({ returnTo: typeof search.returnTo === "string" ? paymentReturnTo(search.returnTo) : undefined }),
  beforeLoad: () => requireAccount("/dashboard"), loader: ({ params }) => readPayment({ data: params.id }),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Detail pembayaran — Atlas Notipay" }] }),
  errorComponent: PaymentUnavailable,
  component: DetailPage,
})

function DetailPage() {
  const payment = Route.useLoaderData()
  const { returnTo } = Route.useSearch()
  if (!payment) return <PaymentNotFound />
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><a href={returnTo ?? (payment.kind === "credit_purchase" ? "/kredit" : "/transaksi")} className="self-start text-sm underline">{returnTo === "/dashboard" ? "Kembali ke ringkasan" : returnTo?.startsWith("/webhook-gagal") ? "Kembali ke kegagalan webhook" : returnTo?.startsWith("/kredit") || (!returnTo && payment.kind === "credit_purchase") ? "Kembali ke Kredit" : "Kembali ke hasil transaksi"}</a><h1 className="section-heading">Detail pembayaran</h1><PaymentDetail initial={payment} /></main>
}
