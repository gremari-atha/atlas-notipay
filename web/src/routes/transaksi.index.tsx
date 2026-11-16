import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { PaymentHistory } from "@/components/payment-history"
import { buttonVariants } from "@/components/ui/button"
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
  component: () => <main id="main" className="page-section flex max-w-4xl flex-col gap-6"><div className="flex flex-wrap items-center justify-between gap-4"><h1 className="section-heading">Riwayat transaksi</h1><Link to="/transaksi/baru" className={buttonVariants()}>Buat pembayaran</Link></div><PaymentHistory initialFilters={Route.useSearch()} /></main>,
})
