import { createFileRoute, notFound } from "@tanstack/react-router"
import { PublicCheckout } from "@/components/payment"
import { PublicCheckoutFailure, PublicCheckoutLoading } from "@/components/payment-shell"
import { readPublicPayment } from "@/lib/payment"

export const Route = createFileRoute("/pay/$token")({
  loader: async ({ params }) => {
    const payment = await readPublicPayment({ data: params.token })
    if (!payment) throw notFound()
    return payment
  },
  headers: () => ({ "Cache-Control": "no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pembayaran QRIS — Atlas Notipay" }, { name: "robots", content: "noindex, nofollow" }, { name: "referrer", content: "no-referrer" }] }),
  pendingComponent: PublicCheckoutLoading,
  notFoundComponent: () => <PublicCheckoutFailure missing />,
  errorComponent: () => <PublicCheckoutFailure />,
  component: () => <PublicCheckout initial={Route.useLoaderData()} token={Route.useParams().token} />,
})
