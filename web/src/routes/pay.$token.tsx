import { createFileRoute } from "@tanstack/react-router"
import { PaymentUnavailable, PublicCheckout } from "@/components/payment"
import { readPublicPayment } from "@/lib/payment"

export const Route = createFileRoute("/pay/$token")({
  loader: ({ params }) => readPublicPayment({ data: params.token }),
  headers: () => ({ "Cache-Control": "no-store", "Referrer-Policy": "no-referrer" }),
  head: () => ({ meta: [{ title: "Pembayaran QRIS — Atlas Notipay" }, { name: "robots", content: "noindex, nofollow" }, { name: "referrer", content: "no-referrer" }] }),
  errorComponent: PaymentUnavailable,
  component: () => <PublicCheckout initial={Route.useLoaderData()} token={Route.useParams().token} />,
})
