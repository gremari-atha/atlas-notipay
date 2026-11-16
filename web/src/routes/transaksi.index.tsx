import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { PaymentHistory } from "@/components/payment-history"
import { buttonVariants } from "@/components/ui/button"
import { requireAccount } from "@/lib/session"
import { validatePaymentSearch } from "@/lib/payment-search"

export const Route = createFileRoute("/transaksi/")({
  validateSearch: validatePaymentSearch,
  beforeLoad: () => requireAccount("/dashboard"),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Riwayat transaksi — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Page,
})

function Page() {
  const navigate = Route.useNavigate()
  return <main id="main" className="page-section flex max-w-4xl flex-col gap-6"><div className="flex flex-wrap items-center justify-between gap-4"><h1 className="section-heading">Riwayat transaksi</h1><Link to="/transaksi/baru" className={buttonVariants()}>Buat pembayaran</Link></div><PaymentHistory initialFilters={Route.useSearch()} onSearch={search => { void navigate({ search }) }} /></main>
}
