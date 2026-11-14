import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { PaymentForm } from "@/components/payment"
import { readDashboard, readMerchantManagement } from "@/lib/merchant"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/transaksi/baru")({
  beforeLoad: () => requireAccount("/dashboard"), loader: async () => {
    const [dashboard, configuration] = await Promise.all([readDashboard(), readMerchantManagement()])
    return { ...dashboard, merchants: configuration.merchants }
  },
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Buat pembayaran — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/dashboard" className="underline">Dashboard</Link><h1 className="section-heading">Buat pembayaran</h1><PaymentForm dashboard={Route.useLoaderData()} /></main>,
})
