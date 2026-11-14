import { createFileRoute, Link } from "@tanstack/react-router"
import { AccountUnavailable } from "@/components/account"
import { CreditPurchases } from "@/components/credit-purchase"
import { readPurchases } from "@/lib/credit-purchase"
import { requireAccount } from "@/lib/session"

export const Route = createFileRoute("/kredit")({
  beforeLoad: () => requireAccount("/dashboard"),
  loader: () => readPurchases(),
  headers: () => ({ "Cache-Control": "private, no-store" }),
  head: () => ({ meta: [{ title: "Beli Kredit — Atlas Notipay" }] }),
  errorComponent: AccountUnavailable,
  component: Page,
})

function Page() {
  const { user } = Route.useRouteContext()
  return <main id="main" className="page-section flex max-w-3xl flex-col gap-6"><Link to="/dashboard" className="underline">Dashboard</Link><h1 className="section-heading">Pembelian Kredit</h1><CreditPurchases owner={user.id} initial={Route.useLoaderData()} /></main>
}
