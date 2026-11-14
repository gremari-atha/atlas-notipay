import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { PaymentHistory } from "@/components/payment-history"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/transaksi/")({
  validateSearch: (search: Record<string, unknown>): { kind?: string; status?: string } => ({
    kind: search.kind === "payment" || search.kind === "credit_purchase" ? search.kind : undefined,
    status: typeof search.status === "string" && ["active", "pending", "verifying", "success", "expired"].includes(search.status) ? search.status : undefined,
  }),
  beforeLoad: () => requireAccount("/dashboard"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Riwayat transaksi — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: () => <main id="main" className="page-section flex max-w-4xl flex-col gap-6"><Link to="/dashboard" className="underline">Dashboard</Link><h1 className="section-heading">Riwayat transaksi</h1><PaymentHistory initialFilters={Route.useSearch()} /></main>,
})
